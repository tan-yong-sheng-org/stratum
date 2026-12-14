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

// runSettingsConvergeRaw runs settings-converge.py against a settings file
// whose CONTENT is given verbatim, so a test can stage a file that is not
// valid JSON. It returns the file's content afterwards, the script's
// combined output and its exit code.
func runSettingsConvergeRaw(t *testing.T, content string, declared string) (string, string, int) {
	t.Helper()

	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(content), 0o644); err != nil {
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
	return string(result), string(out), code
}

// A settings.json that cannot be parsed must not be overwritten. The
// machine-local keys the script promises to preserve (providerInstances,
// linkedEnvironmentsEnabled) would be destroyed by a write that replaces
// the file with the declared keys only.
func TestSettingsConvergeRefusesUnparseableSettings(t *testing.T) {
	original := "THIS IS NOT JSON {{{"
	after, out, code := runSettingsConvergeRaw(t, original,
		`{"defaultModelSelection":{"model":"gpt-5"}}`)

	if code == 0 {
		t.Fatalf("an unparseable settings.json was accepted (exit 0): %s", out)
	}
	if after != original {
		t.Fatalf("the unparseable file was rewritten:\ngot:  %q\nwant: %q", after, original)
	}
	if !strings.Contains(out, "settings.json") {
		t.Errorf("the failure does not name the file: %s", out)
	}
}

// Valid JSON that is not an object is the same hazard: json.load
// succeeds, so the script must check the shape and fail closed rather
// than treat the content as empty.
func TestSettingsConvergeRefusesNonObjectSettings(t *testing.T) {
	for _, content := range []string{"[1,2,3]", `"a string"`, "null", "42"} {
		after, out, code := runSettingsConvergeRaw(t, content,
			`{"defaultModelSelection":{"model":"gpt-5"}}`)

		if code == 0 {
			t.Errorf("non-object settings %q was accepted (exit 0): %s", content, out)
		}
		if after != content {
			t.Errorf("the non-object file %q was rewritten to %q", content, after)
		}
	}
}

// A settings.json that exists but cannot be read must not be replaced
// either: the script writes a temp file and renames it over the target,
// so a failure to read would destroy a file the script never saw.
//
// The fixture depends on the runner's uid. Root can read a file with
// mode 000, so the file IS readable there and the script converges -
// the test cannot make an unreadable file for root. The refusal path
// still exists and is exercised by the invalid-content tests, so the
// root case is skipped rather than asserted false.
func TestSettingsConvergeRefusesUnreadableSettings(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read a file with mode 000, so this fixture cannot be built")
	}
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte("{}"), 0o000); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(settingsPath, 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(settingsPath, 0o644)

	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		"STRATUM_COMPONENT_SETTINGS="+`{"defaultModelSelection":{"model":"gpt-5"}}`)
	out, runErr := cmd.CombinedOutput()
	if runErr == nil {
		t.Fatalf("an unreadable settings.json was accepted (exit 0): %s", out)
	}
	info, err := os.Stat(settingsPath)
	if err != nil {
		t.Fatalf("the settings file is gone: %v", err)
	}
	if info.Size() != 2 {
		t.Fatalf("the unreadable file was rewritten: %d bytes", info.Size())
	}
}

// A staged secret that is present but empty carries no credential.
// Deploying it would write a keyless endpoint into the fleet config and
// report success. A WHITESPACE-ONLY secret is the same case: the check
// has to be on the stripped value, not the file length.
func TestSettingsConvergeRefusesEmptyStagedSecret(t *testing.T) {
	for name, value := range map[string]string{
		"zero byte":  "",
		"whitespace": "   \n\t  \n",
		"newlines":   "\n\n",
	} {
		_, out, code := runSettingsConvergeWithSecrets(t,
			map[string]any{},
			`{"textGenerators":{"g":{"apiKey":{"secret":"tok"}}}}`,
			map[string]string{"tok": value})
		if code == 0 {
			t.Errorf("an empty staged secret (%s) was accepted (exit 0): %s", name, out)
		}
		if !strings.Contains(out, "empty") {
			t.Errorf("the failure (%s) does not say the secret is empty: %s", name, out)
		}
	}
}

// A declared empty apiKey is a keyless endpoint and stays allowed: only
// a PRESENT secret file that strips to empty is a failure.
func TestSettingsConvergeStillAllowsDeclaredEmptyAPIKey(t *testing.T) {
	out, _, err := runSettingsConverge(t,
		map[string]any{},
		`{"textGenerators":{"g":{"apiKey":""}}}`)
	if err != nil {
		t.Fatalf("a declared empty apiKey was refused: %v", err)
	}
	gen, ok := out["textGenerators"].(map[string]any)
	if !ok {
		t.Fatalf("textGenerators not written: %v", out["textGenerators"])
	}
	g, ok := gen["g"].(map[string]any)
	if !ok {
		t.Fatalf("textGenerators.g not written: %v", gen)
	}
	if g["apiKey"] != "" {
		t.Errorf("apiKey = %v, want the declared empty value", g["apiKey"])
	}
}

// Converging must not tighten the file's mode. mkstemp creates 0600, so
// a plain write would silently make every settings.json owner-only.
func TestSettingsConvergePreservesFileMode(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		"STRATUM_COMPONENT_SETTINGS="+`{"defaultModelSelection":{"model":"gpt-5"}}`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("script failed: %v\n%s", err, out)
	}

	info, err := os.Stat(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o644 {
		t.Errorf("mode = %o, want 644: the converge tightened the file", got)
	}
}

// A failed write must not leave the settings content behind in a temp
// file next to the user's settings directory.
func TestSettingsConvergeLeavesNoTempFileOnFailure(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	// The rename is what fails: the target is made un-renameable-over by
	// replacing os.replace with a failing stub. The temp file has been
	// created and holds the settings content at that point, so a script
	// without the cleanup leaves it beside the user's settings file.
	runner := filepath.Join(dir, "runner.py")
	stub := "import os,sys,runpy\n" +
		"def boom(*a): raise OSError(13, 'Permission denied')\n" +
		"os.replace = boom\n" +
		"sys.argv = [sys.argv[1], sys.argv[2]]\n" +
		"runpy.run_path(sys.argv[0], run_name='__main__')\n"
	if err := os.WriteFile(runner, []byte(stub), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("python3", runner, pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		"STRATUM_COMPONENT_SETTINGS="+`{"defaultModelSelection":{"model":"gpt-5"}}`)
	out, _ := cmd.CombinedOutput()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "settings.json" && e.Name() != "settings-converge.py" &&
			e.Name() != "runner.py" {
			t.Errorf("a temp file was left behind: %s (output %s)", e.Name(), out)
		}
	}
}

// TestSettingsConvergeWritesADeclaredNull: a declared null is a value the
// operator asked for, so it must be written. The comparison used
// `settings.get(k) != v`, and get() returns None for a MISSING key, so a
// declared null compared equal to absent: the key was never written and
// the run reported "already converged".
func TestSettingsConvergeWritesADeclaredNull(t *testing.T) {
	parsed, output, err := runSettingsConverge(t,
		map[string]any{},
		`{"favorites": null}`)
	if err != nil {
		t.Fatalf("settings-converge.py failed: %v\n%s", err, output)
	}
	v, ok := parsed["favorites"]
	if !ok {
		t.Fatalf("the declared null was not written: %s", output)
	}
	if v != nil {
		t.Fatalf("favorites = %v, want null", v)
	}
}

// TestSettingsConvergeKeepsANullThatIsAlreadyThere: a declared null that
// the file already holds is converged, not rewritten. The fix must not
// turn every null into a change.
func TestSettingsConvergeKeepsANullThatIsAlreadyThere(t *testing.T) {
	parsed, output, err := runSettingsConverge(t,
		map[string]any{"favorites": nil},
		`{"favorites": null}`)
	if err != nil {
		t.Fatalf("settings-converge.py failed: %v\n%s", err, output)
	}
	if !strings.Contains(output, "already converged") {
		t.Fatalf("a null that was already there was treated as a change: %s", output)
	}
	if _, ok := parsed["favorites"]; !ok {
		t.Fatalf("the null was dropped: %s", output)
	}
}

// runSettingsConvergeWithMode runs the script against a settings file
// created with the given mode, and returns the mode the file has after.
func runSettingsConvergeWithMode(t *testing.T, mode os.FileMode, initial string, declared string, secrets map[string]string) (os.FileMode, string) {
	t.Helper()

	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(initial), mode); err != nil {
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
	if runErr != nil {
		t.Fatalf("the script failed: %v\n%s", runErr, out)
	}
	info, err := os.Stat(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm(), string(out)
}

// TestSettingsConvergeTightensTheModeWhenItWritesASecret: a file that
// holds a resolved credential must not stay world-readable, whatever mode
// it had. This is the rule provider-env.py already applies to a staged
// secret.
func TestSettingsConvergeTightensTheModeWhenItWritesASecret(t *testing.T) {
	mode, out := runSettingsConvergeWithMode(t, 0o644, "{}",
		`{"textGenerators":{"g":{"apiKey":{"secret":"tok"}}}}`,
		map[string]string{"tok": "sekret"})
	if mode != 0o600 {
		t.Fatalf("mode = %o, want 600: the file holds a resolved secret\n%s", mode, out)
	}
}

// TestSettingsConvergeKeepsTheModeWhenThereIsNoSecret: a file with no
// credential in it keeps the operator's mode. The secret rule must not
// tighten every settings.json.
func TestSettingsConvergeKeepsTheModeWhenThereIsNoSecret(t *testing.T) {
	mode, out := runSettingsConvergeWithMode(t, 0o644, "{}",
		`{"favorites":[{"provider":"codex"}]}`, nil)
	if mode != 0o644 {
		t.Fatalf("mode = %o, want 644: there is no secret in this file\n%s", mode, out)
	}
}

// TestSettingsConvergeTightensTheModeForAnExistingSecret: a file that
// already holds a token must not become world-readable again just because
// this run had nothing new to write. The rule is about the CONTENT, not
// about what this run resolved.
func TestSettingsConvergeTightensTheModeForAnExistingSecret(t *testing.T) {
	mode, out := runSettingsConvergeWithMode(t, 0o644,
		`{"textGenerators":{"g":{"apiKey":"old-token"}}}`,
		`{"favorites":[{"provider":"codex"}]}`, nil)
	if mode != 0o600 {
		t.Fatalf("mode = %o, want 600: the file still holds a token\n%s", mode, out)
	}
}

// TestSettingsConvergeKeepsTheModeForADeclaredEmptyKey: a declared empty
// apiKey is a keyless endpoint, not a credential, so the mode is left
// alone.
func TestSettingsConvergeKeepsTheModeForADeclaredEmptyKey(t *testing.T) {
	mode, out := runSettingsConvergeWithMode(t, 0o644, "{}",
		`{"textGenerators":{"g":{"apiKey":""}}}`, nil)
	if mode != 0o644 {
		t.Fatalf("mode = %o, want 644: a declared empty apiKey is a keyless endpoint\n%s", mode, out)
	}
}

// runSettingsConvergeOwned runs settings-converge.py against a settings
// file in a directory the test owns, and returns the settings, the
// output and the sidecar the script wrote.
func runSettingsConvergeOwned(t *testing.T, initial string, env []string) (map[string]any, map[string]any, string) {
	t.Helper()

	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3", pyPath, settingsPath)
	cmd.Env = append(os.Environ(), env...)
	out, runErr := cmd.CombinedOutput()
	if runErr != nil {
		t.Fatalf("settings-converge.py failed: %v\n%s", runErr, out)
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("settings.json is not valid JSON: %v\n%s", err, data)
	}
	record := map[string]any{}
	ownedData, err := os.ReadFile(filepath.Join(dir, ".stratum-owned-settings"))
	if err == nil {
		if err := json.Unmarshal(ownedData, &record); err != nil {
			t.Fatalf("the ownership record is not valid JSON: %v\n%s", err, ownedData)
		}
	}
	return parsed, record, string(out)
}

// TestSettingsConvergeRecordsWhatItWrote: converging overwrites the
// operator's value for a fleet-owned key. Without a record of what
// stratum wrote, nothing can tell that value from one the operator set,
// and a later removal cannot know what is safe to take back.
func TestSettingsConvergeRecordsWhatItWrote(t *testing.T) {
	_, record, output := runSettingsConvergeOwned(t,
		`{"favorites":["operator-fav"]}`,
		[]string{`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`})
	if len(record) == 0 {
		t.Fatalf("nothing was recorded: %s", output)
	}
	entry, ok := record["favorites"].(map[string]any)
	if !ok {
		t.Fatalf("favorites was not recorded: %v", record)
	}
	if entry["written"] == nil {
		t.Fatalf("the value stratum wrote was not recorded: %v", entry)
	}
	// The operator's value before stratum's first write is what a later
	// removal has to put back.
	previous, ok := entry["previous"].([]any)
	if !ok || len(previous) != 1 || previous[0] != "operator-fav" {
		t.Fatalf("the operator's value was not recorded: %v", entry)
	}
}

// TestSettingsConvergeKeepsTheOriginalOperatorValue: a SECOND converge
// must not overwrite the record of the operator's original value with
// the fleet value stratum itself wrote. The record names the value the
// operator had, so that a removal can give it back.
func TestSettingsConvergeKeepsTheOriginalOperatorValue(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{"favorites":["operator-fav"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, declared := range []string{
		`{"favorites":["fleet-fav-1"]}`,
		`{"favorites":["fleet-fav-2"]}`,
	} {
		cmd := exec.Command("python3", pyPath, settingsPath)
		cmd.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS="+declared)
		out, runErr := cmd.CombinedOutput()
		if runErr != nil {
			t.Fatalf("settings-converge.py failed: %v\n%s", runErr, out)
		}
	}
	recordData, err := os.ReadFile(filepath.Join(dir, ".stratum-owned-settings"))
	if err != nil {
		t.Fatalf("the ownership record is missing: %v", err)
	}
	var record map[string]any
	if err := json.Unmarshal(recordData, &record); err != nil {
		t.Fatal(err)
	}
	entry, ok := record["favorites"].(map[string]any)
	if !ok {
		t.Fatalf("favorites was not recorded: %v", record)
	}
	previous, ok := entry["previous"].([]any)
	if !ok || len(previous) != 1 || previous[0] != "operator-fav" {
		t.Fatalf("the record was overwritten by a later converge: %v", entry)
	}
}

// TestSettingsConvergeUnsetGivesTheOperatorValueBack: the removal path
// takes back what stratum wrote and puts the operator's own value back.
func TestSettingsConvergeUnsetGivesTheOperatorValueBack(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{"favorites":["operator-fav"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	converge := exec.Command("python3", pyPath, settingsPath)
	converge.Env = append(os.Environ(), `STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if out, err := converge.CombinedOutput(); err != nil {
		t.Fatalf("the converge failed: %v\n%s", err, out)
	}
	unset := exec.Command("python3", pyPath, settingsPath)
	unset.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	out, err := unset.CombinedOutput()
	if err != nil {
		t.Fatalf("the removal failed: %v\n%s", err, out)
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	fav, ok := parsed["favorites"].([]any)
	if !ok || len(fav) != 1 || fav[0] != "operator-fav" {
		t.Fatalf("the operator's value was not given back: %v\n%s", parsed, data)
	}
	// The record is gone with the value it named.
	if _, err := os.Stat(filepath.Join(dir, ".stratum-owned-settings")); !os.IsNotExist(err) {
		t.Fatalf("the ownership record survived the removal: %v", err)
	}
}

// TestSettingsConvergeUnsetLeavesTheOperatorsOwnValue: a value the
// operator changed after stratum wrote it is NOT stratum's to take back.
func TestSettingsConvergeUnsetLeavesTheOperatorsOwnValue(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	converge := exec.Command("python3", pyPath, settingsPath)
	converge.Env = append(os.Environ(), `STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`)
	if out, err := converge.CombinedOutput(); err != nil {
		t.Fatalf("the converge failed: %v\n%s", err, out)
	}
	// The operator edits the value.
	if err := os.WriteFile(settingsPath, []byte(`{"favorites":["operator-edited"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	unset := exec.Command("python3", pyPath, settingsPath)
	unset.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	out, err := unset.CombinedOutput()
	if err != nil {
		t.Fatalf("the removal failed: %v\n%s", err, out)
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	fav, ok := parsed["favorites"].([]any)
	if !ok || len(fav) != 1 || fav[0] != "operator-edited" {
		t.Fatalf("the operator's own value was taken back: %v\n%s", parsed, data)
	}
	// The record is kept, so a later removal can still try.
	if _, err := os.Stat(filepath.Join(dir, ".stratum-owned-settings")); err != nil {
		t.Fatalf("the ownership record was dropped: %v", err)
	}
}

// TestSettingsConvergeUnsetRemovesNothingWithoutARecord: with no record
// there is nothing of stratum's in the file, so nothing is removed.
func TestSettingsConvergeUnsetRemovesNothingWithoutARecord(t *testing.T) {
	parsed, _, output := runSettingsConvergeOwned(t,
		`{"favorites":["someone-elses"]}`,
		[]string{"STRATUM_COMPONENT_SETTINGS_UNSET=1"})
	fav, ok := parsed["favorites"].([]any)
	if !ok || len(fav) != 1 || fav[0] != "someone-elses" {
		t.Fatalf("a value with no record was removed: %v\n%s", parsed, output)
	}
}

// TestSettingsConvergeUnsetKeepsTheRecordForTheKeyItLeft: when the
// removal takes one key back and leaves another (the operator changed
// it), the record must keep the key that was left. Losing it means a
// later removal no longer knows that the value is the operator's, and
// the next install overwrites it as if stratum still owned it.
func TestSettingsConvergeUnsetKeepsTheRecordForTheKeyItLeft(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	converge := exec.Command("python3", pyPath, settingsPath)
	converge.Env = append(os.Environ(),
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"],"defaultModelSelection":{"model":"gpt-5"}}`)
	if out, err := converge.CombinedOutput(); err != nil {
		t.Fatalf("the converge failed: %v\n%s", err, out)
	}
	// The operator edits one of the two keys.
	if err := os.WriteFile(settingsPath,
		[]byte(`{"favorites":["operator-edited"],"defaultModelSelection":{"model":"gpt-5"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	unset := exec.Command("python3", pyPath, settingsPath)
	unset.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	out, err := unset.CombinedOutput()
	if err != nil {
		t.Fatalf("the removal failed: %v\n%s", err, out)
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	// The key stratum's value still held was taken back.
	if _, ok := parsed["defaultModelSelection"]; ok {
		t.Fatalf("the key stratum set was not removed: %v", parsed)
	}
	// The key the operator owns survived.
	fav, ok := parsed["favorites"].([]any)
	if !ok || len(fav) != 1 || fav[0] != "operator-edited" {
		t.Fatalf("the operator's own value was taken back: %v", parsed)
	}
	// The record still names the key that was left.
	recordData, err := os.ReadFile(filepath.Join(dir, ".stratum-owned-settings"))
	if err != nil {
		t.Fatalf("the ownership record was dropped: %v", err)
	}
	var record map[string]any
	if err := json.Unmarshal(recordData, &record); err != nil {
		t.Fatal(err)
	}
	if _, ok := record["favorites"]; !ok {
		t.Fatalf("the record lost the key that was left: %v", record)
	}
	if _, ok := record["defaultModelSelection"]; ok {
		t.Fatalf("the record kept the key that was removed: %v", record)
	}
}
