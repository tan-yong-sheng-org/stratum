// Package plan turns a loaded configuration into an ordered list of steps,
// without doing anything. It is the dry run every other verb builds on.
package plan

import (
	"fmt"
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// Kind is what a step acts on.
type Kind string

const (
	KindOrigin    Kind = "origin"
	KindComponent Kind = "component"
	KindClient    Kind = "client"
)

// Step is one action a deploy would take.
type Step struct {
	Machine string `json:"machine"`
	Kind    Kind   `json:"kind"`
	Target  string `json:"target"`
	Action  string `json:"action"`
	Detail  string `json:"detail,omitempty"`
	// Owners names where this step came from: config.toml for a hand-declared
	// entry, plus any stacks that contribute it. Empty when no stack is
	// enabled.
	Owners []string `json:"owners,omitempty"`
}

// Options narrows a plan.
type Options struct {
	Host string // only plan this machine
}

// Build returns the ordered steps for every selected machine.
func Build(d *config.Doc, opts Options) ([]Step, error) {
	machines := machineNames(d)
	if opts.Host != "" {
		if _, ok := d.Config.Machines[opts.Host]; !ok {
			return nil, fmt.Errorf("no machine named %q", opts.Host)
		}
		machines = []string{opts.Host}
	}

	var steps []Step
	for _, name := range machines {
		m := d.Config.Machines[name]
		steps = append(steps, originStep(d, name, m))

		ordered, err := orderComponents(d, m.Components)
		if err != nil {
			return nil, fmt.Errorf("machine %s: %w", name, err)
		}
		for _, compName := range ordered {
			c := d.Components[compName]
			detail := componentDetail(d, c, m, d.Config.Kit.DefaultRuntime)
			if compName == "t3" {
				if note := agentHomeNote(d, m, compName); note != "" {
					detail += "; " + note
				}
			}
			steps = append(steps, Step{
				Machine: name,
				Kind:    KindComponent,
				Target:  compName,
				Action:  actionFor(c.Kind),
				Detail:  detail,
				Owners:  owners(d, config.ProvComponent, name, compName),
			})
		}

		for _, clientName := range m.Clients {
			c := d.Clients[clientName]
			if c == nil {
				continue
			}
			steps = append(steps, Step{
				Machine: name,
				Kind:    KindClient,
				Target:  clientName,
				Action:  "link",
				Detail:  "via " + clientName + " on the control plane",
				Owners:  owners(d, config.ProvClient, name, clientName),
			})
		}
	}
	return steps, nil
}

// owners reports who contributed a step: config.toml for a hand-declared
// entry, plus any stacks that claim it.
func owners(d *config.Doc, kind, machine, target string) []string {
	if d.Provenance == nil {
		return nil
	}
	return d.Provenance.Owners(config.Ref{Kind: kind, Machine: machine, Target: target})
}

// originStep describes how the machine comes to exist.
func originStep(d *config.Doc, name string, m config.Machine) Step {
	if m.Origin == nil {
		return Step{Machine: name, Kind: KindOrigin, Target: "ssh", Action: "reach", Detail: m.Address,
			Owners: owners(d, config.ProvMachine, name, "")}
	}
	inst := d.Config.Origins[*m.Origin]
	detail := "origin " + inst.Type
	// Say whether the origin can snapshot a machine: a fleet that mixes
	// snapshot-capable and plain origins must be visible in the plan.
	if plugin := d.Origins[inst.Type]; plugin != nil {
		if plugin.HasCapability("snapshots") {
			detail += " (snapshots)"
		} else {
			detail += " (no snapshots)"
		}
	}
	// Show the merged origin settings that differ from the instance
	// defaults, so a plan reveals a template that only the machine sets.
	if merged := config.MergeOriginSettings(inst, m.OriginSettings); len(merged) > 0 {
		keys := make([]string, 0, len(merged))
		for k := range merged {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, k+"="+merged[k])
		}
		detail += " (" + strings.Join(parts, " ") + ")"
	}
	return Step{Machine: name, Kind: KindOrigin, Target: *m.Origin, Action: "ensure exists", Detail: detail,
		Owners: owners(d, config.ProvMachine, name, "")}
}

// actionFor maps a component kind to the verb the kit uses.
func actionFor(kind string) string {
	switch kind {
	case config.KindSync:
		return "sync"
	case config.KindConfigure:
		return "converge"
	case config.KindPackage:
		return "package"
	default:
		return "install"
	}
}

// OrderComponents sorts a machine's component list so that every hard and
// optional `after` edge comes first. Edges to components that are not on this
// machine are ignored; `after_optional` means precisely that.
func OrderComponents(d *config.Doc, names []string) ([]string, error) {
	return orderComponents(d, names)
}

// orderComponents sorts a machine's component list so that every hard and
// optional `after` edge comes first. Edges to components that are not on this
// machine are ignored; `after_optional` means precisely that.
func orderComponents(d *config.Doc, names []string) ([]string, error) {
	onMachine := make(map[string]bool, len(names))
	for _, n := range names {
		onMachine[n] = true
	}

	// Kahn's algorithm over the induced subgraph.
	indegree := make(map[string]int, len(names))
	dependents := make(map[string][]string, len(names))
	for _, n := range names {
		indegree[n] += 0
	}
	for _, n := range names {
		c, ok := d.Components[n]
		if !ok {
			continue
		}
		for _, dep := range append(append([]string{}, c.After...), c.AfterOptional...) {
			if !onMachine[dep] || dep == n {
				continue
			}
			indegree[n]++
			dependents[dep] = append(dependents[dep], n)
		}
	}

	ready := make([]string, 0, len(names))
	for _, n := range names {
		if indegree[n] == 0 {
			ready = append(ready, n)
		}
	}
	sort.Strings(ready)

	ordered := make([]string, 0, len(names))
	for len(ready) > 0 {
		n := ready[0]
		ready = ready[1:]
		ordered = append(ordered, n)
		next := dependents[n]
		sort.Strings(next)
		for _, dep := range next {
			indegree[dep]--
			if indegree[dep] == 0 {
				ready = append(ready, dep)
			}
		}
		sort.Strings(ready)
	}

	if len(ordered) != len(names) {
		return nil, fmt.Errorf("component `after` dependencies form a cycle")
	}
	return ordered, nil
}

// agentHomeNote names the agents T3 runs from a private home while stratum
// configures their user-home paths. It appears on T3's component step in
// the plan.
func agentHomeNote(d *config.Doc, m config.Machine, clientName string) string {
	var homes []string
	for _, gap := range d.AgentHomeGaps(m) {
		if gap.Client == clientName {
			homes = append(homes, gap.Agent+" ("+gap.Written+" -> "+gap.Isolated+")")
		}
	}
	if len(homes) == 0 {
		return ""
	}
	return "isolated agent home: " + strings.Join(homes, ", ")
}

// syncSkips names the agents a wildcard sync leaves out.
//
// A wildcard sync runs once per agent on the machine, and the agents do not
// all declare the same directories. An agent with no skills_dir cannot take a
// tree into one, so it is skipped, and the plan says so rather than leaving
// the operator to find out when the apply fails.
//
// A named target is not listed: the operator asked for that agent by name,
// so a destination it cannot take is an error to report, not to skip.
func syncSkips(d *config.Doc, c *config.Component, m config.Machine) []string {
	if c.Targets != config.TargetAllAgents {
		return nil
	}
	var skipped []string
	for _, agent := range d.AgentsOnMachine(m) {
		_, missing, err := d.SyncDestination(c, agent)
		if err != nil || missing == "" {
			continue
		}
		skipped = append(skipped, agent+" (no "+missing+")")
	}
	return skipped
}

// componentDetail describes one component step in the kind's own terms.
//
// `targets` is shown resolved: the wildcard becomes the agent list of this
// machine, so the plan says what will actually happen rather than echoing
// the manifest.
func componentDetail(d *config.Doc, c *config.Component, m config.Machine, fleetDefault string) string {
	targets := ""
	if c.Targets != "" {
		targets = c.Targets
		if c.Targets == config.TargetAllAgents {
			if agents := d.AgentsOnMachine(m); len(agents) > 0 {
				targets = strings.Join(agents, ",")
			} else {
				targets = "no agent on this machine"
			}
		}
	}
	switch c.Kind {
	case config.KindSync:
		detail := c.Source + " -> " + c.Destination + ", " + c.Mode
		if targets != "" {
			detail += ", via " + targets
		}
		if skipped := syncSkips(d, c, m); len(skipped) > 0 {
			detail += "; skipped: " + strings.Join(skipped, ", ")
		}
		return detail
	case config.KindConfigure:
		detail := "program " + c.Program
		if c.InstallVersion != "" {
			detail += ", version " + c.InstallVersion
		}
		if len(c.Invalidates) > 0 {
			detail += ", invalidates " + strings.Join(c.Invalidates, ",")
		}
		return detail
	case config.KindPackage:
		// A package names its source and the agent that installs it, which is
		// the whole story: the agent owns the clone and the settings record.
		detail := c.Source
		if targets != "" {
			detail += ", via " + targets
		}
		return detail
	default:
		detail := "runtime " + effectiveRuntime(c, m, fleetDefault)
		if c.InstallVersion != "" {
			detail += ", version " + c.InstallVersion
		}
		if c.Daemon {
			detail += ", daemon"
		}
		if c.Kind == config.KindAgent {
			detail += ", agent"
		}
		return detail
	}
}

// effectiveRuntime resolves runtime precedence: the component's own runtime
// wins, then the machine's, then the fleet default. A component that must run
// on the host (tailscale, t3) declares `bare` and is not moved into a
// container by a machine-level default.
func effectiveRuntime(c *config.Component, m config.Machine, fleetDefault string) string {
	for _, rt := range []string{c.Runtime, m.Runtime, fleetDefault} {
		if rt != "" {
			return rt
		}
	}
	return "bare"
}

func machineNames(d *config.Doc) []string {
	names := make([]string, 0, len(d.Config.Machines))
	for name := range d.Config.Machines {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
