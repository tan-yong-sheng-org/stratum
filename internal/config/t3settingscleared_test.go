package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestSettingsConvergeFailsWhenTheOwnershipRecordCannotBeCleared is
// the K1 regression guard.
//
// clear_owned swallowed every OSError, so the exit-9 guards around it
// could never fire. A removal that could not clear the ownership record
// reported success ("nothing of stratum's is in settings.json", exit 0)
// while the record stayed on disk naming a value the settings never
// got. The next install would then treat the operator's value as
// stratum's and overwrite it.
func TestSettingsConvergeFailsWhenTheOwnershipRecordCannotBeCleared(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can unlink a file in a read-only directory, so the failure cannot be staged")
	}
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	// The settings file is empty and the record names a key that is
	// NOT in it, so nothing is taken back and the record is the thing
	// that gets cleared.
	if err := os.WriteFile(settingsPath, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	pyPath := stageSettingsConverge(t, dir)
	recordPath := filepath.Join(dir, ".stratum-owned-settings")
	// The record names a key with a digest that matches nothing in the
	// settings, so the removal has nothing to take back and the record
	// is cleared.
	record := `{"version": 2, "base_dir": "` + dir + `", "owned": {"favorites": ` +
		`{"written": "0000000000000000000000000000000000000000000000000000000000000000", ` +
		`"previous": null, "previous_present": false}}}`
	if err := os.WriteFile(recordPath, []byte(record), 0o644); err != nil {
		t.Fatal(err)
	}

	// The directory becomes read-only, so the record cannot be unlinked.
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o700)

	unset := exec.Command("python3", pyPath, settingsPath)
	unset.Env = append(os.Environ(), "STRATUM_COMPONENT_SETTINGS_UNSET=1")
	out, err := unset.CombinedOutput()
	text := string(out)
	if err == nil {
		t.Fatalf("the removal reported success even though it could not clear the ownership record:\n%s", text)
	}
	code := err.(*exec.ExitError).ExitCode()
	if code != 9 {
		t.Fatalf("the removal exited %d, want 9 (the ownership record could not be written):\n%s", code, text)
	}
	if !strings.Contains(text, "cannot write the ownership record") {
		t.Fatalf("the failure did not name the ownership record:\n%s", text)
	}
}
