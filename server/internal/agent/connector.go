package agent

// This file is the small, stable connector contract used by the control plane.
// It intentionally wraps the existing Pool/Prober instead of introducing a
// second runtime or an IPC protocol.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	agenttypes "amgo/server/internal/agent/types"
)

type ConnectorDiagnostics struct {
	Name          string    `json:"name"`
	Protocol      Protocol  `json:"protocol"`
	Installed     bool      `json:"installed"`
	Version       string    `json:"version"`
	Login         bool      `json:"login"` // Cached runtime availability, not independent identity verification.
	Launchable    bool      `json:"launchable"`
	Capabilities  []string  `json:"capabilities"`
	ProfilePath   string    `json:"profile_path"`
	LaunchCommand string    `json:"launch_command"`
	RepairHint    string    `json:"repair_hint"`
	ErrorCode     string    `json:"error_code,omitempty"`
	Error         string    `json:"error,omitempty"`
	CheckedAt     time.Time `json:"checked_at"`
}

// DiagnoseConnectors returns a cheap, deterministic view of configured
// connectors. Deep runtime probing remains the responsibility of Prober.
func DiagnoseConnectors(ctx context.Context, cfg Config, prober *Prober, names []string) []ConnectorDiagnostics {
	defs := append([]Definition(nil), cfg.Agents...)
	if len(names) > 0 {
		wanted := make(map[string]struct{}, len(names))
		for _, name := range names {
			if n := strings.TrimSpace(name); n != "" {
				wanted[n] = struct{}{}
			}
		}
		filtered := make([]Definition, 0, len(defs))
		for _, def := range cfg.Agents {
			if _, ok := wanted[def.Name]; ok {
				filtered = append(filtered, def)
			}
		}
		defs = filtered
	}
	out := make([]ConnectorDiagnostics, 0, len(defs))
	for _, def := range defs {
		out = append(out, diagnoseConnector(ctx, def, prober))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func diagnoseConnector(ctx context.Context, def Definition, prober *Prober) ConnectorDiagnostics {
	now := time.Now().UTC()
	name := strings.TrimSpace(def.Name)
	protocol := agentDefinitionProtocol(name, def)
	d := ConnectorDiagnostics{Name: name, Protocol: protocol, Capabilities: connectorCapabilities(name, protocol), CheckedAt: now}
	if _, ok := connectorRegistry[protocol]; !ok {
		d.ErrorCode, d.Error = "invalid_config", fmt.Sprintf("unsupported connector protocol: %s", protocol)
		return d
	}
	decorateConnectorDiagnostics(&d, def)
	if name == "" {
		d.ErrorCode, d.Error = "invalid_config", "agent name required"
		return d
	}
	if strings.TrimSpace(def.Command) == "" {
		d.ErrorCode, d.Error = "command_missing", "agent command required"
		return d
	}
	if _, err := exec.LookPath(def.Command); err != nil {
		d.ErrorCode, d.Error = "not_installed", fmt.Sprintf("%s: %v", def.Command, err)
		return d
	}
	d.Installed, d.Launchable = true, true
	if status, ok := proberStatus(prober, name); ok {
		d.Version = status.Version
		d.Login = status.Available && status.Error == "" && status.RuntimeError == "" && status.ProbeError == ""
		if status.RuntimeError != "" {
			d.Launchable = false
			d.ErrorCode, d.Error = "runtime_unavailable", "runtime unavailable; check agent configuration and retry"
		}
		if status.ProbeError != "" && status.ProbeError != "probe pending" && !status.Available {
			d.Launchable = false
			d.ErrorCode, d.Error = "probe_failed", "agent probe failed; check CLI login and configuration"
		}
	}
	if d.Version == "" {
		version, code, message := connectorVersion(ctx, def.Command)
		d.Version = version
		if code != "" {
			d.Launchable = false
			if d.ErrorCode == "" {
				d.ErrorCode, d.Error = code, message
			}
		}
	}
	if name == "dsh" && protocol == ProtocolACP && d.ErrorCode == "" && !isStandaloneDSHCommand(def.Command) {
		if err := validateDSHACPProfile(def.Env); err != nil {
			d.Launchable = false
			d.ErrorCode, d.Error = "dsh_profile_invalid", err.Error()
		}
	}
	return d
}

func decorateConnectorDiagnostics(d *ConnectorDiagnostics, def Definition) {
	if d == nil || def.Name != "dsh" || d.Protocol != ProtocolACP {
		return
	}
	if isStandaloneDSHCommand(def.Command) {
		d.LaunchCommand = strings.TrimSpace("dsh-acp " + strings.Join(def.Args, " "))
		d.RepairHint = "Install the standalone bridge with npm install -g @openma/deepseek-harness-acp@latest; it fetches and caches its pinned runtime automatically."
		return
	}
	d.LaunchCommand = "dsh --profile amgo-acp"
	d.RepairHint = dshACPRepairHint
	if path, err := dshACPProfilePath(def.Env); err == nil {
		d.ProfilePath = path
	}
}

func proberStatus(p *Prober, name string) (Status, bool) {
	if p == nil {
		return Status{}, false
	}
	return p.GetStatus(name)
}

func connectorVersion(ctx context.Context, command string) (string, string, string) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, command, "--version")
	cmd.WaitDelay = 250 * time.Millisecond
	out, err := cmd.Output()
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", "version_timeout", "version probe timed out"
		}
		return "", "version_probe_failed", fmt.Sprintf("cannot read version; check %s --version: %v", command, err)
	}
	version := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	if version == "" {
		return "", "version_missing", "version probe returned empty output"
	}
	return version, "", ""
}

// The registry is shared by diagnostics, control dispatch and session creation.
// permission is specifically the existing AskUser response contract, not general
// approval of arbitrary CLI operations. ACP lacks a remote response channel.
type connector struct {
	open         func(*Pool, context.Context, Definition, agenttypes.OpenSessionInput) (agenttypes.Session, error)
	capabilities []string
}

var connectorRegistry = map[Protocol]connector{
	ProtocolClaudeSDK: {open: (*Pool).openClaudeSession, capabilities: []string{"cancel", "done", "interrupt", "message", "permission", "stream", "tool"}},
	ProtocolCodexSDK:  {open: (*Pool).openCodexSession, capabilities: []string{"cancel", "done", "interrupt", "message", "permission", "stream", "tool"}},
	ProtocolACP:       {open: (*Pool).openACPSession, capabilities: []string{"cancel", "done", "interrupt", "message", "stream", "tool"}},
}

func connectorCapabilities(name string, protocol Protocol) []string {
	capabilities := append([]string{}, connectorRegistry[protocol].capabilities...)
	if protocol == ProtocolACP && name == "dsh" {
		capabilities = append(capabilities, "model-selection")
		sort.Strings(capabilities)
	}
	return capabilities
}

// SupportsOperation reports support for a configured connector without
// starting a process or probing its installation.
func (p *Pool) SupportsOperation(agentName, capability string) bool {
	if p == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	def, ok := p.cfg.GetAgent(strings.TrimSpace(agentName))
	return !p.closed && ok && slices.Contains(connectorCapabilities(def.Name, agentDefinitionProtocol(def.Name, def)), capability)
}

// DSHACPProfilePath resolves the managed profile path without touching disk.
func DSHACPProfilePath() (string, error) {
	return dshACPProfilePath(nil)
}

func dshACPProfilePath(env map[string]string) (string, error) {
	root, overridden := env["DSH_HOME"]
	if !overridden {
		root = os.Getenv("DSH_HOME")
	}
	root = strings.TrimSpace(root)
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		root = filepath.Join(home, ".dsh")
	}
	return filepath.Join(root, "profiles", "amgo-acp", "cordis.patch.yml"), nil
}

const dshACPProfile = "# Managed by amgo for the dedicated ACP profile.\n- id: acp-bridge\n  config:\n    provider: !!js ctx.agentDefaultModel.currentSelection().provider\n"

const dshACPRepairHint = "Run `dsh plugin --profile amgo-acp add -w @openma/deepseek-harness-acp@0.4.9`, then retry; amgo will recreate the managed cordis.patch.yml profile."

// EnsureDSHACPProfile writes the managed DSH profile atomically and verifies
// its exact content. It never creates a partial profile on failure.
func EnsureDSHACPProfile() (string, error) {
	return ensureDSHACPProfile(nil)
}

func ensureDSHACPProfile(env map[string]string) (string, error) {
	path, err := dshACPProfilePath(env)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", fmt.Errorf("create dsh profile directory: %w", err)
	}
	current, readErr := os.ReadFile(path)
	if readErr == nil && string(current) == dshACPProfile {
		return path, nil
	}
	if readErr == nil && !strings.HasPrefix(string(current), "# Managed by amgo for the dedicated ACP profile.\n") {
		return "", fmt.Errorf("unmanaged DSH profile at %s: back it up and move it aside before retrying", path)
	}
	if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
		return "", fmt.Errorf("read DSH profile: %w", readErr)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".cordis.patch.yml.*")
	if err != nil {
		return "", fmt.Errorf("create dsh profile temp: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return "", fmt.Errorf("chmod dsh profile: %w", err)
	}
	if _, err := tmp.WriteString(dshACPProfile); err != nil {
		_ = tmp.Close()
		return "", fmt.Errorf("write dsh profile: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("close dsh profile: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return "", fmt.Errorf("install dsh profile: %w", err)
	}
	return path, nil
}

// ValidateDSHACPProfile verifies the managed profile without modifying it.
func ValidateDSHACPProfile() error {
	return validateDSHACPProfile(nil)
}

func validateDSHACPProfile(env map[string]string) error {
	path, err := dshACPProfilePath(env)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if string(data) != dshACPProfile {
		return fmt.Errorf("managed profile content mismatch: %s", path)
	}
	return nil
}
