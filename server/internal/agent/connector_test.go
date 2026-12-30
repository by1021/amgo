package agent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	agenttypes "amgo/server/internal/agent/types"
)

func TestConnectorDiagnosticsReportsCapabilitiesAndMissingCommand(t *testing.T) {
	cfg := Config{Agents: []Definition{
		{Name: "codex", Command: "definitely-missing-amgo-command", Protocol: ProtocolCodexSDK},
		{Name: "dsh", Command: "definitely-missing-amgo-command", Protocol: ProtocolACP},
	}}
	got := DiagnoseConnectors(context.Background(), cfg, nil, nil)
	if len(got) != 2 || got[0].Name != "codex" || got[1].Name != "dsh" {
		t.Fatalf("diagnostics = %#v", got)
	}
	for _, item := range got {
		if item.Version != "" {
			t.Fatalf("version must remain present as an empty stable field: %#v", item)
		}
		if item.Installed || item.Launchable || item.ErrorCode != "not_installed" {
			t.Fatalf("missing command diagnostics = %#v", item)
		}
		if len(item.Capabilities) == 0 {
			t.Fatalf("capabilities missing for %s", item.Name)
		}
	}
}

func TestDSHDiagnosticsIncludesProfileAndRepairFields(t *testing.T) {
	t.Setenv("DSH_HOME", t.TempDir())
	cfg := Config{Agents: []Definition{{Name: "dsh", Command: "missing-dsh-for-diagnostics", Protocol: ProtocolACP}}}
	got := DiagnoseConnectors(context.Background(), cfg, nil, nil)
	if len(got) != 1 || got[0].ProfilePath == "" || got[0].LaunchCommand != "dsh --profile amgo-acp" || !strings.Contains(got[0].RepairHint, "dsh plugin --profile amgo-acp add") {
		t.Fatalf("dsh diagnostics = %#v", got)
	}
}

func TestDSHDiagnosticsUsesStandaloneBridgeWithoutProfile(t *testing.T) {
	t.Setenv("DSH_HOME", t.TempDir())
	binDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(binDir, "dsh-acp"), []byte("#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo dsh-acp-fixture; fi\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)
	cfg := Config{Agents: []Definition{{Name: "dsh", Command: "dsh-acp", Protocol: ProtocolACP}}}
	got := DiagnoseConnectors(context.Background(), cfg, nil, nil)
	if len(got) != 1 || got[0].ProfilePath != "" || got[0].LaunchCommand != "dsh-acp" || got[0].Version != "dsh-acp-fixture" || !got[0].Launchable || got[0].ErrorCode != "" || !strings.Contains(got[0].RepairHint, "deepseek-harness-acp") {
		t.Fatalf("standalone dsh diagnostics = %#v", got)
	}
}

func TestConnectorDiagnosticsUsesProbeStatus(t *testing.T) {
	cfg := Config{Agents: []Definition{{Name: "sh", Command: os.Args[0], Protocol: ProtocolACP}}}
	p := &Prober{statuses: map[string]Status{"sh": {Name: "sh", Available: true, Installed: true, Version: "fixture-1"}}}
	got := DiagnoseConnectors(context.Background(), cfg, p, []string{"sh"})
	if len(got) != 1 || got[0].Version != "fixture-1" || !got[0].Login {
		t.Fatalf("diagnostics = %#v", got)
	}
}

func TestDiagnoseConnectorsDoesNotMutateConfigWhenFiltering(t *testing.T) {
	cfg := Config{Agents: []Definition{{Name: "first", Command: os.Args[0]}, {Name: "second", Command: os.Args[0]}}}
	_ = DiagnoseConnectors(context.Background(), cfg, nil, []string{"second"})
	if len(cfg.Agents) != 2 || cfg.Agents[0].Name != "first" || cfg.Agents[1].Name != "second" {
		t.Fatalf("config mutated: %#v", cfg.Agents)
	}
}

func TestConnectorDiagnosticsReportsVersionProbeFailure(t *testing.T) {
	t.Setenv("AMGO_TEST_CONNECTOR_CLI", "failure")
	cfg := Config{Agents: []Definition{{Name: "codex", Command: os.Args[0]}}}
	got := DiagnoseConnectors(context.Background(), cfg, nil, nil)
	if len(got) != 1 || strings.Contains(got[0].Error, "private stderr") || got[0].ErrorCode != "version_probe_failed" || got[0].Launchable {
		t.Fatalf("diagnostics = %#v", got)
	}
}

func TestEnsureDSHACPProfileIsAtomicAndIdempotent(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DSH_HOME", home)
	path, err := EnsureDSHACPProfile()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "acp-bridge") {
		t.Fatalf("profile = %q", data)
	}
	path2, err := EnsureDSHACPProfile()
	if err != nil || path2 != path {
		t.Fatalf("second ensure = %q, %v", path2, err)
	}
	if matches, err := filepath.Glob(filepath.Join(filepath.Dir(path), ".cordis.patch.yml.*")); err != nil || len(matches) != 0 {
		t.Fatalf("temporary profile leaked: matches=%v err=%v", matches, err)
	}
	if err := ValidateDSHACPProfile(); err != nil {
		t.Fatalf("valid profile rejected: %v", err)
	}
	if err := os.WriteFile(path, []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateDSHACPProfile(); err == nil {
		t.Fatal("invalid profile accepted")
	}
}

func TestDSHACPProfilePathUsesHomeWhenUnset(t *testing.T) {
	t.Setenv("DSH_HOME", "")
	path, err := DSHACPProfilePath()
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" && !strings.Contains(path, ".dsh") {
		t.Fatalf("path = %q", path)
	}
	if !strings.HasSuffix(path, filepath.Join("profiles", "amgo-acp", "cordis.patch.yml")) {
		t.Fatalf("path = %q", path)
	}
}

func TestPoolInitializesDSHProfileBeforeACPLaunch(t *testing.T) {
	t.Setenv("DSH_HOME", t.TempDir())
	p := NewPool(Config{Agents: []Definition{{Name: "dsh", Command: "missing-dsh-for-fixture", Protocol: ProtocolACP}}})
	defer p.CloseAll()
	_, err := p.GetOrCreate(context.Background(), agenttypes.OpenSessionInput{SessionKey: "fixture", AgentName: "dsh", RootPath: t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "missing-dsh-for-fixture") {
		t.Fatalf("launch error = %v", err)
	}
	path, pathErr := DSHACPProfilePath()
	if pathErr != nil {
		t.Fatal(pathErr)
	}
	if _, statErr := os.Stat(path); statErr != nil {
		t.Fatalf("profile not initialized: %v", statErr)
	}
}

func TestConnectorDiagnosticsVersionTimeout(t *testing.T) {
	t.Setenv("AMGO_TEST_CONNECTOR_CLI", "timeout")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	d := DiagnoseConnectors(ctx, Config{Agents: []Definition{{Name: "pi", Command: os.Args[0]}}}, nil, nil)[0]
	if !d.Installed || d.Launchable || d.ErrorCode != "version_timeout" || d.Error == "" {
		t.Fatalf("%+v", d)
	}
}

func TestDSHProfilePreservesUnmanagedFile(t *testing.T) {
	t.Setenv("DSH_HOME", t.TempDir())
	path, err := EnsureDSHACPProfile()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("custom"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := EnsureDSHACPProfile(); err == nil {
		t.Fatal("overwrote custom profile")
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "custom" {
		t.Fatalf("profile=%q err=%v", b, err)
	}
	if entries, err := os.ReadDir(filepath.Dir(path)); err != nil || len(entries) != 1 {
		t.Fatalf("entries=%v err=%v", entries, err)
	}
}

func TestConnectorCancelInterruptAndPermission(t *testing.T) {
	p := NewPool(Config{Agents: []Definition{{Name: "pi"}, {Name: "dsh"}, {Name: "claude"}, {Name: "codex"}, {Name: "custom", Protocol: ProtocolCodexSDK}, {Name: "unknown", Protocol: "bad"}}})
	defer p.CloseAll()
	for _, name := range []string{"pi", "dsh", "claude", "codex", "custom", "unknown", "missing"} {
		valid := name != "unknown" && name != "missing"
		if p.SupportsOperation(name, "cancel") != valid || p.SupportsOperation(name, "interrupt") != valid || p.SupportsOperation(name, "permission") != (valid && name != "pi" && name != "dsh") || p.SupportsOperation(name, "invalid") {
			t.Errorf("wrong capability mapping for %s", name)
		}
	}
	p.UpdateConfig(Config{Agents: []Definition{{Name: "codex", Protocol: ProtocolACP}}})
	if p.SupportsOperation("codex", "permission") {
		t.Fatal("ignored protocol override")
	}
	p.CloseAll()
	if p.SupportsOperation("codex", "cancel") {
		t.Fatal("operations available after shutdown")
	}
}

func TestDSHConfiguredHome(t *testing.T) {
	t.Setenv("DSH_HOME", t.TempDir())
	dir := t.TempDir()
	cfg := Config{Agents: []Definition{{Name: "dsh", Command: "missing-amgo-dsh-cli", Env: map[string]string{"DSH_HOME": dir}}}}
	p := NewPool(cfg)
	defer p.CloseAll()
	d := DiagnoseConnectors(context.Background(), cfg, nil, nil)[0]
	if d.ProfilePath != filepath.Join(dir, "profiles", "amgo-acp", "cordis.patch.yml") {
		t.Fatalf("wrong profile path: %s", d.ProfilePath)
	}
	_, err := p.GetOrCreate(context.Background(), agenttypes.OpenSessionInput{SessionKey: "dsh", RootPath: t.TempDir(), AgentName: "dsh"})
	if err == nil {
		t.Fatal("unexpected launch")
	}
	if b, err := os.ReadFile(d.ProfilePath); err != nil || string(b) != dshACPProfile {
		t.Fatalf("profile=%s err=%v", b, err)
	}
	if err := ValidateDSHACPProfile(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("changed other profile: %v", err)
	}
}

func TestDSHLifecycleDelegatesProfileToHost(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "agents.json"))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := DecodeConfig(data)
	if err != nil {
		t.Fatal(err)
	}
	dsh, ok := cfg.GetAgent("dsh")
	if !ok {
		t.Fatal("missing dsh definition")
	}
	for phase, commands := range map[string]LifecycleCommands{"install": dsh.InstallCommands, "update": dsh.UpdateCommands} {
		raw := strings.Join(commands, "\n")
		if !strings.Contains(raw, "@openma/deepseek-harness-acp@latest") || strings.Contains(raw, "cordis.patch.yml") {
			t.Errorf("%s must install the standalone dsh ACP bridge", phase)
		}
	}
}
