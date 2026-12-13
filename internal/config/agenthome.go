// Agent-home isolation.
//
// An agent's configuration lives in its home, which the agent contract
// describes. A client may launch the same agent with a private home under
// its own state, so configuration stratum wrote to the user's home becomes
// invisible to the agent. The kit joins the agent contract, T3's enabled
// provider list, and the components that configure the agent to report that
// gap without writing into T3-managed state.

package config

import "sort"

// AgentHomeGap is one agent whose home T3 isolates while stratum also
// configures it on the machine.
type AgentHomeGap struct {
	// Agent is the agent component's name.
	Agent string

	// Client is the client component that launches the agent.
	Client string

	// Written is the directory stratum writes, from the agent's contract.
	Written string

	// Isolated is the agent's home when T3 launches it with an isolated
	// home, as declared by `client_home`.
	Isolated string
}

// AgentsStratumConfigures returns the agent components on this machine that
// some component acts on: a configure component's expanded `agents` list,
// and a sync or package component's resolved `targets`.
func (d *Doc) AgentsStratumConfigures(m Machine) []string {
	found := map[string]bool{}

	for _, name := range m.Components {
		c := d.Components[name]
		if c == nil {
			continue
		}
		switch c.Kind {
		case KindConfigure:
			merged, err := d.ComponentConfig(m, c)
			if err != nil {
				continue
			}
			for _, agent := range d.ExpandAgentList(stringList(merged["agents"]), m) {
				found[agent] = true
			}
		case KindSync, KindPackage:
			targets, err := d.ResolveTargets(c, m)
			if err != nil {
				continue
			}
			for _, agent := range targets {
				found[agent] = true
			}
		}
	}

	out := make([]string, 0, len(found))
	for agent := range found {
		out = append(out, agent)
	}
	sort.Strings(out)
	return out
}

// providerDriverNames returns the driver names of an enable_providers
// value. The value is either a list of driver names or a list of tables
// carrying a driver and an environment array (issue #82), so a table
// entry is read by its `driver` key. A table without one names nothing.
func providerDriverNames(v any) []string {
	items, ok := v.([]any)
	if !ok {
		return stringList(v)
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		switch entry := item.(type) {
		case string:
			if entry != "" {
				out = append(out, entry)
			}
		case map[string]any:
			driver, _ := entry["driver"].(string)
			if driver != "" {
				out = append(out, driver)
			}
		}
	}
	return out
}

// AgentHomeGaps returns agents installed and configured on the machine that
// T3 enables as provider instances and whose contract declares an isolated
// home. Provider instance names in `enable_providers` match agent component
// names. The agent contract declares `client_home` as the absolute path the
// client uses for that instance's home.
func (d *Doc) AgentHomeGaps(m Machine) []AgentHomeGap {
	t3 := d.Components["t3"]
	if t3 == nil || !contains(m.Components, t3.Name) {
		return nil
	}

	t3Config, err := d.ComponentConfig(m, t3)
	if err != nil {
		return nil
	}

	configured := map[string]bool{}
	for _, agent := range d.AgentsStratumConfigures(m) {
		configured[agent] = true
	}
	installed := map[string]bool{}
	for _, agent := range d.AgentsOnMachine(m) {
		installed[agent] = true
	}

	var gaps []AgentHomeGap
	for _, agentName := range providerDriverNames(t3Config["enable_providers"]) {
		if !installed[agentName] || !configured[agentName] {
			continue
		}
		agent := d.Components[agentName]
		if agent == nil || agent.Agent == nil || !agent.Agent.IsolatesHome() {
			continue
		}
		gaps = append(gaps, AgentHomeGap{
			Agent:    agentName,
			Client:   t3.Name,
			Written:  agent.Agent.ConfigDir,
			Isolated: agent.Agent.ClientHome,
		})
	}

	sort.Slice(gaps, func(i, j int) bool { return gaps[i].Agent < gaps[j].Agent })
	return gaps
}
