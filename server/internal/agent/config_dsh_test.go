package agent

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	agenttypes "amgo/server/internal/agent/types"
)

func TestNormalizeConfigPrefersStandaloneDSHACP(t *testing.T) {
	binDir := t.TempDir()
	dshACP := filepath.Join(binDir, "dsh-acp")
	if err := os.WriteFile(dshACP, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)

	cfg, err := DecodeConfig([]byte(`{"agents":[{"name":"dsh","command":"dsh","protocol":"acp","args":["--profile","amgo-acp"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Agents) != 1 || cfg.Agents[0].Command != "dsh-acp" || len(cfg.Agents[0].Args) != 2 || cfg.Agents[0].Args[0] != "--dsh-path" || cfg.Agents[0].Args[1] != "bundled" {
		t.Fatalf("normalized dsh config = %#v", cfg.Agents)
	}
}

func TestNormalizeConfigPassesInstalledDSHHostToStandaloneBridge(t *testing.T) {
	binDir := t.TempDir()
	for _, name := range []string{"dsh-acp", "dsh"} {
		if err := os.WriteFile(filepath.Join(binDir, name), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", binDir)

	cfg, err := DecodeConfig([]byte(`{"agents":[{"name":"dsh","command":"dsh","protocol":"acp","args":["--profile","amgo-acp"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	wantHost := filepath.Join(binDir, "dsh")
	if len(cfg.Agents) != 1 || cfg.Agents[0].Command != "dsh-acp" || len(cfg.Agents[0].Args) != 2 || cfg.Agents[0].Args[1] != wantHost {
		t.Fatalf("normalized dsh host args = %#v, want host %q", cfg.Agents, wantHost)
	}
}

func TestNormalizeConfigKeepsLegacyDSHWithoutStandaloneBridge(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	cfg, err := DecodeConfig([]byte(`{"agents":[{"name":"dsh","command":"dsh","protocol":"acp","args":["--profile","amgo-acp"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Agents) != 1 || cfg.Agents[0].Command != "dsh" || len(cfg.Agents[0].Args) != 2 {
		t.Fatalf("legacy dsh config = %#v", cfg.Agents)
	}
}

func TestStandaloneDSHConfigLaunchesACPFixture(t *testing.T) {
	binDir := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bridge := filepath.Join(binDir, "dsh-acp")
	if err := os.WriteFile(bridge, []byte("#!/bin/sh\nexec \""+exe+"\" \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	host := filepath.Join(binDir, "dsh")
	if err := os.WriteFile(host, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)

	cfg, err := DecodeConfig([]byte(`{"agents":[{"name":"dsh","command":"dsh","protocol":"acp","args":["--profile","amgo-acp"],"env":{"AMGO_TEST_CONNECTOR_CLI":"dsh"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Agents[0].Command != "dsh-acp" {
		t.Fatalf("normalized command = %q", cfg.Agents[0].Command)
	}
	p := NewPool(cfg)
	defer p.CloseAll()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if _, err := p.GetOrCreate(ctx, agenttypes.OpenSessionInput{SessionKey: "standalone-dsh-fixture", AgentName: "dsh", RootPath: t.TempDir()}); err != nil {
		t.Fatalf("standalone dsh ACP handshake failed: %v", err)
	}
	if status := p.HostStatus(); !status.Alive || status.Sessions != 1 || status.Processes != 1 {
		t.Fatalf("standalone dsh host status = %+v", status)
	}
}
