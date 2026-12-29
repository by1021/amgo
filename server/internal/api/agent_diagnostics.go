package api

import (
	"net/http"
	"net/url"
	"path"
	"strings"

	"amgo/server/internal/agent"
	"amgo/server/internal/api/usecase"
	"amgo/server/internal/e2ee"
)

// handleAgentDiagnostics exposes the connector contract without opening a
// session. It is intentionally cheap enough for a pairing/status screen.
func (h *HTTPHandler) handleAgentDiagnostics(w http.ResponseWriter, r *http.Request) {
	if h.AppContext == nil || h.AppContext.GetAgentPool() == nil {
		respondJSON(w, http.StatusOK, map[string]any{"host": agent.HostStatus{}, "connectors": []agent.ConnectorDiagnostics{}})
		return
	}
	var names []string
	for _, item := range strings.Split(r.URL.Query().Get("agent"), ",") {
		if item = strings.TrimSpace(item); item != "" {
			names = append(names, item)
		}
	}
	pool := h.AppContext.GetAgentPool()
	connectors := agent.DiagnoseConnectors(r.Context(), pool.Config(), h.AppContext.GetProber(), names)
	respondJSON(w, http.StatusOK, map[string]any{"host": pool.HostStatus(), "connectors": connectors})
}

func (h *HTTPHandler) handleWorkbenchSnapshot(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.AppContext == nil {
		respondError(w, http.StatusServiceUnavailable, errServiceUnavailable("app context not configured"))
		return
	}
	var host agent.HostStatus
	var connectors []agent.ConnectorDiagnostics
	if pool := h.AppContext.GetAgentPool(); pool != nil {
		host = pool.HostStatus()
		connectors = agent.DiagnoseConnectors(r.Context(), pool.Config(), h.AppContext.GetProber(), nil)
	} else {
		connectors = []agent.ConnectorDiagnostics{}
	}
	out, err := (&usecase.Service{Registry: h.AppContext}).ListManagedDirs(r.Context())
	if err != nil {
		respondError(w, http.StatusServiceUnavailable, err)
		return
	}
	projects := make([]map[string]any, 0, len(out.Dirs))
	for _, dir := range out.Dirs {
		projects = append(projects, managedDirResponse(dir))
	}
	clientID := strings.TrimSpace(r.Header.Get(clientIDHeaderName))
	manager := h.AppContext.GetE2EEManager()
	var nodeID string
	var e2eeRequired bool
	if manager != nil {
		nodeID = manager.NodeID()
		e2eeRequired = manager.Enabled()
	}
	respondJSON(w, http.StatusOK, map[string]any{
		"host":     host,
		"projects": projects,
		"agents":   connectors,
		"connection": map[string]any{
			"client_id":     e2ee.DeviceID(clientID),
			"node_id":       nodeID,
			"e2ee_required": e2eeRequired,
		},
	})
}

func (h *HTTPHandler) handleDevicesList(w http.ResponseWriter, _ *http.Request) {
	manager := h.AppContext.GetE2EEManager()
	if manager == nil || !manager.Enabled() {
		respondJSON(w, http.StatusOK, []e2ee.ClientInfo{})
		return
	}
	respondJSON(w, http.StatusOK, manager.ListClients())
}

func (h *HTTPHandler) handleDeviceRevoke(w http.ResponseWriter, r *http.Request) {
	manager := h.AppContext.GetE2EEManager()
	if manager == nil || !manager.Enabled() {
		respondError(w, http.StatusServiceUnavailable, errServiceUnavailable("e2ee disabled"))
		return
	}
	// Decode the final escaped segment exactly once, including literal percent signs.
	clientID, err := url.PathUnescape(path.Base(r.URL.EscapedPath()))
	clientID = strings.TrimSpace(clientID)
	if err != nil || clientID == "" {
		respondError(w, http.StatusBadRequest, errInvalidRequest("client id required"))
		return
	}
	if !manager.RevokeClient(clientID) {
		respondError(w, http.StatusNotFound, errInvalidRequest("device not found"))
		return
	}
	h.AppContext.GetSessionStreamHub().DisconnectClient(clientID)
	respondJSON(w, http.StatusOK, map[string]any{"revoked": true, "client_id": clientID})
}
