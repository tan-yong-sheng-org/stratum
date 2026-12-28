package config

import (
	"strings"
	"testing"
)

// --- HasCapability ---------------------------------------------------------

func TestComponentHasCapability(t *testing.T) {
	c := &Component{Capabilities: []string{"device", "Browser", "  sandbox  "}}
	for _, want := range []string{"device", "browser", "sandbox", "DEVICE", "Browser"} {
		if !c.HasCapability(want) {
			t.Errorf("HasCapability(%q) = false, want true", want)
		}
	}
	for _, want := range []string{"", "shell"} {
		if c.HasCapability(want) {
			t.Errorf("HasCapability(%q) = true, want false", want)
		}
	}
	var nilComp *Component
	if nilComp.HasCapability("device") {
		t.Error("a nil component must not claim a capability")
	}
	blank := &Component{Capabilities: []string{"  "}}
	if blank.HasCapability("") {
		t.Error("an empty query must not match a blank capability name")
	}
}

// --- ComponentCapabilities -------------------------------------------------

func TestComponentCapabilitiesListsProviders(t *testing.T) {
	d := Doc{Components: map[string]*Component{
		"agent-device": {Name: "agent-device", Kind: KindInstall, Capabilities: []string{"device"}},
		"ego-browser":  {Name: "ego-browser", Kind: KindInstall, Capabilities: []string{"browser", "device"}},
		"pi":           {Name: "pi", Kind: KindAgent},
	}}
	m := Machine{Components: []string{"agent-device", "ego-browser", "pi"}}

	got := d.ComponentCapabilities(m)
	if len(got) != 2 {
		t.Fatalf("ComponentCapabilities = %d entries, want 2", len(got))
	}
	if got[0].Capability != "browser" || got[1].Capability != "device" {
		t.Errorf("capabilities = %q, %q, want browser, device (sorted)",
			got[0].Capability, got[1].Capability)
	}
	if strings.Join(got[0].Providers, ",") != "ego-browser" {
		t.Errorf("browser providers = %v, want [ego-browser]", got[0].Providers)
	}
	if strings.Join(got[1].Providers, ",") != "agent-device,ego-browser" {
		t.Errorf("device providers = %v, want [agent-device ego-browser]", got[1].Providers)
	}

	// The machine's component order is an implementation detail of the plan.
	// Two machines with the same components must report the same line.
	reversed := Machine{Components: []string{"pi", "ego-browser", "agent-device"}}
	other := d.ComponentCapabilities(reversed)
	if strings.Join(other[1].Providers, ",") != "agent-device,ego-browser" {
		t.Errorf("device providers = %v, want [agent-device ego-browser] regardless of component order",
			other[1].Providers)
	}
}

func TestComponentCapabilitiesSkipsUnknownComponents(t *testing.T) {
	d := Doc{Components: map[string]*Component{
		"agent-device": {Name: "agent-device", Kind: KindInstall, Capabilities: []string{"device"}},
	}}
	m := Machine{Components: []string{"agent-device", "not-installed"}}

	got := d.ComponentCapabilities(m)
	if len(got) != 1 || got[0].Capability != "device" {
		t.Fatalf("ComponentCapabilities = %v, want one device entry", got)
	}
}

func TestComponentCapabilitiesIgnoresEmptyNames(t *testing.T) {
	d := Doc{Components: map[string]*Component{
		"blank": {Name: "blank", Kind: KindInstall, Capabilities: []string{"  "}},
	}}
	if got := d.ComponentCapabilities(Machine{Components: []string{"blank"}}); len(got) != 0 {
		t.Errorf("ComponentCapabilities = %v, want none", got)
	}
}

// --- validation ------------------------------------------------------------

func TestComponentCapabilitiesValidation(t *testing.T) {
	tests := []struct {
		name string
		caps []string
		want string
	}{
		{"empty name", []string{"device", "  "}, "capabilities holds an empty name"},
		{"duplicate name", []string{"device", "Device"}, `capabilities declares "Device" twice`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Doc{Config: &Config{}, Components: map[string]*Component{
				"thing": {Name: "thing", Kind: KindInstall, Capabilities: tt.caps},
			}}
			var found bool
			for _, p := range d.componentRefs() {
				if strings.Contains(p.Msg, tt.want) {
					found = true
				}
			}
			if !found {
				t.Errorf("componentRefs did not report %q, got %v", tt.want, d.componentRefs())
			}
		})
	}
}

func TestComponentCapabilitiesValidationAcceptsDistinctNames(t *testing.T) {
	d := Doc{Config: &Config{}, Components: map[string]*Component{
		"thing": {Name: "thing", Kind: KindInstall, Capabilities: []string{"device", "browser"}},
	}}
	for _, p := range d.componentRefs() {
		if strings.Contains(p.Msg, "capabilities") {
			t.Errorf("componentRefs reported %q for valid capability names", p.Msg)
		}
	}
}
