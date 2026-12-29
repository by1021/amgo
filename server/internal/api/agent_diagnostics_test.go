package api

import (
	"net/http/httptest"
	"strings"
	"testing"

	"amgo/server/internal/agent"
)

func TestAgentDiagnosticsHandlerReturnsStableConnectorShape(t *testing.T) {
	h := &HTTPHandler{AppContext: &AppContext{Agents: agent.NewPool(agent.Config{Agents: []agent.Definition{{Name: "missing", Command: "missing-amgo-command"}}})}}
	defer h.AppContext.Agents.CloseAll()
	r := httptest.NewRequest("GET", "/api/agents/diagnostics?agent=missing", nil)
	w := httptest.NewRecorder()
	h.handleAgentDiagnostics(w, r)
	if w.Code != 200 || w.Body.Len() == 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
	if got := w.Body.String(); !containsAll(got, `"alive":true`, "host", "connectors", "missing", "not_installed") {
		t.Fatalf("body=%q", got)
	}
}

func containsAll(value string, needles ...string) bool {
	for _, needle := range needles {
		if !strings.Contains(value, needle) {
			return false
		}
	}
	return true
}
