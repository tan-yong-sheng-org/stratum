package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestAStackCreatesAMachineWhenTheConfigDeclaresNone: a config whose machines
// all come from a stack has no [machines] section at all, so the machine map
// is nil. The stack assigns into it, and a nil map panics.
func TestAStackCreatesAMachineWhenTheConfigDeclaresNone(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[origins.work]
type = "instabox"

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
origin = "work"
members = ["box-a"]
`)

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	m, ok := d.Config.Machines["box-a"]
	if !ok {
		t.Fatalf("stack did not create box-a; have %v", d.Config.Machines)
	}
	if m.Origin == nil || *m.Origin != "work" {
		t.Fatalf("box-a.origin = %v, want work", m.Origin)
	}
}

// TestTheMachineMapIsUsableWithoutAMachinesSection: the map is allocated even
// when nothing puts an entry in it, so later code can assign into it.
func TestTheMachineMapIsUsableWithoutAMachinesSection(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1
`)
	writeFile(t, filepath.Join(dir, "origins", "instabox", "origin.toml"), `
name = "instabox"
version = "1.0.0"
min_kit_version = 1
cli = "instabox"
verbs = ["exists", "create"]
`)

	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if d.Config.Machines == nil {
		t.Fatal("machine map is nil; assigning into it panics")
	}
	d.Config.Machines["box-a"] = Machine{Address: "box@example.com"}
	if _, ok := d.Config.Machines["box-a"]; !ok {
		t.Fatal("assignment into the machine map was lost")
	}
	if _, err := os.Stat(filepath.Join(dir, "config.toml")); err != nil {
		t.Fatal(err)
	}
}
