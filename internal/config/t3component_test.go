package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The t3 component's uninstall script reverts the AppArmor profile the
// browser setup installed. The order of the two steps is load-bearing:
// apparmor_parser -R reads the profile OUT OF THE FILE to know which
// profile to unload, so with the file already gone the unload exits
// non-zero and the loaded policy stays in the kernel. The host would
// keep the relaxed user-namespace restriction until reboot, which is
// exactly what the script is there to prevent.
func TestT3UninstallUnloadsTheAppArmorProfileBeforeRemovingIt(t *testing.T) {
	path := filepath.Join("..", "..", "config", "components", "t3", "uninstall.sh")
	script, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(script)
	// The COMMAND, not the comment about it: the comment names
	// apparmor_parser -R too, and matching it would compare the comment
	// with the removal instead of the two commands.
	unload := strings.Index(text, "sudo apparmor_parser -R")
	remove := strings.Index(text, `sudo rm -f "$APPARMOR_PROFILE"`)
	if unload < 0 || remove < 0 {
		t.Fatalf("the uninstall script does not unload and remove the profile:\n%s", text)
	}
	if unload > remove {
		t.Errorf("the profile is removed before it is unloaded; the unload reads the profile out of the file, so it cannot work:\n%s", text)
	}
	// A failed unload must be reported, not swallowed: a silent failure
	// leaves the operator believing the host is back to its old posture.
	if !strings.Contains(text, "[WARN] could not unload") {
		t.Errorf("a failed unload is not reported to the operator:\n%s", text)
	}
}
