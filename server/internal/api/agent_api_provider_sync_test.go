package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"amgo/server/internal/agent"
	"amgo/server/internal/preferences"
	"amgo/server/internal/testutil"
)

func TestSwitchPiProviderRestoresConfigWhenLaterWriteFails(t *testing.T) {
	home := t.TempDir()
	testutil.IsolateUserDirs(t, home)
	configPath := filepath.Join(home, "agents.json")
	t.Setenv("amgo_AGENTS_CONFIG", configPath)
	writeJSON(t, configPath, agent.Config{Agents: []agent.Definition{{Name: "pi", Command: "pi"}}})
	modelsPath := filepath.Join(home, ".pi", "agent", "models.json")
	originalModels := "{\"providers\":{\"keep\":{\"api\":\"openai\",\"baseUrl\":\"https://keep.example/v1\"}}}\n"
	if err := os.MkdirAll(filepath.Dir(modelsPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(modelsPath, []byte(originalModels), 0o600); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(home, ".pi", "agent", "settings.json")
	if err := os.WriteFile(settingsPath, []byte("{invalid"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeAgentAPIProviders([]agentAPIProvider{{ID: "api-test", Name: "fixture", BaseURL: "https://provider.example/v1", APIKey: "test-fake-key", Protocols: []string{apiProviderProtocolOpenAICompatible}, Models: []string{"fixture-model"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := switchAgentAPIProvider(agentAPIProviderSwitchRequest{Agent: "pi", ProviderID: "api-test"}, nil); err == nil {
		t.Fatal("expected settings parse error")
	}
	after, err := os.ReadFile(modelsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != originalModels {
		t.Fatalf("partial provider update was not rolled back: %s", after)
	}
}

func TestReapplySyncedPiProviderRestoresEarlierFileWhenSettingsFail(t *testing.T) {
	home := t.TempDir()
	testutil.IsolateUserDirs(t, home)
	t.Setenv("amgo_AGENTS_CONFIG", filepath.Join(home, "agents.json"))
	writeJSON(t, filepath.Join(home, "agents.json"), agent.Config{Agents: []agent.Definition{{Name: "pi", Command: "pi"}}})
	modelsPath := filepath.Join(home, ".pi", "agent", "models.json")
	settingsPath := filepath.Join(home, ".pi", "agent", "settings.json")
	if err := os.MkdirAll(filepath.Dir(modelsPath), 0o700); err != nil {
		t.Fatal(err)
	}
	const before = `{"providers":{"keep":{"api":"openai","baseUrl":"https://keep.example/v1"}}}`
	if err := os.WriteFile(modelsPath, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath, []byte("{invalid"), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := preferences.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateAgentLastConfigSelection("pi", preferences.LastConfigSelection{Type: "api_provider", ID: "api-pi", Name: "fixture"}); err != nil {
		t.Fatal(err)
	}
	provider := agentAPIProvider{ID: "api-pi", Name: "fixture", BaseURL: "https://provider.example/v1", APIKey: "fixture-key", Protocols: []string{apiProviderProtocolOpenAICompatible}, Models: []string{"new-model"}}
	result := reapplySyncedProvider(store, provider)
	if len(result) != 1 || result[0].Success {
		t.Fatalf("expected failed reapply result: %+v", result)
	}
	after, err := os.ReadFile(modelsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != before {
		t.Fatalf("partial synced provider update was not rolled back: %s", after)
	}
}

func TestProviderFixturesDoNotOverwriteExistingConfig(t *testing.T) {
	// Simulate a real user's configuration without touching the actual user.
	testutil.IsolateUserDirs(t, t.TempDir())
	path, err := agentAPIProvidersPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	const original = `[{"id":"user-provider","models":["user-model"]}]`
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Run("fixture", func(t *testing.T) {
		writeAPIProvidersFile(t, []agentAPIProvider{{ID: "test-provider"}})
		providers, err := readAgentAPIProviders()
		if err != nil || len(providers) != 1 || providers[0].ID != "test-provider" {
			t.Fatalf("fixture was not isolated: %v", err)
		}
	})
	got, err := os.ReadFile(path)
	if err != nil || string(got) != original {
		t.Fatalf("fixture overwrote existing configuration: %v", err)
	}
}

func TestTestAgentAPIProviderModelOpenAI(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("Authorization") != "Bearer secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["model"] != "model-a" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": "OK"}}},
		})
	}))
	defer upstream.Close()

	writeAPIProvidersFile(t, []agentAPIProvider{
		{ID: "api-test", Name: "test", BaseURL: upstream.URL + "/v1", APIKey: "secret", Protocols: []string{apiProviderProtocolOpenAICompatible}, Models: []string{"model-a"}},
	})

	result, err := testAgentAPIProviderModel(context.Background(), agentAPIProviderTestRequest{ProviderID: "api-test"})
	if err != nil {
		t.Fatalf("testAgentAPIProviderModel: %v", err)
	}
	if !result.Success || result.Response != "OK" || result.Model != "model-a" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.LatencyMS < 0 {
		t.Fatalf("latency should be non-negative")
	}
	if result.Protocol != apiProviderProtocolOpenAICompatible {
		t.Fatalf("protocol: %s", result.Protocol)
	}

	if _, err := testAgentAPIProviderModel(context.Background(), agentAPIProviderTestRequest{ProviderID: "api-missing"}); err == nil {
		t.Fatalf("missing provider should fail")
	}
}

func TestSyncAllAgentAPIProvidersKeepsModelsOnFailure(t *testing.T) {
	var probeHits atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		probeHits.Add(1)
		if r.URL.Path == "/down/v1/models" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"id": "model-a"}, {"id": "model-b"}},
		})
	}))
	defer upstream.Close()

	writeAPIProvidersFile(t, []agentAPIProvider{
		{ID: "api-good", Name: "good", BaseURL: upstream.URL + "/ok", APIKey: "k1", Models: []string{"old"}, ModelFamilies: []string{"old"}},
		{ID: "api-bad", Name: "bad", BaseURL: upstream.URL + "/down", APIKey: "k2", Models: []string{"keep-me"}, ModelFamilies: []string{"fam"}},
	})

	providers, results, err := syncAllAgentAPIProviders(context.Background(), nil)
	if err != nil {
		t.Fatalf("syncAllAgentAPIProviders: %v", err)
	}
	if probeHits.Load() == 0 {
		t.Fatal("expected probes to run")
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	byID := map[string]agentAPIProviderSyncAllResult{}
	for _, result := range results {
		byID[result.ID] = result
	}
	if !byID["api-good"].Success || byID["api-good"].ModelCount != 2 {
		t.Fatalf("good provider result unexpected: %+v", byID["api-good"])
	}
	if byID["api-bad"].Success {
		t.Fatalf("bad provider should fail")
	}
	if byID["api-bad"].Error == "" {
		t.Fatalf("bad provider should record error")
	}
	byProvider := map[string]agentAPIProvider{}
	for _, provider := range providers {
		byProvider[provider.ID] = provider
	}
	got := byProvider["api-bad"].Models
	if len(got) != 1 || got[0] != "keep-me" {
		t.Fatalf("failed provider must keep old models, got %v", got)
	}
	if len(byProvider["api-good"].Models) != 2 {
		t.Fatalf("good provider models should update, got %v", byProvider["api-good"].Models)
	}
}

func TestSyncPersistenceFailureDoesNotChangeNativeAgentConfig(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"id": "fresh-model"}}})
	}))
	defer upstream.Close()
	home := writeAPIProvidersFile(t, []agentAPIProvider{{
		ID: "api-pi", Name: "fixture", BaseURL: upstream.URL + "/v1",
		APIKey: "secret", Protocols: []string{apiProviderProtocolOpenAICompatible}, Models: []string{"old-model"},
	}})
	t.Setenv("amgo_AGENTS_CONFIG", filepath.Join(home, "agents.json"))
	writeJSON(t, filepath.Join(home, "agents.json"), agent.Config{Agents: []agent.Definition{{Name: "pi", Command: "pi"}}})
	store, err := preferences.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateAgentLastConfigSelection("pi", preferences.LastConfigSelection{Type: "api_provider", ID: "api-pi"}); err != nil {
		t.Fatal(err)
	}
	modelsPath := filepath.Join(home, ".pi", "agent", "models.json")
	if err := os.MkdirAll(filepath.Dir(modelsPath), 0o700); err != nil {
		t.Fatal(err)
	}
	const original = `{"providers":{"fixture":{"models":[{"id":"old-model"}]}}}`
	if err := os.WriteFile(modelsPath, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err = syncAllAgentAPIProvidersWithWriter(context.Background(), store, func([]agentAPIProvider) error {
		return errors.New("simulated provider store failure")
	})
	if err == nil {
		t.Fatal("expected persistence failure")
	}
	got, err := os.ReadFile(modelsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != original {
		t.Fatalf("native config changed before persistence succeeded: %s", got)
	}
}

func TestProviderProbeFailureDoesNotExposeGeminiQueryKey(t *testing.T) {
	const canary = "fixture-secret-query-canary"
	_, err := probeAgentAPIProvider(context.Background(), "http://127.0.0.1:1", canary)
	if err == nil {
		t.Fatal("expected local connection failure")
	}
	if strings.Contains(err.Error(), canary) || strings.Contains(err.Error(), url.QueryEscape(canary)) {
		t.Fatalf("probe error leaked provider key: %s", err)
	}
}

func TestAPIProviderTestURLHelpers(t *testing.T) {
	if got := openAIChatURL("https://api.example.com/v1"); got != "https://api.example.com/v1/chat/completions" {
		t.Fatalf("openAIChatURL: %s", got)
	}
	if got := anthropicMessagesURL("https://api.example.com"); got != "https://api.example.com/v1/messages" {
		t.Fatalf("anthropicMessagesURL: %s", got)
	}
	if got := anthropicMessagesURL("https://api.example.com/v1"); got != "https://api.example.com/v1/messages" {
		t.Fatalf("anthropicMessagesURL suffix: %s", got)
	}
	if got := geminiGenerateURL("https://api.example.com/v1beta", "m1"); got != "https://api.example.com/v1beta/models/m1:generateContent" {
		t.Fatalf("geminiGenerateURL: %s", got)
	}
}

func TestSyncAllAgentAPIProvidersReappliesToAgents(t *testing.T) {
	var mu sync.Mutex
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.URL.Path != "/v1/models" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"id": "fresh-model-a"}, {"id": "fresh-model-b"}},
		})
	}))
	defer upstream.Close()

	tmpHome := writeAPIProvidersFile(t, []agentAPIProvider{
		{ID: "api-pi", Name: "9779", BaseURL: upstream.URL + "/v1", APIKey: "secret", Protocols: []string{apiProviderProtocolOpenAICompatible}, Models: []string{"stale"}},
	})

	// 预置偏好：pi 上次手动应用了供应商 api-pi，codex 关联的是其它供应商。
	store, err := preferences.NewStore()
	if err != nil {
		t.Fatalf("preferences.NewStore: %v", err)
	}
	if err := store.UpdateAgentLastConfigSelection("pi", preferences.LastConfigSelection{Type: "api_provider", ID: "api-pi", Name: "9779"}); err != nil {
		t.Fatalf("UpdateAgentLastConfigSelection(pi): %v", err)
	}
	if err := store.UpdateAgentLastConfigSelection("codex", preferences.LastConfigSelection{Type: "api_provider", ID: "api-other", Name: "other"}); err != nil {
		t.Fatalf("UpdateAgentLastConfigSelection(codex): %v", err)
	}

	providers, results, err := syncAllAgentAPIProviders(context.Background(), store)
	if err != nil {
		t.Fatalf("syncAllAgentAPIProviders: %v", err)
	}
	if len(results) != 1 || !results[0].Success {
		t.Fatalf("unexpected results: %+v", results)
	}
	if len(results[0].Applied) != 1 {
		t.Fatalf("expected only pi to be re-applied, got %+v", results[0].Applied)
	}
	applied := results[0].Applied[0]
	if applied.Agent != "pi" || !applied.Success {
		t.Fatalf("unexpected apply result: %+v", applied)
	}

	// pi 的 models.json 应写入最新模型列表。
	payload, err := os.ReadFile(filepath.Join(tmpHome, ".pi", "agent", "models.json"))
	if err != nil {
		t.Fatalf("read pi models.json: %v", err)
	}
	var piCfg struct {
		Providers map[string]struct {
			Models []struct {
				ID string `json:"id"`
			} `json:"models"`
		} `json:"providers"`
	}
	if err := json.Unmarshal(payload, &piCfg); err != nil {
		t.Fatalf("unmarshal pi models.json: %v", err)
	}
	piProvider, ok := piCfg.Providers["9779"]
	if !ok {
		t.Fatalf("provider 9779 missing in pi models.json: %s", payload)
	}
	if len(piProvider.Models) != 2 || piProvider.Models[0].ID != "fresh-model-a" {
		t.Fatalf("pi models not updated, got %+v", piProvider.Models)
	}

	// codex 关联其它供应商，不应被写入（其配置文件不应被创建）。
	if _, err := os.Stat(filepath.Join(tmpHome, ".codex", "config.toml")); !os.IsNotExist(err) {
		t.Fatalf("codex config should not be touched, err=%v", err)
	}
	_ = providers
}

func TestTruncateAndSanitizeAPIProviderStrings(t *testing.T) {
	if got := truncateAPIProviderResponse("  hello  "); got != "hello" {
		t.Fatalf("truncate: %q", got)
	}
	long := make([]byte, 300)
	for i := range long {
		long[i] = 'a'
	}
	got := truncateAPIProviderResponse(string(long))
	if len(got) != 203 || got[200:] != "..." {
		t.Fatalf("truncate long: %q", got)
	}
	if sanitizeAPIProviderError("   ") != "unknown error" {
		t.Fatalf("sanitize empty")
	}
}
