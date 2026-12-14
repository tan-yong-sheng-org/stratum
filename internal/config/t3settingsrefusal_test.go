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
//
// The exit code is asserted, not just "not zero": the contract says an
// unparseable file is 8, and a crash (an AttributeError, say) also exits
// non-zero while leaving the file alone. Only the documented code proves
// the refusal branch ran.
func TestSettingsConvergeRefusesUnparseableSettings(t *testing.T) {
	original := "THIS IS NOT JSON {{{"
	after, out, code := runSettingsConvergeRaw(t, original,
		`{"defaultModelSelection":{"model":"gpt-5"}}`)

	if code != 8 {
		t.Fatalf("exit %d, want 8 for an unparseable settings.json: %s", code, out)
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
//
// The exit code is asserted, not just "not zero". A crash satisfies a
// non-zero check: dropping the shape guard leaves the script compiling
// but dying with an AttributeError, which exits 1 and still leaves the
// file alone - the test would pass while the documented code 8 never
// ran.
func TestSettingsConvergeRefusesNonObjectSettings(t *testing.T) {
	for _, content := range []string{"[1,2,3]", `"a string"`, "null", "42"} {
		after, out, code := runSettingsConvergeRaw(t, content,
			`{"defaultModelSelection":{"model":"gpt-5"}}`)

		if code != 8 {
			t.Errorf("non-object settings %q exited %d, want 8: %s", content, code, out)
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
// The fixture is a DIRECTORY, not a mode-000 file. open() on a
// directory fails with EISDIR for every uid, root included, so the
// refusal branch stays exercised on the container runners where uid 0
// is the norm - a mode-000 file is readable by root and would have to be
// skipped exactly where the branch matters most.
//
// The path is not a file, so the script must not have replaced it either:
// the directory must still be there.
func TestSettingsConvergeRefusesUnreadableSettings(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.Mkdir(settingsPath, 0o755); err != nil {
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
	out, runErr := cmd.CombinedOutput()
	code := 0
	if runErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(runErr, &exitErr) {
			t.Fatalf("script did not exit normally: %v\n%s", runErr, out)
		}
		code = exitErr.ExitCode()
	}
	if code != 7 {
		t.Fatalf("exit %d, want 7 for an unreadable settings.json: %s", code, out)
	}
	info, err := os.Stat(settingsPath)
	if err != nil {
		t.Fatalf("the settings path is gone: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("the unreadable path was replaced by a file")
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
	//
	// The stub fails the rename whose TARGET is settings.json, so it
	// fails the settings write whichever order the script writes in.
	// The ownership record is committed AFTER the settings rename, so
	// its ABSENCE proves the run failed at the settings rename and did
	// not leave a record naming a value that never landed - a record
	// written before the settings rename names a fleet value the file
	// never got, and the removal path could then never match it, so
	// the key would be kept forever.
	runner := filepath.Join(dir, "runner.py")
	stub := "import os,sys,runpy\n" +
		"_replace = os.replace\n" +
		"def boom(src, dst, *a, **kw):\n" +
		"    if str(dst).endswith('settings.json'):\n" +
		"        raise OSError(13, 'Permission denied')\n" +
		"    return _replace(src, dst, *a, **kw)\n" +
		"os.replace = boom\n" +
		"sys.argv = [sys.argv[1], sys.argv[2]]\n" +
		"runpy.run_path(sys.argv[0], run_name='__main__')\n"
	if err := os.WriteFile(runner, []byte(stub), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("python3", runner, pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		"STRATUM_COMPONENT_SETTINGS="+`{"defaultModelSelection":{"model":"gpt-5"}}`)
	out, runErr := cmd.CombinedOutput()
	if runErr == nil {
		t.Fatalf("the failed settings write was reported as success: %s", out)
	}
	// The ownership record is committed AFTER the settings rename, so
	// its ABSENCE proves the run failed at the settings rename and did
	// not leave a record naming a value that never landed.
	if _, err := os.Stat(filepath.Join(dir, ".stratum-owned-settings")); !os.IsNotExist(err) {
		t.Fatalf("the ownership record survived a failed settings write: %v\n%s", err, out)
	}
	// The settings are untouched: they still hold what they held.
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "{}" {
		t.Fatalf("the settings changed despite the failed write: %s", data)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		// The ownership record is the record's own file, not a leftover
		// temp file.
		if e.Name() != "settings.json" && e.Name() != "settings-converge.py" &&
			e.Name() != "runner.py" && e.Name() != ".stratum-owned-settings" {
			t.Errorf("a temp file was left behind: %s (output %s)", e.Name(), out)
		}
	}
}

// A record that cannot be written AFTER the settings landed must not
// leave the settings holding the fleet value with no record of who
// wrote it. The run reports that nothing was changed, so the settings
// are put back.
func TestSettingsConvergePutsTheSettingsBackWhenTheRecordCannotBeWritten(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	original := `{"defaultModelSelection":{"model":"operator-model"}}`
	if err := os.WriteFile(settingsPath, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	// The ownership record's rename fails: the settings have been
	// written by then.
	runner := filepath.Join(dir, "runner.py")
	stub := "import os,sys,runpy\n" +
		"_replace = os.replace\n" +
		"def boom(src, dst, *a, **kw):\n" +
		"    if str(dst).endswith('.stratum-owned-settings'):\n" +
		"        raise OSError(13, 'Permission denied')\n" +
		"    return _replace(src, dst, *a, **kw)\n" +
		"os.replace = boom\n" +
		"sys.argv = [sys.argv[1], sys.argv[2]]\n" +
		"runpy.run_path(sys.argv[0], run_name='__main__')\n"
	if err := os.WriteFile(runner, []byte(stub), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("python3", runner, pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		"STRATUM_COMPONENT_SETTINGS="+`{"defaultModelSelection":{"model":"gpt-5"}}`)
	out, runErr := cmd.CombinedOutput()
	if runErr == nil {
		t.Fatalf("the failed record write was reported as success: %s", out)
	}
	exitErr, ok := runErr.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 9 {
		t.Fatalf("exit %v, want 9 for a record that cannot be written: %s", runErr, out)
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != original {
		t.Fatalf("the settings were not put back: %s", data)
	}
}

// The settings that are put back must carry the mode they had. The
// restore writes a new file and renames it over the settings, so
// without an explicit chmod the mode is whatever the umask says: a
// settings file that held a credential at 0600 would come back
// readable by everyone while the run reported "nothing was changed".
func TestSettingsConvergePutsTheSettingsBackWithTheirOwnMode(t *testing.T) {
	for _, mode := range []os.FileMode{0o600, 0o640, 0o644} {
		dir := t.TempDir()
		settingsPath := filepath.Join(dir, "settings.json")
		original := `{"defaultModelSelection":{"model":"operator-model"}}`
		if err := os.WriteFile(settingsPath, []byte(original), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(settingsPath, mode); err != nil {
			t.Fatal(err)
		}

		script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
		pyPath := filepath.Join(dir, "settings-converge.py")
		if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
			t.Fatal(err)
		}
		runner := filepath.Join(dir, "runner.py")
		stub := "import os,sys,runpy\n" +
			"_replace = os.replace\n" +
			"def boom(src, dst, *a, **kw):\n" +
			"    if str(dst).endswith('.stratum-owned-settings'):\n" +
			"        raise OSError(13, 'Permission denied')\n" +
			"    return _replace(src, dst, *a, **kw)\n" +
			"os.replace = boom\n" +
			"sys.argv = [sys.argv[1], sys.argv[2]]\n" +
			"runpy.run_path(sys.argv[0], run_name='__main__')\n"
		if err := os.WriteFile(runner, []byte(stub), 0o600); err != nil {
			t.Fatal(err)
		}

		cmd := exec.Command("python3", runner, pyPath, settingsPath)
		cmd.Env = append(os.Environ(),
			"STRATUM_COMPONENT_SETTINGS="+`{"defaultModelSelection":{"model":"gpt-5"}}`)
		out, runErr := cmd.CombinedOutput()
		if runErr == nil {
			t.Fatalf("the failed record write was reported as success: %s", out)
		}
		info, err := os.Stat(settingsPath)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != mode {
			t.Fatalf("the restored settings have mode %o, want %o: %s", got, mode, out)
		}
	}
}

// A settings file that holds a credential must come back at 0600 even
// if it was wide before: the restore may not make a token readable by
// everyone.
func TestSettingsConvergePutsTheSettingsBackAt0600WhenTheyHoldACredential(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	original := `{"textGenerators":{"g":{"apiKey":"tok"}},"defaultModelSelection":{"model":"operator-model"}}`
	if err := os.WriteFile(settingsPath, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(settingsPath, 0o644); err != nil {
		t.Fatal(err)
	}

	script := readScript(t, filepath.Join("..", "..", "config", "components", "t3", "settings-converge.py"))
	pyPath := filepath.Join(dir, "settings-converge.py")
	if err := os.WriteFile(pyPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	runner := filepath.Join(dir, "runner.py")
	stub := "import os,sys,runpy\n" +
		"_replace = os.replace\n" +
		"def boom(src, dst, *a, **kw):\n" +
		"    if str(dst).endswith('.stratum-owned-settings'):\n" +
		"        raise OSError(13, 'Permission denied')\n" +
		"    return _replace(src, dst, *a, **kw)\n" +
		"os.replace = boom\n" +
		"sys.argv = [sys.argv[1], sys.argv[2]]\n" +
		"runpy.run_path(sys.argv[0], run_name='__main__')\n"
	if err := os.WriteFile(runner, []byte(stub), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("python3", runner, pyPath, settingsPath)
	cmd.Env = append(os.Environ(),
		"STRATUM_COMPONENT_SETTINGS="+`{"defaultModelSelection":{"model":"gpt-5"}}`)
	out, runErr := cmd.CombinedOutput()
	if runErr == nil {
		t.Fatalf("the failed record write was reported as success: %s", out)
	}
	info, err := os.Stat(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("the restored settings have mode %o, want 0600: %s", got, out)
	}
}
