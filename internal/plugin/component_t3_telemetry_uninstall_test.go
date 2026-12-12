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
