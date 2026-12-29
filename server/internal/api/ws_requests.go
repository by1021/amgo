package api

import (
	"context"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Session jobs may be dequeued by a different HTTP/WS handler. The receipt
// belongs to the host's shared hub, not to the submitting socket.
type requestScope struct{ root, session, operation, id string }
type requestReceipt struct {
	ready     chan struct{}
	timestamp time.Time
	key       string
	failure   *WSResponseError
	control   *controlResult
	done      *WSResponse
	finished  time.Time
}
type requestBook struct {
	mu        sync.Mutex
	entries   map[requestScope]*requestReceipt
	nextSweep time.Time
}

func (b *requestBook) reserve(scope requestScope) (*requestReceipt, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now().UTC()
	if b.entries == nil {
		b.entries = make(map[requestScope]*requestReceipt)
	}
	if !now.Before(b.nextSweep) {
		for k, v := range b.entries {
			if !v.finished.IsZero() && now.Sub(v.finished) >= 24*time.Hour {
				delete(b.entries, k)
			}
		}
		b.nextSweep = now.Add(time.Minute)
	}
	if r := b.entries[scope]; r != nil {
		return r, false
	}
	r := &requestReceipt{timestamp: now, ready: make(chan struct{})}
	b.entries[scope] = r
	return r, true
}

func (b *requestBook) resolve(scope requestScope, key string, failure *WSResponseError) {
	b.mu.Lock()
	defer b.mu.Unlock()
	r := b.entries[scope]
	if r == nil {
		return
	}
	r.key, r.failure = key, failure
	if failure != nil {
		// No job was submitted. Concurrent waiters see the real failure, and a
		// later explicit retry can start again after the cause is fixed.
		delete(b.entries, scope)
	} else if scope.session != key {
		scope.session = key
		b.entries[scope] = r
	}
	close(r.ready)
}

func (b *requestBook) finish(scope requestScope, done WSResponse) {
	if scope.id == "" {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if r := b.entries[scope]; r != nil && r.done == nil {
		r.done = &done
		r.finished = time.Now()
	}
}

// A duplicate must not see an accepted response until creation (including
// worktree setup) succeeded. Never wait on a socket or a channel under mu.
func (h *WSHandler) beginSubmission(ctx context.Context, conn *websocket.Conn, clientID string, scope requestScope) (time.Time, bool) {
	if scope.id == "" {
		return time.Now().UTC(), true
	}
	book := &h.AppContext.GetSessionStreamHub().requests
	r, owner := book.reserve(scope)
	if owner {
		return r.timestamp, true
	}
	select {
	case <-ctx.Done():
		return time.Time{}, false
	case <-r.ready:
	}
	if r.failure != nil {
		h.sendWSError(conn, clientID, scope.id, r.failure.Code, r.failure.Message)
		return time.Time{}, false
	}
	book.mu.Lock()
	done := r.done
	book.mu.Unlock()
	h.sendWSAcceptedAt(conn, clientID, scope.id, scope.root, r.key, r.timestamp)
	if done != nil {
		_ = h.writeWSJSON(clientID, conn, *done)
	}
	return r.timestamp, false
}

// Unlike completion replayed by session.ready, a retry receipt can refer
// to an older turn. It must not close the session's current stream.
func buildDoneReceipt(rootID, key, id string) WSResponse {
	response := buildSessionDoneResponse(rootID, key, id, true)
	response.Payload["receipt_only"] = true
	return response
}

// Controls are single-shot RPCs. Even an error can follow a side effect
// (e.g. a runtime interrupt), so replay the original result on every retry.
type controlResult struct {
	response WSResponse
	done     *WSResponse // only for an answer that started a separate turn
}

func controlError(id, code, message string) controlResult {
	return controlResult{response: WSResponse{ID: id, Type: "session.error", Payload: map[string]any{}, Error: &WSResponseError{Code: code, Message: message}}}
}

func (h *WSHandler) handleControl(ctx context.Context, conn *websocket.Conn, clientID string, req WSRequest, run func(context.Context, *websocket.Conn, string, WSRequest) controlResult) {
	scope := requestScope{getString(req.Payload, "root_id"), getString(req.Payload, "session_key"), req.Type, req.ID}
	book := &h.AppContext.GetSessionStreamHub().requests
	var receipt *requestReceipt
	if scope.id != "" {
		var owner bool
		receipt, owner = book.reserve(scope)
		if !owner {
			select {
			case <-ctx.Done():
				return
			case <-receipt.ready:
			}
			result := receipt.control
			_ = h.writeWSJSON(clientID, conn, result.response)
			if result.done != nil {
				_ = h.writeWSJSON(clientID, conn, *result.done)
			}
			return
		}
	}
	result := run(ctx, conn, clientID, req)
	if receipt != nil {
		book.mu.Lock()
		receipt.control = &result
		receipt.finished = time.Now()
		close(receipt.ready)
		book.mu.Unlock()
	}
	if result.response.Type != "" {
		_ = h.writeWSJSON(clientID, conn, result.response)
	}
}
