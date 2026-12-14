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

// TestSettingsConvergeRefusesANonTableGenerator: a generator entry that
// is not a table cannot be read for its apiKey, so it cannot be checked
// for a credential. It is refused rather than skipped: writing it into
// settings.json and reporting success breaks the contract that an
// unknown answer must not look like a success.
func TestSettingsConvergeRefusesANonTableGenerator(t *testing.T) {
	for name, declared := range map[string]string{
		"array with a string entry": `{"textGenerators": ["gpt"]}`,
		"array with a number entry": `{"textGenerators": [42]}`,
		"table with a string entry": `{"textGenerators": {"g": "notatable"}}`,
		"table with a null entry":   `{"textGenerators": {"g": null}}`,
	} {
		after, out, code := runSettingsConvergeRaw(t, `{}`, declared)
		if code == 0 {
			t.Errorf("%s was accepted (exit 0): %s", name, out)
		}
		if after != "{}" {
			t.Errorf("%s was written into settings.json: %s", name, after)
		}
		if !strings.Contains(out, "textGenerators") {
			t.Errorf("%s: the failure does not name the key: %s", name, out)
		}
	}
}
