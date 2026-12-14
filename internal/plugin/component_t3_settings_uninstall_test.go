package plugin

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The default installation puts settings.json under the tree the
// uninstall removes ($HOME/.t3/userdata), so the fleet-settings removal
// only works if the runtime is removed and the operator's data is kept.
//
// The uninstall is driven end to end: settings-converge.py writes a
// fleet key and its ownership sidecar, then uninstall.sh has to take
// that key back while the operator's own keys stay in settings.json.
// Deleting the tree first makes the removal unreachable: the operator's
// values die with it and the sidecar goes with them, which reads as a
// successful uninstall.
func TestT3UninstallKeepsTheOperatorSettingsUnderTheDefaultHome(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(home, ".t3")
	userdata := filepath.Join(base, "userdata")
	if err := os.MkdirAll(userdata, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(base, "runtime", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	runtime := filepath.Join(base, "runtime", "bin", "t3code")
	if err := os.WriteFile(runtime, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	operator := `{"providerInstances":{"local":{"driver":"pi"}},"linkedEnvironmentsEnabled":false}`
	settings := filepath.Join(userdata, "settings.json")
	if err := os.WriteFile(settings, []byte(operator), 0o600); err != nil {
		t.Fatal(err)
	}

	converge := filepath.Join(filepath.Dir(uninstallScript(t)), "settings-converge.py")
	cmd := exec.Command("python3", converge, settings)
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`,
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("converging the fleet settings failed: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(userdata, ".stratum-owned-settings")); err != nil {
		t.Fatalf("the ownership record was not written: %v", err)
	}

	// The install records where service.env went in the drop-in, and
	// writes the marker the uninstall keys on.
	dropin := filepath.Join(home, ".config", "systemd", "user", "t3code.service.d", "stratum.conf")
	if err := os.MkdirAll(filepath.Dir(dropin), 0o755); err != nil {
		t.Fatal(err)
	}
	line := "Environment=\"T3CODE_HOME=" + base + "\"\n"
	if err := os.WriteFile(dropin, []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".rb-installed-t3"), []byte("1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd = exec.Command("bash", uninstallScript(t), "1.0.0")
	cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("uninstall.sh failed: %v\n%s", err, out)
	}

	if _, err := os.Stat(runtime); err == nil {
		t.Errorf("uninstall.sh left the runtime behind")
	}
	data, err := os.ReadFile(settings)
	if err != nil {
		t.Fatalf("the operator's settings did not survive the uninstall: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("settings.json is not JSON after the uninstall: %v\n%s", err, data)
	}
	if _, ok := got["favorites"]; ok {
		t.Errorf("the fleet key survived the uninstall:\n%s", data)
	}
	if _, ok := got["providerInstances"]; !ok {
		t.Errorf("the operator's own key was dropped:\n%s", data)
	}
	if enabled, ok := got["linkedEnvironmentsEnabled"]; !ok || enabled != false {
		t.Errorf("the operator's own value was changed:\n%s", data)
	}
	if strings.Contains(string(out), "[WARN] could not remove the fleet settings") {
		t.Errorf("the fleet settings were not taken back:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(userdata, ".stratum-owned-settings")); err == nil {
		t.Errorf("the ownership record survived a successful removal")
	}
}

// STRATUM_PURGE is what removes the operator's data too; an uninstall
// must not take the database and settings with it by default.
func TestT3UninstallPurgeRemovesTheOperatorSettings(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(home, ".t3")
	userdata := filepath.Join(base, "userdata")
	if err := os.MkdirAll(userdata, 0o755); err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(userdata, "settings.json")
	if err := os.WriteFile(settings, []byte(`{"linkedEnvironmentsEnabled":false}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".rb-installed-t3"), []byte("1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", uninstallScript(t), "1.0.0")
	cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH"), "STRATUM_PURGE=true"}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("uninstall.sh failed: %v\n%s", err, out)
	}
	if _, err := os.Stat(base); err == nil {
		t.Errorf("STRATUM_PURGE left the operator's tree behind")
	}
}
