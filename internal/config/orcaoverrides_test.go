package config

import (
	"path/filepath"
	"strings"
	"testing"
)

// The port, whether the service runs at all, and the pairing address
// are the values that differ between hosts, so a fleet has to be able
// to override them per machine. The manifest's per_machine list is what
// config validation checks an override against, so without it every
// per-machine override is a config error.
func TestOrcaAcceptsPerMachineOverrides(t *testing.T) {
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
components = ["orca"]

[machines.box.overrides.orca]
port = 7777
service = false
pairing_address = "box.example.internal"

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
	comp, ok := d.Components["orca"]
	if !ok {
		t.Fatalf("the orca component is not registered; have %v", d.Components)
	}
	for _, key := range []string{"port", "service", "pairing_address"} {
		found := false
		for _, k := range comp.PerMachine {
			if k == key {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%q is not in the orca component's per_machine list; have %v", key, comp.PerMachine)
		}
	}

	// The list has to be accepted by validation too, not just present
	// on the loaded component. Load skips the cross-reference check, so
	// a test that only reads PerMachine passes even when validation
	// rejects every one of these overrides.
	for _, p := range Validate(dir) {
		if strings.Contains(p.Msg, "overrides.orca") {
			t.Errorf("validation rejects a declared per-machine override: %s", p.Msg)
		}
	}
}

// A key that is NOT declared per_machine must still be rejected, so
// the list is a real allowlist and not a blanket.
func TestOrcaRejectsAnUndeclaredOverride(t *testing.T) {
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
components = ["orca"]

[machines.box.overrides.orca]
not_a_real_key = "x"

[secrets]
`)
	writeFile(t, filepath.Join(dir, "origins", "instabox", "origin.toml"), `
name = "instabox"
version = "1.0.0"
min_kit_version = 1
cli = "instabox"
verbs = ["exists", "create"]
`)

	// The override check lives in the cross-reference validation, which
	// Validate runs and Load does not.
	problems := Validate(dir)
	for _, p := range problems {
		if strings.Contains(p.Msg, "not_a_real_key") {
			return
		}
	}
	t.Fatalf("an undeclared override was accepted; problems: %v", problems)
}
