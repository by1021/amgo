package api

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"amgo/server/internal/agent"
	agenttypes "amgo/server/internal/agent/types"
	"amgo/server/internal/fs"
	"amgo/server/internal/session"
	"github.com/gorilla/websocket"
)

// The subprocess only advances when the test releases each chunk. This makes
// the disconnect occur during a real turn rather than between two turns.
func TestReconnectACPProcess(t *testing.T) {
	dir := os.Getenv("AMGO_TEST_RECONNECT_DIR")
	if dir == "" {
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	out := json.NewEncoder(os.Stdout)
	for scanner.Scan() {
		var req struct {
			ID     any
			Method string
			Params struct{ SessionID string }
		}
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			t.Fatal(err)
		}
		var result any = map[string]any{}
		switch req.Method {
		case "initialize":
			result = map[string]any{"protocolVersion": 1, "agentCapabilities": map[string]any{}}
		case "session/new":
			result = map[string]string{"sessionId": "fixture"}
		case "session/prompt":
			f, err := os.OpenFile(filepath.Join(dir, "calls"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintln(f, "prompt")
			f.Close()
			for _, part := range []string{"first", "offline", "live", "finish"} {
				deadline := time.Now().Add(15 * time.Second)
				for {
					if _, err := os.Stat(filepath.Join(dir, part)); err == nil {
						break
					}
					if time.Now().After(deadline) {
						t.Fatalf("waiting for %s", part)
					}
					time.Sleep(5 * time.Millisecond)
				}
				if part == "finish" {
					break
				}
				update := map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]string{"type": "text", "text": part}}
				_ = out.Encode(map[string]any{"jsonrpc": "2.0", "method": "session/update", "params": map[string]any{"sessionId": req.Params.SessionID, "update": update}})
			}
			result = map[string]string{"stopReason": "end_turn"}
		}
		if req.ID != nil {
			_ = out.Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
		}
	}
}

func dialSessionWS(t *testing.T, server *httptest.Server) *websocket.Conn {
	t.Helper()
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/ws?client_id=device", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func readSessionWS(t *testing.T, conn *websocket.Conn, want string) WSResponse {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	for {
		var resp WSResponse
		if err := conn.ReadJSON(&resp); err != nil {
			t.Fatalf("waiting for %s: %v", want, err)
		}
		if resp.Type == want {
			return resp
		}
		switch resp.Type {
		case "session.meta.updated", "session.user_message", "session.queue.updated", "agent.status.changed":
			continue
		}
		t.Fatalf("want %s, got %+v error=%+v", want, resp, resp.Error)
	}
}

func waitSessionWS(t *testing.T, what string, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ready() {
		if time.Now().After(deadline) {
			t.Fatalf("timeout waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestHostAliveReconnectCursorAndRequestID(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	release := func(part string) {
		if err := os.WriteFile(filepath.Join(dir, part), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	registry := fs.NewRegistry(filepath.Join(dir, "registry.json"))
	root, err := registry.Upsert(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pool := agent.NewPool(agent.Config{Agents: []agent.Definition{{Name: "fixture", Protocol: agent.ProtocolACP, Command: exe, Args: []string{"-test.run=^TestReconnectACPProcess$"}, Env: map[string]string{"AMGO_TEST_RECONNECT_DIR": dir}}}})
	defer pool.CloseAll()
	app := &AppContext{Dirs: registry, Agents: pool}
	mgr, err := app.GetSessionManager(root.ID)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := mgr.Create(context.Background(), session.CreateInput{Type: session.TypeChat, Agent: "fixture"})
	if err != nil {
		t.Fatal(err)
	}
	hub := app.GetSessionStreamHub()
	handler := &WSHandler{AppContext: app}
	server := httptest.NewServer(handler)
	defer server.Close()
	conn := dialSessionWS(t, server)
	submit := WSRequest{ID: "one", Type: "session.message", Payload: map[string]any{"root_id": root.ID, "session_key": sess.Key, "agent": "fixture", "content": "hello", "type": "chat"}}
	send := func(req WSRequest) {
		t.Helper()
		if err := conn.WriteJSON(req); err != nil {
			t.Fatal(err)
		}
	}
	chunk := func(want string) string {
		t.Helper()
		resp := readSessionWS(t, conn, "session.stream")
		event := resp.Payload["event"].(map[string]any)
		if event["type"] != "message_chunk" || event["data"].(map[string]any)["content"] != want {
			t.Fatalf("want %s, got %+v", want, event)
		}
		return event["event_cursor"].(string)
	}
	release("first")
	send(submit)
	accepted := readSessionWS(t, conn, "session.accepted")
	cursor := chunk("first")
	conn.Close()
	waitSessionWS(t, "unregister", func() bool { return len(hub.GetSessionClientIDs(sess.Key, false)) == 0 })
	release("offline")
	waitSessionWS(t, "offline chunk", func() bool { return strings.HasSuffix(hub.PendingSessionSnapshot(sess.Key).Summary, "offline") })
	if _, ok := pool.Get("fixture-" + sess.Key); !ok || !hub.IsSessionReplying(sess.Key) {
		t.Fatal("session died on disconnect")
	}
	conn = dialSessionWS(t, server)
	send(WSRequest{Type: "session.ready", Payload: map[string]any{"root_id": root.ID, "session_key": sess.Key, "event_cursor": cursor}})
	if chunk("offline") == cursor {
		t.Fatal("duplicate cursor")
	}
	send(submit)
	if got := readSessionWS(t, conn, "session.accepted"); got.Payload["timestamp"] != accepted.Payload["timestamp"] {
		t.Fatal("changed acceptance time")
	}
	release("live")
	chunk("live")
	release("finish")
	for {
		_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
		var resp WSResponse
		if err := conn.ReadJSON(&resp); err != nil {
			t.Fatal(err)
		}
		if resp.Type == "session.done" && resp.ID == submit.ID {
			break
		}
		if resp.Type == "session.stream" && resp.Payload["event"].(map[string]any)["type"] == "message_done" {
			continue
		}
		t.Fatalf("unexpected event after live: %+v", resp)
	}
	waitSessionWS(t, "turn cleanup", func() bool { return hub.sessionEditIdle(sess.Key) })
	send(submit)
	if got := readSessionWS(t, conn, "session.accepted"); got.Payload["timestamp"] != accepted.Payload["timestamp"] {
		t.Fatal("changed completed acceptance time")
	}
	if done := readSessionWS(t, conn, "session.done"); done.ID != submit.ID || done.Payload["replay"] != true || done.Payload["receipt_only"] != true {
		t.Fatalf("done not replayed: %+v", done)
	}
	if calls, err := os.ReadFile(filepath.Join(dir, "calls")); err != nil || string(calls) != "prompt\n" {
		t.Fatalf("agent calls = %q, %v", calls, err)
	}
	pool.CloseAll()
	if _, ok := pool.Get("fixture-" + sess.Key); ok {
		t.Fatal("session survived shutdown")
	}
}

func TestReconnectSupersededReadyCannotClaimNewSocket(t *testing.T) {
	hub := NewStreamHub(nil)
	first, second := &websocket.Conn{}, &websocket.Conn{}
	hub.RegisterClient("device", first)
	hub.BindSessionClient("s", "device")
	hub.replayStates[pendingClientKey("device", "s")] = &ClientReplayState{Status: ClientStreamStatusReplay}
	hub.RegisterClient("device", second)
	hub.UnregisterClient("device", first)
	hub.replayPending("root", "device", "s", "1:1", first)
	if hub.HasReplayClients("root", "s") || len(hub.GetSessionClientIDs("s", false)) != 0 {
		t.Fatal("stale ready registered on replacement")
	}
	if err := hub.WriteJSON("device", first, WSResponse{}); err != nil || hub.connLocks[first] != nil {
		t.Fatal("stale callback re-registered old socket")
	}
}

func TestReconnectReplacementWaitsForCursor(t *testing.T) {
	app := &AppContext{}
	hub := app.GetSessionStreamHub()
	server := httptest.NewServer(&WSHandler{AppContext: app})
	defer server.Close()
	hub.SetPendingUserAt("root", "s", "", "pi", "", "", "", "", false, "hi", time.Now(), 8)
	first := dialSessionWS(t, server)
	ready := func(conn *websocket.Conn, cursor string) {
		t.Helper()
		if err := conn.WriteJSON(WSRequest{Type: "session.ready", Payload: map[string]any{"root_id": "root", "session_key": "s", "event_cursor": cursor}}); err != nil {
			t.Fatal(err)
		}
	}
	cursor := func(conn *websocket.Conn) any {
		t.Helper()
		return readSessionWS(t, conn, "session.stream").Payload["event"].(map[string]any)["event_cursor"]
	}
	ready(first, "")
	hub.BroadcastSessionStream("root", "s", &StreamEvent{Type: "message_chunk"})
	if got := cursor(first); got != "8:1" {
		t.Fatalf("first cursor = %v", got)
	}
	hub.mu.RLock()
	old := hub.clients["device"]
	hub.mu.RUnlock()
	second := dialSessionWS(t, server)
	waitSessionWS(t, "replacement registration", func() bool {
		hub.mu.RLock()
		defer hub.mu.RUnlock()
		return hub.clients["device"] != nil && hub.clients["device"] != old
	})
	hub.BroadcastSessionStream("root", "s", &StreamEvent{Type: "message_chunk"})
	ready(second, "8:1")
	if got := cursor(second); got != "8:2" {
		t.Fatalf("missing cursor = %v", got)
	}
	hub.BroadcastSessionStream("root", "s", &StreamEvent{Type: "message_chunk"})
	if got := cursor(second); got != "8:3" {
		t.Fatalf("duplicate after replacement: %v", got)
	}
}

func newAsyncAnswerFixture(t *testing.T, command string) (*WSHandler, WSRequest) {
	t.Helper()
	registry := fs.NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	root, err := registry.Upsert(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pool := agent.NewPool(agent.Config{Agents: []agent.Definition{{Name: "codex", Protocol: agent.ProtocolCodexSDK, Command: command}}})
	t.Cleanup(pool.CloseAll)
	app := &AppContext{Dirs: registry, Agents: pool}
	mgr, err := app.GetSessionManager(root.ID)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	sess, err := mgr.Create(ctx, session.CreateInput{Type: session.TypeChat, Agent: "codex"})
	if err != nil {
		t.Fatal(err)
	}
	call := agenttypes.ToolCall{CallID: "ask", Kind: agenttypes.ToolKindAskUser, RawType: "request_user_input_async", Status: "running", Meta: map[string]any{"toolUseId": "ask", "questions": []agenttypes.AskUserQuestionItem{{Question: "Go?"}}}}
	if err := mgr.AddExchangeAux(ctx, sess.Key, session.ExchangeAux{Seq: 1, ToolCall: &call}); err != nil {
		t.Fatal(err)
	}
	handler := &WSHandler{AppContext: app}
	req := WSRequest{ID: "answer", Type: "session.answer_question", Payload: map[string]any{"root_id": root.ID, "session_key": sess.Key, "tool_use_id": "ask", "answers": map[string]any{"q_0": "yes"}}}
	return handler, req
}

func TestReconnectAsyncAnswerFailureClearsPending(t *testing.T) {
	handler, req := newAsyncAnswerFixture(t, filepath.Join(t.TempDir(), "missing-codex"))
	result := handler.handleSessionAnswerQuestion(context.Background(), nil, "device", req)
	if result.response.Error == nil || result.response.Error.Code != "session.answer_question_failed" {
		t.Fatalf("expected startup failure: %+v", result)
	}
	if handler.AppContext.GetSessionStreamHub().IsSessionReplying(getString(req.Payload, "session_key")) {
		t.Fatal("failed async answer left pending turn")
	}
	if result.done == nil || result.done.ID != req.ID {
		t.Fatal("missing completion receipt for failed turn")
	}
}

// In the child the SDK supplies its own app-server arguments, not Go test flags.
func TestMain(m *testing.M) {
	dir := os.Getenv("AMGO_TEST_ASYNC_ANSWER_DIR")
	if dir == "" {
		os.Exit(m.Run())
	}
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var req struct {
			ID     json.RawMessage
			Method string
		}
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			panic(err)
		}
		if req.ID == nil {
			continue
		}
		reply := func(data string) { fmt.Printf(`{"jsonrpc":"2.0","id":%s,"result":%s}`+"\n", req.ID, data) }
		switch req.Method {
		case "initialize":
			reply(`{"userAgent":"fixture"}`)
		case "thread/start":
			reply(`{"thread":{"id":"fixture"},"model":"fixture"}`)
		case "turn/start":
			reply(`{"turn":{"id":"turn1","status":"inProgress"}}`)
			if err := os.WriteFile(filepath.Join(dir, "started"), nil, 0600); err != nil {
				panic(err)
			}
			until := time.Now().Add(10 * time.Second)
			for {
				if _, err := os.Stat(filepath.Join(dir, "release")); err == nil {
					break
				}
				if time.Now().After(until) {
					os.Exit(2)
				}
				time.Sleep(5 * time.Millisecond)
			}
			fmt.Println(`{"method":"turn/started","params":{"threadId":"fixture","turn":{"id":"turn1","status":"inProgress"}}}`)
			fmt.Println(`{"method":"item/completed","params":{"threadId":"fixture","turnId":"turn1","item":{"id":"message1","type":"agentMessage","text":"after disconnect"}}}`)
			fmt.Println(`{"method":"turn/completed","params":{"threadId":"fixture","turn":{"id":"turn1","status":"completed"}}}`)
		default:
			reply("{}")
		}
	}
	os.Exit(0)
}

func TestReconnectAsyncAnswerSurvivesDisconnect(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AMGO_TEST_ASYNC_ANSWER_DIR", dir)
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	handler, req := newAsyncAnswerFixture(t, exe)
	server := httptest.NewServer(handler)
	defer server.Close()
	hub := handler.AppContext.GetSessionStreamHub()
	key := getString(req.Payload, "session_key")
	conn := dialSessionWS(t, server)
	if err := conn.WriteJSON(req); err != nil {
		t.Fatal(err)
	}
	waitSessionWS(t, "answer turn", func() bool { _, err := os.Stat(filepath.Join(dir, "started")); return err == nil })
	conn.Close()
	waitSessionWS(t, "socket close", func() bool { return len(hub.getAllClientIDs()) == 0 })
	if !hub.IsSessionReplying(key) {
		t.Fatal("answer did not stay active")
	}
	conn = dialSessionWS(t, server)
	if err := conn.WriteJSON(req); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "release"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	readSessionWS(t, conn, "session.answer_question.accepted")
	done := readSessionWS(t, conn, "session.done")
	if done.ID != req.ID || done.Payload["receipt_only"] != true || hub.IsSessionReplying(key) {
		t.Fatalf("answer did not finish: %+v", done)
	}
	mgr, err := handler.AppContext.GetSessionManager(getString(req.Payload, "root_id"))
	if err != nil {
		t.Fatal(err)
	}
	current, err := mgr.Get(context.Background(), key, 0)
	if err != nil || len(current.Exchanges) == 0 || !strings.Contains(current.Exchanges[len(current.Exchanges)-1].Content, "after disconnect") {
		t.Fatalf("no persisted offline reply: %+v err=%v", current, err)
	}
}
