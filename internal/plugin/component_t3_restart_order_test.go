package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestInstallScriptRestartsAfterTheSettingsConverge: the t3 server read
// settings.json when it started, which is before install.sh converges
// the fleet settings. So the converged permission mode, provider
// enablement and fleet settings would never reach the running server
// while the install reports [OK].
//
// The install must restart the service once, AFTER the blocks that write
// settings.json. A restart BEFORE them would restart the server into the
// old state; no restart at all would leave the server serving what it
// read at boot.
func TestInstallScriptRestartsAfterTheSettingsConverge(t *testing.T) {
	installPath, err := filepath.Abs("../../config/components/t3/install.sh")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(installPath)
	if err != nil {
		t.Skipf("the t3 install script is not present: %v", err)
	}
	lines := strings.Split(string(data), "\n")

	// The line that starts the service, the line that writes the fleet
	// settings, and the line that restarts it.
	serviceIdx, settingsIdx, restartIdx := -1, -1, -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "if t3 service install"):
			serviceIdx = i
		case strings.HasPrefix(trimmed, "python3 ") && strings.Contains(trimmed, "settings-converge.py"):
			settingsIdx = i
		case strings.HasPrefix(trimmed, "bash ") && strings.Contains(trimmed, "restart.sh"):
			restartIdx = i
		}
	}
	if serviceIdx < 0 {
		t.Fatalf("install.sh never starts the t3 service")
	}
	if settingsIdx < 0 {
		t.Fatalf("install.sh never converges the fleet settings")
	}
	if restartIdx < 0 {
		t.Fatalf("install.sh never restarts the t3 service, so the converged settings never reach the server")
	}
	if restartIdx < settingsIdx {
		t.Fatalf("install.sh restarts the service at line %d, before the settings converge at line %d: the server would be restarted into the old state",
			restartIdx+1, settingsIdx+1)
	}
	if restartIdx < serviceIdx {
		t.Fatalf("install.sh restarts the service at line %d, before the service starts at line %d",
			restartIdx+1, serviceIdx+1)
	}
}
