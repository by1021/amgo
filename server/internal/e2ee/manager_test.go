package e2ee

import (
	"bytes"
	"testing"
	"time"
)

func TestOpenSessionForClientZeroesReplacedSessionKey(t *testing.T) {
	manager := newTestManager()
	firstKey := []byte("0123456789abcdef0123456789abcdef")
	if _, err := manager.OpenSessionForClient("client", DerivedKey{Transport: firstKey}); err != nil {
		t.Fatalf("OpenSessionForClient first: %v", err)
	}
	manager.mu.RLock()
	firstSessionID := manager.clientIDs["client"]
	firstSession := manager.sessions[firstSessionID]
	firstStoredKey := firstSession.Key
	manager.mu.RUnlock()

	if _, err := manager.OpenSessionForClient("client", DerivedKey{Transport: []byte("abcdef0123456789abcdef0123456789")}); err != nil {
		t.Fatalf("OpenSessionForClient second: %v", err)
	}

	if !allZero(firstStoredKey) {
		t.Fatalf("replaced session key was not zeroed: %x", firstStoredKey)
	}
}

func TestSessionForClientZeroesExpiredSessionKey(t *testing.T) {
	manager := newTestManager()
	if _, err := manager.OpenSessionForClient("client", DerivedKey{Transport: []byte("0123456789abcdef0123456789abcdef")}); err != nil {
		t.Fatalf("OpenSessionForClient: %v", err)
	}
	manager.mu.Lock()
	sessionID := manager.clientIDs["client"]
	session := manager.sessions[sessionID]
	storedKey := session.Key
	session.LastSeenAt = time.Now().Add(-idleTTL - time.Minute)
	manager.mu.Unlock()

	if _, err := manager.SessionForClient("client"); err == nil {
		t.Fatal("expected expired session error")
	}
	if !allZero(storedKey) {
		t.Fatalf("expired session key was not zeroed: %x", storedKey)
	}
}

func TestCleanupExpiredZeroesExpiredSessionKey(t *testing.T) {
	manager := newTestManager()
	if _, err := manager.OpenSessionForClient("client", DerivedKey{Transport: []byte("0123456789abcdef0123456789abcdef")}); err != nil {
		t.Fatalf("OpenSessionForClient: %v", err)
	}
	manager.mu.Lock()
	sessionID := manager.clientIDs["client"]
	session := manager.sessions[sessionID]
	storedKey := session.Key
	session.LastSeenAt = time.Now().Add(-idleTTL - time.Minute)
	manager.mu.Unlock()

	manager.CleanupExpired()

	if !allZero(storedKey) {
		t.Fatalf("cleanup did not zero expired session key: %x", storedKey)
	}
}

func newTestManager() *Manager {
	return NewManager(Config{
		Enabled:       true,
		NodeID:        "node",
		PairingSecret: "secret",
	})
}

func allZero(value []byte) bool {
	return bytes.Equal(value, make([]byte, len(value)))
}

func TestListAndRevokeClients(t *testing.T) {
	m := newTestManager()
	key := DerivedKey{Transport: []byte("0123456789abcdef0123456789abcdef")}
	for _, id := range []string{"web-device-alpha.tab1", "web-device-alpha.tab2", "beta"} {
		if _, err := m.OpenSessionForClient(id, key); err != nil {
			t.Fatal(err)
		}
	}
	clients := m.ListClients()
	if len(clients) != 2 || clients[0].ClientID != "beta" || clients[1].ClientID != "web-device-alpha" || !clients[1].Active || clients[1].CreatedAt.IsZero() || clients[1].LastSeenAt.Before(clients[1].CreatedAt) {
		t.Fatalf("clients=%+v", clients)
	}
	stored := m.sessions[m.clientIDs["web-device-alpha.tab1"]].Key
	if !m.RevokeClient("web-device-alpha") || !allZero(stored) {
		t.Fatal("device keys not removed")
	}
	if m.RevokeClient("web-device-alpha") || m.RevokeClient("missing") {
		t.Fatal("unexpected repeat revoke")
	}
	for _, id := range []string{"web-device-alpha.tab1", "web-device-alpha.tab2", "web-device-alpha.after-reload"} {
		if _, err := m.SessionForClient(id); err == nil || err.Error() != "e2ee_session_missing" {
			t.Fatalf("session %s: %v", id, err)
		}
		if _, err := m.OpenSessionForClient(id, key); err == nil || err.Error() != "e2ee_device_revoked" {
			t.Fatalf("reopen %s: %v", id, err)
		}
	}
	if _, err := m.SessionForClient("beta"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.OpenSessionForClient("web-device-repaired.tab1", key); err != nil {
		t.Fatal(err)
	}
}
