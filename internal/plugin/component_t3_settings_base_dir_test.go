package plugin

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The pointer that tells the uninstall where the fleet settings are has
// to survive a base dir change.
//
// The fleet settings were converged into $T3CODE_HOME/userdata, and the
// ownership sidecar sits next to them. The uninstall resolves the base
// dir from the systemd drop-in, and the install from the environment,
// and the two can disagree - so a pointer at a fixed path under $HOME
// carries the answer from one to the other.
//
// The pointer used to hold a single line and was overwritten on every
// install. So when T3CODE_HOME moved, the new install overwrote the
// pointer with the new base dir, and the old base dir - which still held
// the fleet settings and any resolved credential - was no longer
// pointed at. The uninstall then searched the new base, found no
// record, and printed success while the old settings stayed on disk.
//
// The pointer now holds one base dir per line and the uninstall removes
// the fleet settings from EVERY listed base dir.
func TestT3UninstallRemovesTheFleetSettingsFromEveryRecordedBaseDir(t *testing.T) {
	home := t.TempDir()

	// The base dir the fleet settings were FIRST written into.
	oldBase := filepath.Join(home, ".t3")
	oldUserdata := filepath.Join(oldBase, "userdata")
	if err := os.MkdirAll(oldUserdata, 0o755); err != nil {
		t.Fatal(err)
	}
	oldSettings := filepath.Join(oldUserdata, "settings.json")
	operator := `{"providerInstances":{"local":{"driver":"pi"}}}`
	if err := os.WriteFile(oldSettings, []byte(operator), 0o600); err != nil {
		t.Fatal(err)
	}

	converge := filepath.Join(filepath.Dir(uninstallScript(t)), "settings-converge.py")
	cmd := exec.Command("python3", converge, oldSettings)
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		`STRATUM_COMPONENT_SETTINGS={"favorites":["fleet-fav"]}`,
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("converging the fleet settings failed: %v\n%s", err, out)
	}
	oldRecord := filepath.Join(oldUserdata, ".stratum-owned-settings")
	if _, err := os.Stat(oldRecord); err != nil {
		t.Fatalf("the ownership record was not written: %v", err)
	}

	// The base dir the SECOND install used. T3CODE_HOME moved.
	newBase := filepath.Join(home, ".t3-new")
	newUserdata := filepath.Join(newBase, "userdata")
	if err := os.MkdirAll(newUserdata, 0o755); err != nil {
		t.Fatal(err)
	}

	// The install records the base dir it wrote into, and the uninstall
	// reads that record back. The helper is driven for real, so the
	// test fails if the install side stops appending - which is the
	// defect: a single-line pointer lost the old base dir.
	helper := filepath.Join(filepath.Dir(uninstallScript(t)), "fleet-base-dir.sh")
	record := func(base string) {
		cmd := exec.Command("bash", helper, "record", base)
		cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("recording the base dir %s failed: %v\n%s", base, err, out)
		}
	}
	record(oldBase)
	// The SECOND install, with the moved T3CODE_HOME.
	record(newBase)

	// The uninstall is told about the NEW base dir, the way the
	// systemd drop-in would name it.
	cmd = exec.Command("bash", uninstallScript(t), "1.0.0")
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"T3CODE_HOME=" + newBase,
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("uninstall.sh failed: %v\n%s", err, out)
	}

	// The fleet key has to be gone from the OLD base dir. Before the
	// fix it survived, because the uninstall only looked in the base
	// dir the pointer named last.
	data, err := os.ReadFile(oldSettings)
	if err != nil {
		t.Fatalf("the old settings.json did not survive the uninstall: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("the old settings.json is not JSON after the uninstall: %v\n%s", err, data)
	}
	if _, ok := got["favorites"]; ok {
		t.Errorf("the fleet key survived the uninstall in the OLD base dir:\n%s", data)
	}
	if _, ok := got["providerInstances"]; !ok {
		t.Errorf("the operator's own key was dropped from the old base dir:\n%s", data)
	}
	if _, err := os.Stat(oldRecord); err == nil {
		t.Errorf("the ownership record in the OLD base dir survived a successful removal")
	}
	if strings.Contains(string(out), "could not remove the fleet settings") {
		t.Errorf("the fleet settings were not taken back:\n%s", out)
	}
}
