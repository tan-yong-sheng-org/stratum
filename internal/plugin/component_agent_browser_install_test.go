package plugin

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The agent-browser package declares a node engine range. npm only reports
// EBADENGINE when the running node is too old, which says nothing about
// whether the browser works, so the install script checks the range itself
// and warns. These tests run the shipped script with fake binaries on PATH
// and pin that behaviour: warn when node is below the range floor, say
// nothing otherwise, and never let the check break the install.

const abFakeNpm = `#!/bin/sh
printf '%s\n' "$*" >> "$FAKE_NPM_LOG"
if [ "$1" = "view" ]; then
  if [ -n "$FAKE_NPM_VIEW_FAIL" ]; then
    echo "npm error code E404" >&2
    exit 1
  fi
  printf '%s\n' "$FAKE_NPM_RANGE"
fi
exit 0
`

const abFakeNode = `#!/bin/sh
case "$1" in
  -v|--version) printf '%s\n' "$FAKE_NODE_VERSION" ;;
esac
exit 0
`

const abFakeAgentBrowser = `#!/bin/sh
case "$1" in
  --version) printf 'agent-browser %s\n' "$FAKE_AB_VERSION" ;;
esac
exit 0
`

const abFakePython = `#!/bin/sh
exit 0
`

const abWarnNodeEngine = "below the package's node requirement"

// abInstallScriptPath returns the shipped install script, or skips the test
// when the kit is not checked out beside this package.
func abInstallScriptPath(t *testing.T) string {
	t.Helper()
	script, err := filepath.Abs("../../config/components/agent-browser/install.sh")
	if err != nil {
		t.Fatalf("resolve the agent-browser install script: %v", err)
	}
	if _, err := os.Stat(script); err != nil {
		t.Skipf("the agent-browser install script is not present: %v", err)
	}
	return script
}

// abWriteFakeBin writes an executable fake command into dir.
func abWriteFakeBin(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
		t.Fatalf("write the fake %s: %v", name, err)
	}
}

// abInstallRun is what one run of the install script produced.
type abInstallRun struct {
	stdout string
	stderr string
	npmLog string
}

type abInstallCase struct {
	name        string
	nodeVersion string
	npmRange    string
	viewFails   bool
	abVersion   string
	wantWarn    bool
	wantInstall bool
}

// abRunInstall runs the shipped install script with fakes on PATH.
func abRunInstall(t *testing.T, tc abInstallCase) abInstallRun {
	t.Helper()
	bin := t.TempDir()
	npmLog := filepath.Join(t.TempDir(), "npm.log")
	abWriteFakeBin(t, bin, "npm", abFakeNpm)
	abWriteFakeBin(t, bin, "node", abFakeNode)
	abWriteFakeBin(t, bin, "agent-browser", abFakeAgentBrowser)
	abWriteFakeBin(t, bin, "python3", abFakePython)

	cmd := exec.Command("bash", abInstallScriptPath(t), "0.36.0")
	cmd.Env = []string{
		"HOME=" + t.TempDir(),
		"PATH=" + bin + ":/usr/bin:/bin",
		"FAKE_NPM_LOG=" + npmLog,
		"FAKE_NPM_RANGE=" + tc.npmRange,
		"FAKE_NODE_VERSION=" + tc.nodeVersion,
		"FAKE_AB_VERSION=" + tc.abVersion,
	}
	if tc.viewFails {
		cmd.Env = append(cmd.Env, "FAKE_NPM_VIEW_FAIL=1")
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("the install script failed: %v\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}
	log, err := os.ReadFile(npmLog)
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("read the npm log: %v", err)
	}
	return abInstallRun{stdout: stdout.String(), stderr: stderr.String(), npmLog: string(log)}
}

func TestAgentBrowserInstallWarnsWhenNodeIsBelowTheEngineFloor(t *testing.T) {
	run := abRunInstall(t, abInstallCase{
		name:        "warn",
		nodeVersion: "v22.23.3",
		npmRange:    ">=24.0.0",
		abVersion:   "0.36.0",
		wantWarn:    true,
	})
	if !strings.Contains(run.stderr, abWarnNodeEngine) {
		t.Fatalf("stderr = %q, want a node engine warning", run.stderr)
	}
	if strings.Contains(run.stdout, abWarnNodeEngine) {
		t.Fatalf("stdout = %q, want the warning on stderr only", run.stdout)
	}
	if !strings.Contains(run.stderr, "node 22.23.3") {
		t.Fatalf("stderr = %q, want the running node version named", run.stderr)
	}
	if !strings.Contains(run.stderr, ">=24.0.0") {
		t.Fatalf("stderr = %q, want the required range named", run.stderr)
	}
	if !strings.Contains(run.npmLog, "view agent-browser@0.36.0 engines.node") {
		t.Fatalf("npm log = %q, want the engine range to be looked up", run.npmLog)
	}
}

func TestAgentBrowserInstallStaysQuietWhenNodeMeetsTheEngineFloor(t *testing.T) {
	cases := []abInstallCase{
		{name: "newer", nodeVersion: "v24.18.1", npmRange: ">=24.0.0", abVersion: "0.36.0"},
		{name: "equal", nodeVersion: "v24.0.0", npmRange: ">=24.0.0", abVersion: "0.36.0"},
		{name: "newer patch", nodeVersion: "v24.0.1", npmRange: ">=24.0.0", abVersion: "0.36.0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			run := abRunInstall(t, tc)
			if strings.Contains(run.stderr, abWarnNodeEngine) {
				t.Fatalf("stderr = %q, want no node engine warning", run.stderr)
			}
		})
	}
}

func TestAgentBrowserInstallStaysQuietWhenTheRangeHasNoFloor(t *testing.T) {
	cases := []abInstallCase{
		{name: "no range", nodeVersion: "v22.23.3", npmRange: "", abVersion: "0.36.0"},
		{name: "wildcard", nodeVersion: "v22.23.3", npmRange: "24.x", abVersion: "0.36.0"},
		{name: "upper bound only", nodeVersion: "v22.23.3", npmRange: "<25", abVersion: "0.36.0"},
		{name: "no node version", nodeVersion: "", npmRange: ">=24.0.0", abVersion: "0.36.0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			run := abRunInstall(t, tc)
			if strings.Contains(run.stderr, abWarnNodeEngine) {
				t.Fatalf("stderr = %q, want no node engine warning", run.stderr)
			}
		})
	}
}

func TestAgentBrowserInstallSurvivesAFailingRangeLookup(t *testing.T) {
	run := abRunInstall(t, abInstallCase{
		name:        "view fails",
		nodeVersion: "v22.23.3",
		npmRange:    ">=24.0.0",
		viewFails:   true,
		abVersion:   "0.30.0",
		wantInstall: true,
	})
	if strings.Contains(run.stderr, abWarnNodeEngine) {
		t.Fatalf("stderr = %q, want no node engine warning", run.stderr)
	}
	if !strings.Contains(run.npmLog, "install -g agent-browser@0.36.0") {
		t.Fatalf("npm log = %q, want the install to have run", run.npmLog)
	}
}

func TestAgentBrowserInstallWarnsAndStillInstalls(t *testing.T) {
	run := abRunInstall(t, abInstallCase{
		name:        "old node, new package",
		nodeVersion: "v22.23.3",
		npmRange:    ">=24.0.0",
		abVersion:   "0.30.0",
		wantWarn:    true,
		wantInstall: true,
	})
	if !strings.Contains(run.stderr, abWarnNodeEngine) {
		t.Fatalf("stderr = %q, want a node engine warning", run.stderr)
	}
	if !strings.Contains(run.npmLog, "install -g agent-browser@0.36.0") {
		t.Fatalf("npm log = %q, want the install to have run", run.npmLog)
	}
}

func TestAgentBrowserInstallWarnsForARangeWithAnUpperBound(t *testing.T) {
	run := abRunInstall(t, abInstallCase{
		name:        "bounded range",
		nodeVersion: "v22.23.3",
		npmRange:    ">=24.0.0 <25",
		abVersion:   "0.36.0",
		wantWarn:    true,
	})
	if !strings.Contains(run.stderr, abWarnNodeEngine) {
		t.Fatalf("stderr = %q, want a node engine warning", run.stderr)
	}
}

func TestAgentBrowserInstallReadsVersionPartsAsDecimals(t *testing.T) {
	run := abRunInstall(t, abInstallCase{
		name:        "leading zero",
		nodeVersion: "v22.09.03",
		npmRange:    ">=24.0.0",
		abVersion:   "0.36.0",
		wantWarn:    true,
	})
	if !strings.Contains(run.stderr, abWarnNodeEngine) {
		t.Fatalf("stderr = %q, want a node engine warning", run.stderr)
	}
}
