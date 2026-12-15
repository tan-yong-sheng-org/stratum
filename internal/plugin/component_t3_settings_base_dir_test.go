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

// The pointer is the only thing that knows where a surviving fleet
// setting is, so it has to outlive an uninstall that did not take every
// fleet key back.
//
// A fleet key the operator has since changed keeps its ownership
// record: the record names a value stratum set, so a later removal can
// still take the rest back. The uninstall must not delete the pointer
// in that case - and for a custom T3CODE_HOME the systemd drop-in, which
// holds the same path, is already gone by then. A later uninstall
// would search the default base, find no record, and report success
// while the fleet credential stayed on disk.
func TestT3UninstallKeepsTheBaseDirPointerWhileAnOwnershipRecordSurvives(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(home, ".t3-custom")
	userdata := filepath.Join(base, "userdata")
	if err := os.MkdirAll(userdata, 0o755); err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(userdata, "settings.json")
	// The operator changed the fleet key after stratum wrote it, so
	// the removal keeps the key and keeps the record.
	if err := os.WriteFile(settings, []byte(`{"favorites":["operator-fav"]}`), 0o600); err != nil {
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

	// The operator takes the key over.
	if err := os.WriteFile(settings, []byte(`{"favorites":["operator-fav"]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	helper := filepath.Join(filepath.Dir(uninstallScript(t)), "fleet-base-dir.sh")
	record := exec.Command("bash", helper, "record", base)
	record.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
	if out, err := record.CombinedOutput(); err != nil {
		t.Fatalf("recording the base dir failed: %v\n%s", err, out)
	}

	cmd = exec.Command("bash", uninstallScript(t), "1.0.0")
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"T3CODE_HOME=" + base,
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("uninstall.sh failed: %v\n%s", err, out)
	}

	pointer := filepath.Join(home, ".rb-t3-fleet-base-dir")
	if _, err := os.Stat(pointer); err != nil {
		t.Errorf("the fleet base dir pointer was deleted while an ownership record survived:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(userdata, ".stratum-owned-settings")); err != nil {
		t.Errorf("the ownership record was deleted even though the operator owns the key now:\n%s", out)
	}
}

// A purge removes the operator's data, and that includes a fleet whose
// T3CODE_HOME was not the default. The default tree went at the top of
// the uninstall; a custom base dir is only known once the drop-in has
// been read, so it is removed after the ownership cleanup.
func TestT3UninstallPurgeRemovesACustomBaseDir(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(home, ".t3-custom")
	userdata := filepath.Join(base, "userdata")
	if err := os.MkdirAll(userdata, 0o755); err != nil {
		t.Fatal(err)
	}
	// The operator's own data, which a purge is meant to remove.
	if err := os.WriteFile(filepath.Join(userdata, "settings.json"), []byte(`{"a":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".rb-installed-t3"), []byte("1.0.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", uninstallScript(t), "1.0.0")
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"T3CODE_HOME=" + base,
		"STRATUM_PURGE=true",
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("uninstall.sh failed: %v\n%s", err, out)
	}

	if _, err := os.Stat(base); err == nil {
		t.Errorf("the custom base dir survived the purge:\n%s", out)
	}
}
