package e2ee

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

var ErrDeviceRevoked = errors.New("e2ee_device_revoked")

// DeviceID groups independent browser page transports without changing legacy IDs.
func DeviceID(clientID string) string {
	if strings.HasPrefix(clientID, "web-device-") {
		device, _, _ := strings.Cut(clientID, ".")
		return device
	}
	return clientID
}

const idleTTL = 24 * time.Hour

type ClientInfo struct {
	ClientID   string    `json:"client_id"`
	CreatedAt  time.Time `json:"created_at"`
	LastSeenAt time.Time `json:"last_seen_at"`
	Active     bool      `json:"active"`
}

type Session struct {
	ID         string
	NodeID     string
	Key        []byte
	CreatedAt  time.Time
	LastSeenAt time.Time
}

type Manager struct {
	mu        sync.RWMutex
	cfg       Config
	sessions  map[string]*Session
	clientIDs map[string]string
	revoked   map[string]struct{}
}

func NewManager(cfg Config) *Manager {
	return &Manager{
		cfg:       cfg,
		sessions:  map[string]*Session{},
		clientIDs: map[string]string{},
		revoked:   map[string]struct{}{},
	}
}

func (m *Manager) Enabled() bool {
	return m != nil && m.cfg.Enabled && m.cfg.PairingSecret != ""
}

func (m *Manager) NodeID() string {
	if m == nil {
		return ""
	}
	return m.cfg.NodeID
}

func (m *Manager) PairingSecret() string {
	if m == nil {
		return ""
	}
	return m.cfg.PairingSecret
}

func (m *Manager) OpenSessionForClient(clientID string, key DerivedKey) (*Session, error) {
	if !m.Enabled() {
		return nil, errors.New("e2ee disabled")
	}
	if clientID == "" {
		return nil, errors.New("client_id required")
	}
	sessionID, err := randomSessionID()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	sess := &Session{
		ID:         sessionID,
		NodeID:     m.cfg.NodeID,
		Key:        append([]byte(nil), key.Transport...),
		CreatedAt:  now,
		LastSeenAt: now,
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, revoked := m.revoked[DeviceID(clientID)]; revoked {
		zeroBytes(sess.Key)
		return nil, ErrDeviceRevoked
	}
	if previousID := m.clientIDs[clientID]; previousID != "" {
		m.removeSessionLocked(previousID)
	}
	m.sessions[sess.ID] = sess
	m.clientIDs[clientID] = sess.ID
	return cloneSession(sess), nil
}

// ListClients returns only non-secret pairing metadata. Expired sessions are
// removed before the snapshot so the workbench never exposes stale devices.
func (m *Manager) ListClients() []ClientInfo {
	if m == nil || !m.Enabled() {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	devices := make(map[string]ClientInfo)
	for clientID, sessionID := range m.clientIDs {
		sess := m.sessions[sessionID]
		if sess == nil || expiredLocked(sess) {
			if sess != nil {
				m.removeSessionLocked(sessionID)
			}
			delete(m.clientIDs, clientID)
			continue
		}
		id := DeviceID(clientID)
		info := devices[id]
		if info.CreatedAt.IsZero() || sess.CreatedAt.Before(info.CreatedAt) {
			info.CreatedAt = sess.CreatedAt
		}
		if sess.LastSeenAt.After(info.LastSeenAt) {
			info.LastSeenAt = sess.LastSeenAt
		}
		info.ClientID, info.Active = id, true
		devices[id] = info
	}
	out := make([]ClientInfo, 0, len(devices))
	for _, info := range devices {
		out = append(out, info)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ClientID < out[j].ClientID })
	return out
}

// RevokeClient invalidates the transport key and client binding atomically.
func (m *Manager) RevokeClient(clientID string) bool {
	if m == nil {
		return false
	}
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	device := DeviceID(clientID)
	found := false
	for id, sessionID := range m.clientIDs {
		if DeviceID(id) == device {
			delete(m.clientIDs, id)
			m.removeSessionLocked(sessionID)
			found = true
		}
	}
	if found {
		// Like session bindings, revocations live for the lifetime of this manager.
		m.revoked[device] = struct{}{}
	}
	return found
}

func (m *Manager) SessionForClient(clientID string) (*Session, error) {
	if !m.Enabled() {
		return nil, errors.New("e2ee_required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	sessionID := m.clientIDs[clientID]
	if sessionID == "" {
		return nil, errors.New("e2ee_session_missing")
	}
	sess := m.sessions[sessionID]
	if sess == nil {
		delete(m.clientIDs, clientID)
		return nil, errors.New("e2ee_session_missing")
	}
	if expiredLocked(sess) {
		m.removeSessionLocked(sessionID)
		delete(m.clientIDs, clientID)
		return nil, errors.New("e2ee_session_expired")
	}
	sess.LastSeenAt = time.Now().UTC()
	return cloneSession(sess), nil
}

func (m *Manager) CleanupExpired() {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, sess := range m.sessions {
		if expiredLocked(sess) {
			m.removeSessionLocked(id)
			m.clearClientBindingLocked(id)
		}
	}
}

func (m *Manager) StartCleanup(stop <-chan struct{}) {
	if m == nil {
		return
	}
	ticker := time.NewTicker(time.Hour)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				m.CleanupExpired()
			case <-stop:
				return
			}
		}
	}()
}

func expiredLocked(sess *Session) bool {
	if sess == nil {
		return true
	}
	return time.Since(sess.LastSeenAt) > idleTTL
}

func (m *Manager) clearClientBindingLocked(sessionID string) {
	for clientID, current := range m.clientIDs {
		if current == sessionID {
			delete(m.clientIDs, clientID)
		}
	}
}

func (m *Manager) removeSessionLocked(sessionID string) {
	sess := m.sessions[sessionID]
	if sess != nil {
		zeroBytes(sess.Key)
		sess.Key = nil
	}
	delete(m.sessions, sessionID)
}

func zeroBytes(value []byte) {
	for i := range value {
		value[i] = 0
	}
}

func cloneSession(sess *Session) *Session {
	if sess == nil {
		return nil
	}
	return &Session{
		ID:         sess.ID,
		NodeID:     sess.NodeID,
		Key:        append([]byte(nil), sess.Key...),
		CreatedAt:  sess.CreatedAt,
		LastSeenAt: sess.LastSeenAt,
	}
}

func randomSessionID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}
