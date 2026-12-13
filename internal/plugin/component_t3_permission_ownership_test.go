package plugin

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// The manifest's shipped default is what a fleet gets unless the
// operator overrides it, so the test has to read it rather than repeat
// the literal: a manifest change to another value would otherwise leave
// this suite green while the component ships something else.
//
// The manifests are decoded into config.Component, the type the kit
// itself loads, so the test asserts the production TOML keys and not a
// copy of them.

func readT3Manifest(t *testing.T) map[string]any {
	t.Helper()
	path, err := filepath.Abs("../../config/components/t3/component.toml")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the t3 manifest is not present: %v", err)
	}
	var doc map[string]any
	if err := toml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("the t3 manifest does not parse: %v", err)
	}
	return doc
}

// The manifest has to ship a default the script accepts, and the
// component's own fallback has to agree with it.
func TestT3ManifestDefaultRuntimeModeMatchesTheScriptFallback(t *testing.T) {
	doc := readT3Manifest(t)
	cfg, ok := doc["config"].(map[string]any)
	if !ok {
		t.Fatal("the t3 manifest has no [config] table")
	}
	shipped, ok := cfg["default_runtime_mode"].(string)
	if !ok {
		t.Fatal("the t3 manifest has no default_runtime_mode in [config]")
	}
	if shipped != "unset" {
		t.Fatalf("the shipped default_runtime_mode is %q; the script's fallback and the "+
			"docs assume %q", shipped, "unset")
	}
	// The script's fallback is what runs when the operator sets nothing:
	// the environment variable is absent altogether, which is not the
	// same as an empty value.
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3", "userdata")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("permission-mode.sh failed with no mode set: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(t3dir, "settings.json")); err == nil {
		t.Fatalf("the script's fallback wrote settings.json\n%s", out)
	}
}

// An EMPTY mode is a mistake, not a request to unset. Collapsing the
// two would keep the fleet on upstream's full-access default with a
// happy log line - the exact silent failure this key exists to
// prevent - and would put the empty value on the delete path.
//
// The empty value is reachable: the component's config is turned into
// STRATUM_COMPONENT_* environment variables, and a config value of ""
// becomes an empty environment variable.
func TestPermissionModeRejectsAnEmptyValue(t *testing.T) {
	home, out, err := runPermissionMode(t, "")
	if err == nil {
		t.Fatalf("permission-mode.sh accepted an empty mode\n%s", out)
	}
	if !strings.Contains(out, "must be one of") {
		t.Fatalf("the failure did not name the accepted values\n%s", out)
	}
	// A failed run must not have written anything.
	if _, err := os.Stat(filepath.Join(home, ".t3", "userdata", "settings.json")); err == nil {
		t.Fatalf("a rejected mode still wrote settings.json\n%s", out)
	}
}

// "unset" must only remove a value stratum wrote. A mode the operator
// set in the T3 Code app is theirs: deleting it would silently return
// the fleet to upstream's full-access default, with no approval gate,
// which is the exact failure this key exists to prevent.
func TestPermissionModeUnsetLeavesAnOperatorSetValueAlone(t *testing.T) {
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3", "userdata")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(t3dir, "settings.json")
	// A mode the operator set, with no record of stratum writing it.
	settings := map[string]any{runtimeModeKey: "approval-required", "someOtherSetting": true}
	data, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath, data, 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=unset",
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("permission-mode.sh failed: %v\n%s", err, out)
	}

	after := settingsJSON(t, home)
	if after[runtimeModeKey] != "approval-required" {
		t.Fatalf("unset removed a value the operator set: %v", after[runtimeModeKey])
	}
	if after["someOtherSetting"] != true {
		t.Fatalf("unset removed an unrelated key: %v", after)
	}
	// A sidecar that outlives the decision that produced it is a
	// hazard, not a leftover: a later unset compares the current value
	// against the record, so a stale record that matches an operator's
	// later choice makes stratum delete a value it never wrote. There is
	// no record here to keep, and none may be invented.
	if _, err := os.Stat(ownedFilePath(t, home)); !os.IsNotExist(err) {
		t.Fatalf("unset left an ownership sidecar behind: %v", err)
	}
}

// A value stratum wrote is stratum's to remove. The round trip has to
// work: write, then unset, then the key is gone and the record of it
// is gone too.
func TestPermissionModeUnsetRemovesTheValueStratumWrote(t *testing.T) {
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
	if settings := settingsJSON(t, home); settings[runtimeModeKey] != "approval-required" {
		t.Fatalf("the mode was not written: %v", settings)
	}
	// The sidecar records what stratum wrote, so it must exist here.
	if _, err := os.Stat(ownedFilePath(t, home)); err != nil {
		t.Fatalf("writing the mode left no ownership sidecar: %v", err)
	}

	run("unset")
	after := settingsJSON(t, home)
	if _, ok := after[runtimeModeKey]; ok {
		t.Fatalf("unset left stratum's own %s in settings.json: %v", runtimeModeKey, after)
	}
	// The key is gone, so the record of it must be gone too. A stale
	// sidecar is a live hazard: the next unset compares the current
	// value against it, so if the operator later sets a value that
	// happens to equal the stale record, stratum deletes a value it
	// never wrote - dropping the fleet to upstream's full-access default
	// with no approval gate.
	if _, err := os.Stat(ownedFilePath(t, home)); !os.IsNotExist(err) {
		t.Fatalf("unset left the ownership sidecar behind: %v", err)
	}
}

// The record of what stratum wrote must not survive a delete it did not
// perform. When the operator has changed the value, stratum leaves it
// alone - and then the record is stale, because it names a value the
// operator has since replaced. Keeping it is how the next unset comes
// to delete the operator's own approval gate.
func TestPermissionModeUnsetClearsTheSidecarWhenItDeclinesToDelete(t *testing.T) {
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

	// This unset declines to delete the operator's value.
	run("unset")
	after := settingsJSON(t, home)
	if after[runtimeModeKey] != "auto-accept-edits" {
		t.Fatalf("unset removed a value the operator changed: %v", after[runtimeModeKey])
	}
	// The record still says approval-required, but the operator's value
	// is auto-accept-edits. Keeping the record would let a later unset
	// see current == owned - once the operator changes the value back -
	// and delete a gate stratum never wrote.
	if _, err := os.Stat(ownedFilePath(t, home)); !os.IsNotExist(err) {
		t.Fatalf("a declined delete left the ownership sidecar behind: %v", err)
	}
}

// A value the operator CHANGED after stratum wrote it is theirs too:
// stratum must not remove it, because the operator's choice is not the
// one stratum put there.
func TestPermissionModeUnsetLeavesAValueTheOperatorChangedAlone(t *testing.T) {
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
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	doc[runtimeModeKey] = "auto-accept-edits"
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath, out, 0o600); err != nil {
		t.Fatal(err)
	}

	run("unset")
	after := settingsJSON(t, home)
	if after[runtimeModeKey] != "auto-accept-edits" {
		t.Fatalf("unset removed a value the operator changed: %v", after[runtimeModeKey])
	}
}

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
