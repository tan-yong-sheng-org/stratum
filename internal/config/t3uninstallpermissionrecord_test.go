package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestT3UninstallKeepsThePermissionModeRecordWhenSettingsCannotBeRead
// is the F6 regression guard.
//
// grep exits 2 when it cannot read the file, and 1 when the key is
// simply absent. The uninstall used to treat every non-match as "the
// key is absent", so an unreadable settings.json made it delete the
// ownership record while announcing "[OK] removed the permission mode".
// The key was still in settings.json, but nothing said who wrote it, so
// the operator's value was stranded: a later unset saw no record and
// left the key alone forever.
func TestT3UninstallKeepsThePermissionModeRecordWhenSettingsCannotBeRead(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read a mode-000 file, so the unreadable case cannot be staged")
	}
	comp, err := filepath.Abs(filepath.Join("..", "..", "config", "components", "t3"))
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	settingsDir := filepath.Join(home, ".t3", "userdata")
	if err := os.MkdirAll(settingsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(settingsDir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{"defaultRuntimeMode":"stratum-set"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	// The record is the raw value stratum wrote, not JSON.
	recordPath := filepath.Join(settingsDir, ".stratum-default-runtime-mode")
	if err := os.WriteFile(recordPath, []byte("stratum-set\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The kit marker, so the uninstall does not skip.
	if err := os.WriteFile(filepath.Join(home, ".rb-installed-t3"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	// The settings file cannot be read.
	if err := os.Chmod(settingsPath, 0o000); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", filepath.Join(comp, "uninstall.sh"))
	cmd.Dir = comp
	cmd.Env = append(os.Environ(),
		"HOME="+home,
		"T3CODE_HOME="+filepath.Join(home, ".t3"),
		"PERSISTED_T3CODE_HOME="+filepath.Join(home, ".t3"),
	)
	out, runErr := cmd.CombinedOutput()
	err = runErr
	text := string(out)
	if err != nil {
		t.Fatalf("the uninstall failed: %v\n%s", err, text)
	}
	if !strings.Contains(text, "cannot read settings.json") {
		t.Fatalf("the uninstall did not say it could not read settings.json:\n%s", text)
	}
	if strings.Contains(text, "removed the permission mode and its ownership record") {
		t.Fatalf("the uninstall claimed it removed the permission mode while it could not read the file:\n%s", text)
	}
	// The record must survive, so a later unset can still take the key
	// back.
	if _, err := os.Stat(recordPath); err != nil {
		t.Fatalf("the ownership record was dropped even though settings.json could not be read: %v\n%s", err, text)
	}
}
