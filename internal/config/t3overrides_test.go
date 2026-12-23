package config

import (
	"path/filepath"
	"testing"
)

// A name can be both a component and a client: t3 is. The override
// table for "t3" then feeds both, and both sides have to accept the
// same key set. config.toml validation already accepts a key that
// either side declares; the client linker rejects a key that is not in
// the CLIENT's list, so a table that config.toml accepts must be
// accepted there too.
func TestT3ClientAcceptsTheComponentsProjectOverrides(t *testing.T) {
	kitDir, err := filepath.Abs(filepath.Join("..", "..", "config"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("STRATUM_KIT_DIR", kitDir)

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
components = ["t3"]
clients = ["t3"]

[machines.box.overrides.t3]
project_path = "~/code/app"
project_title = "app"
project_tracks = "~/shared-libs"

[secrets]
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
		t.Fatalf("load: %v", err)
	}
	comp, ok := d.Components["t3"]
	if !ok {
		t.Fatalf("the t3 component is not registered; have %v", d.Components)
	}
	client, ok := d.Clients["t3"]
	if !ok {
		t.Fatalf("the t3 client is not registered; have %v", d.Clients)
	}
	for _, key := range comp.PerMachine {
		if !contains(client.PerMachine, key) {
			t.Errorf("the t3 component allows the override %q but the t3 client does not; the client linker would reject it", key)
		}
	}
}
