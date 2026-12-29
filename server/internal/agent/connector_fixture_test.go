package agent

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	types "amgo/server/internal/agent/types"
)

// The child is this test binary, but its stdin/stdout implement the real CLI
// wire protocols. No network, login or model is needed by any fixture.
func TestMain(m *testing.M) {
	switch name := os.Getenv("AMGO_TEST_CONNECTOR_CLI"); name {
	case "timeout":
		time.Sleep(20 * time.Second)
		os.Exit(2)
	case "failure":
		fmt.Fprintln(os.Stderr, "private stderr")
		os.Exit(1)
	case "codex", "claude", "pi", "dsh":
		if slices.Contains(os.Args, "--version") {
			fmt.Println("fixture-1")
			os.Exit(0)
		}
		runConnectorFixture(name)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func runConnectorFixture(name string) {
	scan := bufio.NewScanner(os.Stdin)
	for scan.Scan() {
		var req struct {
			ID        json.RawMessage `json:"id"`
			Method    string          `json:"method"`
			Type      string          `json:"type"`
			RequestID string          `json:"request_id"`
		}
		if err := json.Unmarshal(scan.Bytes(), &req); err != nil {
			panic(err)
		}
		reply := func(result string) { fmt.Printf(`{"jsonrpc":"2.0","id":%s,"result":%s}`+"\n", req.ID, result) }
		switch name {
		case "codex":
			switch req.Method {
			case "initialize":
				reply(`{"userAgent":"fixture"}`)
			case "thread/start":
				reply(`{"thread":{"id":"fixture"},"model":"fixture"}`)
			case "turn/start":
				reply(`{"turn":{"id":"turn1","status":"inProgress"}}`)
				// The pinned SDK subscribes only after consuming turn/start.
				// Model a normal latency between starting and streaming.
				time.Sleep(50 * time.Millisecond)
				fmt.Println(`{"method":"turn/started","params":{"threadId":"fixture","turn":{"id":"turn1","status":"inProgress"}}}`)
				fmt.Println(`{"method":"item/started","params":{"threadId":"fixture","turnId":"turn1","item":{"id":"tool1","type":"commandExecution","command":"fixture","status":"inProgress"}}}`)
				fmt.Println(`{"id":818,"method":"item/tool/requestUserInput","params":{"threadId":"fixture","turnId":"turn1","itemId":"ask1","questions":[{"id":"q_0","question":"Proceed?","header":"Choice","options":[{"label":"yes","description":"Go"},{"label":"no","description":"Stop"}]}]}}`)
			case "turn/interrupt":
				reply("{}")
				fmt.Println(`{"method":"turn/completed","params":{"threadId":"fixture","turn":{"id":"turn1","status":"interrupted"}}}`)
			case "":
				if string(req.ID) != "818" || !strings.Contains(scan.Text(), `"yes"`) {
					panic(scan.Text())
				}
				fmt.Println(`{"method":"item/completed","params":{"threadId":"fixture","turnId":"turn1","item":{"id":"message1","type":"agentMessage","text":"hello"}}}`)
				fmt.Println(`{"method":"turn/completed","params":{"threadId":"fixture","turn":{"id":"turn1","status":"completed"}}}`)
			default:
				if req.ID != nil {
					reply("{}")
				}
			}
		case "claude":
			switch req.Type {
			case "control_request":
				fmt.Printf(`{"type":"control_response","response":{"subtype":"success","request_id":%q,"response":{}}}`+"\n", req.RequestID)
			case "user":
				fmt.Println(`{"type":"assistant","session_id":"fixture","message":{"role":"assistant","content":[{"type":"text","text":"hello"},{"type":"tool_use","id":"tool1","name":"Read","input":{"file_path":"fixture"}}]}}`)
				fmt.Println(`{"type":"control_request","request_id":"perm1","request":{"subtype":"can_use_tool","tool_name":"AskUserQuestion","tool_use_id":"ask1","input":{"questions":[{"header":"Choice","question":"Proceed?","options":[{"label":"yes","description":"Go"},{"label":"no","description":"Stop"}]}]}}}`)
			case "control_response":
				if !strings.Contains(scan.Text(), `"yes"`) {
					panic(scan.Text())
				}
				fmt.Println(`{"type":"result","session_id":"fixture","subtype":"success","is_error":false,"num_turns":1}`)
			}
		default:
			switch req.Method {
			case "initialize":
				reply(`{"protocolVersion":1,"agentCapabilities":{},"authMethods":[]}`)
			case "session/new":
				reply(`{"sessionId":"fixture"}`)
			case "session/prompt":
				fmt.Println(`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"fixture","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"hello"}}}}`)
				fmt.Println(`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"fixture","update":{"sessionUpdate":"tool_call","toolCallId":"tool1","title":"Read fixture","kind":"read","status":"in_progress"}}}`)
				reply(`{"stopReason":"end_turn"}`)
			default:
				if req.ID != nil {
					reply("{}")
				}
			}
		}
	}
}

func TestConnectorSessionFixtures(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"codex", "claude", "pi", "dsh"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("DSH_HOME", t.TempDir())
			t.Setenv("AMGO_TEST_CONNECTOR_CLI", name)
			t.Setenv("GORACE", "atexit_sleep_ms=0")
			cfg := Config{Agents: []Definition{{Name: name, Command: exe, Env: map[string]string{"AMGO_TEST_CONNECTOR_CLI": name}}}}
			p := NewPool(cfg)
			defer p.CloseAll()
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			s, err := p.GetOrCreate(ctx, types.OpenSessionInput{SessionKey: "fixture-key", AgentName: name, RootPath: t.TempDir()})
			if err != nil {
				t.Fatal(err)
			}
			var mu sync.Mutex
			var message string
			var tools, permissions, done int
			s.OnUpdate(func(e types.Event) {
				mu.Lock()
				defer mu.Unlock()
				switch e.Type {
				case types.EventTypeMessageChunk:
					message += e.Data.(types.MessageChunk).Content
				case types.EventTypeToolCall:
					call := e.Data.(types.ToolCall)
					if call.Kind == types.ToolKindAskUser {
						permissions++
						if call.CallID != "ask1" || call.Meta["questions"] == nil {
							t.Errorf("ask = %+v", call)
						}
						if err := s.AnswerQuestion(ctx, types.AskUserAnswer{ToolUseID: call.CallID, Answers: map[string]string{"q_0": "yes"}}); err != nil {
							t.Errorf("answer: %v", err)
						}
					} else if call.CallID == "tool1" {
						tools++
					}
				case types.EventTypeMessageDone:
					done++
				}
			})
			if err := s.SendMessage(ctx, "hello fixture"); err != nil {
				t.Fatal(err)
			}
			if status := p.HostStatus(); !status.Alive || status.Sessions != 1 || status.Processes != 1 {
				t.Errorf("resident host status: %+v", status)
			}
			mu.Lock()
			defer mu.Unlock()
			wantPerm := 0
			if name == "codex" || name == "claude" {
				wantPerm = 1
			}
			if message != "hello" || tools != 1 || permissions != wantPerm || done != 1 {
				t.Fatalf("message=%q tools=%d permission=%d done=%d", message, tools, permissions, done)
			}
			d := DiagnoseConnectors(ctx, cfg, nil, nil)[0]
			if !d.Installed || !d.Launchable || d.Version != "fixture-1" || !slices.Contains(d.Capabilities, "tool") || slices.Contains(d.Capabilities, "permission") != (wantPerm > 0) {
				t.Fatalf("diagnostics do not match session: %+v", d)
			}
		})
	}
}
