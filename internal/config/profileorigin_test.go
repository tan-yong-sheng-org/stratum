package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAStackOriginConflictsWithTheProfileOrigin: a stack member that names a
// profile, in a stack that sets an origin of its own, must not silently take
// the stack's origin when the profile names a different one.
func TestAStackOriginConflictsWithTheProfileOrigin(t *testing.T) {
	dir := profileOriginFixture(t, "prod", "staging")
	_, err := Load(dir)
	if err == nil {
		t.Fatal("Load succeeded; want an origin conflict error")
	}
	msg := err.Error()
	for _, want := range []string{"staging", "prod", "agent-host"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("error %q does not name %q", msg, want)
		}
	}
}

// TestAStackOriginThatMatchesTheProfileOriginIsFine: the same origins are not
// a conflict.
func TestAStackOriginThatMatchesTheProfileOriginIsFine(t *testing.T) {
	dir := profileOriginFixture(t, "staging", "staging")
	d, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	m, ok := d.Config.Machines["box-a"]
	if !ok {
		t.Fatalf("stack did not create box-a; have %v", d.Config.Machines)
	}
	if m.Origin == nil || *m.Origin != "staging" {
		t.Fatalf("box-a.origin = %v, want staging", m.Origin)
	}
}

// TestAMachineOriginBeatsBothTheStackAndTheProfile: a member that names an
// origin of its own keeps it, and neither the stack nor the profile conflicts
// with it.
func TestAMachineOriginBeatsBothTheStackAndTheProfile(t *testing.T) {
	dir := profileOriginFixture(t, "prod", "staging")
	// Give the member its own origin, which is what the operator wrote.
	path := filepath.Join(dir, "stacks", "fleet", "stack.toml")
	body := readFile(t, path)
	body = strings.Replace(body, `profile = "agent-host"`, "profile = \"agent-host\"\norigin = \"own\"", 1)
	writeFile(t, path, body)

	d, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	m, ok := d.Config.Machines["box-a"]
	if !ok {
		t.Fatalf("stack did not create box-a; have %v", d.Config.Machines)
	}
	if m.Origin == nil || *m.Origin != "own" {
		t.Fatalf("box-a.origin = %v, want own", m.Origin)
	}
}

// profileOriginFixture writes a config whose profile names one origin and a
// stack that names another, with a member that inherits the profile.
func profileOriginFixture(t *testing.T, profileOrigin, stackOrigin string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[profiles.agent-host]
origin = "`+profileOrigin+`"

[stacks]
enabled = ["fleet"]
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
origin = "`+stackOrigin+`"
members = ["box-a"]

[machines.box-a]
profile = "agent-host"
`)
	for _, axis := range []string{"origins", "components", "clients"} {
		if err := os.MkdirAll(filepath.Join(dir, axis, "instabox"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
