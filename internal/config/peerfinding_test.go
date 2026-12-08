package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPeerFindingDeclaredMachineKeepsItsProfileOrigin: a machine declared in
// config.toml, in a stack that names the same member with a different
// origin. The stack's origin never applies to a declared machine, so the
// machine must keep the profile's origin and load.
func TestPeerFindingDeclaredMachineKeepsItsProfileOrigin(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[profiles.agent-host]
origin = "prod"

[stacks]
enabled = ["fleet"]

[machines.box-a]
profile = "agent-host"
address = "box-a@example.com"
`)
	writeFile(t, filepath.Join(dir, "origins", "instabox", "origin.toml"), `
name = "instabox"
version = "1.0.0"
min_kit_version = 1
cli = "instabox"
verbs = ["exists", "create"]
`)
	writeFile(t, filepath.Join(dir, "stacks", "fleet", "stack.toml"), `
name = "fleet"
version = "1.0.0"
min_kit_version = 1
origin = "staging"
members = ["box-a"]

[machines.box-a]
profile = "agent-host"
`)
	for _, axis := range []string{"origins", "components", "clients"} {
		if err := os.MkdirAll(filepath.Join(dir, axis, "instabox"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	d, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	m := d.Config.Machines["box-a"]
	if m.Origin == nil || *m.Origin != "prod" {
		t.Fatalf("box-a.origin = %v, want prod", m.Origin)
	}
}

// TestPeerFindingASecondStackDropsTheProfile: the first stack creates the
// machine and the second one names the profile for it. The second stack
// contributes to an existing machine, and that path has to carry the
// profile reference over; otherwise it is dropped whole and the machine
// loses the profile's components before the profile is ever expanded.
func TestPeerFindingASecondStackDropsTheProfile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[profiles.agent-host]
origin = "prod"
components = ["tailscale"]

[stacks]
enabled = ["one", "two"]
`)
	writeFile(t, filepath.Join(dir, "origins", "instabox", "origin.toml"), `
name = "instabox"
version = "1.0.0"
min_kit_version = 1
cli = "instabox"
verbs = ["exists", "create"]
`)
	// The first stack creates the machine, with no profile.
	writeFile(t, filepath.Join(dir, "stacks", "one", "stack.toml"), `
name = "one"
version = "1.0.0"
min_kit_version = 1
members = ["box-a"]
`)
	// The second stack names the profile for the same machine.
	writeFile(t, filepath.Join(dir, "stacks", "two", "stack.toml"), `
name = "two"
version = "1.0.0"
min_kit_version = 1
members = ["box-a"]

[machines.box-a]
profile = "agent-host"
`)
	for _, axis := range []string{"origins", "components", "clients"} {
		if err := os.MkdirAll(filepath.Join(dir, axis, "instabox"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	d, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	m := d.Config.Machines["box-a"]
	if m.Profile != "agent-host" {
		t.Fatalf("box-a.profile = %q, want agent-host", m.Profile)
	}
	if strings.Join(m.Components, ",") != "tailscale" {
		t.Fatalf("box-a.components = %v, want [tailscale]", m.Components)
	}
}
