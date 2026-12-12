package plugin

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The t3 component decides which permission mode agents start in on a
// fleet machine. Upstream defaults to "full-access" (bypass approvals),
// so the operator had no way to lower it. These tests run the real
// script against a fake home directory, so the contract is enforced by
// the script itself and not by a description of it.

// permissionModeScript returns the path of the t3 component's
// permission-mode script.
func permissionModeScript(t *testing.T) string {
	t.Helper()
	script, err := filepath.Abs("../../config/components/t3/permission-mode.sh")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); err != nil {
		t.Skipf("the t3 permission-mode script is not present: %v", err)
	}
	return script
}

// runtimeModeKey is the settings.json key upstream reads the default
// agent permission mode from.
const runtimeModeKey = "default" + "Runtime" + "Mode"

// runPermissionMode runs permission-mode.sh with a given
// STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE value against a fake home,
// and returns the home directory and the command output.
func runPermissionMode(t *testing.T, value string) (string, string, error) {
	t.Helper()
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3", "userdata")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=" + value,
	}
	out, err := cmd.CombinedOutput()
	return home, string(out), err
}

// settingsJSON returns the parsed settings.json in a fake home.
func settingsJSON(t *testing.T, home string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(home, ".t3", "userdata", "settings.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatal(err)
	}
	var settings map[string]any
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatalf("settings.json is not valid JSON: %v", err)
	}
	return settings
}

// The default has to leave the setting alone: a fleet operator who has
// not opted in keeps upstream's behaviour.
func TestPermissionModeDefaultIsUnset(t *testing.T) {
	home, out, err := runPermissionMode(t, "unset")
	if err != nil {
		t.Fatalf("permission-mode.sh failed: %v\n%s", err, out)
	}
	if _, ok := settingsJSON(t, home)[runtimeModeKey]; ok {
		t.Fatalf("unset wrote %s to settings.json", runtimeModeKey)
	}
}

// A configured mode has to land in settings.json under the key upstream
// reads it from, and the file has to stay valid JSON.
func TestPermissionModeWritesConfiguredMode(t *testing.T) {
	home, out, err := runPermissionMode(t, "approval-required")
	if err != nil {
		t.Fatalf("permission-mode.sh failed: %v\n%s", err, out)
	}
	settings := settingsJSON(t, home)
	if settings[runtimeModeKey] != "approval-required" {
		t.Fatalf("settings.json[%s] = %v, want approval-required", runtimeModeKey, settings[runtimeModeKey])
	}
}

// An unknown mode has to fail loudly rather than write a value upstream
// would reject (which would make the whole file fall back to defaults).
func TestPermissionModeRejectsUnknownValue(t *testing.T) {
	_, out, err := runPermissionMode(t, "supervised")
	if err == nil {
		t.Fatalf("permission-mode.sh accepted an unknown mode\n%s", out)
	}
	if !strings.Contains(out, "must be one of") {
		t.Fatalf("the failure did not name the accepted values\n%s", out)
	}
}

// "unset" has to remove the key stratum owns so upstream's default
// applies again, without touching the rest of the file.
func TestPermissionModeUnsetRemovesOwnedKey(t *testing.T) {
	home, _, err := runPermissionMode(t, "full-access")
	if err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(home, ".t3", "userdata", "settings.json")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	// Add another key the operator set, to prove it survives.
	var settings map[string]any
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatal(err)
	}
	settings["someOtherSetting"] = true
	out, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath, out, 0o600); err != nil {
		t.Fatal(err)
	}

	// Run the script again against the SAME home, with unset.
	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=unset",
	}
	out2, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("permission-mode.sh failed: %v\n%s", err, out2)
	}
	settings = settingsJSON(t, home)
	if _, ok := settings[runtimeModeKey]; ok {
		t.Fatalf("unset left %s in settings.json", runtimeModeKey)
	}
	if settings["someOtherSetting"] != true {
		t.Fatalf("unset removed an unrelated key: %v", settings)
	}
}
