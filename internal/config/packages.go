package config

import "sort"

// Packages under their agent.
//
// A package component is an artifact an AGENT installs into itself: the
// agent owns the clone, the dependencies and the settings record, and the
// kit only orders it and asks for it. So a package is not a thing on the
// machine in its own right - it belongs to the agent that installs it.
//
// The owner comes from what the manifest already says: a package names its
// agent with `targets`. Nothing here changes the config format; this is a
// reading of it.

// PackageOwners returns the agents on this machine that install the given
// package component.
//
// The order is the one the kit already resolves targets in: the machine's
// component order for the wildcard, the manifest's own order for a named
// list.
//
// A package that names no agent, or names an agent that is not installed on
// this machine, has no owner: the validator reports that separately, and a
// listing must not fail over one bad manifest.
func (d *Doc) PackageOwners(m Machine, c *Component) []string {
	if c == nil || c.Kind != KindPackage || c.Targets == "" {
		return nil
	}
	if c.Targets == TargetAllAgents {
		return d.AgentsOnMachine(m)
	}
	installed := map[string]bool{}
	for _, name := range d.AgentsOnMachine(m) {
		installed[name] = true
	}
	var out []string
	for _, name := range splitNames(c.Targets) {
		if installed[name] {
			out = append(out, name)
		}
	}
	return out
}

// PackagesOfAgent returns the package components on this machine that the
// given agent installs, in name order.
//
// A package that targets every agent belongs to each of them: every app on
// the machine really does install it.
func (d *Doc) PackagesOfAgent(m Machine, agent string) []string {
	var out []string
	seen := map[string]bool{}
	for _, name := range m.Components {
		if seen[name] {
			continue
		}
		seen[name] = true
		c := d.Components[name]
		if c == nil {
			continue
		}
		for _, owner := range d.PackageOwners(m, c) {
			if owner == agent {
				out = append(out, name)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}
