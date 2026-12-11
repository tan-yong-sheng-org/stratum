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

// TestPeerFindingADeclaredMachineKeepsItsOwnOrigin: a machine declared in
// config.toml with an origin of its own, in a stack whose member names a
// profile that names a different origin.
//
// The stack contributes components and clients to a declared machine; it
// does not set that machine's origin, and it does not apply the member's
// profile to it either. So neither the stack's origin nor the profile's
// origin competes with the machine's own, and the load must succeed.
func TestPeerFindingADeclaredMachineKeepsItsOwnOrigin(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[profiles.agent-host]
origin = "staging"

[stacks]
enabled = ["fleet"]

[machines.box-a]
origin = "prod"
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

// TestPeerFindingASecondStackDoesNotRejudgeTheOrigin: the first stack
// creates the machine with an origin, and the second one names a profile
// with a different origin.
//
// The second stack contributes to a machine that already exists, so it does
// not set that machine's origin. The machine keeps the origin the first
// stack gave it, and the profile's origin is dropped by the ordinary rule
// that a machine's own origin wins. Nothing competes for the origin, so the
// load must succeed.
func TestPeerFindingASecondStackDoesNotRejudgeTheOrigin(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[profiles.agent-host]
origin = "staging"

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
	writeFile(t, filepath.Join(dir, "stacks", "one", "stack.toml"), `
name = "one"
version = "1.0.0"
min_kit_version = 1
origin = "prod"
members = ["box-a"]
`)
	writeFile(t, filepath.Join(dir, "stacks", "two", "stack.toml"), `
name = "two"
version = "1.0.0"
min_kit_version = 1
origin = "prod"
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
