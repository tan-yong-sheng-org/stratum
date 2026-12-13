package plugin

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The record must not survive an apply that wrote nothing. A non-unset
// apply that finds the value already set changes no settings.json, and
// if the operator has changed the value since stratum wrote it, the
// record names a value the settings no longer hold. Keeping it is how a
// later unset comes to delete a value stratum never wrote: the operator
// changes the app back to what the stale record names, the next unset
// sees current == owned, and stratum deletes the operator's approval
// gate.
func TestPermissionModeNoOpApplyClearsAStaleSidecar(t *testing.T) {
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3", "userdata")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(t3dir, "settings.json")

	run := func(mode string) {
		cmd := exec.Command("bash", permissionModeScript(t))
		cmd.Env = []string{
			"HOME=" + home,
			"PATH=" + os.Getenv("PATH"),
			"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=" + mode,
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("permission-mode.sh failed in mode %q: %v\n%s", mode, err, out)
		}
	}

	run("approval-required")
	// The operator picks a different mode in the T3 app.
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	doc := map[string]any{}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	doc[runtimeModeKey] = "auto-accept-edits"
	data, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath, data, 0o600); err != nil {
		t.Fatal(err)
	}

	// The fleet's config now matches what the operator set, so this
	// apply writes nothing at all.
	run("auto-accept-edits")
	after := settingsJSON(t, home)
	if after[runtimeModeKey] != "auto-accept-edits" {
		t.Fatalf("the apply changed the operator's value: %v", after[runtimeModeKey])
	}
	// The record still names approval-required, but the settings hold
	// auto-accept-edits. It is stale and must be gone.
	if _, err := os.Stat(ownedFilePath(t, home)); !os.IsNotExist(err) {
		t.Fatalf("a no-op apply left the stale ownership sidecar behind: %v", err)
	}
}

// The record is dropped only AFTER the settings write commits. If the
// record went first and the write then failed, settings.json would
// still hold the value with no record of who wrote it - and a later
// unset would treat the value as the operator's own, so the gate could
// never be removed again.
//
// The write is broken at the commit step, not at the temp-file step:
// a failure while creating the temp file happens before the record is
// touched at all, so it cannot tell the two orderings apart.

// The record is dropped only AFTER the settings write commits. If the
// record went first and the write then failed, settings.json would
// still hold the value with no record of who wrote it - and a later
// unset would treat the value as the operator's own, so the gate could
// never be removed again.
//
// The write is broken at the commit step, not at the temp-file step:
// a failure while creating the temp file happens before the record is
// touched at all, so it cannot tell the two orderings apart.
func TestPermissionModeKeepsTheSidecarUntilTheWriteCommits(t *testing.T) {
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3", "userdata")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}

	run := func(mode string) {
		cmd := exec.Command("bash", permissionModeScript(t))
		cmd.Env = []string{
			"HOME=" + home,
			"PATH=" + os.Getenv("PATH"),
			"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=" + mode,
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("permission-mode.sh failed in mode %q: %v\n%s", mode, err, out)
		}
	}

	run("approval-required")

	// A python3 whose os.replace fails, so the settings write breaks
	// exactly at the commit step - after the temp file exists, after the
	// record has been touched or not.
	broken := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(broken, 0o755); err != nil {
		t.Fatal(err)
	}
	sitecustomize := filepath.Join(broken, "sitecustomize.py")
	body := "import os\n_real = os.replace\ndef _replace(src, dst, **kw):\n    raise OSError(28, 'No space left on device')\nos.replace = _replace\n"
	if err := os.WriteFile(sitecustomize, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	python := filepath.Join(broken, "python3")
	shim := "#!/bin/sh\nPYTHONPATH=\"" + broken + ":$PYTHONPATH\" exec " + pythonPath(t) + " \"$@\"\n"
	if err := os.WriteFile(python, []byte(shim), 0o755); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + broken + ":" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=unset",
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("the script reported success although the settings write failed:\n%s", out)
	}

	// The key is still there, so the record of it must still be there:
	// a later unset has to be able to recognise and remove it.
	after := settingsJSON(t, home)
	if _, ok := after[runtimeModeKey]; !ok {
		t.Fatalf("the failed write removed the key anyway: %v", after)
	}
	if _, err := os.Stat(ownedFilePath(t, home)); err != nil {
		t.Fatalf("the failed write dropped the ownership sidecar: %v", err)
	}
}

// pythonPath returns the python3 the script runs, so a test can wrap it.

// pythonPath returns the python3 the script runs, so a test can wrap it.
func pythonPath(t *testing.T) string {
	t.Helper()
	p, err := exec.LookPath("python3")
	if err != nil {
		t.Skipf("python3 is not available: %v", err)
	}
	return p
}

// A failed settings write must not leave the ownership record naming a
// value the settings no longer hold. The record is written before the
// settings write commits, so a failure between the two would leave a
// stale record - and a stale record that happens to match an operator's
// later choice lets a later unset delete a value stratum never wrote,
// dropping the fleet to upstream's full-access default with no
// approval gate.

// A failed settings write must not leave the ownership record naming a
// value the settings no longer hold. The record is written before the
// settings write commits, so a failure between the two would leave a
// stale record - and a stale record that happens to match an operator's
// later choice lets a later unset delete a value stratum never wrote,
// dropping the fleet to upstream's full-access default with no
// approval gate.
func TestPermissionModeRestoresTheSidecarWhenTheWriteFails(t *testing.T) {
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3", "userdata")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}

	run := func(mode string) {
		cmd := exec.Command("bash", permissionModeScript(t))
		cmd.Env = []string{
			"HOME=" + home,
			"PATH=" + os.Getenv("PATH"),
			"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=" + mode,
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("permission-mode.sh failed in mode %q: %v\n%s", mode, err, out)
		}
	}

	run("approval-required")

	// Break the settings write at the commit step.
	broken := brokenPythonDir(t)

	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + broken + ":" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=auto-accept-edits",
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("the script reported success although the settings write failed:\n%s", out)
	}

	// The settings still hold the value stratum wrote, so the record
	// must name that same value. A record naming the value the failed
	// write tried to set would be stale.
	after := settingsJSON(t, home)
	if after[runtimeModeKey] != "approval-required" {
		t.Fatalf("the failed write changed the settings anyway: %v", after[runtimeModeKey])
	}
	record, err := os.ReadFile(ownedFilePath(t, home))
	if err != nil {
		t.Fatalf("the failed write dropped the ownership sidecar: %v", err)
	}
	if strings.TrimSpace(string(record)) != "approval-required" {
		t.Fatalf("the record names %q, but the settings hold %q: a stale record can delete "+
			"an operator's value", strings.TrimSpace(string(record)), after[runtimeModeKey])
	}
}

// brokenPythonDir returns a directory whose python3 fails at the
// os.replace that commits the settings write.

// brokenPythonDir returns a directory whose python3 fails at the
// os.replace that commits the settings write.
func brokenPythonDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	sitecustomize := filepath.Join(dir, "sitecustomize.py")
	body := "import os\n_real = os.replace\ndef _replace(src, dst, **kw):\n" +
		"    if str(dst).endswith('settings.json'):\n" +
		"        raise OSError(28, 'No space left on device')\n" +
		"    return _real(src, dst, **kw)\nos.replace = _replace\n"
	if err := os.WriteFile(sitecustomize, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	python := filepath.Join(dir, "python3")
	shim := "#!/bin/sh\nPYTHONPATH=\"" + dir + ":$PYTHONPATH\" exec " + pythonPath(t) + " \"$@\"\n"
	if err := os.WriteFile(python, []byte(shim), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// A failed settings write must not fabricate an ownership record.
//
// The record names the value STRATUM wrote. Restoring it to whatever
// settings.json holds would be wrong when that value is one the
// OPERATOR set: the record would claim ownership of the operator's
// choice, and a later unset - which deletes the key when the record
// still names what settings.json holds - would delete the operator's
// approval gate and drop the host to upstream's full-access default
// with no gate at all.
//
// The sequence this test walks: the operator sets approval-required in
// the app (no record), the fleet configures a different mode, the
// settings write fails, and the next apply with the shipped "unset"
// default must leave the operator's value alone.

// A failed settings write must not fabricate an ownership record.
//
// The record names the value STRATUM wrote. Restoring it to whatever
// settings.json holds would be wrong when that value is one the
// OPERATOR set: the record would claim ownership of the operator's
// choice, and a later unset - which deletes the key when the record
// still names what settings.json holds - would delete the operator's
// approval gate and drop the host to upstream's full-access default
// with no gate at all.
//
// The sequence this test walks: the operator sets approval-required in
// the app (no record), the fleet configures a different mode, the
// settings write fails, and the next apply with the shipped "unset"
// default must leave the operator's value alone.
func TestPermissionModeDoesNotFabricateARecordAfterAFailedWrite(t *testing.T) {
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3", "userdata")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}

	// The operator set this; stratum never wrote it, so there is no
	// record.
	if err := os.WriteFile(filepath.Join(t3dir, "settings.json"),
		[]byte(`{"defaultRuntimeMode": "approval-required"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	broken := brokenPythonDir(t)
	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + broken + ":" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=full-access",
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("the script reported success although the settings write failed:\n%s", out)
	}

	// No record may be invented for a value stratum never wrote.
	if _, err := os.Stat(ownedFilePath(t, home)); err == nil {
		record, _ := os.ReadFile(ownedFilePath(t, home))
		t.Fatalf("the failed write fabricated an ownership record naming %q, which the "+
			"operator set: a later unset would delete their approval gate",
			strings.TrimSpace(string(record)))
	}

	// And the next apply must leave the operator's value alone.
	cmd = exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=unset",
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the unset failed: %v\n%s", err, out)
	}
	after := settingsJSON(t, home)
	if after[runtimeModeKey] != "approval-required" {
		t.Fatalf("the operator's approval gate was deleted: settings.json holds %v",
			after[runtimeModeKey])
	}
}

// A failed settings write must put the record back to what it named
// before the run, not to what settings.json holds.
//
// When the record names stratum's own value and the settings still hold
// it, the record must survive the failed write unchanged: the value is
// still stratum's. Restoring the value settings.json holds instead
// would be right only by luck - it is the same value here, but it is
// the record's own value that is being restored, and the two differ
// whenever the operator changed the setting after stratum wrote it.

// A failed settings write must put the record back to what it named
// before the run, not to what settings.json holds.
//
// When the record names stratum's own value and the settings still hold
// it, the record must survive the failed write unchanged: the value is
// still stratum's. Restoring the value settings.json holds instead
// would be right only by luck - it is the same value here, but it is
// the record's own value that is being restored, and the two differ
// whenever the operator changed the setting after stratum wrote it.
func TestPermissionModeRestoresTheRecordItOwnedAfterAFailedWrite(t *testing.T) {
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3", "userdata")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}

	// The settings hold what stratum wrote, and the record names it.
	if err := os.WriteFile(filepath.Join(t3dir, "settings.json"),
		[]byte(`{"defaultRuntimeMode": "approval-required"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ownedFilePath(t, home),
		[]byte("approval-required\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	broken := brokenPythonDir(t)
	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + broken + ":" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=full-access",
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("the script reported success although the settings write failed:\n%s", out)
	}

	record, err := os.ReadFile(ownedFilePath(t, home))
	if err != nil {
		t.Fatalf("the failed write dropped the ownership sidecar: %v", err)
	}
	if strings.TrimSpace(string(record)) != "approval-required" {
		t.Fatalf("the record names %q, not the value stratum owned (%q)",
			strings.TrimSpace(string(record)), "approval-required")
	}
}
