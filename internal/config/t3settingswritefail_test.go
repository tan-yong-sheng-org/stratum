package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A settings file that cannot be written must fail with its OWN exit
// code and say so in a form an operator can act on.
//
// The failure used to escape as an uncaught OSError: the run ended with
// a Python traceback and exit 1. Exit 1 is the code for "the declared
// settings are unusable - not JSON, not a table, or a key that is not
// fleet-owned", so a caller could not tell a broken settings file from
// an unwritable settings directory, and the traceback said nothing about
// which file could not be written.
func TestSettingsConvergeFailsWithItsOwnCodeWhenTheSettingsCannotBeWritten(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	pyPath := stageSettingsConverge(t, dir)

	// The rename of the temp file onto the settings is what fails. The
	// stub fails the rename whose TARGET is settings.json, so it fails
	// the settings write whichever order the script writes in, and it
	// fails no other rename - the ownership record's own rename, if the
	// script gets that far, still works.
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
	if code := runErr.(*exec.ExitError).ExitCode(); code != 12 {
		t.Fatalf("exit code = %d, want 12 (the settings-write failure has its own code):\n%s",
			code, out)
	}
	text := string(out)
	if !strings.Contains(text, "[FAIL] cannot write "+settingsPath) {
		t.Errorf("the failure did not name the file it could not write:\n%s", text)
	}
	if strings.Contains(text, "Traceback") {
		t.Errorf("the failure escaped as a traceback instead of a reported error:\n%s", text)
	}

	// The settings are untouched and no temp file is left behind.
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "{}" {
		t.Fatalf("the settings changed despite the failed write: %s", data)
	}
	// The ownership record must NOT survive the failed write. The
	// record is committed before the settings are written, so a
	// settings write that fails has to take it back: a record naming a
	// value the settings never got makes the removal path compare the
	// current value against a digest it can never match, and keep the
	// key FOREVER.
	//
	// The record was absent before the run, so it has to be absent
	// after it. The temp-file check below used to ALLOW the record to
	// be there, so a regression that stopped rolling it back would
	// have passed this test.
	recordPath := filepath.Join(dir, ".stratum-owned-settings")
	if _, err := os.Stat(recordPath); err == nil {
		data, _ := os.ReadFile(recordPath)
		t.Errorf("the ownership record survived a failed settings write:\n%s\n(output %s)", data, out)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "settings.json" && e.Name() != "runner.py" &&
			!stagedSettingsConvergeModule(e.Name()) {
			t.Errorf("a temp file was left behind: %s (output %s)", e.Name(), out)
		}
	}
}

// The removal path writes the settings too, and it must fail the same
// way: with the settings-write code, and without a traceback.
func TestSettingsRemovalFailsWithItsOwnCodeWhenTheSettingsCannotBeWritten(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	// The settings hold the value stratum wrote, so the removal path
	// has something to take back and actually rewrites the file.
	if err := os.WriteFile(settingsPath,
		[]byte(`{"defaultModelSelection":{"model":"gpt-5"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	// The record names the value stratum wrote, so the removal path has
	// something to take back. The digest is of the value as the record
	// writes it, so the removal path recognises it as stratum's own.
	record := `{"version":2,"base_dir":"` + dir + `","owned":{"defaultModelSelection":{"written":"bdd69fb9b1e861bfd8c3965c470af66859fb06f7f69f580d2eb0d859a476bcc0","previous":null,"previous_present":false}}}`
	if err := os.WriteFile(filepath.Join(dir, ".stratum-owned-settings"), []byte(record), 0o600); err != nil {
		t.Fatal(err)
	}

	pyPath := stageSettingsConverge(t, dir)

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
	cmd.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	out, runErr := cmd.CombinedOutput()
	if runErr == nil {
		t.Fatalf("the failed removal write was reported as success: %s", out)
	}
	if code := runErr.(*exec.ExitError).ExitCode(); code != 12 {
		t.Fatalf("exit code = %d, want 12 (the settings-write failure has its own code):\n%s",
			code, out)
	}
	text := string(out)
	if !strings.Contains(text, "[FAIL] cannot write "+settingsPath) {
		t.Errorf("the failure did not name the file it could not write:\n%s", text)
	}
	if strings.Contains(text, "Traceback") {
		t.Errorf("the failure escaped as a traceback instead of a reported error:\n%s", text)
	}
}
