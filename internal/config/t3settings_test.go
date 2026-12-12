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

// The t3 component's fleet settings (issue #92) are merged into
// settings.json by settings-converge.py. The script accepts only the
// allowlist of fleet-owned keys, leaves every other key as the user set
// it, and writes atomically.
//
// These tests run the real script, so the contract is enforced by the
// script itself.

// runSettingsConverge runs settings-converge.py against a settings file
// with the given STRATUM_COMPONENT_SETTINGS value. It returns the
// resulting settings.json and the script's combined output.
func runSettingsConverge(t *testing.T, settings map[string]any, declared string) (map[string]any, string, error) {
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

	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS="+declared)
	out, runErr := cmd.CombinedOutput()

	// The file is read even when the script failed: a rejected run must
	// leave the file it was pointed at untouched, and the test has to be
	// able to see that.
	result, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var out2 map[string]any
	if err := json.Unmarshal(result, &out2); err != nil {
		t.Fatalf("settings.json is not valid JSON after convergence: %v\n%s", err, result)
	}
	return out2, string(out), runErr
}

// A declared key is written; a key the operator did not declare keeps
// the value the user set locally.
func TestSettingsConvergeWritesOwnedKeysOnly(t *testing.T) {
	out, _, err := runSettingsConverge(t,
		map[string]any{
			"providerInstances":         map[string]any{"pi": map[string]any{"enabled": true}},
			"linkedEnvironmentsEnabled": true,
		},
		`{"favorites":[{"provider":"codex","model":"gpt-5"}]}`)
	if err != nil {
		t.Fatalf("settings-converge.py failed: %v", err)
	}
	fav, ok := out["favorites"].([]any)
	if !ok || len(fav) != 1 {
		t.Fatalf("favorites not written: %v", out["favorites"])
	}
	// The machine-local keys are untouched.
	if _, ok := out["providerInstances"]; !ok {
		t.Error("providerInstances was removed")
	}
	if out["linkedEnvironmentsEnabled"] != true {
		t.Error("linkedEnvironmentsEnabled was changed")
	}
}

// runSettingsConvergeWithSecrets is runSettingsConverge with a staged
// secrets directory and the script's exit code returned, so a test can
// assert which failure it was (the exit code is the contract).
func runSettingsConvergeWithSecrets(t *testing.T, settings map[string]any, declared string, secrets map[string]string) (map[string]any, string, int) {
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
		if err := os.WriteFile(filepath.Join(secretsDir, name), []byte(value), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		"STRATUM_COMPONENT_SETTINGS="+declared,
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

	result, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(result, &parsed); err != nil {
		t.Fatalf("settings.json is not valid JSON after convergence: %v\n%s", err, result)
	}
	return parsed, string(out), code
}

// A textGenerators apiKey that carries a literal value is refused with
// its own exit code, and the value never reaches the output.
func TestSettingsConvergeRefusesLiteralAPIKey(t *testing.T) {
	declared := `{"textGenerators":[{"kind":"openai","baseUrl":"https://api.example","apiKey":"sk-LITERAL-SECRET"}]}`
	out, output, code := runSettingsConvergeWithSecrets(t, map[string]any{}, declared, nil)
	if code != 3 {
		t.Errorf("exit code = %d, want 3 (literal apiKey refused)\n%s", code, output)
	}
	if !strings.Contains(output, "textGenerators") {
		t.Errorf("failure does not name the offending key: %s", output)
	}
	if strings.Contains(output, "sk-LITERAL-SECRET") {
		t.Errorf("the secret value reached the output: %s", output)
	}
	if _, ok := out["textGenerators"]; ok {
		t.Error("the refused run wrote textGenerators")
	}
}

// An apiKey that is not a usable secret reference is a different
// failure, with its own exit code.
func TestSettingsConvergeRefusesMalformedSecretRef(t *testing.T) {
	declared := `{"textGenerators":[{"kind":"openai","baseUrl":"https://api.example","apiKey":{"token":"NAME"}}]}`
	_, output, code := runSettingsConvergeWithSecrets(t, map[string]any{}, declared, nil)
	if code != 4 {
		t.Errorf("exit code = %d, want 4 (malformed secret reference)\n%s", code, output)
	}
	if !strings.Contains(output, "secret") {
		t.Errorf("failure does not name the problem: %s", output)
	}
}

// A secret reference to a secret that was not staged is fatal, and the
// message names the missing secret - never its value.
func TestSettingsConvergeRefusesMissingStagedSecret(t *testing.T) {
	declared := `{"textGenerators":[{"kind":"openai","baseUrl":"https://api.example","apiKey":{"secret":"ABSENT"}}]}`
	_, output, code := runSettingsConvergeWithSecrets(t, map[string]any{}, declared, map[string]string{"OTHER": "x"})
	if code != 5 {
		t.Errorf("exit code = %d, want 5 (secret not staged)\n%s", code, output)
	}
	if !strings.Contains(output, "ABSENT") {
		t.Errorf("failure does not name the missing secret: %s", output)
	}
}

// A staged secret is written into the settings file, and its value
// never appears in the output.
func TestSettingsConvergeResolvesStagedSecret(t *testing.T) {
	declared := `{"textGenerators":[{"kind":"openai","baseUrl":"https://api.example","apiKey":{"secret":"OAI"}}]}`
	out, output, code := runSettingsConvergeWithSecrets(t, map[string]any{}, declared, map[string]string{"OAI": "sk-STAGED-VALUE\n"})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\n%s", code, output)
	}
	if strings.Contains(output, "sk-STAGED-VALUE") {
		t.Errorf("the secret value reached the output: %s", output)
	}
	gens, ok := out["textGenerators"].([]any)
	if !ok || len(gens) != 1 {
		t.Fatalf("textGenerators was not written: %#v", out["textGenerators"])
	}
	gen, ok := gens[0].(map[string]any)
	if !ok {
		t.Fatalf("textGenerators entry is not a table: %#v", gens[0])
	}
	if gen["apiKey"] != "sk-STAGED-VALUE" {
		t.Errorf("apiKey = %#v, want the staged secret value", gen["apiKey"])
	}
}

// An absent or empty apiKey is a keyless endpoint: allowed.
func TestSettingsConvergeAllowsKeylessGenerator(t *testing.T) {
	for _, declared := range []string{
		`{"textGenerators":[{"kind":"ollama","baseUrl":"http://127.0.0.1:11434"}]}`,
		`{"textGenerators":[{"kind":"ollama","baseUrl":"http://127.0.0.1:11434","apiKey":""}]}`,
	} {
		out, output, code := runSettingsConvergeWithSecrets(t, map[string]any{}, declared, nil)
		if code != 0 {
			t.Errorf("exit code = %d, want 0 for a keyless endpoint\n%s", code, output)
		}
		if _, ok := out["textGenerators"]; !ok {
			t.Errorf("textGenerators was not written: %s", output)
		}
	}
}

// A key outside the allowlist is refused, and the file is left as it
// was. The operator cannot clobber machine-local state through this
// path.
func TestSettingsConvergeRejectsNonOwnedKey(t *testing.T) {
	original := map[string]any{"providerInstances": map[string]any{"pi": map[string]any{"enabled": true}}}
	out, output, err := runSettingsConverge(t, original, `{"providerInstances":{}}`)
	if err == nil {
		t.Fatal("settings-converge.py accepted a key it does not own")
	}
	if !strings.Contains(output, "not fleet-owned") {
		t.Errorf("failure does not name the problem: %s", output)
	}
	// The file the script was pointed at is left as it was: the script
	// exits before it writes. Compare the whole value, not just the
	// key's presence - a regression that wrote {} before failing would
	// leave the key present but the machine-local state clobbered.
	got, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	want, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("the rejected run changed the file:\n got %s\nwant %s", got, want)
	}
}

// Running it twice with the same declaration changes nothing the second
// time: convergence is idempotent.
func TestSettingsConvergeIsIdempotent(t *testing.T) {
	declared := `{"defaultModelSelection":{"provider":"codex","model":"gpt-5"}}`
	first, _, err := runSettingsConverge(t, map[string]any{}, declared)
	if err != nil {
		t.Fatalf("first run failed: %v", err)
	}
	second, out, err := runSettingsConverge(t, first, declared)
	if err != nil {
		t.Fatalf("second run failed: %v", err)
	}
	if !strings.Contains(out, "already converged") {
		t.Errorf("second run did not report convergence: %s", out)
	}
	if second["defaultModelSelection"] == nil {
		t.Error("defaultModelSelection lost on the second run")
	}
}

// An empty declaration is a no-op: the component may declare no
// settings at all.
func TestSettingsConvergeWithoutDeclarationIsNoop(t *testing.T) {
	out, _, err := runSettingsConverge(t, map[string]any{"favorites": []any{}}, "")
	if err != nil {
		t.Fatalf("settings-converge.py failed on an empty declaration: %v", err)
	}
	if _, ok := out["favorites"]; !ok {
		t.Error("an empty declaration changed the file")
	}
}
