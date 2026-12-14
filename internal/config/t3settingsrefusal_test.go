package config

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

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
