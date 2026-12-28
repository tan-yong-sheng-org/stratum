package config

import (
	"fmt"
	"strings"
)

// SyncDestination resolves a sync component's destination against the agent
// named by target.
//
// The resolved path comes back in path. When the agent does not declare a
// place the destination names, that field comes back in missing: the agent
// cannot take the tree, and the caller decides whether to skip the agent or
// to fail. A destination that is malformed, or that names a field no agent
// contract has, is an error - that is a config bug, and it stays loud.
//
// The distinction matters because a wildcard sync runs once per agent on the
// machine, and the agents do not all declare the same directories. An agent
// with no skills_dir cannot receive a tree into one; that is a fact about
// the agent, and the sync leaves it out.
func (d *Doc) SyncDestination(c *Component, target string) (path string, missing string, err error) {
	dest := c.Destination
	if target == "" {
		return dest, "", nil
	}
	agent := d.Components[target]
	if agent == nil || agent.Agent == nil {
		return "", "", fmt.Errorf("sync target %q is not an agent component", target)
	}
	for {
		start := strings.Index(dest, "{target.")
		if start < 0 {
			break
		}
		end := strings.Index(dest[start:], "}")
		if end < 0 {
			return "", "", fmt.Errorf("sync destination %q has an unclosed {target. placeholder", c.Destination)
		}
		end += start
		field := dest[start+len("{target.") : end]
		value, known := agentSyncValue(agent.Agent, field)
		if !known {
			return "", "", fmt.Errorf("sync destination %q references unknown target field %q", c.Destination, field)
		}
		if value == "" {
			return "", field, nil
		}
		// A sync destination is a directory: the remote script makes it
		// one and unpacks a tree into it. config_path is the agent's own
		// configuration FILE, so naming it here would have the sync
		// treat that file as a directory - and in mirror mode delete
		// what it finds inside it.
		if field == "config_path" {
			return "", "", fmt.Errorf("sync destination %q uses %q, which is a file; the destination must be a directory (use config_dir, or a path under it)", c.Destination, field)
		}
		dest = dest[:start] + value + dest[end+1:]
	}
	return dest, "", nil
}

// agentSyncValue returns the value the named agent gives the field, and
// whether the field is one an agent contract has at all.
//
// The list of fields is closed: a destination naming anything else is a
// config bug, and it must not be mistaken for an agent that merely does not
// declare a place.
func agentSyncValue(a *AgentContract, field string) (string, bool) {
	switch field {
	case "config_dir":
		return a.ConfigDir, true
	case "config_path":
		return a.ConfigPath, true
	case "extensions_dir":
		return a.ExtensionsDir, true
	case "dotfiles_dir":
		return a.DotfilesDir, true
	case "skills_dir":
		return a.SkillsDir, true
	case "route":
		return a.Route, true
	case "route_probe":
		return a.RouteProbe, true
	}
	return "", false
}
