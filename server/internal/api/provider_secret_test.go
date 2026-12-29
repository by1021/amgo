package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"amgo/server/internal/testutil"
)

func TestProviderSecretEncryptsAndMigratesLegacyPlaintext(t *testing.T) {
	root := t.TempDir()
	testutil.IsolateUserDirs(t, root)
	path, err := agentAPIProvidersPath()
	if err != nil {
		t.Fatal(err)
	}
	const secret = "test-fake-key-provider-123"
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`[{"id":"p","name":"fixture","apiKey":"`+secret+`"}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	providers, err := readAgentAPIProviders()
	if err != nil {
		t.Fatal(err)
	}
	if len(providers) != 1 || providers[0].APIKey != secret {
		t.Fatalf("legacy key lost: %#v %v", providers, err)
	}
	stored, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(stored), secret) || !strings.Contains(string(stored), "apiKeyEncrypted") {
		t.Fatalf("legacy file not encrypted: %s", stored)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("provider file mode %o", info.Mode().Perm())
	}
	keyPath, err := agentAPIProvidersPath()
	if err != nil {
		t.Fatal(err)
	}
	keyPath = strings.TrimSuffix(keyPath, "api-providers.json") + "api-providers.key"
	keyInfo, err := os.Stat(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	if keyInfo.Mode().Perm() != 0o600 {
		t.Fatalf("secret key mode %o", keyInfo.Mode().Perm())
	}
	reread, err := readAgentAPIProviders()
	if err != nil || reread[0].APIKey != secret {
		t.Fatalf("decrypt after migration: %#v %v", reread, err)
	}
}

func TestProviderSecretEnvelopeAuthenticatesProviderID(t *testing.T) {
	testutil.IsolateUserDirs(t, t.TempDir())
	env, err := encryptProviderAPIKey("one", "test-fake-key-provider-456")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decryptProviderAPIKey("two", env); err == nil {
		t.Fatal("provider ID mismatch must fail authentication")
	}
	got, err := decryptProviderAPIKey("one", env)
	if err != nil || got != "test-fake-key-provider-456" {
		t.Fatalf("decrypt: %q %v", got, err)
	}
}

func TestDecryptMissingProviderSecretKeyFailsWithoutCreatingReplacement(t *testing.T) {
	testutil.IsolateUserDirs(t, t.TempDir())
	envelope, err := encryptProviderAPIKey("one", "test-fake-key-provider-missing")
	if err != nil {
		t.Fatal(err)
	}
	path, err := agentAPIProvidersPath()
	if err != nil {
		t.Fatal(err)
	}
	keyPath := strings.TrimSuffix(path, "api-providers.json") + "api-providers.key"
	if err := os.Remove(keyPath); err != nil {
		t.Fatal(err)
	}
	if _, err := decryptProviderAPIKey("one", envelope); err == nil {
		t.Fatal("decrypt without persisted key should fail")
	}
	if _, err := os.Stat(keyPath); !os.IsNotExist(err) {
		t.Fatalf("decrypt created replacement key: stat error = %v", err)
	}
}

func TestUpdateAgentAPIProviderKeepsSecretWhenKeyBlank(t *testing.T) {
	testutil.IsolateUserDirs(t, t.TempDir())
	const secret = "test-fake-key-provider-update"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+secret {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"message":"bad key"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"model-current"}]}`))
	}))
	defer upstream.Close()
	if err := writeAgentAPIProviders([]agentAPIProvider{{ID: "api-edit", Name: "Original", BaseURL: upstream.URL + "/v1", APIKey: secret, Protocols: []string{apiProviderProtocolOpenAICompatible}, Models: []string{"old"}}}); err != nil {
		t.Fatal(err)
	}
	updated, err := updateAgentAPIProvider(context.Background(), "api-edit", agentAPIProviderCreateRequest{Name: "Renamed", BaseURL: upstream.URL + "/v1"})
	if err != nil {
		t.Fatal(err)
	}
	if updated.APIKey != secret || updated.Name != "Renamed" || len(updated.Models) != 1 || updated.Models[0] != "model-current" {
		t.Fatalf("unexpected updated provider: %#v", updated)
	}
	providers, err := readAgentAPIProviders()
	if err != nil || len(providers) != 1 || providers[0].APIKey != secret {
		t.Fatalf("persisted provider lost key: %#v %v", providers, err)
	}
}

func TestUpdateAgentAPIProviderRequiresNewKeyWhenEndpointChanges(t *testing.T) {
	testutil.IsolateUserDirs(t, t.TempDir())
	const secret = "test-fake-key-provider-endpoint"
	if err := writeAgentAPIProviders([]agentAPIProvider{{ID: "api-edit", Name: "Original", BaseURL: "https://old.example/v1", APIKey: secret}}); err != nil {
		t.Fatal(err)
	}
	_, err := updateAgentAPIProvider(context.Background(), "api-edit", agentAPIProviderCreateRequest{Name: "Renamed", BaseURL: "https://new.example/v1"})
	if err == nil || !strings.Contains(err.Error(), "api key required when changing provider endpoint") {
		t.Fatalf("endpoint change without new key error = %v", err)
	}
	providers, err := readAgentAPIProviders()
	if err != nil || len(providers) != 1 || providers[0].BaseURL != "https://old.example/v1" || providers[0].APIKey != secret {
		t.Fatalf("failed edit changed stored provider: %#v %v", providers, err)
	}
}
