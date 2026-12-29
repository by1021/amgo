package api

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"amgo/server/internal/agent"
	"amgo/server/internal/fs"
	"amgo/server/internal/session"
	"github.com/gorilla/websocket"
)

func TestRequestIDCreationAliasesAndFailure(t *testing.T) {
	var book requestBook
	scope := requestScope{"root", "", "session.message", "id"}
	r, _ := book.reserve(scope)
	if dup, owner := book.reserve(scope); owner || dup != r {
		t.Fatal("duplicate creation")
	}
	select {
	case <-r.ready:
		t.Fatal("premature acceptance")
	default:
	}
	book.resolve(scope, "created", nil)
	<-r.ready
	actual := scope
	actual.session = "created"
	book.finish(actual, buildSessionDoneResponse(scope.root, actual.session, scope.id, true))
	for _, s := range []requestScope{scope, actual} {
		if got, owner := book.reserve(s); owner || got.key != "created" || got.done == nil || got.done.ID != "id" {
			t.Fatalf("alias lost: %+v", got)
		}
	}
	for _, s := range []requestScope{{"other", "", "session.message", "id"}, {"root", "other", "session.message", "id"}, {"root", "", "session.slash_command.run", "id"}} {
		failed, owner := book.reserve(s)
		if !owner {
			t.Fatal("cross-scope collision")
		}
		book.resolve(s, "", &WSResponseError{Code: "creation_failed"})
		<-failed.ready
		if failed.failure == nil {
			t.Fatal("failure acknowledged as accepted")
		}
		if _, retry := book.reserve(s); !retry {
			t.Fatal("failed creation blocked retry")
		}
	}
}

func TestRequestIDConcurrentReservation(t *testing.T) {
	var book requestBook
	var owners atomic.Int32
	var wg sync.WaitGroup
	scope := requestScope{"root", "s", "session.message", "id"}
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, owner := book.reserve(scope)
			if owner {
				owners.Add(1)
				book.resolve(scope, "s", nil)
			}
			select {
			case <-r.ready:
				if r.key != "s" {
					t.Error("lost resolved key")
				}
			case <-time.After(3 * time.Second):
				t.Error("waiter stuck")
			}
		}()
	}
	wg.Wait()
	if owners.Load() != 1 {
		t.Fatalf("owners=%d", owners.Load())
	}
}

func TestCancelInterruptAndPermissionCapabilities(t *testing.T) {
	registry := fs.NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	root, err := registry.Upsert(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pool := agent.NewPool(agent.Config{Agents: []agent.Definition{{Name: "pi", Protocol: agent.ProtocolACP}, {Name: "codex", Protocol: agent.ProtocolCodexSDK}}})
	defer pool.CloseAll()
	app := &AppContext{Dirs: registry, Agents: pool}
	mgr, err := app.GetSessionManager(root.ID)
	if err != nil {
		t.Fatal(err)
	}
	hub := app.GetSessionStreamHub()
	server := httptest.NewServer(&WSHandler{AppContext: app})
	defer server.Close()
	conn := dialSessionWS(t, server)
	for _, name := range []string{"missing", "pi", "codex"} {
		sess, err := mgr.Create(context.Background(), session.CreateInput{Type: session.TypeChat, Agent: name})
		if err != nil {
			t.Fatal(err)
		}
		hub.SetPendingReply(root.ID, sess.Key, "test")
		hub.EnqueueSessionMessage(root.ID, sess.Key, "test", QueuedUserMessage{ID: "first"})
		hub.EnqueueSessionMessage(root.ID, sess.Key, "test", QueuedUserMessage{ID: "second"})
		answerBroadcast := false
		send := func(op, want, code string) {
			t.Helper()
			if err := conn.WriteJSON(WSRequest{Type: op, ID: op, Payload: map[string]any{"session_key": sess.Key, "root_id": root.ID, "agent": "codex", "tool_use_id": "missing", "answers": map[string]string{"q": "yes"}, "queue_id": "second"}}); err != nil {
				t.Fatal(err)
			}
			if code == "session.answer_question_failed" && !answerBroadcast {
				answerBroadcast = true
				// Runtime errors are broadcast to bound subscribers before the RPC error.
				event := readSessionWS(t, conn, "session.stream")
				if event.Payload["event"].(map[string]any)["type"] != "error" {
					t.Fatalf("expected error broadcast: %+v", event)
				}
			}
			resp := readSessionWS(t, conn, want)
			if resp.ID != op || code != "" && (resp.Error == nil || resp.Error.Code != code) {
				t.Fatalf("%s %s: %+v", name, op, resp)
			}
		}
		if name == "missing" {
			send("session.cancel", "session.error", "session.cancel_unsupported")
			send("session.interrupt", "session.error", "session.interrupt_unsupported")
			send("session.queue.send_now", "session.error", "session.interrupt_unsupported")
			_, queue, frozen := hub.queueSnapshot(sess.Key)
			if frozen || len(queue) != 2 || queue[0].ID != "first" {
				t.Fatal("unsupported operation changed queue")
			}
		} else {
			for _, op := range []string{"session.cancel", "session.interrupt"} {
				send(op, op+".accepted", "")
				hub.UnfreezeQueuedSessionMessages(sess.Key)
				send(op, op+".accepted", "")
				if _, _, frozen := hub.queueSnapshot(sess.Key); frozen {
					t.Errorf("duplicate %s froze a later queue", op)
				}
			}
			send("session.queue.send_now", "session.accepted", "")
		}
		if name == "codex" {
			send("session.answer_question", "session.error", "session.answer_question_failed")
			send("session.answer_question", "session.error", "session.answer_question_failed")
		} else {
			send("session.answer_question", "session.error", "session.permission_unsupported")
		}
	}
}

func TestRequestIDSlashDoneReplay(t *testing.T) {
	app := &AppContext{}
	server := httptest.NewServer(&WSHandler{AppContext: app})
	defer server.Close()
	conn := dialSessionWS(t, server)
	request := WSRequest{ID: "cmd", Type: "session.slash_command.run", Payload: map[string]any{"root_id": "missing", "agent": "codex", "command": "status"}}
	var stamp any
	for i := 0; i < 2; i++ {
		if err := conn.WriteJSON(request); err != nil {
			t.Fatal(err)
		}
		accepted := readSessionWS(t, conn, "session.accepted")
		if i == 0 {
			stamp = accepted.Payload["timestamp"]
			readSessionWS(t, conn, "session.slash_command.stream")
		} else if stamp == nil || stamp != accepted.Payload["timestamp"] {
			t.Fatal("changed accepted timestamp")
		}
		done := readSessionWS(t, conn, "session.slash_command.done")
		if done.ID != request.ID || done.Payload["command"] != "status" {
			t.Fatalf("wrong completion: %+v", done)
		}
	}
}

func TestRequestIDConcurrentPermissionAnswer(t *testing.T) {
	handler := &WSHandler{AppContext: &AppContext{}}
	req := WSRequest{Type: "session.answer_question", ID: "same", Payload: map[string]any{"root_id": "root", "session_key": "s"}}
	var calls atomic.Int32
	run := func(context.Context, *websocket.Conn, string, WSRequest) controlResult {
		calls.Add(1)
		done := buildSessionDoneResponse("root", "s", req.ID, true)
		return controlResult{response: WSResponse{ID: req.ID, Type: "session.answer_question.accepted"}, done: &done}
	}
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			handler.handleControl(context.Background(), nil, "device", req, run)
		}()
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("answer called %d times", calls.Load())
	}
	r, owner := handler.AppContext.GetSessionStreamHub().requests.reserve(requestScope{"root", "s", req.Type, req.ID})
	if owner || r.control == nil || r.control.response.Type != "session.answer_question.accepted" || r.control.done == nil || r.control.done.ID != req.ID || r.finished.IsZero() {
		t.Fatal("incomplete answer receipt")
	}
}
