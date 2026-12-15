package plugin

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The uninstall has to REPORT what actually happened.
//
// The fleet settings are removed by settings-converge.py, which owns
// the semantics. When that removal does not COMPLETE - a record it
// cannot read, a settings file it cannot write - the fleet credential is
// still in settings.json. The uninstall used to print "[OK] t3 removed"
// and exit 0 in that case, and the Go apply layer trusts the exit code
// alone, so `stratum delete` printed "[ok] component t3 uninstalled"
// while the credential was still on disk.
//
// These tests drive uninstall.sh end to end and check that a cleanup
// that did not complete is a nonzero exit, and that the success line is
// not printed.

// t3UninstallFixture builds a home with the runtime installed, the
// operator's settings in place, and a fleet key converged on top of
// them.
func t3UninstallFixture(t *testing.T, settingsBody string) (string, string, string) {
	t.Helper()
	home := t.TempDir()
	base := filepath.Join(home, ".t3")
	userdata := filepath.Join(base, "userdata")
	if err := os.MkdirAll(filepath.Join(base, "runtime", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(userdata, 0o755); err != nil {
		t.Fatal(err)
	}
	runtime := filepath.Join(base, "runtime", "bin", "t3code")
	if err := os.WriteFile(runtime, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(userdata, "settings.json")
	if err := os.WriteFile(settings, []byte(settingsBody), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".rb-installed-t3"), []byte("1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return home, base, settings
}

// t3ConvergeFleet converges a fleet key, so the ownership marker and
// the fleet value are both in place.
func t3ConvergeFleet(t *testing.T, home, settings, declaration string) {
	t.Helper()
	converge := filepath.Join(filepath.Dir(uninstallScript(t)), "settings-converge.py")
	cmd := exec.Command("python3", converge, settings)
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_SETTINGS=" + declaration,
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("converging the fleet settings failed: %v\n%s", err, out)
	}
}

// A fleet credential that the uninstall could NOT remove must make the
// uninstall fail, and the failure must name the file that still holds
// it.
func TestT3UninstallFailsWhenTheFleetSettingsSurvive(t *testing.T) {
	home, _, settings := t3UninstallFixture(t, `{"linkedEnvironmentsEnabled":false}`)
	t3ConvergeFleet(t, home, settings, `{"favorites":["fleet-fav"]}`)

	// The ownership marker is corrupt: the removal cannot tell what
	// stratum owns, so it refuses (exit 10) and the fleet value stays.
	marker := filepath.Join(filepath.Dir(settings), ".stratum-owned-settings")
	if err := os.WriteFile(marker, []byte("not json at all {{{"), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", uninstallScript(t), "1.0.0")
	cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("the uninstall reported success while the fleet credential was still in place:\n%s", out)
	}
	text := string(out)
	if !strings.Contains(text, "[FAIL]") {
		t.Errorf("the failure was not reported:\n%s", text)
	}
	if strings.Contains(text, "[OK] t3 removed") {
		t.Errorf("the uninstall printed its success line while the fleet credential survived:\n%s", text)
	}
	if !strings.Contains(text, settings) {
		t.Errorf("the failure did not name the file that still holds the credential:\n%s", text)
	}
	data, readErr := os.ReadFile(settings)
	if readErr != nil {
		t.Fatalf("the settings are unreadable: %v", readErr)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("settings.json is not JSON: %v", err)
	}
	if _, ok := got["favorites"]; !ok {
		t.Errorf("the fleet key is gone, so the fixture did not measure the failure:\n%s", data)
	}
}

// The operator's own settings must survive a failed removal: the
// uninstall failed to remove the fleet's keys, but it has no business
// destroying what belongs to the operator.
func TestT3UninstallKeepsTheOperatorSettingsWhenTheFleetRemovalFails(t *testing.T) {
	home, _, settings := t3UninstallFixture(t, `{"linkedEnvironmentsEnabled":false,"providerInstances":{"local":{"driver":"pi"}}}`)
	t3ConvergeFleet(t, home, settings, `{"favorites":["fleet-fav"]}`)

	marker := filepath.Join(filepath.Dir(settings), ".stratum-owned-settings")
	if err := os.WriteFile(marker, []byte("not json at all {{{"), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", uninstallScript(t), "1.0.0")
	cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
	out, _ := cmd.CombinedOutput()

	data, err := os.ReadFile(settings)
	if err != nil {
		t.Fatalf("the operator's settings did not survive the failed uninstall: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("settings.json is not JSON: %v\n%s", err, data)
	}
	if _, ok := got["providerInstances"]; !ok {
		t.Errorf("the operator's own key was dropped by the failed uninstall:\n%s", data)
	}
	if enabled, ok := got["linkedEnvironmentsEnabled"]; !ok || enabled != false {
		t.Errorf("the operator's own value was changed:\n%s", data)
	}
	_ = out
}

// The ownership marker must be KEPT when the removal failed: dropping
// it would leave the fleet keys in settings.json with no record of who
// wrote them, so the next install overwrites the operator's value as if
// stratum still owned it.
func TestT3UninstallKeepsTheOwnershipMarkerWhenTheRemovalFails(t *testing.T) {
	home, _, settings := t3UninstallFixture(t, `{"linkedEnvironmentsEnabled":false}`)
	t3ConvergeFleet(t, home, settings, `{"favorites":["fleet-fav"]}`)

	marker := filepath.Join(filepath.Dir(settings), ".stratum-owned-settings")
	if err := os.WriteFile(marker, []byte("not json at all {{{"), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", uninstallScript(t), "1.0.0")
	cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
	out, _ := cmd.CombinedOutput()

	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("the ownership marker was dropped after a failed removal: %v\n%s", err, out)
	}
}

// A removal that COMPLETED must still print the success line and exit
// zero: the fix must not turn every uninstall into a failure.
func TestT3UninstallReportsSuccessWhenTheFleetSettingsAreRemoved(t *testing.T) {
	home, _, settings := t3UninstallFixture(t, `{"linkedEnvironmentsEnabled":false}`)
	t3ConvergeFleet(t, home, settings, `{"favorites":["fleet-fav"]}`)

	cmd := exec.Command("bash", uninstallScript(t), "1.0.0")
	cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("a complete removal reported a failure: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "[OK] t3 removed") {
		t.Errorf("a complete removal did not print its success line:\n%s", out)
	}
	data, readErr := os.ReadFile(settings)
	if readErr != nil {
		t.Fatal(readErr)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("settings.json is not JSON: %v", err)
	}
	if _, ok := got["favorites"]; ok {
		t.Errorf("the fleet key survived a complete removal:\n%s", data)
	}
}

// The uninstall must find the fleet settings in the directory the marker
// names, not the one the drop-in names.
//
// The install resolves the settings directory from the environment
// (T3CODE_HOME) while the uninstall resolves it from the systemd
// drop-in, and the two can disagree. When they do, the uninstall cleans
// up one directory and the fleet value stays in the other - and the run
// reports success. The marker names the directory the value is
// actually in, so it is the one the cleanup has to aim at.
func TestT3UninstallRemovesTheFleetSettingsFromTheDirectoryTheMarkerNames(t *testing.T) {
	home, _, settings := t3UninstallFixture(t, `{"linkedEnvironmentsEnabled":false}`)
	t3ConvergeFleet(t, home, settings, `{"favorites":["fleet-fav"]}`)

	// The drop-in names a DIFFERENT base directory, the way it does
	// when the service was configured with one T3CODE_HOME and the
	// install wrote the settings under another.
	//
	// The file name matters: the uninstall reads the drop-in the
	// INSTALL writes, which is "stratum.conf". A drop-in under another
	// name is never read, so the uninstall falls back to its own
	// T3CODE_HOME and the test would pass for the wrong reason.
	other := filepath.Join(home, ".t3-elsewhere")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	dropin := filepath.Join(home, ".config", "systemd", "user", "t3code.service.d", "stratum.conf")
	if err := os.MkdirAll(filepath.Dir(dropin), 0o755); err != nil {
		t.Fatal(err)
	}
	line := "Environment=\"T3CODE_HOME=" + other + "\"\n"
	if err := os.WriteFile(dropin, []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
	// The install also writes the pointer to the base dir it used. The
	// uninstall reads it to find the directory the fleet settings are
	// in, because the ownership marker that names that directory sits
	// NEXT TO the settings and so cannot be found first.
	pointer := filepath.Join(home, ".rb-t3-fleet-base-dir")
	if err := os.WriteFile(pointer, []byte(filepath.Join(home, ".t3")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", uninstallScript(t), "1.0.0")
	cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the uninstall failed: %v\n%s", err, out)
	}
	data, readErr := os.ReadFile(settings)
	if readErr != nil {
		t.Fatal(readErr)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("settings.json is not JSON: %v", err)
	}
	if _, ok := got["favorites"]; ok {
		t.Errorf("the fleet key survived the uninstall: the cleanup looked in %s instead of the directory the marker names\n%s",
			other, data)
	}
}
