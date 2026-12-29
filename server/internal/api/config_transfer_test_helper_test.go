package api

import (
	"os"
	"testing"

	configpkg "amgo/server/internal/config"
	"amgo/server/internal/kanban"
	"amgo/server/internal/preferences"
	"amgo/server/internal/testutil"
)

func newConfigTransferTestHandler(t *testing.T) (*HTTPHandler, string) {
	t.Helper()
	testutil.IsolateUserDirs(t, t.TempDir())
	t.Setenv("amgo_AGENTS_CONFIG", "")
	dir, err := configpkg.AmgoConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	prefs, err := preferences.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	return &HTTPHandler{AppContext: &AppContext{Prefs: prefs, Kanban: kanban.NewService(kanban.NewTemplateStoreAt(dir), nil)}}, dir
}

func writeAPIProvidersFile(t *testing.T, providers []agentAPIProvider) string {
	t.Helper()
	root := t.TempDir()
	testutil.IsolateUserDirs(t, root)
	path, err := agentAPIProvidersPath()
	if err != nil {
		t.Fatalf("agentAPIProvidersPath: %v", err)
	}
	testutil.RequireWithin(t, root, path)
	if err := writeAgentAPIProviders(providers); err != nil {
		t.Fatalf("write providers: %v", err)
	}
	return root
}
