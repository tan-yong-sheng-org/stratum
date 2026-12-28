// The path from a declared machine to a coding agent running on it,
// proved end to end: the config declares the machine, apply installs the
// agent-kind component on the target, the exec verb runs a command there
// and hands back its output and its exit code, and the live status reports
// the component's probe as healthy.
//
// The fake origin runs its commands on the local machine, so "the target"
// is the fixture's target directory under t.TempDir(): the file the
// install script writes lands there, and the probe reads it back.
//
// The fixture's origin script is not the shared one in fakeorigin_test.go.
// That one refuses any argv that is not the issue #109 program shape, and
// the live status sends a bare `true` first, to check the machine is
// reachable before it probes anything.

package apply

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/plan"
	"github.com/tan-yong-sheng/stratum/internal/status"
)

// cloudAgentOriginScript is the fixture's fake origin. It answers `exists`,
// copies files on `push`, and runs the command on `exec`.
//
// The exec branch takes the argv the kit sends after `exec <machine> --`.
// The issue #109 shape is the program marker plus one program word: the
// program is run with bash -c and its exit code is the command's. Anything
// else is a plain command, which is what the live status sends when it
// checks the machine is reachable.
const cloudAgentOriginScript = `#!/usr/bin/env bash
case "$1" in
  exists) exit 0 ;;
  exec)
    shift 2
    [ "$1" = "--" ] && shift
    if [ "$1" = "@program@" ] && [ "$#" -eq 2 ]; then
      bash -c "$2"
      exit $?
    fi
    bash -c "$*"
    exit $?
    ;;
  push)
    cp "$3" "$4"
    ;;
esac
exit 0
`

// cloudAgentFixture builds a scratch config directory and a scratch kit
// directory: a fake origin plugin, and one component of kind "agent" whose
// install script writes a marker file on the target.
//
// It returns the loaded document, the machine it declares, and the path of
// the marker.
func cloudAgentFixture(t *testing.T) (*config.Doc, config.Machine, string) {
	t.Helper()
	root := t.TempDir()
	configDir := filepath.Join(root, "config")
	kitDir := filepath.Join(root, "kit")
	targetHome := filepath.Join(root, "target")
	marker := filepath.Join(targetHome, "codet-installed")

	write := func(path, body string, mode os.FileMode) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), mode); err != nil {
			t.Fatal(err)
		}
	}

	// The kit: the origin plugin and the agent component.
	write(filepath.Join(kitDir, "origins", "fake", "origin.toml"), `
name = "fake"
description = "A fake origin that runs commands on the local machine."
version = "0.0.0"
min_kit_version = 1
verbs = ["exists", "exec", "push"]
`, 0o644)
	write(filepath.Join(kitDir, "origins", "fake", "origin.sh"), cloudAgentOriginScript, 0o755)
	write(filepath.Join(kitDir, "components", "codet", "component.toml"), `
name = "codet"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
probe = "test -f `+marker+`"
install = "install.sh"

[agent]
cli = "codet"
`, 0o644)
	write(filepath.Join(kitDir, "components", "codet", "install.sh"), `#!/usr/bin/env bash
set -e
mkdir -p "`+targetHome+`"
printf 'codet 1.0.0\n' > "`+marker+`"
`, 0o755)

	// The fleet config: one origin instance, one machine, one component.
	write(filepath.Join(configDir, "config.toml"), `
[kit]
version = 1
default_runtime = "bare"

[origins.work]
type = "fake"

[machines.box]
origin = "work"
components = ["codet"]
`, 0o644)
	write(filepath.Join(configDir, "auth.json"), `{"origins":{}}`, 0o600)

	t.Setenv("STRATUM_KIT_DIR", kitDir)
	d, err := config.Load(configDir)
	if err != nil {
		t.Fatal(err)
	}
	m, ok := d.Config.Machines["box"]
	if !ok {
		t.Fatal("the fixture declares no machine named box")
	}
	return d, m, marker
}

// TestCloudAgentPathFromDeclaredMachineToRunningAgent: a machine the config
// declares becomes a host that runs a coding agent.
//
// The three legs are the three the CLI offers: apply installs the
// agent-kind component on the machine, `stratum exec` runs a command on it
// and hands back what the command produced, and `stratum status --live`
// probes the component on the machine and reports it healthy.
func TestCloudAgentPathFromDeclaredMachineToRunningAgent(t *testing.T) {
	d, m, marker := cloudAgentFixture(t)
	steps := []plan.Step{{Kind: plan.KindComponent, Target: "codet"}}

	// Leg one: apply installs the agent on the target.
	if err := applyMachine(d, "box", m, steps, Options{}); err != nil {
		t.Fatalf("applyMachine: %v", err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("the marker on the target: %v", err)
	}

	// Leg two: the exec verb runs a command on the machine. The remote
	// stdout and the remote exit code come back as data, not as an error.
	res, err := Exec(d, ExecOptions{
		Host:    "box",
		Command: []string{"sh", "-c", "printf remote-out; exit 3"},
	})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if res.Stdout != "remote-out" {
		t.Errorf("Stdout = %q, want %q", res.Stdout, "remote-out")
	}
	if res.ExitCode != 3 {
		t.Errorf("ExitCode = %d, want 3", res.ExitCode)
	}

	// Leg three: the live status probes the component on the machine.
	rep, err := status.Live(d, "box")
	if err != nil {
		t.Fatalf("status.Live: %v", err)
	}
	if len(rep.Machines) != 1 {
		t.Fatalf("live status rows = %d, want 1", len(rep.Machines))
	}
	var found bool
	for _, p := range rep.Machines[0].Probes {
		if p.Component != "codet" {
			continue
		}
		found = true
		if !p.OK {
			t.Errorf("probe %q = not ok, want ok (detail %q)", p.Command, p.Detail)
		}
	}
	if !found {
		t.Fatalf("live status has no probe for codet: %+v", rep.Machines[0].Probes)
	}
	if len(rep.Problems) != 0 {
		t.Errorf("live status problems = %v, want none", rep.Problems)
	}
}
