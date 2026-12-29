package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"amgo/server/internal/agent"
	"amgo/server/internal/e2ee"
	"amgo/server/internal/fs"

	"github.com/gorilla/websocket"
)

func TestWorkbenchSnapshotContainsOnlyOperationalState(t *testing.T) {
	registry := fs.NewRegistry(t.TempDir() + "/registry.json")
	root, err := registry.Upsert(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := &HTTPHandler{AppContext: &AppContext{
		Dirs:   registry,
		E2EE:   e2ee.NewManager(e2ee.Config{Enabled: true, NodeID: "node", PairingSecret: "pairing-secret"}),
		Agents: agent.NewPool(agent.Config{Agents: []agent.Definition{{Name: "fixture", Command: "missing-fixture"}}}),
	}}
	defer h.AppContext.GetAgentPool().CloseAll()
	key := []byte("0123456789abcdef0123456789abcdef")
	if _, err := h.AppContext.E2EE.OpenSessionForClient("client-1", e2ee.DerivedKey{Transport: key}); err != nil {
		t.Fatal(err)
	}
	body := workbenchRequest(t, h.Routes(), "GET", "/api/workbench/snapshot", "client-1", key, 200)
	for _, key := range []string{"\"host\"", "\"projects\"", "\"agents\"", "\"connection\"", root.ID, "client-1", "node"} {
		if !strings.Contains(body, key) {
			t.Fatalf("snapshot missing %s: %s", key, body)
		}
	}
	for _, secret := range []string{"pairing-secret", "transport_key", "private_key"} {
		if strings.Contains(body, secret) {
			t.Fatalf("snapshot leaked %s", secret)
		}
	}
}

func TestWorkbenchSnapshotRequiresPairing(t *testing.T) {
	h := &HTTPHandler{AppContext: &AppContext{E2EE: e2ee.NewManager(e2ee.Config{Enabled: true, NodeID: "node", PairingSecret: "pairing-secret"})}}
	for _, path := range []string{"/api/workbench/snapshot", "/api/devices", "/api/dirs", "/api/sessions", "/api/file?path=example"} {
		workbenchRequest(t, h.Routes(), "GET", path, "unpaired", []byte("unpaired"), 401)
	}
	workbenchRequest(t, h.Routes(), "DELETE", "/api/devices/b", "unpaired", []byte("unpaired"), 401)
}

func TestWorkbenchSnapshotWithoutE2EEManagerDoesNotPanic(t *testing.T) {
	registry := fs.NewRegistry(t.TempDir() + "/registry.json")
	if _, err := registry.Upsert(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	h := &HTTPHandler{AppContext: &AppContext{Dirs: registry}}
	w := httptest.NewRecorder()
	h.handleWorkbenchSnapshot(w, httptest.NewRequest("GET", "/api/workbench/snapshot", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"e2ee_required":false`) {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func workbenchRequest(t *testing.T, router http.Handler, method, path, id string, key []byte, want int) string {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	ts := time.Now().UTC().Format(time.RFC3339)
	req.Header.Set(e2eeHeaderName, "1")
	req.Header.Set(clientIDHeaderName, id)
	req.Header.Set(e2eeTSHeaderName, ts)
	req.Header.Set(e2eeProofHeaderName, e2ee.BuildRequestProof(key, method, path, ts, id))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != want {
		t.Fatalf("%s %s status=%d body=%s", method, path, w.Code, w.Body.String())
	}
	if want == 401 {
		if !strings.Contains(w.Body.String(), "e2ee_session_missing") {
			t.Fatalf("%s: %s", path, w.Body.String())
		}
		return ""
	}
	var env e2ee.CipherEnvelope
	if w.Header().Get(e2eeHeaderName) != "1" || json.Unmarshal(w.Body.Bytes(), &env) != nil {
		t.Fatal("response not protected")
	}
	data, err := e2ee.DecryptBytes(key, &env)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestWorkbenchDeviceRevokeDisconnectsSocketAndBlocksReopen(t *testing.T) {
	manager := e2ee.NewManager(e2ee.Config{Enabled: true, NodeID: "node", PairingSecret: "secret"})
	app := &AppContext{E2EE: manager}
	router := (&HTTPHandler{AppContext: app}).Routes()
	server := httptest.NewServer(&WSHandler{AppContext: app})
	defer server.Close()
	a, b := bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 32)
	const tab = "web-device-b.tab1"
	for id, key := range map[string][]byte{"a": a, tab: b} {
		if _, err := manager.OpenSessionForClient(id, e2ee.DerivedKey{Transport: key}); err != nil {
			t.Fatal(err)
		}
	}
	ts := time.Now().UTC().Format(time.RFC3339)
	path := "/ws?client_id=" + tab
	proof := e2ee.BuildRequestProof(b, "GET", path, ts, tab)
	target := "ws" + strings.TrimPrefix(server.URL, "http") + path + "&e2ee_ts=" + url.QueryEscape(ts) + "&e2ee_proof=" + url.QueryEscape(proof)
	conn, _, err := websocket.DefaultDialer.Dial(target, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var devices []map[string]any
	body := workbenchRequest(t, router, "GET", "/api/devices", "a", a, 200)
	if json.Unmarshal([]byte(body), &devices) != nil || len(devices) != 2 || devices[1]["client_id"] != "web-device-b" || len(devices[1]) != 4 {
		t.Fatal(body)
	}
	workbenchRequest(t, router, "DELETE", "/api/devices/web-device-b", "a", a, 200)
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, _, err := conn.ReadMessage(); !websocket.IsCloseError(err, 4003) {
		t.Fatalf("expected device revoked close, got %v", err)
	}
	if ws, resp, err := websocket.DefaultDialer.Dial(target, nil); err == nil {
		ws.Close()
		t.Fatal("revoked WS reconnected")
	} else if resp == nil || resp.StatusCode != 401 {
		t.Fatalf("unexpected ws error: %v", err)
	} else {
		resp.Body.Close()
	}
	workbenchRequest(t, router, "GET", "/api/devices", tab, b, 401)
	if data := workbenchRequest(t, router, "GET", "/api/devices", "a", a, 200); strings.Contains(data, "web-device-b") {
		t.Fatal(data)
	}
	_, pk, err := e2ee.GenerateECDHKeypair()
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(map[string]string{"client_id": "web-device-b.after-refresh", "node_id": "node", "client_eph_pk": pk, "client_nonce": "nonce", "proof": e2ee.BuildOpenProof("secret", "node", pk, "nonce")})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", "/api/e2ee/open", bytes.NewReader(payload)))
	if w.Code != 403 || !strings.Contains(w.Body.String(), "e2ee_device_revoked") {
		t.Fatalf("reopen %d %s", w.Code, w.Body.String())
	}
}

func TestWorkbenchRevokeEscapedClientID(t *testing.T) {
	manager := e2ee.NewManager(e2ee.Config{Enabled: true, NodeID: "node", PairingSecret: "secret"})
	router := (&HTTPHandler{AppContext: &AppContext{E2EE: manager}}).Routes()
	key := bytes.Repeat([]byte{1}, 32)
	for _, id := range []string{"admin", "a/b", "a%2Fb"} {
		if _, err := manager.OpenSessionForClient(id, e2ee.DerivedKey{Transport: key}); err != nil {
			t.Fatal(err)
		}
	}
	workbenchRequest(t, router, "DELETE", "/api/devices/a%2Fb", "admin", key, 200)
	if _, err := manager.SessionForClient("a/b"); err == nil {
		t.Fatal("escaped device still active")
	}
	if _, err := manager.SessionForClient("a%2Fb"); err != nil {
		t.Fatal("revoked literal percent device")
	}
	workbenchRequest(t, router, "DELETE", "/api/devices/a%252Fb", "admin", key, 200)
	if _, err := manager.SessionForClient("a%2Fb"); err == nil {
		t.Fatal("literal percent device still active")
	}
}
