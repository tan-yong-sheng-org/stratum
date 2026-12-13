package plugin

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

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
