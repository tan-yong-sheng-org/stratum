package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// The kit ships a browser and a device bridge as components, and ADR-013
// gives a component one way to say what it brings: a top-level capabilities
// array. The names are free-form, so nothing in the code fails when a
// manifest drops one - the capability just stops being discoverable and the
// report says nothing about it. These tests pin the names the fleet asks
// for.
//
// The manifest is read with the same type the kit loads it with, so a
// capability that landed inside the [config] table (a TOML key written
// after the first table header is a key OF that table) is caught here
// instead of silently disappearing from the report.
func TestShippedComponentsDeclareTheirCapabilities(t *testing.T) {
	for _, tc := range []struct {
		component  string
		capability string
	}{
		{"agent-browser", "browser"},
		{"agent-device", "device"},
	} {
		path := filepath.Join("..", "..", "config", "components", tc.component, "component.toml")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("the %s manifest is not present: %v", tc.component, err)
		}
		var c Component
		if err := toml.Unmarshal(data, &c); err != nil {
			t.Fatalf("the %s manifest does not parse: %v", tc.component, err)
		}
		if !c.HasCapability(tc.capability) {
			t.Errorf("the %s component does not declare the capability %q", tc.component, tc.capability)
		}
		if _, nested := c.Config[tc.capability]; nested {
			t.Errorf("the %s component declares %q inside its [config] table, not as a top-level capability",
				tc.component, tc.capability)
		}
	}
}
