package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runSettingsConvergeWithMode runs the script against a settings file
// created with the given mode, and returns the mode the file has after.
func runSettingsConvergeWithMode(t *testing.T, mode os.FileMode, initial string, declared string, secrets map[string]string) (os.FileMode, string) {
	t.Helper()

	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(initial), mode); err != nil {
		t.Fatal(err)
	}
	// os.WriteFile applies the process umask to the mode it creates
	// the file with, so a fixture that must be world-readable can
	// come out 0600 on a host with a hardened umask - and the mode
	// tests below then fail for a reason that has nothing to do with
	// the code under test. The mode is set explicitly after creation,
	// so the fixture is exactly the mode the test asked for.
	if err := os.Chmod(settingsPath, mode); err != nil {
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
	pyPath := stageSettingsConverge(t, dir)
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
