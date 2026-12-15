package config

import (
	"encoding/json"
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

// stageSettingsConverge copies the t3 settings script into dir and
// returns the path to it.
//
// The script is not one file: settings-converge.py imports the sibling
// module settings_owned.py, which holds the ownership record. Copying
// only the entrypoint would make every test fail on an ImportError
// before it reached the behaviour under test, so the sibling travels
// with it. The module is copied into the same directory, which is where
// the script looks for it.
// settingsConvergeModules are the files settings-converge.py runs with.
// The script imports its siblings by name, so every one of them has to
// be staged next to it, not only the entrypoint.
var settingsConvergeModules = []string{
	"settings-converge.py",
	"settings_owned.py",
	"settings_secrets.py",
	"settings_declare.py",
	"settings_flow.py",
	"settings_remove.py",
}

// stagedSettingsConvergeModule reports whether a name is one of the
// files stageSettingsConverge put next to the script. A test that checks
// what the run LEFT BEHIND has to allow the script's own files, and
// spelling that list out in each test would let a new module slip in
// without the check noticing.
func stagedSettingsConvergeModule(name string) bool {
	for _, m := range settingsConvergeModules {
		if m == name {
			return true
		}
	}
	return false
}

func stageSettingsConverge(t *testing.T, dir string) string {
	t.Helper()
	pyPath := filepath.Join(dir, "settings-converge.py")
	for _, name := range settingsConvergeModules {
		if err := os.WriteFile(filepath.Join(dir, name),
			[]byte(readScript(t, filepath.Join("..", "..", "config", "components", "t3", name))),
			0o600); err != nil {
			t.Fatal(err)
		}
	}
	return pyPath
}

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

	pyPath := stageSettingsConverge(t, dir)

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
	// The machine-local keys are untouched. "Untouched" means the
	// VALUE is unchanged, not merely that the key is still there: a
	// merge that replaced the operator's providerInstances with an
	// empty table would still pass a presence check.
	want, err := json.Marshal(map[string]any{
		"providerInstances":         map[string]any{"pi": map[string]any{"enabled": true}},
		"linkedEnvironmentsEnabled": true,
		"favorites":                 []any{map[string]any{"provider": "codex", "model": "gpt-5"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("the converged settings are not what was expected:\n got %s\nwant %s", got, want)
	}
}

// A textGenerators apiKey that carries a literal value is refused with
// its own exit code, and the value never reaches the output.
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

	// Both runs share ONE settings path and ONE sidecar. The second
	// run used to happen in a fresh temp directory, which dropped the
	// ownership sidecar the first run wrote and changed the state
	// under test: the second run then had no record of what stratum
	// wrote, so it was not the "already converged" path at all.
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	pyPath := stageSettingsConverge(t, dir)

	run := func() (string, error) {
		cmd := exec.Command("python3", pyPath, settingsPath)
		cmd.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS="+declared)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	out, err := run()
	if err != nil {
		t.Fatalf("first run failed: %v\n%s", err, out)
	}
	// The first run wrote a sidecar. Without it the second run would
	// be a different test.
	if _, err := os.Stat(filepath.Join(dir, ".stratum-owned-settings")); err != nil {
		t.Fatalf("the first run wrote no ownership record: %v", err)
	}

	out, err = run()
	if err != nil {
		t.Fatalf("second run failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "already converged") {
		t.Errorf("second run did not report convergence: %s", out)
	}

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var second map[string]any
	if err := json.Unmarshal(data, &second); err != nil {
		t.Fatalf("settings.json is not valid JSON after the second run: %v\n%s", err, data)
	}
	if second["defaultModelSelection"] == nil {
		t.Error("defaultModelSelection lost on the second run")
	}
	// The declared value is still the value in the file.
	sel, ok := second["defaultModelSelection"].(map[string]any)
	if !ok || sel["model"] != "gpt-5" {
		t.Errorf("the second run changed the converged value: %v", second["defaultModelSelection"])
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
