package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A record that was ALREADY stale before the run must not be restored by
// the rollback.
//
// The record names what stratum last wrote. When the operator changes the
// value since then, the record no longer matches settings.json, and a
// later unset already treats that value as the operator's own and leaves
// it alone.
//
// Restoring such a record after a failed write re-arms the hazard the
// record exists to prevent. The operator may pick the value the stale
// record names again in the app; the next unset then sees
// current == owned, concludes stratum wrote it, and deletes it - dropping
// the host to upstream's full-access default with no approval gate.
//
// The failed write must leave the record gone, so the later unset keeps
// treating the value as the operator's.
func TestPermissionModeDoesNotRestoreAStaleRecordAfterAFailedWrite(t *testing.T) {
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3", "userdata")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}

	// The operator set this in the app. Stratum never wrote it, so there
	// is no record of it.
	if err := os.WriteFile(filepath.Join(t3dir, "settings.json"),
		[]byte(`{"defaultRuntimeMode": "approval-required"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	// A record from an earlier run names a value the settings no longer
	// hold. It is stale before this run starts.
	if err := os.WriteFile(ownedFilePath(t, home),
		[]byte("full-access\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	broken := brokenPythonDir(t)
	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + broken + ":" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=auto",
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("the script reported success although the settings write failed:\n%s", out)
	}

	// The stale record must not come back.
	if _, err := os.Stat(ownedFilePath(t, home)); err == nil {
		record, _ := os.ReadFile(ownedFilePath(t, home))
		t.Fatalf("the failed write restored the stale record naming %q: the operator had "+
			"already changed the value, and if they pick it again the next unset would "+
			"delete their approval gate",
			strings.TrimSpace(string(record)))
	}

	// The settings still hold the operator's value, and the next unset
	// must leave it alone.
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
