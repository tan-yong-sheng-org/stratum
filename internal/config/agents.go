package config

import (
	"fmt"
	"sort"
	"strings"
)

// Agent selection.
//
// A machine may install ZERO, ONE, or MANY coding agents. Coding agents are
// components with kind = "agent"; there is no separate "agents" axis and no
// separate list to keep in sync with the component list.
//
// Two concepts must not be conflated:
//
//   - installed agents: the agent-kind components on this machine.
//   - preferred agent: the one to use when the operator does not name one.
//
// The preferred agent is optional. It never changes what gets installed.

// TargetAllAgents is the wildcard an agent-aware component uses to mean
// "every agent-kind component installed on this machine".
const TargetAllAgents = "*"

// AgentsOnMachine returns the agent-kind components installed on a machine,
// in component-list order, deduplicated.
//
// A component name that resolves to no manifest is skipped: the validator
// reports that separately, and a helper must not fail the whole fleet
// report over one bad name.
func (d *Doc) AgentsOnMachine(m Machine) []string {
	var out []string
	seen := map[string]bool{}
	for _, name := range m.Components {
		if seen[name] {
			continue
		}
		seen[name] = true
		c := d.Components[name]
		if c == nil || c.Kind != KindAgent {
			continue
		}
		out = append(out, name)
	}
	return out
}

// SortedAgents returns the machine's agents in alphabetical order. Use it
// for reporting; use AgentsOnMachine when component order matters.
func (d *Doc) SortedAgents(m Machine) []string {
	out := d.AgentsOnMachine(m)
	sort.Strings(out)
	return out
}

// hasAgentByCLIName reports whether the machine installs an agent whose
// executable is called cli.
//
// An agent's identity is its executable name, not its component key. A
// namespaced user plugin ("user/pi") still installs the "pi" executable, so
// naming the agent by its CLI name keeps working when a plugin is ejected.
func (d *Doc) hasAgentByCLIName(m Machine, cli string) bool {
	_, ok := d.agentKeyByCLIName(m, cli)
	return ok
}

// agentKeyByCLIName returns the component key of the machine's agent whose
// executable is called cli.
//
// The first agent in the machine's component order wins: two components that
// install the same executable are the same agent wearing different keys.
func (d *Doc) agentKeyByCLIName(m Machine, cli string) (string, bool) {
	for _, name := range d.AgentsOnMachine(m) {
		c := d.Components[name]
		if c == nil {
			continue
		}
		if c.Agent.EffectiveCLI(c.Name) == cli {
			return name, true
		}
	}
	return "", false
}

// agentComponentKey resolves an agent name on a machine to the component key
// that installs it.
//
// The name may be the component's key ("pi", "user/pi") or the agent's CLI
// name ("pi"): both name the same agent, so both resolve to the key that
// carries it.
//
// The CLI name is checked first, matching the validator: an agent's identity
// is its executable name, and a component key that collides with it must not
// shadow that. The component key is only accepted when the machine installs
// it, so a built-in the machine does not carry cannot be picked by name.
//
// A name that is neither form is an error that names both, so a config that
// names the wrong one says so.
func (d *Doc) agentComponentKey(m Machine, name string) (string, error) {
	if key, ok := d.agentKeyByCLIName(m, name); ok {
		return key, nil
	}
	c, ok := d.Components[name]
	switch {
	case !ok:
		return "", fmt.Errorf("%q names neither an agent component key nor the CLI name of an agent installed on this machine", name)
	case c.Kind != KindAgent:
		return "", fmt.Errorf("%q is a %q component, not an agent", name, c.Kind)
	case !contains(m.Components, name):
		return "", fmt.Errorf("%q is an agent component, but it is not installed on this machine", name)
	}
	return name, nil
}

// ResolveAgent picks the agent to use on a machine.
//
// Order, most specific first:
//
//	explicit name (from the caller)
//	  -> machine.default_agent
//	  -> (exactly one agent installed on the machine) -> that one
//	  -> error
//
// There is deliberately no arbitrary fallback. When several agents are
// installed and nothing is configured, guessing picks the wrong agent
// silently, which is worse than an error on a verb the operator types
// deliberately.
//
// The result is a component key. The default agent may be named by its
// component key or by its CLI name, and both resolve to the key that
// installs it, so the caller can look the agent up without guessing.
//
// An explicit name is returned as-is; the caller decides whether to check
// it against the machine's agents.
func (d *Doc) ResolveAgent(m Machine, explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	if m.DefaultAgent != "" {
		key, err := d.agentComponentKey(m, m.DefaultAgent)
		if err != nil {
			return "", fmt.Errorf("default_agent %w", err)
		}
		return key, nil
	}
	agents := d.AgentsOnMachine(m)
	switch len(agents) {
	case 1:
		return agents[0], nil
	case 0:
		return "", fmt.Errorf("no coding agent is installed on this machine")
	default:
		return "", fmt.Errorf(
			"several coding agents are installed (%s); name one explicitly or set default_agent",
			strings.Join(agents, ", "))
	}
}

// ResolveTargets expands a component's `targets` into the agents it applies
// to on one machine.
//
// Two forms, with different missing-target semantics:
//
//   - "*"  every agent-kind component installed on the machine. An absent
//     agent is not an error: a machine with pi and no codex is normal.
//   - a named list  only those agents. A named agent that is NOT installed
//     is an error, because the operator asked for it by name and a typo
//     must not silently do nothing.
//
// An empty `targets` returns no agents and no error: a component without
// targets simply does not target any agent.
// ResolveTargets resolves a component's `targets` field to the agent
// components it applies to on this machine.
//
//   - empty: no targets, returns nil.
//   - "*": every agent-kind component installed on the machine. A machine
//     with no agent yields an empty list, which is not an error - the
//     component simply has nothing to act on.
//   - a comma-separated list of names: each must name an agent component
//     that is installed on the machine. A named target that is missing is
//     an error, because the component explicitly asked for it.
func (d *Doc) ResolveTargets(c *Component, m Machine) ([]string, error) {
	if c == nil || c.Targets == "" {
		return nil, nil
	}
	if c.Targets == TargetAllAgents {
		return d.AgentsOnMachine(m), nil
	}
	names := splitNames(c.Targets)
	installed := map[string]bool{}
	for _, name := range d.AgentsOnMachine(m) {
		installed[name] = true
	}
	for _, name := range names {
		target := d.Components[name]
		switch {
		case target == nil:
			return nil, fmt.Errorf("targets names %q, which is not a component", name)
		case target.Kind != KindAgent:
			return nil, fmt.Errorf("targets names %q, which is a %q component, not an agent", name, target.Kind)
		case !installed[name]:
			return nil, fmt.Errorf("targets names agent %q, which is not installed on this machine", name)
		}
	}
	return names, nil
}

// ExpandAgentList resolves an agent list that may contain the wildcard.
//
// A list of plain names is returned unchanged. A list containing "*" is
// replaced by the machine's installed agents, and any explicit names are
// kept alongside them.
//
// The wildcard is what lets one configure component serve a fleet whose
// machines carry different agent sets, without editing the component when
// an agent is added.
func (d *Doc) ExpandAgentList(list []string, m Machine) []string {
	wildcard := false
	var out []string
	for _, name := range list {
		if name == TargetAllAgents {
			wildcard = true
			continue
		}
		out = append(out, name)
	}
	if !wildcard {
		return out
	}
	installed := d.AgentsOnMachine(m)
	seen := map[string]bool{}
	for _, n := range out {
		seen[n] = true
	}
	for _, n := range installed {
		if !seen[n] {
			out = append(out, n)
			seen[n] = true
		}
	}
	return out
}

// splitNames splits a comma-separated name list, trimming spaces.
func splitNames(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
