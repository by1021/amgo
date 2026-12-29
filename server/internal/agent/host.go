package agent

// HostStatus describes the resident Pool, independently of connected clients.
// Processes counts tracked root processes, not descendants or lazy sessions.
type HostStatus struct {
	Alive          bool `json:"alive"`
	Sessions       int  `json:"sessions"`
	ActiveSessions int  `json:"active_sessions"`
	Processes      int  `json:"processes"`
}

// HostStatus reuses the Pool's process lifecycle and session ownership. No
// heartbeat, extra goroutine, or second copy of the session map is needed.
func (p *Pool) HostStatus() HostStatus {
	var status HostStatus
	if p == nil {
		return status
	}
	// Query process roots outside p.mu: the runtimes and session PID providers
	// take their own locks and agentProcessRoots reads the session map.
	for _, pids := range p.agentProcessRoots() {
		status.Processes += len(pids)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	status.Alive = !p.closed && p.processCtx != nil && p.processCtx.Err() == nil
	for _, entry := range p.sessions {
		if entry == nil || entry.session == nil || entry.closing {
			continue
		}
		status.Sessions++
		if entry.activeUses > 0 {
			status.ActiveSessions++
		}
	}
	return status
}
