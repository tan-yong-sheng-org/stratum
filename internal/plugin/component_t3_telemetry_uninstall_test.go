package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// uninstallScript returns the path of the t3 component's uninstall
// script.
func uninstallScript(t *testing.T) string {
	t.Helper()
	script, err := filepath.Abs("../../config/components/t3/uninstall.sh")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); err != nil {
		t.Skipf("the t3 uninstall script is not present: %v", err)
	}
	return script
}

// The key stratum writes has to be a key the uninstall script removes,
// or `stratum delete` would leave the flag behind on the host.
//
// The uninstall script is driven for real: install writes the key into
// service.env and the ownership file, then uninstall.sh removes it. A
// test that only re-runs telemetry.sh with "unset" exercises the
// remove_owned path inside telemetry.sh, and would still pass if
// uninstall.sh stopped removing owned keys altogether.
//
// uninstall.sh removes $HOME/.t3 outright when the kit installed the
// server, which takes service.env with it. So the flag is written into
// a service.env OUTSIDE that directory - the same shape as a host that
// set T3CODE_HOME elsewhere - so that "the file is gone" cannot stand
// in for "the key was removed".
func TestT3UninstallRemovesTheTelemetryKey(t *testing.T) {
	home, _, err := runTelemetry(t, "off")
	if err != nil {
		t.Fatalf("installing the telemetry flag failed: %v", err)
	}
	if !strings.Contains(serviceEnv(t, home), telemetryEnv) {
		t.Fatalf("the flag was not written to service.env")
	}

	// A second, operator-owned service.env that uninstall.sh has to
	// clean the key out of, and that survives the uninstall.
	base := filepath.Join(home, "t3code")
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}
	extraEnv := filepath.Join(base, "service.env")
	// Another key the operator set, so the file is not empty once the
	// telemetry key is gone. uninstall.sh removes a service.env that
	// held nothing but stratum's keys, so without this the file would
	// be deleted and "the file is gone" would stand in for "the key was
	// removed".
	if err := os.WriteFile(extraEnv, []byte(telemetryEnv+"=false\nT3CODE_HOST=10.0.0.1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The ownership list names the key, so uninstall.sh removes it.
	keysFile := filepath.Join(home, ".rb-t3-service-env")
	if err := os.WriteFile(keysFile, []byte(telemetryEnv+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// uninstall.sh only removes what this kit installed, so the marker
	// has to be there.
	marker := filepath.Join(home, ".rb-installed-t3")
	if err := os.WriteFile(marker, []byte("1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", uninstallScript(t), "1.0.0")
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"T3CODE_HOME=" + base,
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("uninstall.sh failed: %v\n%s", err, out)
	}

	// The file survived, so what is checked is the KEY, not the file.
	data, err := os.ReadFile(extraEnv)
	if err != nil {
		t.Fatalf("the operator's service.env did not survive the uninstall: %v", err)
	}
	if strings.Contains(string(data), telemetryEnv) {
		t.Errorf("the telemetry key is still in service.env after uninstall.sh:\n%s", data)
	}
	// The ownership record goes with it, or a later install would treat
	// the operator's own value as stratum's.
	if _, err := os.Stat(keysFile); err == nil {
		t.Errorf("uninstall.sh left the ownership file behind")
	}
}

// The permission mode and its ownership sidecar have to go with the
// uninstall.
//
// The sidecar says "stratum wrote this value". Left behind, a later
// install overwrites the operator's own choice as if stratum still
// owned it, and a later unset deletes a value stratum never wrote -
// the operator's approval gate, silently.
//
// uninstall.sh removes $HOME/.t3 outright when the kit installed the
// server, so the sidecar is written under a base dir OUTSIDE that
// directory - the same shape as a host that set T3CODE_HOME elsewhere -
// so "the directory is gone" cannot stand in for "the record was
// removed".
func TestT3UninstallRemovesThePermissionModeRecord(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(home, "t3code")
	userdata := filepath.Join(base, "userdata")
	if err := os.MkdirAll(userdata, 0o755); err != nil {
		t.Fatal(err)
	}

	// The install writes the mode and the record into the settings the
	// server reads.
	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"T3CODE_HOME=" + base,
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=approval-required",
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("writing the permission mode failed: %v\n%s", err, out)
	}
	record := filepath.Join(userdata, ".stratum-default-runtime-mode")
	if _, err := os.Stat(record); err != nil {
		t.Fatalf("the ownership record was not written: %v", err)
	}

	// uninstall.sh only removes what this kit installed, so the marker
	// has to be there.
	marker := filepath.Join(home, ".rb-installed-t3")
	if err := os.WriteFile(marker, []byte("1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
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

	if _, err := os.Stat(record); err == nil {
		t.Errorf("uninstall.sh left the ownership record behind")
	}
	// The key itself goes too: it is stratum's own value, and the
	// server reads it.
	data, err := os.ReadFile(filepath.Join(userdata, "settings.json"))
	if err != nil {
		t.Fatalf("the settings did not survive the uninstall: %v", err)
	}
	if strings.Contains(string(data), runtimeModeKey) {
		t.Errorf("the permission mode is still in the settings after uninstall.sh:\n%s", data)
	}
}

// The uninstall must not drop the ownership record while the permission
// mode is still in settings.json.
//
// A record that outlives its value is the exact hazard the record
// exists to prevent: with defaultRuntimeMode still in settings.json
// and no record naming it, the next unset treats the value as the
// operator's own and leaves it alone - so the permission gate can
// never be taken back.
//
// The removal fails when the settings write cannot commit. The
// uninstall must notice that the key is still there and keep the
// record, so a later unset can still remove the mode.
func TestT3UninstallKeepsThePermissionModeRecordWhenTheModeSurvives(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(home, "t3code")
	userdata := filepath.Join(base, "userdata")
	if err := os.MkdirAll(userdata, 0o755); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"T3CODE_HOME=" + base,
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=approval-required",
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("writing the permission mode failed: %v\n%s", err, out)
	}
	record := filepath.Join(userdata, ".stratum-default-runtime-mode")
	if _, err := os.Stat(record); err != nil {
		t.Fatalf("the ownership record was not written: %v", err)
	}

	marker := filepath.Join(home, ".rb-installed-t3")
	if err := os.WriteFile(marker, []byte("1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Break the settings write, so the unset cannot remove the key.
	broken := brokenPythonDir(t)
	cmd = exec.Command("bash", uninstallScript(t), "1.0.0")
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + broken + ":" + os.Getenv("PATH"),
		"T3CODE_HOME=" + base,
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("uninstall.sh failed: %v\n%s", err, out)
	}

	// The mode is still there, so the record must be too.
	settings := filepath.Join(userdata, "settings.json")
	data, err := os.ReadFile(settings)
	if err != nil {
		t.Fatalf("the settings file is gone: %v", err)
	}
	if !strings.Contains(string(data), "defaultRuntimeMode") {
		t.Fatalf("the permission mode was removed although the write was broken: %s", data)
	}
	if _, err := os.Stat(record); err != nil {
		t.Fatalf("the ownership record was dropped while the mode was still in "+
			"settings.json: a later unset would treat it as the operator's own and "+
			"never remove the gate: %v", err)
	}
}

// The uninstall removes a stale record even when permission-mode.sh is
// not there to run.
//
// The record is the fallback the uninstall has when the unset script
// cannot run: a record that outlives the install makes a later install
// overwrite the operator's value as if stratum still owned it. Here
// settings.json holds no permission mode at all, so the record names
// nothing and is pure staleness.
//
// The script is missing rather than broken on purpose: this is the
// path where the uninstall's own removal is the only thing that runs.
func TestT3UninstallRemovesAStaleRecordWithoutTheUnsetScript(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(home, "t3code")
	userdata := filepath.Join(base, "userdata")
	if err := os.MkdirAll(userdata, 0o755); err != nil {
		t.Fatal(err)
	}

	// A record with no key behind it: the value is long gone.
	record := filepath.Join(userdata, ".stratum-default-runtime-mode")
	if err := os.WriteFile(record, []byte("approval-required"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(userdata, "settings.json")
	if err := os.WriteFile(settings, []byte("{\"other\": true}"), 0o600); err != nil {
		t.Fatal(err)
	}

	marker := filepath.Join(home, ".rb-installed-t3")
	if err := os.WriteFile(marker, []byte("1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Copy the uninstall script somewhere without its sibling, so the
	// unset path cannot run.
	dir := t.TempDir()
	data, err := os.ReadFile(uninstallScript(t))
	if err != nil {
		t.Fatal(err)
	}
	alone := filepath.Join(dir, "uninstall.sh")
	if err := os.WriteFile(alone, data, 0o755); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", alone, "1.0.0")
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"T3CODE_HOME=" + base,
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("uninstall.sh failed: %v\n%s", err, out)
	}

	if _, err := os.Stat(record); err == nil {
		t.Fatalf("uninstall.sh left a stale ownership record behind: a later install " +
			"would overwrite the operator's value as if stratum still owned it")
	}
}
