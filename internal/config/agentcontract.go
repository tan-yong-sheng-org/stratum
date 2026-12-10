package config

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// The agent contract.
//
// An agent is a component with kind = "agent": an install that also declares
// how other components may act on it. The contract is what makes the agent
// axis extensible - a component that wants to "route the agent" or "install
// a package into the agent" asks the contract, not the shell.
//
// Everything here is per-agent. A machine may carry several agents, and each
// answers for itself.

// Agent capability names.
//
// A capability says what an agent can be asked to do, so a component can
// say "route the agents that support routing" instead of naming them. The
// names are open: a plugin may declare a capability the kit has never heard
// of, and the kit passes it through without interpreting it.
//
// The kit defines no default set. The list below is what the components in
// this repo use, and it is not a closed vocabulary.
const (
	// CapabilityRoute: the agent can be pointed at a gateway group. The
	// agent's `route` template says how.
	CapabilityRoute = "route"

	// CapabilityPackages: the agent installs packages itself, with its own
	// installer, and keeps its own record of them. The agent's `package`
	// template says how.
	CapabilityPackages = "packages"

	// CapabilityExtensions: the agent loads extensions from a directory it
	// watches, so a tree can be synced into it. The agent's
	// `extensions_dir` says where.
	CapabilityExtensions = "extensions"

	// CapabilityDotfiles: the agent keeps a tracked dotfiles tree.
	// The agent's `dotfiles_dir` says where.
	CapabilityDotfiles = "dotfiles"

	// CapabilitySkills: the agent reads skills from a directory it
	// watches, so a tree can be synced into it. The agent's
	// `skills_dir` says where.
	CapabilitySkills = "skills"

	// CapabilityMCP: the agent reads MCP servers from a config file.
	CapabilityMCP = "mcp"

	// CapabilityHooks: the agent runs hooks declared in its config
	// file. The agent's `config_path` says where, so hooks are
	// config-file-shaped, not a directory of their own.
	CapabilityHooks = "hooks"
)

// AgentContract is what a component knows about an agent it may act on.
//
// Every field is optional except the ones the schema requires. An agent that
// supports nothing the kit knows about is still a valid agent: it installs,
// and that is all.
type AgentContract struct {
	// CLI is the agent's executable name, used when a component has to act
	// on the agent itself (route it, install its packages). It defaults to
	// the component name when empty, which is the common case.
	CLI string `toml:"cli"`

	// ConfigDir is where this agent keeps its state.
	ConfigDir string `toml:"config_dir"`

	// ConfigPath is the agent's own configuration file, when it has one.
	// A component that needs to read or write a specific file names it
	// here instead of assuming a layout.
	ConfigPath string `toml:"config_path"`

	// ExtensionsDir is where this agent loads extensions from.
	ExtensionsDir string `toml:"extensions_dir"`

	// DotfilesDir is where this agent's tracked dotfiles tree lives.
	DotfilesDir string `toml:"dotfiles_dir"`

	// SkillsDir is where this agent loads skills from.
	SkillsDir string `toml:"skills_dir"`

	// Route is the command template that points this agent at a gateway
	// group. {group} is substituted.
	Route string `toml:"route"`

	// RouteProbe is the command that prints this agent's current route, used
	// to converge instead of re-running.
	RouteProbe string `toml:"route_probe"`

	// Package is the command template that installs a package into this
	// agent. {source} is substituted with the package spec. An agent that
	// installs packages itself declares this and the `packages` capability.
	Package string `toml:"package"`

	// PackageRemove is the command template that removes a package from
	// this agent. {source} is substituted with the package spec. When it is
	// empty, the kit derives the removal command from Package by replacing
	// the install verb, which is right for agents whose installer has a
	// matching remove verb.
	PackageRemove string `toml:"package_remove"`

	// Capabilities names what this agent can be asked to do. A component
	// asks for a capability; the kit resolves it to the agents that have
	// it. Unknown names are carried through, so a plugin can add its own.
	Capabilities []string `toml:"capabilities"`

	// ClientHome is the absolute path where this agent's home lives when
	// the client launches it with an isolated home.
	//
	// It is empty when the agent reads the user's real home. A client that
	// isolates the agent's home sets this to the resolved home path, so the
	// kit can report that stratum's user-home configuration is invisible to
	// the agent.
	//
	// The value is the agent's home, not one file inside it: isolation
	// covers the whole tree (skills, rules, MCP config), so pointing at one
	// file would understate the gap.
	ClientHome string `toml:"client_home"`
}

// IsolatesHome reports whether the agent contract declares a separate
// client home. Such an agent does not read the user's home directory, so
// configuration stratum writes there is invisible to it.
func (a *AgentContract) IsolatesHome() bool {
	return a != nil && strings.TrimSpace(a.ClientHome) != ""
}

// HasCapability reports whether the agent declares the given capability.
//
// The comparison is case-insensitive and ignores surrounding whitespace, so
// a manifest does not have to be pedantic about casing.
func (a *AgentContract) HasCapability(name string) bool {
	if a == nil {
		return false
	}
	want := strings.ToLower(strings.TrimSpace(name))
	for _, have := range a.Capabilities {
		if strings.ToLower(strings.TrimSpace(have)) == want {
			return true
		}
	}
	return false
}

// EffectiveCLI returns the agent's executable name, defaulting to the
// component's own name when the contract does not name one.
func (a *AgentContract) EffectiveCLI(componentName string) string {
	if a != nil && a.CLI != "" {
		return a.CLI
	}
	return componentName
}

// AgentCapableNames returns the agent components on a machine that declare
// the given capability, in component-list order.
//
// A machine with no such agent is not an error: the caller decides whether
// "none" is acceptable. That is the difference between a component that
// says "route whatever can be routed" and one that says "route pi".
func (d *Doc) AgentCapableNames(m Machine, capability string) []string {
	var out []string
	for _, name := range d.AgentsOnMachine(m) {
		c := d.Components[name]
		if c == nil {
			continue
		}
		if c.Agent.HasCapability(capability) {
			out = append(out, name)
		}
	}
	return out
}

// AgentCapabilityReport describes, for one capability, which agents on a
// machine provide it. It is what `stratum status` shows, so an operator can
// see at a glance what the fleet's agents can actually do.
type AgentCapabilityReport struct {
	Capability string
	Providers  []string
}

// AgentCapabilities lists every capability any agent on the machine
// declares, with the agents that provide each, sorted for stable output.
func (d *Doc) AgentCapabilities(m Machine) []AgentCapabilityReport {
	seen := map[string][]string{}
	for _, name := range d.AgentsOnMachine(m) {
		c := d.Components[name]
		if c == nil || c.Agent == nil {
			continue
		}
		for _, cap := range c.Agent.Capabilities {
			key := strings.ToLower(strings.TrimSpace(cap))
			if key == "" {
				continue
			}
			seen[key] = append(seen[key], name)
		}
	}
	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]AgentCapabilityReport, 0, len(keys))
	for _, k := range keys {
		out = append(out, AgentCapabilityReport{Capability: k, Providers: seen[k]})
	}
	return out
}

// ValidateAgentContract checks one agent's contract for internal
// consistency: a capability that needs a template must have one.
//
// The rule is deliberately narrow. A capability the kit has never heard of
// is not checked, because the kit does not know what it needs.
func ValidateAgentContract(at string, c *Component) []Problem {
	var problems []Problem
	if c.Agent == nil {
		return problems
	}
	for _, cap := range c.Agent.Capabilities {
		switch strings.ToLower(strings.TrimSpace(cap)) {
		case CapabilityRoute:
			if c.Agent.Route == "" {
				problems = append(problems, Problem{at,
					fmt.Sprintf("agent declares the %q capability but has no route template", CapabilityRoute)})
			}
		case CapabilityPackages:
			if c.Agent.Package == "" {
				problems = append(problems, Problem{at,
					fmt.Sprintf("agent declares the %q capability but has no package template", CapabilityPackages)})
			}
		case CapabilityExtensions:
			if c.Agent.ExtensionsDir == "" {
				problems = append(problems, Problem{at,
					fmt.Sprintf("agent declares the %q capability but has no extensions_dir", CapabilityExtensions)})
			}
		case CapabilityDotfiles:
			if c.Agent.DotfilesDir == "" {
				problems = append(problems, Problem{at,
					fmt.Sprintf("agent declares the %q capability but has no dotfiles_dir", CapabilityDotfiles)})
			}
		case CapabilitySkills:
			if c.Agent.SkillsDir == "" {
				problems = append(problems, Problem{at,
					fmt.Sprintf("agent declares the %q capability but has no skills_dir", CapabilitySkills)})
			}
		case CapabilityHooks:
			// Hooks are declared inside the agent's own configuration, so
			// there is no hooks_dir to point at: the agent looks in its
			// config file, or in a config directory that holds one.
			if c.Agent.ConfigPath == "" && c.Agent.ConfigDir == "" {
				problems = append(problems, Problem{at,
					fmt.Sprintf("agent declares the %q capability but has neither a config_path nor a config_dir", CapabilityHooks)})
			}
		}
	}
	if home := c.Agent.ClientHome; home != "" {
		if !filepath.IsAbs(home) {
			problems = append(problems, Problem{at,
				fmt.Sprintf("agent client_home = %q must be an absolute path", home)})
		}
	}
	return problems
}
