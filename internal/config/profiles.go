// Machine profiles: a reusable set of components, agents and origin
// defaults that machines inherit.
//
// Every machine in a fleet tends to carry the same component list, and
// writing it out N times means adding one component is N edits, and a
// machine that misses an edit silently diverges. A profile declares the
// common shape once; a machine names it and says only what is different.
//
// A profile is a plain list, not a hierarchy: it composes lists and does
// not inherit from another profile. That keeps the resolution a single
// merge with no cycle to detect.
//
// The machine's own fields win over the profile's. Lists are the
// exception in one direction only: the profile's components, clients,
// agents and secrets are ADDED to the machine's, because a machine that
// names a profile means "these plus mine". Every other field replaces.

package config

import (
	"fmt"
	"sort"
	"strings"
)

// expandProfiles folds every machine's profile into the machine itself.
//
// It runs at load time, before validation, so a validation message can
// say what the machine actually resolved to. A machine naming a profile
// that does not exist is left alone here: the validator reports it with
// the list of the machines that inherit it.
func (d *Doc) expandProfiles() {
	if len(d.Config.Profiles) == 0 {
		return
	}
	for name, m := range d.Config.Machines {
		if m.Profile == "" {
			continue
		}
		p, ok := d.Config.Profiles[m.Profile]
		if !ok {
			// The validator reports the unknown profile. Leaving the
			// machine untouched keeps the message about the reference
			// rather than about a half-merged machine.
			continue
		}
		d.Config.Machines[name] = p.applyTo(m)
	}
}

// applyTo folds a profile into a machine.
//
// The profile's lists come first and the machine's own follow, so the
// order is stable and the machine's entries are the ones that come last.
// The machine's scalar fields replace the profile's.
func (p Profile) applyTo(m Machine) Machine {
	out := m
	out.Components = unionLists(p.Components, p.Agents, m.Components)
	out.Clients = unionLists(p.Clients, nil, m.Clients)
	out.Secrets = unionLists(p.Secrets, nil, m.Secrets)
	if out.Runtime == "" {
		out.Runtime = p.Runtime
	}
	if out.DefaultAgent == "" {
		out.DefaultAgent = p.DefaultAgent
	}
	if out.Origin == nil && p.Origin != "" {
		origin := p.Origin
		out.Origin = &origin
	}
	return out
}

// unionLists joins lists into one, dropping duplicates and keeping the
// first occurrence of each name.
//
// The order is the order the names were declared in, so a plan that
// prints the components reads in the operator's order rather than in a
// sorted one: a component's position in the list is a choice.
func unionLists(lists ...[]string) []string {
	var out []string
	seen := map[string]bool{}
	for _, list := range lists {
		for _, name := range list {
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

// ProfileMachines returns the machines that inherit the named profile,
// sorted by name.
//
// It is how the validator says "these machines inherit it", so an unknown
// profile name comes with the list of the machines that will not resolve.
func (d *Doc) ProfileMachines(profile string) []string {
	var out []string
	for name, m := range d.Config.Machines {
		if m.Profile == profile {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// profileRefs reports the problems in the profile references.
//
// An unknown profile name is the one problem worth reporting: the machine
// inherits nothing, so it silently runs without the components the
// operator expected. The message names the machines that inherit it, so
// the operator sees the blast radius rather than one machine at a time.
func (d *Doc) profileRefs() []Problem {
	var problems []Problem
	for _, name := range sortedKeys(d.Config.Machines) {
		m := d.Config.Machines[name]
		if m.Profile == "" {
			continue
		}
		if _, ok := d.Config.Profiles[m.Profile]; ok {
			continue
		}
		inheritors := d.ProfileMachines(m.Profile)
		problems = append(problems, Problem{"config.toml",
			fmt.Sprintf("machines.%s.profile = %q, which is not a profile", name, m.Profile)})
		if len(inheritors) > 1 {
			problems = append(problems, Problem{"config.toml",
				fmt.Sprintf("profile %q is inherited by %d machines: %s",
					m.Profile, len(inheritors), strings.Join(inheritors, ", "))})
		}
	}
	return problems
}
