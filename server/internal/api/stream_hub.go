package api

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	agenttypes "amgo/server/internal/agent/types"
	"amgo/server/internal/api/usecase"
	"amgo/server/internal/e2ee"
	"amgo/server/internal/notify"
	"amgo/server/internal/session"

	"github.com/gorilla/websocket"
)

type StreamHub struct {
	requests        requestBook
	mu              sync.RWMutex
	e2eeManager     *e2ee.Manager
	clients         map[string]*websocket.Conn
	connLocks       map[*websocket.Conn]*sync.Mutex
	sessionClients  map[string]map[string]struct{}
	pendingSessions map[string]*SessionPendingState
	replayStates    map[string]*ClientReplayState
	completed       map[string]*CompletedSessionState
	edits           map[string]bool
	jobs            map[string]int
}

type PendingUserMessage struct {
	Agent       string    `json:"agent,omitempty"`
	Model       string    `json:"model,omitempty"`
	Mode        string    `json:"mode,omitempty"`
	Effort      string    `json:"effort,omitempty"`
	FastService string    `json:"fast_service,omitempty"`
	PlanMode    bool      `json:"plan_mode,omitempty"`
	Content     string    `json:"content"`
	Timestamp   time.Time `json:"timestamp"`
}

type QueuedUserMessage struct {
	ID string `json:"id"`
	PendingUserMessage
	ClientCtx usecase.ClientContext `json:"-"`
}

type SessionPendingState struct {
	RootID          string
	SessionTitle    string
	Active          bool
	QueueFrozen     bool
	User            *PendingUserMessage
	Queue           []QueuedUserMessage
	ReplyingList    []StreamEvent
	BaseExchangeSeq int
	NextEventSeq    uint64
	Summary         string
	UpdatedAt       time.Time
}

type ClientStreamStatus string

const (
	ClientStreamStatusReplay ClientStreamStatus = "replay"
	ClientStreamStatusLive   ClientStreamStatus = "live"
)

type ClientReplayState struct {
	Status       ClientStreamStatus
	LastEventSeq uint64
}

type CompletedSessionState struct {
	RequestID string
	Completed time.Time
}

type ReplyingSessionState struct {
	RootID       string    `json:"rootId"`
	SessionKey   string    `json:"sessionKey"`
	SessionTitle string    `json:"sessionTitle"`
	Status       string    `json:"status"`
	Summary      string    `json:"summary"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type PendingSessionSnapshot struct {
	RootID       string
	SessionTitle string
	Summary      string
	UpdatedAt    time.Time
}

type replayStep struct {
	completed *CompletedSessionState
	events    []StreamEvent
	live      bool
}

func blank(value string) bool {
	return strings.TrimSpace(value) == ""
}

func NewStreamHub(e2eeManager *e2ee.Manager) *StreamHub {
	return &StreamHub{
		e2eeManager:     e2eeManager,
		clients:         make(map[string]*websocket.Conn),
		connLocks:       make(map[*websocket.Conn]*sync.Mutex),
		sessionClients:  make(map[string]map[string]struct{}),
		pendingSessions: make(map[string]*SessionPendingState),
		replayStates:    make(map[string]*ClientReplayState),
		completed:       make(map[string]*CompletedSessionState),
	}
}

func pendingClientKey(clientID, sessionKey string) string {
	return clientID + "::" + sessionKey
}

func cloneEvent(ev StreamEvent) StreamEvent {
	return StreamEvent{Type: ev.Type, Data: ev.Data, EventCursor: ev.EventCursor}
}

func cloneUserExchange(msg *PendingUserMessage) *session.Exchange {
	if msg == nil {
		return nil
	}
	return &session.Exchange{
		Role:        "user",
		Agent:       msg.Agent,
		Model:       msg.Model,
		Mode:        msg.Mode,
		Effort:      msg.Effort,
		FastService: msg.FastService,
		Content:     msg.Content,
		Timestamp:   msg.Timestamp,
	}
}

func buildSessionStreamResponse(rootID, sessionKey string, event *StreamEvent) WSResponse {
	return WSResponse{
		Type: "session.stream",
		Payload: map[string]any{
			"root_id":     rootID,
			"session_key": sessionKey,
			"event":       event,
		},
	}
}

func buildSessionDoneResponse(rootID, sessionKey, requestID string, replay bool) WSResponse {
	payload := map[string]any{
		"root_id":     rootID,
		"session_key": sessionKey,
	}
	if replay {
		payload["replay"] = true
	}
	return WSResponse{
		ID:      requestID,
		Type:    "session.done",
		Payload: payload,
	}
}

func buildSlashCommandStreamResponse(rootID, sessionKey, command, requestID string, event *StreamEvent) WSResponse {
	return WSResponse{
		ID:   requestID,
		Type: "session.slash_command.stream",
		Payload: map[string]any{
			"root_id":     rootID,
			"session_key": sessionKey,
			"command":     command,
			"request_id":  requestID,
			"event":       event,
		},
	}
}

func buildSlashCommandDoneResponse(rootID, sessionKey, command, requestID string) WSResponse {
	return WSResponse{
		ID:   requestID,
		Type: "session.slash_command.done",
		Payload: map[string]any{
			"root_id":     rootID,
			"session_key": sessionKey,
			"command":     command,
			"request_id":  requestID,
		},
	}
}

func buildSessionUserMessageResponse(rootID, sessionKey, sessionType, sessionName, agentName, model, mode, effort, fastService string, planMode bool, content string, timestamp time.Time, queued bool) WSResponse {
	queueState := "active"
	if queued {
		queueState = "dequeued"
	}
	sessionPayload := map[string]any{
		"key":          sessionKey,
		"type":         sessionType,
		"agent":        agentName,
		"model":        model,
		"mode":         mode,
		"effort":       effort,
		"fast_service": fastService,
		"plan_mode":    planMode,
		"created_at":   timestamp,
		"updated_at":   timestamp,
	}
	if strings.TrimSpace(sessionName) != "" {
		sessionPayload["name"] = sessionName
	}
	return WSResponse{
		Type: "session.user_message",
		Payload: map[string]any{
			"root_id":     rootID,
			"session_key": sessionKey,
			"session":     sessionPayload,
			"exchange": map[string]any{
				"role":         "user",
				"agent":        agentName,
				"model":        model,
				"mode":         mode,
				"effort":       effort,
				"fast_service": fastService,
				"content":      content,
				"timestamp":    timestamp,
				"queued":       queued,
				"queue_state":  queueState,
			},
		},
	}
}

func buildSessionQueueUpdatedResponse(rootID, sessionKey string, queue []QueuedUserMessage, frozen bool) WSResponse {
	return WSResponse{
		Type: "session.queue.updated",
		Payload: map[string]any{
			"root_id":      rootID,
			"session_key":  sessionKey,
			"queue":        queue,
			"queue_frozen": frozen,
		},
	}
}

func (h *StreamHub) ensurePendingSessionLocked(sessionKey string) *SessionPendingState {
	state := h.pendingSessions[sessionKey]
	if state == nil {
		state = &SessionPendingState{}
		h.pendingSessions[sessionKey] = state
	}
	return state
}

func (h *StreamHub) clearReplayStatesForSessionLocked(sessionKey string) {
	for _, replayKey := range h.getReplayKeyListLocked(sessionKey, "") {
		delete(h.replayStates, replayKey)
	}
}

func (h *StreamHub) RegisterClient(clientID string, conn *websocket.Conn) *websocket.Conn {
	if blank(clientID) || conn == nil {
		return nil
	}
	h.mu.Lock()
	previous := h.clients[clientID]
	if previous != nil && previous != conn {
		// A replacement must supply its own cursor before receiving live data.
		h.unbindClientLocked(clientID)
	}
	h.clients[clientID] = conn
	if _, ok := h.connLocks[conn]; !ok {
		h.connLocks[conn] = &sync.Mutex{}
	}
	h.mu.Unlock()
	if previous == conn {
		return nil
	}
	return previous
}

// DisconnectClient closes and unregisters every live socket for a revoked device.
func (h *StreamHub) DisconnectClient(clientID string) {
	if blank(clientID) {
		return
	}
	device := e2ee.DeviceID(clientID)
	var sockets []*websocket.Conn
	h.mu.Lock()
	for id, conn := range h.clients {
		if e2ee.DeviceID(id) != device {
			continue
		}
		delete(h.clients, id)
		h.unbindClientLocked(id)
		delete(h.connLocks, conn)
		sockets = append(sockets, conn)
	}
	h.mu.Unlock()
	deadline := time.Now().Add(time.Second)
	for _, conn := range sockets {
		_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(4003, e2ee.ErrDeviceRevoked.Error()), deadline)
		_ = conn.Close()
	}
}

func (h *StreamHub) UnregisterClient(clientID string, conn *websocket.Conn) {
	if blank(clientID) {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	existing := h.clients[clientID]
	delete(h.connLocks, conn)
	if existing != conn {
		return
	}
	delete(h.clients, clientID)
	h.unbindClientLocked(clientID)
}

func (h *StreamHub) unbindClientLocked(clientID string) {
	for sessionKey, clientSet := range h.sessionClients {
		delete(clientSet, clientID)
		if len(clientSet) == 0 {
			delete(h.sessionClients, sessionKey)
		}
	}
	for _, replayKey := range h.getReplayKeyListLocked("", clientID) {
		delete(h.replayStates, replayKey)
	}
}

func (h *StreamHub) BindSessionClient(sessionKey, clientID string) {
	h.bindSocket(sessionKey, clientID, nil)
}

func (h *StreamHub) bindSocket(sessionKey, clientID string, conn *websocket.Conn) {
	if blank(sessionKey) || blank(clientID) {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if conn != nil && h.clients[clientID] != conn {
		return
	}
	h.bindSessionClientLocked(sessionKey, clientID)
}

func (h *StreamHub) bindSessionClientLocked(sessionKey, clientID string) {
	if _, ok := h.clients[clientID]; !ok {
		return
	}
	clientSet := h.sessionClients[sessionKey]
	if clientSet == nil {
		clientSet = make(map[string]struct{})
		h.sessionClients[sessionKey] = clientSet
	}
	clientSet[clientID] = struct{}{}
}

func (h *StreamHub) GetSessionClientIDs(sessionKey string, liveOnly bool) []string {
	if blank(sessionKey) {
		return nil
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	clients := h.sessionSocketsLocked(sessionKey, liveOnly)
	ids := make([]string, 0, len(clients))
	for id := range clients {
		ids = append(ids, id)
	}
	return ids
}

// Snapshot the socket as well as the ID. Looking it up again after unlock
// could send the old socket's live event to its replacement before ready.
func (h *StreamHub) sessionSocketsLocked(sessionKey string, liveOnly bool) map[string]*websocket.Conn {
	members := h.sessionClients[sessionKey]
	out := make(map[string]*websocket.Conn, len(members))
	for id := range members {
		if conn := h.clients[id]; conn != nil && (!liveOnly || !h.isReplayClientLocked(id, sessionKey)) {
			out[id] = conn
		}
	}
	return out
}

func (h *StreamHub) sessionSockets(sessionKey string) map[string]*websocket.Conn {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.sessionSocketsLocked(sessionKey, false)
}

func (h *StreamHub) getAllClientIDs() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if len(h.clients) == 0 {
		return nil
	}
	clientIDs := make([]string, 0, len(h.clients))
	for clientID, conn := range h.clients {
		if conn != nil {
			clientIDs = append(clientIDs, clientID)
		}
	}
	return clientIDs
}

func (h *StreamHub) SetPendingUser(rootID, sessionKey, sessionTitle, agent, model, mode, effort, fastService string, planMode bool, content string) *PendingUserMessage {
	return h.SetPendingUserAt(rootID, sessionKey, sessionTitle, agent, model, mode, effort, fastService, planMode, content, time.Now().UTC())
}

func (h *StreamHub) SetPendingUserAt(rootID, sessionKey, sessionTitle, agent, model, mode, effort, fastService string, planMode bool, content string, timestamp time.Time, baseExchangeSeq ...int) *PendingUserMessage {
	h.mu.Lock()
	defer h.mu.Unlock()
	if timestamp.IsZero() {
		timestamp = time.Now().UTC()
	} else {
		timestamp = timestamp.UTC()
	}
	state := h.ensurePendingSessionLocked(sessionKey)
	delete(h.completed, sessionKey)
	state.RootID = rootID
	state.SessionTitle = strings.TrimSpace(sessionTitle)
	state.Active = true
	state.User = &PendingUserMessage{
		Agent:       agent,
		Model:       model,
		Mode:        mode,
		Effort:      effort,
		FastService: fastService,
		PlanMode:    planMode,
		Content:     content,
		Timestamp:   timestamp,
	}
	state.ReplyingList = nil
	state.BaseExchangeSeq = 0
	if len(baseExchangeSeq) > 0 && baseExchangeSeq[0] > 0 {
		state.BaseExchangeSeq = baseExchangeSeq[0]
	}
	state.NextEventSeq = 0
	state.Summary = ""
	state.UpdatedAt = state.User.Timestamp
	h.clearReplayStatesForSessionLocked(sessionKey)
	return &PendingUserMessage{
		Agent:       state.User.Agent,
		Model:       state.User.Model,
		Mode:        state.User.Mode,
		Effort:      state.User.Effort,
		FastService: state.User.FastService,
		PlanMode:    state.User.PlanMode,
		Content:     state.User.Content,
		Timestamp:   state.User.Timestamp,
	}
}

func (h *StreamHub) IsSessionReplying(sessionKey string) bool {
	if blank(sessionKey) {
		return false
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	state := h.pendingSessions[sessionKey]
	return state != nil && state.Active
}

func cloneQueue(queue []QueuedUserMessage) []QueuedUserMessage {
	if len(queue) == 0 {
		return nil
	}
	out := make([]QueuedUserMessage, len(queue))
	copy(out, queue)
	return out
}

func (h *StreamHub) queueSnapshot(sessionKey string) (string, []QueuedUserMessage, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	state := h.pendingSessions[sessionKey]
	if state == nil {
		return "", nil, false
	}
	return state.RootID, cloneQueue(state.Queue), state.QueueFrozen
}

func (h *StreamHub) EnqueueSessionMessage(rootID, sessionKey, sessionTitle string, item QueuedUserMessage) []QueuedUserMessage {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.enqueueSessionMessageLocked(rootID, sessionKey, sessionTitle, item)
}

// Reserve a turn before starting its goroutine so concurrent HTTP and WS
// submissions queue behind the same active conversation.
func (h *StreamHub) reserveOrQueueSessionMessage(rootID, key, title string, item QueuedUserMessage) ([]QueuedUserMessage, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	state := h.ensurePendingSessionLocked(key)
	if state.Active || h.edits[key] {
		if h.edits[key] {
			state.QueueFrozen = true
		}
		return h.enqueueSessionMessageLocked(rootID, key, title, item), true
	}
	delete(h.completed, key)
	state.RootID, state.SessionTitle, state.Active = rootID, title, true
	state.UpdatedAt = time.Now().UTC()
	return nil, false
}

func (h *StreamHub) enqueueSessionMessageLocked(rootID, sessionKey, sessionTitle string, item QueuedUserMessage) []QueuedUserMessage {
	if item.ID == "" {
		item.ID = time.Now().UTC().Format("20060102150405.000000000")
	}
	if item.Timestamp.IsZero() {
		item.Timestamp = time.Now().UTC()
	}
	state := h.ensurePendingSessionLocked(sessionKey)
	delete(h.completed, sessionKey)
	state.RootID = rootID
	if strings.TrimSpace(sessionTitle) != "" {
		state.SessionTitle = strings.TrimSpace(sessionTitle)
	}
	state.Queue = append(state.Queue, item)
	state.UpdatedAt = item.Timestamp
	return cloneQueue(state.Queue)
}

func (h *StreamHub) RemoveQueuedSessionMessage(sessionKey, queueID string) []QueuedUserMessage {
	h.mu.Lock()
	defer h.mu.Unlock()
	state := h.pendingSessions[sessionKey]
	if state == nil || queueID == "" {
		return nil
	}
	next := state.Queue[:0]
	for _, item := range state.Queue {
		if item.ID == queueID {
			// A withdrawn submission will never enter runSessionMessage.
			done := buildDoneReceipt(state.RootID, sessionKey, item.ID)
			done.Payload["removed"] = true
			h.requests.finish(requestScope{state.RootID, sessionKey, "session.message", item.ID}, done)
			continue
		}
		next = append(next, item)
	}
	state.Queue = next
	state.UpdatedAt = time.Now().UTC()
	return cloneQueue(state.Queue)
}

func (h *StreamHub) UpdateQueuedSessionMessage(sessionKey, queueID, content string) []QueuedUserMessage {
	h.mu.Lock()
	defer h.mu.Unlock()
	state := h.pendingSessions[sessionKey]
	if state == nil || queueID == "" {
		return nil
	}
	for i := range state.Queue {
		if state.Queue[i].ID == queueID {
			state.Queue[i].Content = content
			break
		}
	}
	state.UpdatedAt = time.Now().UTC()
	return cloneQueue(state.Queue)
}

func (h *StreamHub) FreezeQueuedSessionMessages(sessionKey string) ([]QueuedUserMessage, bool) {
	if blank(sessionKey) {
		return nil, false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	state := h.pendingSessions[sessionKey]
	if state == nil || len(state.Queue) == 0 {
		return nil, false
	}
	state.QueueFrozen = true
	state.UpdatedAt = time.Now().UTC()
	return cloneQueue(state.Queue), true
}

func (h *StreamHub) UnfreezeQueuedSessionMessages(sessionKey string) ([]QueuedUserMessage, bool) {
	if blank(sessionKey) {
		return nil, false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	state := h.pendingSessions[sessionKey]
	if h.edits[sessionKey] {
		if state == nil {
			return nil, false
		}
		return cloneQueue(state.Queue), false
	}
	if state == nil || !state.QueueFrozen {
		if state == nil {
			return nil, false
		}
		return cloneQueue(state.Queue), false
	}
	state.QueueFrozen = false
	state.UpdatedAt = time.Now().UTC()
	return cloneQueue(state.Queue), true
}

func (h *StreamHub) PopQueuedSessionMessage(sessionKey, queueID string) (QueuedUserMessage, []QueuedUserMessage, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	state := h.pendingSessions[sessionKey]
	if h.edits[sessionKey] {
		return QueuedUserMessage{}, nil, false
	}
	if state == nil || len(state.Queue) == 0 {
		return QueuedUserMessage{}, nil, false
	}
	if state.Active {
		return QueuedUserMessage{}, cloneQueue(state.Queue), false
	}
	index := 0
	if trimmedQueueID := strings.TrimSpace(queueID); trimmedQueueID != "" {
		index = -1
		for i := range state.Queue {
			if state.Queue[i].ID == trimmedQueueID {
				index = i
				break
			}
		}
		if index < 0 {
			return QueuedUserMessage{}, cloneQueue(state.Queue), false
		}
	} else if state.QueueFrozen {
		return QueuedUserMessage{}, cloneQueue(state.Queue), false
	}
	item := state.Queue[index]
	state.Active = true
	state.Queue = append(state.Queue[:index], state.Queue[index+1:]...)
	state.UpdatedAt = time.Now().UTC()
	h.clearReplayStatesForSessionLocked(sessionKey)
	return item, cloneQueue(state.Queue), true
}

func (h *StreamHub) PromoteQueuedSessionMessage(sessionKey, queueID string) ([]QueuedUserMessage, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	state := h.pendingSessions[sessionKey]
	if h.edits[sessionKey] {
		return nil, false
	}
	if state == nil || len(state.Queue) == 0 || strings.TrimSpace(queueID) == "" {
		return nil, false
	}
	index := -1
	for i := range state.Queue {
		if state.Queue[i].ID == queueID {
			index = i
			break
		}
	}
	if index < 0 {
		return cloneQueue(state.Queue), false
	}
	if index > 0 {
		item := state.Queue[index]
		copy(state.Queue[1:index+1], state.Queue[0:index])
		state.Queue[0] = item
	}
	state.QueueFrozen = false
	state.UpdatedAt = time.Now().UTC()
	return cloneQueue(state.Queue), true
}

func (h *StreamHub) SetPendingReply(rootID, sessionKey, sessionTitle string) {
	if blank(sessionKey) {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	state := h.ensurePendingSessionLocked(sessionKey)
	delete(h.completed, sessionKey)
	state.RootID = rootID
	state.SessionTitle = strings.TrimSpace(sessionTitle)
	state.Active = true
	if state.UpdatedAt.IsZero() {
		state.UpdatedAt = time.Now().UTC()
	}
}

func (h *StreamHub) GetPendingUserExchange(sessionKey string) *session.Exchange {
	h.mu.Lock()
	defer h.mu.Unlock()
	state := h.pendingSessions[sessionKey]
	if state == nil {
		return nil
	}
	return cloneUserExchange(state.User)
}

func (h *StreamHub) PendingSessionSnapshot(sessionKey string) PendingSessionSnapshot {
	h.mu.RLock()
	defer h.mu.RUnlock()
	state := h.pendingSessions[sessionKey]
	if state == nil {
		return PendingSessionSnapshot{}
	}
	return PendingSessionSnapshot{
		RootID:       state.RootID,
		SessionTitle: state.SessionTitle,
		Summary:      state.Summary,
		UpdatedAt:    state.UpdatedAt,
	}
}

func (h *StreamHub) AppendReplyEvent(sessionKey string, event StreamEvent) StreamEvent {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.appendReplyEventLocked(sessionKey, event)
}

func (h *StreamHub) appendReplyEventLocked(sessionKey string, event StreamEvent) StreamEvent {
	state := h.ensurePendingSessionLocked(sessionKey)
	state.NextEventSeq++
	event.EventCursor = formatEventCursor(state.BaseExchangeSeq, state.NextEventSeq)
	if coalesceUserShellStreamEvent(state, event) {
		state.UpdatedAt = time.Now().UTC()
		return event
	}
	state.ReplyingList = append(state.ReplyingList, cloneEvent(event))
	state.UpdatedAt = time.Now().UTC()
	if event.Type == "message_chunk" {
		if chunk, ok := event.Data.(agenttypes.MessageChunk); ok {
			state.Summary = lastRunes(state.Summary+chunk.Content, notify.BodyMaxRunes)
		}
	} else if isAuxiliarySummaryBoundary(event.Type) {
		state.Summary = ""
	}
	return event
}

func formatEventCursor(baseExchangeSeq int, eventSeq uint64) string {
	return fmt.Sprintf("%d:%d", baseExchangeSeq, eventSeq)
}

func parseEventCursor(value string) (int, uint64, bool) {
	parts := strings.Split(strings.TrimSpace(value), ":")
	if len(parts) != 2 {
		return 0, 0, false
	}
	baseExchangeSeq, err := strconv.Atoi(parts[0])
	if err != nil || baseExchangeSeq < 0 {
		return 0, 0, false
	}
	eventSeq, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		return 0, 0, false
	}
	return baseExchangeSeq, eventSeq, true
}

func isAuxiliarySummaryBoundary(eventType string) bool {
	switch agenttypes.EventType(eventType) {
	case agenttypes.EventTypeThoughtChunk,
		agenttypes.EventTypeToolCall,
		agenttypes.EventTypeToolUpdate,
		agenttypes.EventTypeTodoUpdate,
		agenttypes.EventTypePlanUpdate,
		agenttypes.EventTypeCompact:
		return true
	default:
		return false
	}
}

const maxReplayUserShellStreamBytes = 256 * 1024

func coalesceUserShellStreamEvent(state *SessionPendingState, event StreamEvent) bool {
	if state == nil || event.Type != string(agenttypes.EventTypeToolUpdate) {
		return false
	}
	next, ok := event.Data.(agenttypes.ToolCall)
	if !ok || next.Meta == nil || next.Meta["source"] != "userShell" || next.Meta["phase"] != "stream" || next.CallID == "" {
		return false
	}
	for i := len(state.ReplyingList) - 1; i >= 0; i-- {
		prevEvent := state.ReplyingList[i]
		if prevEvent.Type != event.Type {
			continue
		}
		prev, ok := prevEvent.Data.(agenttypes.ToolCall)
		if !ok || prev.CallID != next.CallID || prev.Meta == nil || prev.Meta["source"] != "userShell" || prev.Meta["phase"] != "stream" {
			continue
		}
		merged := prev
		merged.Status = next.Status
		merged.Meta = map[string]any{}
		for key, value := range prev.Meta {
			merged.Meta[key] = value
		}
		for key, value := range next.Meta {
			merged.Meta[key] = value
		}
		merged.Meta["replaySnapshot"] = true
		text := toolCallText(prev.Content) + toolCallText(next.Content)
		if len(text) > maxReplayUserShellStreamBytes {
			text = text[len(text)-maxReplayUserShellStreamBytes:]
			merged.Meta["replayTruncated"] = true
			merged.Meta["replayTruncation"] = "tail"
		}
		merged.Content = []agenttypes.ToolCallContentItem{{Type: "text", Text: text}}
		state.ReplyingList[i] = StreamEvent{Type: event.Type, Data: merged, EventCursor: event.EventCursor}
		return true
	}
	return false
}

func toolCallText(items []agenttypes.ToolCallContentItem) string {
	if len(items) == 0 {
		return ""
	}
	var b strings.Builder
	for _, item := range items {
		b.WriteString(item.Text)
	}
	return b.String()
}

func (h *StreamHub) ListReplyingSessions() []ReplyingSessionState {
	h.mu.RLock()
	defer h.mu.RUnlock()
	items := make([]ReplyingSessionState, 0, len(h.pendingSessions))
	for sessionKey, state := range h.pendingSessions {
		if state == nil || !state.Active || blank(sessionKey) || blank(state.RootID) {
			continue
		}
		items = append(items, ReplyingSessionState{
			RootID:       state.RootID,
			SessionKey:   sessionKey,
			SessionTitle: state.SessionTitle,
			Status:       "replying",
			Summary:      state.Summary,
			UpdatedAt:    state.UpdatedAt,
		})
	}
	return items
}

func (h *StreamHub) ReplayPending(rootID, clientID, sessionKey, eventCursor string) {
	h.replayPending(rootID, clientID, sessionKey, eventCursor, nil)
}

func (h *StreamHub) replayPending(rootID, clientID, sessionKey, eventCursor string, conn *websocket.Conn) {
	h.mu.Lock()
	// Binding and taking the replay cursor are one transition. A live send
	// must not slip between these two steps.
	current := h.clients[clientID]
	if current == nil || (conn != nil && current != conn) {
		h.mu.Unlock()
		return
	}
	if state := h.pendingSessions[sessionKey]; state != nil && state.RootID != "" && state.RootID != rootID {
		h.mu.Unlock()
		return
	}
	h.bindSessionClientLocked(sessionKey, clientID)
	lastEventSeq := uint64(0)
	if state := h.pendingSessions[sessionKey]; state != nil {
		if baseExchangeSeq, parsedEventSeq, ok := parseEventCursor(eventCursor); ok &&
			baseExchangeSeq == state.BaseExchangeSeq && parsedEventSeq <= state.NextEventSeq {
			lastEventSeq = parsedEventSeq
		}
	}
	key := pendingClientKey(clientID, sessionKey)
	replay := &ClientReplayState{
		Status:       ClientStreamStatusReplay,
		LastEventSeq: lastEventSeq,
	}
	h.replayStates[key] = replay
	h.mu.Unlock()

	// A replacement socket with the same client ID owns a new cursor. An
	// older replay must neither advance that cursor nor write to that socket.
	_, queue, frozen := h.queueSnapshot(sessionKey)
	if len(queue) > 0 {
		_ = h.WriteJSON(clientID, current, buildSessionQueueUpdatedResponse(rootID, sessionKey, queue, frozen))
	}
	for {
		h.mu.Lock()
		if h.clients[clientID] != current || h.replayStates[key] != replay {
			h.mu.Unlock()
			return
		}
		step := h.nextReplayStepLocked(clientID, sessionKey)
		h.mu.Unlock()
		for i := range step.events {
			_ = h.WriteJSON(clientID, current, buildSessionStreamResponse(rootID, sessionKey, &step.events[i]))
		}
		if step.live {
			if step.completed != nil {
				_ = h.WriteJSON(clientID, current, buildSessionDoneResponse(rootID, sessionKey, step.completed.RequestID, true))
			}
			return
		}
	}
}

func (h *StreamHub) HasReplayClients(rootID, sessionKey string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.hasReplayClientsLocked(sessionKey)
}

func (h *StreamHub) hasReplayClientsLocked(sessionKey string) bool {
	for _, replayKey := range h.getReplayKeyListLocked(sessionKey, "") {
		replay := h.replayStates[replayKey]
		if replay != nil && replay.Status == ClientStreamStatusReplay {
			return true
		}
	}
	return false
}

func (h *StreamHub) ClearSessionPending(sessionKey string) {
	if blank(sessionKey) {
		return
	}
	h.mu.Lock()
	for h.hasReplayClientsLocked(sessionKey) {
		h.mu.Unlock()
		time.Sleep(10 * time.Millisecond)
		h.mu.Lock()
	}
	defer h.mu.Unlock()
	state := h.pendingSessions[sessionKey]
	if state != nil && len(state.Queue) > 0 {
		state.Active = false
		state.User = nil
		state.ReplyingList = nil
		state.Summary = ""
		state.UpdatedAt = time.Now().UTC()
	} else {
		delete(h.pendingSessions, sessionKey)
	}
	h.clearReplayStatesForSessionLocked(sessionKey)
}

func (h *StreamHub) SendToClient(clientID string, resp WSResponse) {
	if blank(clientID) {
		return
	}
	h.mu.RLock()
	conn := h.clients[clientID]
	h.mu.RUnlock()
	if conn == nil {
		return
	}
	_ = h.WriteJSON(clientID, conn, resp)
}

func (h *StreamHub) BroadcastAll(resp WSResponse) {
	for _, clientID := range h.getAllClientIDs() {
		h.SendToClient(clientID, resp)
	}
}

func (h *StreamHub) BroadcastSessionStream(rootID, sessionKey string, event *StreamEvent) {
	if event == nil {
		return
	}
	// Snapshot live recipients with the append, or the same event could
	// also be picked up by a concurrent replay.
	h.mu.Lock()
	stored := h.appendReplyEventLocked(sessionKey, *event)
	clients := h.sessionSocketsLocked(sessionKey, true)
	h.mu.Unlock()
	for clientID, conn := range clients {
		resp := buildSessionStreamResponse(rootID, sessionKey, &stored)
		_ = h.WriteJSON(clientID, conn, resp)
	}
}

func (h *StreamHub) BroadcastSessionDone(rootID, sessionKey, requestID string) {
	h.mu.Lock()
	h.completed[sessionKey] = &CompletedSessionState{
		RequestID: requestID,
		Completed: time.Now().UTC(),
	}
	clients := h.sessionSocketsLocked(sessionKey, true)
	h.mu.Unlock()
	resp := buildSessionDoneResponse(rootID, sessionKey, requestID, false)
	for clientID, conn := range clients {
		_ = h.WriteJSON(clientID, conn, resp)
	}
}

func (h *StreamHub) BroadcastSessionUserMessage(
	rootID string,
	sessionKey string,
	sessionType string,
	sessionName string,
	agentName string,
	model string,
	mode string,
	effort string,
	fastService string,
	planMode bool,
	content string,
	excludeClientID string,
	queued bool,
) {
	h.BroadcastSessionUserMessageAt(rootID, sessionKey, sessionType, sessionName, agentName, model, mode, effort, fastService, planMode, content, time.Now().UTC(), excludeClientID, queued)
}

func (h *StreamHub) BroadcastSessionUserMessageAt(
	rootID string,
	sessionKey string,
	sessionType string,
	sessionName string,
	agentName string,
	model string,
	mode string,
	effort string,
	fastService string,
	planMode bool,
	content string,
	timestamp time.Time,
	excludeClientID string,
	queued bool,
	baseExchangeSeq ...int,
) {
	pendingUser := h.SetPendingUserAt(rootID, sessionKey, sessionName, agentName, model, mode, effort, fastService, planMode, content, timestamp, baseExchangeSeq...)
	resp := buildSessionUserMessageResponse(rootID, sessionKey, sessionType, sessionName, agentName, model, mode, effort, fastService, planMode, content, pendingUser.Timestamp, queued)
	for clientID, conn := range h.sessionSockets(sessionKey) {
		if clientID == excludeClientID {
			continue
		}
		_ = h.WriteJSON(clientID, conn, resp)
	}
}

func (h *StreamHub) BroadcastSessionQueueUpdated(rootID, sessionKey string, queue []QueuedUserMessage) {
	_, _, frozen := h.queueSnapshot(sessionKey)
	resp := buildSessionQueueUpdatedResponse(rootID, sessionKey, queue, frozen)
	for clientID, conn := range h.sessionSockets(sessionKey) {
		_ = h.WriteJSON(clientID, conn, resp)
	}
}

func lastRunes(value string, max int) string {
	if max <= 0 || value == "" {
		return ""
	}
	if utf8.RuneCountInString(value) <= max {
		return value
	}
	runes := []rune(value)
	return "..." + string(runes[len(runes)-max:])
}

func (h *StreamHub) WriteJSON(clientID string, conn *websocket.Conn, value any) error {
	if conn == nil {
		return nil
	}
	// Late callbacks to a closed or superseded socket must not recreate
	// a writer lock after UnregisterClient has removed it.
	h.mu.RLock()
	lock := h.connLocks[conn]
	current := h.clients[clientID]
	h.mu.RUnlock()
	if clientID != "" && (current != conn || lock == nil) {
		return nil
	}
	if lock == nil {
		lock = h.getConnLock(conn)
	}
	lock.Lock()
	defer lock.Unlock()
	if h.e2eeManager != nil && h.e2eeManager.Enabled() {
		if resp, ok := value.(WSResponse); ok && resp.Type == "e2ee.error" {
			return conn.WriteJSON(resp)
		}
		sess, err := h.e2eeManager.SessionForClient(clientID)
		if err != nil {
			return nil
		}
		payload, err := json.Marshal(value)
		if err != nil {
			return err
		}
		envelope, err := e2ee.EncryptBytes(sess.Key, payload)
		if err != nil {
			return err
		}
		return conn.WriteJSON(envelope)
	}
	return conn.WriteJSON(value)
}

func (h *StreamHub) getConnLock(conn *websocket.Conn) *sync.Mutex {
	h.mu.RLock()
	lock := h.connLocks[conn]
	h.mu.RUnlock()
	if lock != nil {
		return lock
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if existing := h.connLocks[conn]; existing != nil {
		return existing
	}
	created := &sync.Mutex{}
	h.connLocks[conn] = created
	return created
}

func (h *StreamHub) collectReplayStep(clientID, sessionKey string) replayStep {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.nextReplayStepLocked(clientID, sessionKey)
}

func (h *StreamHub) nextReplayStepLocked(clientID, sessionKey string) replayStep {
	clientKey := pendingClientKey(clientID, sessionKey)
	replay := h.replayStates[clientKey]
	if replay == nil {
		return replayStep{live: true}
	}
	state := h.pendingSessions[sessionKey]
	if state == nil {
		replay.Status = ClientStreamStatusLive
		return replayStep{live: true, completed: h.completed[sessionKey]}
	}
	events := make([]StreamEvent, 0, len(state.ReplyingList))
	maxEventSeq := replay.LastEventSeq
	for _, event := range state.ReplyingList {
		baseExchangeSeq, eventSeq, ok := parseEventCursor(event.EventCursor)
		if !ok || baseExchangeSeq != state.BaseExchangeSeq || eventSeq <= replay.LastEventSeq {
			continue
		}
		events = append(events, cloneEvent(event))
		if eventSeq > maxEventSeq {
			maxEventSeq = eventSeq
		}
	}
	if len(events) == 0 {
		replay.Status = ClientStreamStatusLive
		return replayStep{live: true, completed: h.completed[sessionKey]}
	}
	sort.SliceStable(events, func(i, j int) bool {
		_, left, _ := parseEventCursor(events[i].EventCursor)
		_, right, _ := parseEventCursor(events[j].EventCursor)
		return left < right
	})
	replay.LastEventSeq = maxEventSeq
	return replayStep{events: events}
}

func (h *StreamHub) isReplayClientLocked(clientID, sessionKey string) bool {
	for _, replayKey := range h.getReplayKeyListLocked(sessionKey, clientID) {
		state := h.replayStates[replayKey]
		return state != nil && state.Status != ClientStreamStatusLive
	}
	return false
}

func (h *StreamHub) getReplayKeyListLocked(sessionKey, clientID string) []string {
	if len(h.replayStates) == 0 {
		return nil
	}
	keys := make([]string, 0, len(h.replayStates))
	for replayKey := range h.replayStates {
		if sessionKey != "" && !strings.HasSuffix(replayKey, "::"+sessionKey) {
			continue
		}
		if clientID != "" && !strings.HasPrefix(replayKey, clientID+"::") {
			continue
		}
		keys = append(keys, replayKey)
	}
	return keys
}
