package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// profileFixture writes a config directory with one profile and two
// machines that inherit it, one of which adds a component of its own.
//
// The fixture's config.toml is minimal: the profile behaviour does not
// need a real origin plugin.
func profileFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write := func(rel, body string) {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("config.toml", `
[kit]
version = 1
default_runtime = "bare"

[profiles.agent-host]
components = ["tailscale", "magpie"]
agents = ["pi"]
clients = ["t3"]
default_agent = "pi"

[machines.box]
profile = "agent-host"
address = "box@example.com"
components = ["t3"]

[machines.laptop]
profile = "agent-host"
address = "laptop@example.com"
`)
	// Plugin directories make the fixture self-contained, so KitDir does
	// not fall back to ~/.stratum/kit.
	for _, axis := range []string{"origins", "components", "clients"} {
		if err := os.MkdirAll(filepath.Join(dir, axis, "instabox"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestAProfileAddsItsComponentsToTheMachine: a machine that names a
// profile gets the profile's components plus its own.
func TestAProfileAddsItsComponentsToTheMachine(t *testing.T) {
	doc, err := Load(profileFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	box := doc.Config.Machines["box"]
	want := []string{"tailscale", "magpie", "pi", "t3"}
	if strings.Join(box.Components, ",") != strings.Join(want, ",") {
		t.Fatalf("box components = %v, want %v", box.Components, want)
	}
	if strings.Join(box.Clients, ",") != "t3" {
		t.Fatalf("box clients = %v, want [t3]", box.Clients)
	}
	if box.DefaultAgent != "pi" {
		t.Fatalf("box default_agent = %q, want pi", box.DefaultAgent)
	}
}

// TestAProfileDoesNotDuplicateAComponentTheMachineAlreadyHas: a machine
// that names a component the profile also names gets it once.
func TestAProfileDoesNotDuplicateAComponentTheMachineAlreadyHas(t *testing.T) {
	dir := profileFixture(t)
	path := filepath.Join(dir, "config.toml")
	data, _ := os.ReadFile(path)
	writeFile(t, path, strings.Replace(string(data),
		`components = ["t3"]`, `components = ["t3", "magpie"]`, 1))

	doc, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	box := doc.Config.Machines["box"]
	seen := map[string]int{}
	for _, c := range box.Components {
		seen[c]++
	}
	if seen["magpie"] != 1 {
		t.Fatalf("magpie appears %d times in %v, want once", seen["magpie"], box.Components)
	}
}

// TestAMachineOwnsFieldWinsOverTheProfile: a machine that names its own
// runtime keeps it. The profile is the default, not the override.
func TestAMachineOwnsFieldWinsOverTheProfile(t *testing.T) {
	dir := profileFixture(t)
	path := filepath.Join(dir, "config.toml")
	data, _ := os.ReadFile(path)
	data = []byte(strings.Replace(string(data), "[profiles.agent-host]", "[profiles.agent-host]\nruntime = \"podman\"", 1))
	data = []byte(strings.Replace(string(data),
		"[machines.box]\nprofile = \"agent-host\"", "[machines.box]\nprofile = \"agent-host\"\nruntime = \"docker\"", 1))
	writeFile(t, path, string(data))

	doc, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := doc.Config.Machines["box"].Runtime; got != "docker" {
		t.Fatalf("box runtime = %q, want docker", got)
	}
	// The machine that names nothing keeps the profile's runtime.
	if got := doc.Config.Machines["laptop"].Runtime; got != "podman" {
		t.Fatalf("laptop runtime = %q, want podman", got)
	}
}

// TestAnUnknownProfileIsReportedWithItsMachines: an unknown profile name
// is a config error, and the message names the machines that inherit it,
// so the operator sees the blast radius.
func TestAnUnknownProfileIsReportedWithItsMachines(t *testing.T) {
	dir := profileFixture(t)
	path := filepath.Join(dir, "config.toml")
	data, _ := os.ReadFile(path)
	writeFile(t, path, strings.Replace(string(data),
		`profile = "agent-host"`, `profile = "ghost"`, -1))

	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, `profile = "ghost"`) && strings.Contains(p.Msg, "not a profile") {
			found = true
		}
	}
	if !found {
		t.Fatalf("problems = %v, want one about the unknown profile", problems)
	}
}

// TestProfileMachinesListsTheInheritors: the helper that names the
// machines inheriting a profile.
func TestProfileMachinesListsTheInheritors(t *testing.T) {
	doc, err := Load(profileFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(doc.ProfileMachines("agent-host"), ",")
	if got != "box,laptop" {
		t.Fatalf("inheritors = %q, want box,laptop", got)
	}
}

// TestAStackMemberKeepsItsProfile: a stack member that names a profile
// inherits it. The stack merge copies the member's overrides, and a
// dropped profile field would silently omit the profile's components.
func TestAStackMemberKeepsItsProfile(t *testing.T) {
	dir := profileFixture(t)
	writeFile(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1
default_runtime = "bare"

[profiles.agent-host]
components = ["tailscale"]
clients = ["t3"]

[stacks]
enabled = ["fleet"]

[machines.laptop]
address = "laptop@example.com"
`)
	for _, axis := range []string{"origins", "components", "clients"} {
		if err := os.MkdirAll(filepath.Join(dir, axis, "instabox"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(dir, "stacks", "fleet", "stack.toml"), `
name = "fleet"
version = "1.0.0"
min_kit_version = 1
members = ["box-a"]

[machines.box-a]
profile = "agent-host"
`)

	doc, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	m, ok := doc.Config.Machines["box-a"]
	if !ok {
		t.Fatalf("stack did not create box-a; have %v", doc.Config.Machines)
	}
	if m.Profile != "agent-host" {
		t.Fatalf("box-a.profile = %q, want agent-host", m.Profile)
	}
	if strings.Join(m.Components, ",") != "tailscale" {
		t.Fatalf("box-a.components = %v, want [tailscale]", m.Components)
	}
	if strings.Join(m.Clients, ",") != "t3" {
		t.Fatalf("box-a.clients = %v, want [t3]", m.Clients)
	}
}
