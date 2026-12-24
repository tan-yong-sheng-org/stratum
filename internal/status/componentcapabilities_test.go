package status

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestStatusShowsComponentCapabilities covers the ADR-013 surface: status
// reports which capabilities the machine's components declare and which
// component provides each, apart from the agent capabilities.
func TestStatusShowsComponentCapabilities(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1
default_runtime = "bare"

[machines.box]
origin = "local"
components = ["agent-device"]
`)
	write(t, filepath.Join(dir, "origins", "local", "origin.toml"), `
name = "local"
version = "1.0.0"
min_kit_version = 1
verbs = ["exists"]
`)
	write(t, filepath.Join(dir, "components", "agent-device", "component.toml"), `
name = "agent-device"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
install_version = "latest"
install = "install.sh"
capabilities = ["device"]
`)
	d := load(t, dir)
	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	m := r.Machines[0]
	joined := strings.Join(m.ComponentCapabilities, " ")
	if !strings.Contains(joined, "device:agent-device") {
		t.Errorf("component capabilities = %v, want device:agent-device", m.ComponentCapabilities)
	}
	// The agent capability field keeps its own meaning: a machine with no
	// agent reports no agent capabilities.
	if len(m.Capabilities) != 0 {
		t.Errorf("a machine with no agents must not report agent capabilities: %v", m.Capabilities)
	}
}

// TestStatusOmitsComponentCapabilitiesWithoutCapabilities covers the
// negative: a component that declares no capability adds no line.
func TestStatusOmitsComponentCapabilitiesWithoutCapabilities(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1
default_runtime = "bare"

[machines.box]
origin = "local"
components = ["agent-device"]
`)
	write(t, filepath.Join(dir, "origins", "local", "origin.toml"), `
name = "local"
version = "1.0.0"
min_kit_version = 1
verbs = ["exists"]
`)
	write(t, filepath.Join(dir, "components", "agent-device", "component.toml"), `
name = "agent-device"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
install_version = "latest"
install = "install.sh"
`)
	d := load(t, dir)
	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Machines[0].ComponentCapabilities; len(got) != 0 {
		t.Errorf("a component with no capabilities must report none: %v", got)
	}
}
