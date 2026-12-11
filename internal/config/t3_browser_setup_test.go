package config

import (
	"strings"
	"testing"
)

// The T3 browser host setup lives in its own script because install.sh is
// at the per-file size budget. These tests pin the split: install.sh must
// delegate, and the sibling must carry the launch check that proves the
// sandbox actually starts. Without the launch check a container guest
// whose host denies user namespaces reports a clean setup while the
// browser cannot start - issue #80.

const t3BrowserSetupScript = "../../config/components/t3/browser-setup.sh"

func TestT3InstallDelegatesBrowserHostSetup(t *testing.T) {
	script := readScript(t, t3InstallScript)
	if !strings.Contains(script, "browser-setup.sh") {
		t.Fatalf("install.sh does not run browser-setup.sh; the browser host setup would be skipped:\n%s", script)
	}
	// The setup itself must not be inlined back into install.sh: that file
	// is at the per-file size budget, and a second copy is how it went over.
	if strings.Contains(script, "t3 browser setup") {
		t.Errorf("install.sh still runs 't3 browser setup' itself; it belongs in browser-setup.sh")
	}
}

func TestT3BrowserSetupVerifiesTheSandboxLaunches(t *testing.T) {
	script := readScript(t, t3BrowserSetupScript)
	// The launch is the whole point: a profile on disk is not proof.
	for _, want := range []string{"--headless", "--dump-dom", "about:blank", "No usable sandbox"} {
		if !strings.Contains(script, want) {
			t.Errorf("browser-setup.sh does not contain %q; it cannot verify the sandbox launches", want)
		}
	}
	// The remedy must name the container host, not just the guest.
	if !strings.Contains(script, "container's HOST") {
		t.Errorf("browser-setup.sh does not name the container-host remedy")
	}
}
