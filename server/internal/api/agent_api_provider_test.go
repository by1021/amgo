package api

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"amgo/server/internal/agent"
	"amgo/server/internal/testutil"
)

func TestAPIProviderCapabilityModesAreExplicit(t *testing.T) {
	if got := apiProviderMode("codex"); got != "switch" {
		t.Fatalf("codex mode=%q", got)
	}
	if got := apiProviderMode("pi"); got != "coexist" {
		t.Fatalf("pi mode=%q", got)
	}
	if got := apiProviderMode("dsh"); got != "unsupported" {
		t.Fatalf("dsh mode=%q", got)
	}
	statuses := applyAgentAPIProviderCapabilities([]agent.Status{{Name: "dsh"}})
	if statuses[0].APIProviderReason == "" || statuses[0].SupportsAPIProviderSwitch {
		t.Fatalf("missing actionable unsupported capability: %+v", statuses[0])
	}
}

func TestApplyClaudeAPIProviderReplacesConfiguredEnv(t *testing.T) {
	home := t.TempDir()
	testutil.IsolateUserDirs(t, home)
	configPath := filepath.Join(home, "agents.json")
	t.Setenv("amgo_AGENTS_CONFIG", configPath)

	writeJSON(t, configPath, agent.Config{
		Agents: []agent.Definition{
			{
				Name:     "claude",
				Command:  "claude",
				Protocol: agent.ProtocolClaudeSDK,
				Env: map[string]string{
					"ANTHROPIC_AUTH_TOKEN": "old-token",
					"ANTHROPIC_BASE_URL":   "https://old.example.com",
					"ANTHROPIC_API_KEY":    "old-key",
					"ANTHROPIC_MODEL":      "old-model",
					"KEEP_ME":              "unchanged",
				},
				ConfigBackup: agent.ConfigBackupDefaults{
					EnvKeys: []string{
						"ANTHROPIC_AUTH_TOKEN",
						"ANTHROPIC_BASE_URL",
						"ANTHROPIC_API_KEY",
						"ANTHROPIC_MODEL",
					},
				},
			},
		},
	})
	if err := os.Chmod(configPath, 0o600); err != nil {
		t.Fatal(err)
	}

	err := applyAgentAPIProvider("claude", agentAPIProvider{
		BaseURL: "https://new.example.com",
		APIKey:  "new-key",
	}, nil)
	if err != nil {
		t.Fatalf("applyAgentAPIProvider: %v", err)
	}

	cfg, err := agent.LoadConfig("")
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	def, ok := cfg.GetAgent("claude")
	if !ok {
		t.Fatal("claude not configured")
	}
	want := map[string]string{
		"ANTHROPIC_BASE_URL":   "https://new.example.com",
		"ANTHROPIC_AUTH_TOKEN": "new-key",
		"KEEP_ME":              "unchanged",
	}
	if !stringMapsEqual(def.Env, want) {
		t.Fatalf("claude env = %#v, want %#v", def.Env, want)
	}
	info, err := os.Stat(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("Claude config mode = %o, want preserved 600", info.Mode().Perm())
	}
}

func stringMapsEqual(left, right map[string]string) bool {
	if len(left) != len(right) {
		return false
	}
	for key, value := range left {
		if right[key] != value {
			return false
		}
	}
	return true
}

func TestApplyOMPAPIProviderUsesProtocolBaseURL(t *testing.T) {
	for _, tc := range []struct {
		name, protocol, baseURL, wantURL, wantAPI string
	}{
		{"openai-root", apiProviderProtocolOpenAICompatible, "https://gateway.example", "https://gateway.example/v1", "openai-completions"},
		{"openai-versioned", apiProviderProtocolOpenAICompatible, "https://gateway.example/v1/", "https://gateway.example/v1", "openai-completions"},
		{"openai-prefix", apiProviderProtocolOpenAICompatible, "https://gateway.example/proxy/", "https://gateway.example/proxy/v1", "openai-completions"},
		{"anthropic-root", apiProviderProtocolAnthropicCompatible, "https://gateway.example", "https://gateway.example", "anthropic-messages"},
		{"anthropic-versioned", apiProviderProtocolAnthropicCompatible, "https://gateway.example/v1/", "https://gateway.example", "anthropic-messages"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			testutil.IsolateUserDirs(t, home)
			path := filepath.Join(home, ".omp", "agent", "models.yml")
			if err := writeYAMLMap(path, map[string]any{
				"providers":  map[string]any{"existing": map[string]any{"baseUrl": "https://existing.example/v1"}},
				"modelRoles": map[string]any{"smol": "existing/small"},
			}, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := applyOMPAPIProvider(agentAPIProvider{
				Name: "a9-deepseek", BaseURL: tc.baseURL, APIKey: "test-key",
				Protocols: []string{tc.protocol}, Models: []string{"deepseek-v4-pro"},
			}); err != nil {
				t.Fatal(err)
			}
			cfg, err := readYAMLMap(path)
			if err != nil {
				t.Fatal(err)
			}
			providers := ensureYAMLMap(cfg, "providers")
			provider, ok := providers["a9-deepseek"].(map[string]any)
			if !ok || provider["baseUrl"] != tc.wantURL || provider["api"] != tc.wantAPI || provider["authHeader"] != (tc.protocol == apiProviderProtocolOpenAICompatible) {
				t.Fatalf("unexpected OMP provider URL, protocol, or auth header: %#v", provider)
			}
			roles := ensureYAMLMap(cfg, "modelRoles")
			if providers["existing"] == nil || roles["smol"] != "existing/small" || roles["main"] != "a9-deepseek/deepseek-v4-pro" {
				t.Fatal("OMP role selection or existing provider changed unexpectedly")
			}
		})
	}
}

func TestMergeCodexAPIProviderConfigKeepsExistingModelProviderKey(t *testing.T) {
	existing := `model_provider = "custom"
model = "old-model"

[model_providers.custom]
name = "old"
base_url = "https://old.example.com/v1"
experimental_bearer_token = "old-key"
`
	got := mergeCodexAPIProviderConfig(existing, agentAPIProvider{
		Name:    "new-profile",
		Models:  []string{"new-model"},
		BaseURL: "https://new.example.com",
		APIKey:  "new-key",
	})
	if !strings.Contains(got, `model_provider = "custom"`) {
		t.Fatalf("model_provider key changed: %s", got)
	}
	if strings.Contains(got, "model_provider = \"new-profile\"") || strings.Contains(got, "[model_providers.new-profile]") {
		t.Fatalf("new profile name leaked into channel key: %s", got)
	}
	if !strings.Contains(got, "[model_providers.custom]") || !strings.Contains(got, `name = "new-profile"`) {
		t.Fatalf("provider table was not updated: %s", got)
	}
	if strings.Contains(got, "model =") {
		t.Fatalf("model should be left unset for Codex to choose: %s", got)
	}
}

func TestMergeCodexAPIProviderConfigReplacesQuotedProviderTable(t *testing.T) {
	existing := `model_provider = "custom"

[model_providers."custom"]
name = "old"
base_url = "https://old.example.com/v1"
`
	got := mergeCodexAPIProviderConfig(existing, agentAPIProvider{
		Name:    "new-profile",
		BaseURL: "https://new.example.com",
		APIKey:  "new-key",
	})
	if strings.Contains(got, `[model_providers."custom"]`) {
		t.Fatalf("quoted provider table was not replaced: %s", got)
	}
	if count := strings.Count(got, "[model_providers.custom]"); count != 1 {
		t.Fatalf("provider table count = %d, want 1: %s", count, got)
	}
	if strings.Contains(got, `base_url = "https://old.example.com/v1"`) {
		t.Fatalf("old provider settings were retained: %s", got)
	}
}

func TestMergeCodexAPIProviderConfigKeepsUnownedFields(t *testing.T) {
	existing := `model_provider = "custom"
model = "new-model"
base_url = "https://top-level-unknown.example"

[other]
base_url = "https://other.example"
wire_api = "keep-me"

[model_providers.custom]
name = "old"
base_url = "https://old.example/v1"
wire_api = "old-wire"
experimental_bearer_token = "old-key"
custom_option = "keep-me"
`
	got := mergeCodexAPIProviderConfig(existing, agentAPIProvider{Name: "new", BaseURL: "https://new.example/v1", APIKey: "new-key", Models: []string{"new-model"}})
	for _, want := range []string{`base_url = "https://top-level-unknown.example"`, `base_url = "https://other.example"`, `wire_api = "keep-me"`, `custom_option = "keep-me"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("unowned field %q was removed: %s", want, got)
		}
	}
	if strings.Contains(got, `base_url = "https://old.example/v1"`) || strings.Contains(got, `experimental_bearer_token = "old-key"`) {
		t.Fatalf("owned fields were not replaced: %s", got)
	}
}

func TestApplyPiAPIProviderPreservesUnknownProviderFields(t *testing.T) {
	home := t.TempDir()
	testutil.IsolateUserDirs(t, home)
	path := filepath.Join(home, ".pi", "agent", "models.json")
	if err := writeJSONObject(path, map[string]any{"providers": map[string]any{"fixture": map[string]any{"customOption": "keep-me", "baseUrl": "https://old.example"}}}, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := applyPiAPIProvider(agentAPIProvider{Name: "fixture", BaseURL: "https://new.example/v1", APIKey: "test-key", Protocols: []string{apiProviderProtocolOpenAICompatible}, Models: []string{"model-a"}}); err != nil {
		t.Fatal(err)
	}
	cfg, err := readJSONObject(path)
	if err != nil {
		t.Fatal(err)
	}
	provider := ensureJSONObject(ensureJSONObject(cfg, "providers"), "fixture")
	if provider["customOption"] != "keep-me" || provider["apiKey"] != "test-key" {
		t.Fatalf("unexpected provider fields: %#v", provider)
	}
}

func TestMergeCodexAPIProviderConfigOmitsModelWhenProviderHasNoCatalog(t *testing.T) {
	got := mergeCodexAPIProviderConfig(`model_provider = "custom"
model = "old-model"
`, agentAPIProvider{Name: "profile", BaseURL: "https://example.com", APIKey: "key"})
	if strings.Contains(got, "model =") {
		t.Fatalf("model should be omitted when provider has no model catalog: %s", got)
	}
}

func TestMergeCodexAPIProviderConfigKeepsExistingModelWhenProviderAdvertisesIt(t *testing.T) {
	got := mergeCodexAPIProviderConfig(`model_provider = "custom"
model = "shared-model"

[model_providers.custom]
name = "old"
`, agentAPIProvider{
		Name:    "profile",
		Models:  []string{"other-model", " shared-model "},
		BaseURL: "https://example.com",
		APIKey:  "key",
	})
	if !strings.Contains(got, `model = "shared-model"`) {
		t.Fatalf("existing compatible model was not preserved: %s", got)
	}
}

func TestCodexModelProviderFromConfigParsesCommentsAndQuotedValues(t *testing.T) {
	if got := codexModelProviderFromConfig("model_provider = \"custom\" # keep this key\n[model_providers.custom]\n"); got != "custom" {
		t.Fatalf("commented provider = %q, want custom", got)
	}
	if got := codexModelProviderFromConfig("model_provider = 'custom'\n[model_providers.custom]\n"); got != "custom" {
		t.Fatalf("literal provider = %q, want custom", got)
	}
}
