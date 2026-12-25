package config

import (
	"sort"
	"strings"
)

// Component capabilities.
//
// A component can offer a machine something another component wants: a
// device bridge, a browser, a sandbox. Until now the only capability
// carrier was the agent contract, which lives inside the `[agent]` block
// and so could only describe an agent. A non-agent component had nowhere
// to say what it brings.
//
// The names are free-form, exactly like the agent contract's capabilities
// (ADR-009). The kit carries an unknown name through unchanged, so a
// plugin can add its own without a kit change.

// HasCapability reports whether the component declares the given capability.
//
// The comparison is case-insensitive and ignores surrounding whitespace, so
// a manifest does not have to be pedantic about casing. An empty query
// matches nothing: a blank name says nothing, so it satisfies nothing.
func (c *Component) HasCapability(name string) bool {
	if c == nil {
		return false
	}
	want := strings.ToLower(strings.TrimSpace(name))
	if want == "" {
		return false
	}
	for _, have := range c.Capabilities {
		if strings.ToLower(strings.TrimSpace(have)) == want {
			return true
		}
	}
	return false
}

// ComponentCapabilityReport describes, for one capability, which components
// on a machine offer it. It is the component-side counterpart to
// AgentCapabilityReport: one line per capability, the providers behind it.
type ComponentCapabilityReport struct {
	Capability string
	Providers  []string
}

// ComponentCapabilities lists every capability the components on the machine
// declare, with the components that offer each, sorted for stable output.
//
// A component name that resolves to no manifest is skipped: the validator
// reports that separately, and a report must not fail over one bad name.
func (d *Doc) ComponentCapabilities(m Machine) []ComponentCapabilityReport {
	seen := map[string][]string{}
	for _, name := range m.Components {
		c := d.Components[name]
		if c == nil {
			continue
		}
		for _, cap := range c.Capabilities {
			key := strings.ToLower(strings.TrimSpace(cap))
			if key == "" {
				continue
			}
			if !contains(seen[key], name) {
				seen[key] = append(seen[key], name)
			}
		}
	}
	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]ComponentCapabilityReport, 0, len(keys))
	for _, k := range keys {
		providers := seen[k]
		// The providers are sorted too: the machine's component order is an
		// implementation detail of the plan, and two machines with the same
		// components must report the same capability line.
		sort.Strings(providers)
		out = append(out, ComponentCapabilityReport{Capability: k, Providers: providers})
	}
	return out
}
