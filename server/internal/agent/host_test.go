package agent

import (
	"context"
	"testing"

	types "amgo/server/internal/agent/types"
)

func TestHostAliveBeyondRequestAndCloseAll(t *testing.T) {
	// Codex starts a CLI lazily on first input; opening a session alone must
	// be observed as a resident session, not an already-running process.
	p := NewPool(Config{Agents: []Definition{{Name: "codex"}}})
	defer p.CloseAll()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s, err := p.GetOrCreate(ctx, types.OpenSessionInput{SessionKey: "fixture", AgentName: "codex", RootPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	end := p.BeginSessionUse("fixture")
	cancel()
	if got, ok := p.Get("fixture"); !ok || got != s {
		t.Fatal("request cancellation released the resident session")
	}
	if st := p.HostStatus(); !st.Alive || st.Sessions != 1 || st.ActiveSessions != 1 || st.Processes != 0 {
		t.Fatalf("active status=%+v", st)
	}
	end()
	if st := p.HostStatus(); !st.Alive || st.Sessions != 1 || st.ActiveSessions != 0 {
		t.Fatalf("idle status=%+v", st)
	}
	p.CloseAll()
	if st := p.HostStatus(); st.Alive || st.Sessions != 0 || st.Processes != 0 {
		t.Fatalf("shutdown status=%+v", st)
	}
}
