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
// The install must restart the service once, AFTER every block that
// writes settings.json. A restart BEFORE them would restart the server
// into the old state; no restart at all would leave the server serving
// what it read at boot.
//
// EVERY writer is checked, not only settings-converge.py: the permission
// mode and the provider environment also write settings.json, and a
// restart between them and the converge would leave the converge
// unread.
//
// Every matching line is compared, not only the last one: a second
// converge after the restart would mean the restart does not cover it,
// and a second restart before the writers would mean the effective
// restart precedes them. Recording only the last occurrence of each
// marker measures neither.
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

	// Every line that writes the settings, and every line that restarts
	// the service.
	var serviceLines, permLines, providerLines, convergeLines, restartLines []int
	var labsLines []int

	// The Labs gate is an inline python heredoc that rewrites
	// settings.json. It has no script name to match, so the block is
	// found by its heredoc opener and every line of it counts as a
	// writer.
	labsStart, labsEnd := -1, -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if labsStart < 0 && strings.HasPrefix(trimmed, "python3 -") && strings.HasSuffix(trimmed, "<<'PY'") {
			labsStart = i
			continue
		}
		if labsStart >= 0 && labsEnd < 0 && trimmed == "PY" {
			labsEnd = i
			continue
		}
		if labsStart >= 0 && labsEnd < 0 {
			labsLines = append(labsLines, i)
		}
	}

	// A COMMENT is not an invocation. The install script explains each
	// step in a comment that names the script it runs, and a matcher
	// that counted those comments would still find a restart when the
	// executable restart was deleted - so the test would pass while
	// the converged settings never reached the server.
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		switch {
		case strings.HasPrefix(trimmed, "if t3 service install"):
			serviceLines = append(serviceLines, i)
		case strings.Contains(trimmed, "permission-mode.sh"):
			permLines = append(permLines, i)
		case strings.Contains(trimmed, "provider-env.py"):
			providerLines = append(providerLines, i)
		case strings.Contains(trimmed, "settings-converge.py"):
			convergeLines = append(convergeLines, i)
		case strings.Contains(trimmed, "restart.sh"):
			restartLines = append(restartLines, i)
		}
	}

	if len(serviceLines) == 0 {
		t.Fatalf("install.sh never starts the t3 service")
	}
	if len(convergeLines) == 0 {
		t.Fatalf("install.sh never converges the fleet settings")
	}
	if len(permLines) == 0 {
		t.Fatalf("install.sh never applies the permission mode, so the test would not cover that writer")
	}
	if len(providerLines) == 0 {
		t.Fatalf("install.sh never writes the provider environment, so the test would not cover that writer")
	}
	if len(labsLines) == 0 {
		t.Fatalf("install.sh has no Labs gate block, so the test would not cover that writer")
	}
	if len(restartLines) == 0 {
		t.Fatalf("install.sh never restarts the t3 service, so the converged settings never reach the server")
	}
	// EXACTLY ONE restart. A second restart is a second chance for the
	// server to read a half-written settings file, and the guarantee
	// this test states is "the restart happens after every writer" -
	// with two restarts that is not the same statement.
	if len(restartLines) != 1 {
		t.Fatalf("install.sh restarts the t3 service %d times, want exactly 1: %v",
			len(restartLines), restartLines)
	}

	// EVERY writer must come before EVERY restart. Comparing the last
	// writer with the first restart is not enough: a restart between two
	// writers leaves the later one unread.
	writers := map[string][]int{
		"the Labs gate":            labsLines,
		"the permission mode":      permLines,
		"the provider environment": providerLines,
		"the settings converge":    convergeLines,
	}
	for name, wl := range writers {
		for _, w := range wl {
			for _, r := range restartLines {
				if r < w {
					t.Fatalf("install.sh restarts the service at line %d, before %s writes the settings at line %d: the server would keep serving the old settings",
						r+1, name, w+1)
				}
			}
		}
	}

	// And every restart must come after the service starts, or the
	// restart is of a service that is not up.
	for _, r := range restartLines {
		for _, s := range serviceLines {
			if r < s {
				t.Fatalf("install.sh restarts the service at line %d, before the service starts at line %d",
					r+1, s+1)
			}
		}
	}
}
