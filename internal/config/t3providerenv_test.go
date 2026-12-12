package config

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The t3 component's enable_providers accepts either a comma-separated
// list of driver names or a JSON array whose entries are driver names or
// tables with an environment array. The table form carries per-machine
// provider environment (issue #82): a custom endpoint, an API key staged
// as a secret, a second account's config dir.
//
// These tests run the real Python block from install.sh against a fake
// settings.json, so the contract is enforced by the script itself.

// enableProvidersPython returns the Python source of provider-env.py,
// the script install.sh calls to merge enable_providers into settings.json.
func enableProvidersPython(t *testing.T) string {
	t.Helper()
	return readScript(t, filepath.Join("..", "..", "config", "components", "t3", "provider-env.py"))
}

// runEnableProviders runs the extracted Python block against a settings
// file and a secrets dir, returning the resulting settings.json.
func runEnableProviders(t *testing.T, settings map[string]any, providersJSON string, secrets map[string]string) map[string]any {
	t.Helper()

	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	data, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath, data, 0o600); err != nil {
		t.Fatal(err)
	}

	secretsDir := filepath.Join(dir, "secrets")
	if err := os.MkdirAll(secretsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, value := range secrets {
		if err := os.WriteFile(filepath.Join(secretsDir, name), []byte(value+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// Write the Python source to a temp file and run it with the
	// environment variables provider-env.py reads.
	pyPath := filepath.Join(dir, "provider-env.py")
	if err := os.WriteFile(pyPath, []byte(enableProvidersPython(t)), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		"STRATUM_COMPONENT_ENABLE_PROVIDERS="+providersJSON,
		"STRATUM_SECRETS_DIR="+secretsDir,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("provider-env.py failed: %v\n%s", err, out)
	}

	result, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var settingsOut map[string]any
	if err := json.Unmarshal(result, &settingsOut); err != nil {
		t.Fatalf("settings.json is not valid JSON after enable_providers: %v\n%s", err, result)
	}
	return settingsOut
}

// The comma-separated form is the historical one; it must keep working.
func TestEnableProvidersCommaSeparated(t *testing.T) {
	out := runEnableProviders(t, map[string]any{}, "pi,claudeAgent", nil)
	instances := out["providerInstances"].(map[string]any)
	if instances["pi"].(map[string]any)["enabled"] != true {
		t.Errorf("pi instance not enabled: %v", instances["pi"])
	}
	if instances["claudeAgent"].(map[string]any)["enabled"] != true {
		t.Errorf("claudeAgent instance not enabled: %v", instances["claudeAgent"])
	}
}

// The JSON form carries a table with an environment array. A `value`
// entry is written as-is; a `secret` entry reads from the secrets dir
// and writes with sensitive = true.
func TestEnableProvidersJSONWithEnvironment(t *testing.T) {
	providersJSON := `[
		"pi",
		{"driver": "claudeAgent", "environment": [
			{"name": "ANTHROPIC_BASE_URL", "value": "https://gateway.example.com"},
			{"name": "ANTHROPIC_AUTH_TOKEN", "secret": "anthropic-token"}
		]}
	]`
	secrets := map[string]string{"anthropic-token": "sk-test-token-123"}
	out := runEnableProviders(t, map[string]any{}, providersJSON, secrets)

	instances := out["providerInstances"].(map[string]any)
	claude := instances["claudeAgent"].(map[string]any)
	if claude["enabled"] != true {
		t.Errorf("claudeAgent not enabled: %v", claude)
	}
	env := claude["environment"].([]any)
	if len(env) != 2 {
		t.Fatalf("environment has %d entries, want 2", len(env))
	}
	baseURL := env[0].(map[string]any)
	if baseURL["name"] != "ANTHROPIC_BASE_URL" || baseURL["value"] != "https://gateway.example.com" {
		t.Errorf("ANTHROPIC_BASE_URL entry wrong: %v", baseURL)
	}
	token := env[1].(map[string]any)
	if token["name"] != "ANTHROPIC_AUTH_TOKEN" {
		t.Errorf("token entry name wrong: %v", token)
	}
	if token["value"] != "sk-test-token-123" {
		t.Errorf("token value = %v, want sk-test-token-123", token["value"])
	}
	if token["sensitive"] != true {
		t.Errorf("token sensitive = %v, want true", token["sensitive"])
	}
}

// A secret that is not staged must fail the install, not silently drop
// the credential the operator declared.
func TestEnableProvidersMissingSecretFails(t *testing.T) {
	providersJSON := `[{"driver": "claudeAgent", "environment": [
		{"name": "ANTHROPIC_AUTH_TOKEN", "secret": "missing-token"}
	]}]`
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	secretsDir := filepath.Join(dir, "secrets")
	if err := os.MkdirAll(secretsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	pyPath := filepath.Join(dir, "provider-env.py")
	if err := os.WriteFile(pyPath, []byte(enableProvidersPython(t)), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		"STRATUM_COMPONENT_ENABLE_PROVIDERS="+providersJSON,
		"STRATUM_SECRETS_DIR="+secretsDir,
	)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("provider-env.py succeeded with a missing secret\n%s", out)
	}
	if !strings.Contains(string(out), "missing-token") {
		t.Errorf("error does not name the missing secret: %s", out)
	}
}

// An existing provider instance with enabled=false is left alone; the
// operator's explicit choice wins.
func TestEnableProvidersRespectsEnabledFalse(t *testing.T) {
	settings := map[string]any{
		"providerInstances": map[string]any{
			"pi": map[string]any{"driver": "pi", "enabled": false},
		},
	}
	out := runEnableProviders(t, settings, "pi", nil)
	instances := out["providerInstances"].(map[string]any)
	if instances["pi"].(map[string]any)["enabled"] != false {
		t.Errorf("pi enabled=false was overridden: %v", instances["pi"])
	}
}
