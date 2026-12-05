// The merged configuration of one component on one machine.
//
// A component's effective configuration is not just what its manifest
// says: the component's own config.toml overlay, the machine's per-machine
// overrides and the agent-list expansion all apply. Every consumer needs
// the SAME merged result - the installer, the plan, and the drift check -
// so the merge lives here rather than in whichever package happens to need
// it first.

package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

// ComponentConfig returns the merged configuration for one component on one
// machine.
//
// The merge order is:
//
//  1. the component's manifest [config] table
//  2. the component's own config.toml overlay, if it has one
//  3. the machine's per-component overrides, for the keys the component
//     declares as per-machine
//
// The `agents` key is then expanded against the machine's installed agents
// when it contains the wildcard "*", and `agent_clis` is added alongside
// it so a script that has to run an agent's own CLI knows the executable
// name, which the contract declares and which may differ from the
// component name.
func (d *Doc) ComponentConfig(m Machine, c *Component) (map[string]any, error) {
	merged := map[string]any{}
	for k, v := range c.Config {
		merged[k] = v
	}

	path := filepath.Join(d.PluginDir("components", c.Key()), "config.toml")
	if _, err := os.Stat(path); err == nil {
		var overlay struct {
			Config map[string]any `toml:"config"`
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if err := toml.Unmarshal(data, &overlay); err != nil {
			return nil, fmt.Errorf("components/%s/config.toml: %w", c.Name, err)
		}
		for k, v := range overlay.Config {
			merged[k] = v
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	for k, v := range m.Overrides[c.Name] {
		if !contains(c.PerMachine, k) {
			continue
		}
		merged[k] = v
	}

	if list, ok := merged["agents"].([]any); ok {
		names := d.ExpandAgentList(stringList(list), m)
		merged["agents"] = names
		merged["agent_clis"] = d.AgentCLIs(names)
	}
	return merged, nil
}

// AgentCLIs returns the executable name of each named agent, in order.
// An agent with no contract falls back to its component name, which is the
// common case.
func (d *Doc) AgentCLIs(names []string) []string {
	out := make([]string, 0, len(names))
	for _, name := range names {
		c := d.Components[name]
		if c == nil || c.Agent == nil {
			out = append(out, name)
			continue
		}
		out = append(out, c.Agent.EffectiveCLI(name))
	}
	return out
}
