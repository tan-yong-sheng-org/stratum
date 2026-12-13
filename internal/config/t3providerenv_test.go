package config

import (
	"encoding/json"
	"errors"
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

// fakeCLIPath stages an executable stand-in for each named CLI and
// returns a PATH that finds them.
//
// provider-env.py skips a provider whose CLI is not on PATH, so a test
// that wants to exercise the provider branch has to provide one. Without
// it the tests reach nothing on a machine that does not have the real
// CLI - which is normal: the t3 component itself treats an absent CLI
// as a skip, not a failure. A test that depends on the host having the
// CLI installed proves nothing at all, because on a machine without it
// the assertion is never reached and the test still passes.
func fakeCLIPath(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("#!/usr/bin/env bash\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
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
		// The stand-in CLIs come first, so the provider branch is
		// always taken whatever the host has installed.
		"PATH="+fakeCLIPath(t, "pi", "claude")+string(os.PathListSeparator)+os.Getenv("PATH"),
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
		// The stand-in CLIs come first, so the provider branch is
		// always taken whatever the host has installed.
		"PATH="+fakeCLIPath(t, "pi", "claude")+string(os.PathListSeparator)+os.Getenv("PATH"),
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

// runProviderEnv runs provider-env.py directly and returns its combined
// output and exit code, so a test can assert which failure it was.
func runProviderEnv(t *testing.T, settings map[string]any, providersJSON string, secrets map[string]string, mode os.FileMode) (string, int) {
	t.Helper()

	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	data, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath, data, mode); err != nil {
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
	pyPath := filepath.Join(dir, "provider-env.py")
	if err := os.WriteFile(pyPath, []byte(enableProvidersPython(t)), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		// The stand-in CLIs come first, so the provider branch is
		// always taken whatever the host has installed.
		"PATH="+fakeCLIPath(t, "pi", "claude")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"STRATUM_COMPONENT_ENABLE_PROVIDERS="+providersJSON,
		"STRATUM_SECRETS_DIR="+secretsDir,
	)
	out, runErr := cmd.CombinedOutput()
	code := 0
	if runErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(runErr, &exitErr) {
			t.Fatalf("script did not exit normally: %v\n%s", runErr, out)
		}
		code = exitErr.ExitCode()
	}
	return string(out), code
}

// A rotated secret must reach settings.json. The first write used to
// win forever, leaving a revoked credential in place.
func TestEnableProvidersRotatedSecretReachesSettings(t *testing.T) {
	providersJSON := `[{"driver": "claudeAgent", "environment": [
		{"name": "ANTHROPIC_AUTH_TOKEN", "secret": "anthropic-token"}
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
	if err := os.WriteFile(filepath.Join(secretsDir, "anthropic-token"), []byte("sk-old-value\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	pyPath := filepath.Join(dir, "provider-env.py")
	if err := os.WriteFile(pyPath, []byte(enableProvidersPython(t)), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		// The stand-in CLIs come first, so the provider branch is
		// always taken whatever the host has installed.
		"PATH="+fakeCLIPath(t, "pi", "claude")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"STRATUM_COMPONENT_ENABLE_PROVIDERS="+providersJSON,
		"STRATUM_SECRETS_DIR="+secretsDir,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("first run failed: %v\n%s", err, out)
	}
	// Rotate the secret and run again.
	if err := os.WriteFile(filepath.Join(secretsDir, "anthropic-token"), []byte("sk-rotated-value\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		// The stand-in CLIs come first, so the provider branch is
		// always taken whatever the host has installed.
		"PATH="+fakeCLIPath(t, "pi", "claude")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"STRATUM_COMPONENT_ENABLE_PROVIDERS="+providersJSON,
		"STRATUM_SECRETS_DIR="+secretsDir,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("second run failed: %v\n%s", err, out)
	}
	result, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(result, &parsed); err != nil {
		t.Fatal(err)
	}
	env := parsed["providerInstances"].(map[string]any)["claudeAgent"].(map[string]any)["environment"].([]any)
	if got := env[0].(map[string]any)["value"]; got != "sk-rotated-value" {
		t.Errorf("api token = %v, want the rotated value", got)
	}
}

// A dropped environment is cleared: the fleet no longer declares one.
func TestEnableProvidersDropsRemovedEnvironment(t *testing.T) {
	settings := map[string]any{
		"providerInstances": map[string]any{
			"claudeAgent": map[string]any{
				"driver": "claudeAgent", "enabled": true,
				"environment": []any{map[string]any{"name": "A", "value": "old"}},
			},
		},
	}
	out := runEnableProviders(t, settings, `[{"driver": "claudeAgent"}]`, nil)
	inst := out["providerInstances"].(map[string]any)["claudeAgent"].(map[string]any)
	if _, ok := inst["environment"]; ok {
		t.Errorf("the removed environment is still there: %v", inst)
	}
}

// A plain driver name says nothing about the environment, so an existing
// one is left alone. The shipped enable_providers = ["pi"] is a plain
// name, and it must not silently wipe what t3code or the operator set.
func TestEnableProvidersPlainNameKeepsExistingEnvironment(t *testing.T) {
	settings := map[string]any{
		"providerInstances": map[string]any{
			"pi": map[string]any{
				"driver": "pi", "enabled": true,
				"environment": []any{map[string]any{"name": "A", "value": "kept"}},
			},
		},
	}
	out := runEnableProviders(t, settings, `["pi"]`, nil)
	inst := out["providerInstances"].(map[string]any)["pi"].(map[string]any)
	env, ok := inst["environment"].([]any)
	if !ok {
		t.Fatalf("the plain driver name dropped the existing environment: %v", inst)
	}
	if len(env) != 1 {
		t.Fatalf("environment has %d entries, want 1", len(env))
	}
	if got := env[0].(map[string]any)["value"]; got != "kept" {
		t.Errorf("environment value = %v, want the existing one", got)
	}
}

// An empty staged secret is fatal, not an empty credential.
func TestEnableProvidersEmptySecretFails(t *testing.T) {
	out, code := runProviderEnv(t, map[string]any{},
		`[{"driver": "claudeAgent", "environment": [{"name": "A", "secret": "empty-token"}]}]`,
		map[string]string{"empty-token": ""}, 0o600)
	if code == 0 {
		t.Fatalf("an empty staged secret was accepted\n%s", out)
	}
	if !strings.Contains(out, "empty-token") {
		t.Errorf("the error does not name the secret: %s", out)
	}
}

// A malformed environment entry is reported by position only: an entry
// may carry a literal credential, which must not reach the log.
func TestEnableProvidersMalformedEntryDoesNotLeak(t *testing.T) {
	out, code := runProviderEnv(t, map[string]any{},
		`[{"driver": "claudeAgent", "environment": ["sk-LITERAL-SECRET"]}]`, nil, 0o600)
	if code == 0 {
		t.Fatalf("a malformed environment entry was accepted\n%s", out)
	}
	if strings.Contains(out, "sk-LITERAL-SECRET") {
		t.Errorf("the literal value reached the output: %s", out)
	}
	if !strings.Contains(out, "entry 0") {
		t.Errorf("the error does not name the offending position: %s", out)
	}
}

// A settings file holding a staged secret must not stay world-readable.
func TestEnableProvidersSecretForcesPrivateMode(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	secretsDir := filepath.Join(dir, "secrets")
	if err := os.MkdirAll(secretsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(secretsDir, "anthropic-token"), []byte("sk-x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	pyPath := filepath.Join(dir, "provider-env.py")
	if err := os.WriteFile(pyPath, []byte(enableProvidersPython(t)), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		`STRATUM_COMPONENT_ENABLE_PROVIDERS=[{"driver": "claudeAgent", "environment": [{"name": "A", "secret": "anthropic-token"}]}]`,
		"STRATUM_SECRETS_DIR="+secretsDir,
		// provider-env.py skips a provider whose CLI is not on PATH, so
		// without a stand-in the secret is never written and the file
		// keeps the mode it was created with. The test would then assert
		// nothing about the secret, and pass or fail depending on
		// whether the machine happens to have the real CLI.
		"PATH="+fakeCLIPath(t, "claude")+string(os.PathListSeparator)+os.Getenv("PATH"),
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("run failed: %v\n%s", err, out)
	}
	info, err := os.Stat(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("settings.json mode = %v, want 0600", info.Mode().Perm())
	}
}

// A plain driver name must not erase an existing environment.
//
// The shipped config declares enable_providers = ["pi"], and the Go
// side collapses an all-scalar list to the comma form. So every plain
// name install runs this path - and the name says nothing at all
// about the environment. Reading "no environment was declared" as
// "the environment was dropped" deleted a provider's environment that
// t3code or the operator had set, silently.
//
// Only a table without an environment key drops one.
func TestEnableProvidersPlainDriverNameKeepsTheEnvironment(t *testing.T) {
	settings := map[string]any{
		"providerInstances": map[string]any{
			"pi": map[string]any{
				"driver": "pi", "enabled": true,
				"environment": []any{map[string]any{"name": "PI_TOKEN", "value": "operator-set"}},
			},
		},
	}
	out := runEnableProviders(t, settings, `["pi"]`, nil)
	inst := out["providerInstances"].(map[string]any)["pi"].(map[string]any)
	env, ok := inst["environment"].([]any)
	if !ok {
		t.Fatalf("the plain driver name erased the provider environment: %v", inst)
	}
	if len(env) != 1 || env[0].(map[string]any)["value"] != "operator-set" {
		t.Fatalf("the provider environment was changed: %v", env)
	}
}

// The comma form is the same case: a plain name, so the environment
// stays.
func TestEnableProvidersCommaFormKeepsTheEnvironment(t *testing.T) {
	settings := map[string]any{
		"providerInstances": map[string]any{
			"claudeAgent": map[string]any{
				"driver": "claudeAgent", "enabled": true,
				"environment": []any{map[string]any{"name": "A", "value": "keep"}},
			},
		},
	}
	out := runEnableProviders(t, settings, "claudeAgent", nil)
	inst := out["providerInstances"].(map[string]any)["claudeAgent"].(map[string]any)
	env, ok := inst["environment"].([]any)
	if !ok {
		t.Fatalf("the comma form erased the provider environment: %v", inst)
	}
	if len(env) != 1 || env[0].(map[string]any)["value"] != "keep" {
		t.Fatalf("the provider environment was changed: %v", env)
	}
}
