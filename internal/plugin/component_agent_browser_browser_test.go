package plugin

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The browser binaries that `agent-browser install` downloads come from a
// host an origin's egress often does not allow, while the machine may
// already carry a browser agent-browser can drive. These tests run the
// shipped install script with fakes on PATH and pin that behaviour: the
// download runs only when the machine has no browser, and the script says
// which browser it will drive when it has one.

// abFakeAgentBrowserLog records every call the install script makes.
const abFakeAgentBrowserLog = `#!/bin/sh
printf '%s\n' "$*" >> "$FAKE_AB_LOG"
case "$1" in
  --version) printf 'agent-browser %s\n' "$FAKE_AB_VERSION" ;;
esac
exit 0
`

// abFakeBrowser stands in for a browser that is already on the machine.
const abFakeBrowser = `#!/bin/sh
printf 'Chromium 156.0.0.0\n'
exit 0
`

// abBrowserRun is what one run of the install script produced.
type abBrowserRun struct {
	stdout string
	stderr string
	abLog  string
}

// abRunBrowserInstall runs the shipped install script with a PATH that holds
// only the fakes and the real tools the script needs, so that no browser on
// the host can be found by accident. When withBrowser is set, a fake
// chromium is on that PATH.
func abRunBrowserInstall(t *testing.T, withBrowser bool) abBrowserRun {
	t.Helper()
	bin := t.TempDir()
	abLog := filepath.Join(t.TempDir(), "agent-browser.log")
	abWriteFakeBin(t, bin, "npm", abFakeNpm)
	abWriteFakeBin(t, bin, "node", abFakeNode)
	abWriteFakeBin(t, bin, "agent-browser", abFakeAgentBrowserLog)
	abWriteFakeBin(t, bin, "python3", abFakePython)
	if withBrowser {
		abWriteFakeBin(t, bin, "chromium", abFakeBrowser)
	}
	// The script reads the npm log and greps the version out of it, so the
	// real tools it calls need to be on PATH. Nothing else is, so no
	// browser on this host can be found.
	for _, tool := range []string{"grep", "head", "timeout", "sed", "cat"} {
		found, err := exec.LookPath(tool)
		if err != nil {
			continue
		}
		if err := os.Symlink(found, filepath.Join(bin, tool)); err != nil {
			t.Fatalf("link the real %s into the fake PATH: %v", tool, err)
		}
	}

	cmd := exec.Command("bash", abInstallScriptPath(t), "0.36.0")
	cmd.Env = []string{
		"HOME=" + t.TempDir(),
		"PATH=" + bin,
		"FAKE_NPM_LOG=" + filepath.Join(t.TempDir(), "npm.log"),
		"FAKE_AB_LOG=" + abLog,
		"FAKE_NPM_RANGE=>>=24.0.0",
		"FAKE_NODE_VERSION=v24.18.1",
		// A version that is not the one asked for, so the script installs.
		"FAKE_AB_VERSION=0.30.0",
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("the install script failed: %v\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}
	// The script must not need a tool the PATH does not hold. A missing
	// tool is a warning the shell prints and keeps going, so the run
	// above can pass while the script silently did the wrong thing.
	if strings.Contains(stderr.String(), "command not found") {
		t.Fatalf("the install script needed a tool that is not on its PATH:\nstderr: %s", stderr.String())
	}
	log, err := os.ReadFile(abLog)
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("read the agent-browser log: %v", err)
	}
	return abBrowserRun{stdout: stdout.String(), stderr: stderr.String(), abLog: string(log)}
}

func TestAgentBrowserInstallDownloadsOnlyWhenTheMachineHasNoBrowser(t *testing.T) {
	run := abRunBrowserInstall(t, false)
	if !strings.Contains(run.abLog, "install") {
		t.Fatalf("agent-browser log = %q, want the browser download to have run", run.abLog)
	}
}

func TestAgentBrowserInstallUsesTheBrowserAlreadyOnTheMachine(t *testing.T) {
	run := abRunBrowserInstall(t, true)
	if strings.Contains(run.abLog, "install\n") {
		t.Fatalf("agent-browser log = %q, want no browser download", run.abLog)
	}
	if !strings.Contains(run.stdout, "will drive the browser already on this machine") {
		t.Fatalf("stdout = %q, want the script to name the browser it will drive", run.stdout)
	}
	if !strings.Contains(run.stdout, "chromium") {
		t.Fatalf("stdout = %q, want the browser path named", run.stdout)
	}
}
