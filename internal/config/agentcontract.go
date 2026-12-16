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

	// CapabilityMCP: the agent can be given an MCP server, and the agent's
	// own CLI is how. The agent's `mcp_add`, `mcp_remove` and `mcp_login`
	// templates say how; `mcp_list` says how to read the current entries
	// back. An agent that only reads a config file by hand declares the
	// capability without the templates, and a component that needs to
	// register servers skips it.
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

	// MCPAdd is the command template that registers an MCP server with this
	// agent. {name} is substituted with the server name and {url} with the
	// server URL. The agent's own CLI does the write, so the format stays
	// the agent's business and an existing entry of the same name is
	// replaced rather than duplicated.
	MCPAdd string `toml:"mcp_add"`

	// MCPRemove is the command template that removes the MCP server {name}
	// from this agent. It is required when MCPAdd is set: a component that
	// can add an entry it cannot take back out is a leak.
	MCPRemove string `toml:"mcp_remove"`

	// MCPLogin is the command template that signs this agent in to an OAuth
	// MCP server {name}. It is optional: without it the component registers
	// the endpoint and leaves sign-in to the operator. The component wraps
	// the command in its own timeout, so the template needs no timeout flag.
	MCPLogin string `toml:"mcp_login"`

	// MCPList is the command template that lists this agent's MCP servers as
	// JSON, so a component can read the current entry back instead of
	// guessing. Required when MCPAdd is set: without it the component cannot
	// tell its own entry from one it did not write.
	MCPList string `toml:"mcp_list"`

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

	// PortablePaths are the agent config paths that should match across
	// the fleet. They are relative to the agent's config_dir (or absolute
	// when they start with / or ~). A status check hashes each path on
	// every machine and reports drift when hashes differ.
	//
	// Machine-local state (sessions, project trust, credentials, runtime
	// paths) belongs in MachineLocalPaths, not here.
	PortablePaths []string `toml:"portable_paths"`

	// MachineLocalPaths are the agent config paths that are expected to
	// differ per machine. They are excluded from drift verdicts.
	MachineLocalPaths []string `toml:"machine_local_paths"`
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
	// The mcp_* templates are a set: they only mean something for an agent
	// that declares the mcp capability, and add/remove are a pair. Login
	// and list hang off add, because both act on a server the agent was
	// given.
	mcpTemplates := c.Agent.MCPAdd != "" || c.Agent.MCPRemove != "" || c.Agent.MCPLogin != "" || c.Agent.MCPList != ""
	if mcpTemplates && !c.Agent.HasCapability(CapabilityMCP) {
		problems = append(problems, Problem{at,
			fmt.Sprintf("agent declares mcp_* templates but not the %q capability", CapabilityMCP)})
	}
	if c.Agent.MCPAdd != "" && c.Agent.MCPRemove == "" {
		problems = append(problems, Problem{at,
			"agent has mcp_add but no mcp_remove: a component could not take its own entry back out"})
	}
	if c.Agent.MCPAdd != "" && c.Agent.MCPList == "" {
		problems = append(problems, Problem{at,
			"agent has mcp_add but no mcp_list: a component could not read the entry back to stay idempotent"})
	}
	if c.Agent.MCPRemove != "" && c.Agent.MCPAdd == "" {
		problems = append(problems, Problem{at,
			"agent has mcp_remove but no mcp_add: nothing would ever create the entry to remove"})
	}
	if (c.Agent.MCPLogin != "" || c.Agent.MCPList != "") && c.Agent.MCPAdd == "" {
		problems = append(problems, Problem{at,
			"agent has mcp_login or mcp_list but no mcp_add: both act on a server the agent was given"})
	}
	if home := c.Agent.ClientHome; home != "" {
		if !filepath.IsAbs(home) {
			problems = append(problems, Problem{at,
				fmt.Sprintf("agent client_home = %q must be an absolute path", home)})
		}
	}
	problems = append(problems, validateAgentConfigPaths(at, c.Agent)...)
	return problems
}

// AgentConfigPathKey canonicalizes a declared agent config path so that two
// spellings of the same path compare equal: a relative declaration
// resolves against the agent's config dir, and the ~ and $HOME spellings
// of the home directory collapse to one form.
//
// This is the ONE key for a declared path. The manifest validator and the
// drift probe must agree on it: if they disagree, a path declared both
// portable and machine-local can pass validation and then be dropped by
// the probe, and the fleet would read clean for a path that is never
// hashed. An empty declaration has no key.
func AgentConfigPathKey(a *AgentContract, p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	p = agentRemotePath(a, p)
	for _, prefix := range []string{"~/", "$HOME/"} {
		if strings.HasPrefix(p, prefix) {
			p = "$HOME/" + strings.TrimPrefix(p, prefix)
			break
		}
	}
	if p == "~" || p == "$HOME" {
		p = "$HOME"
	}
	return normalizeAgentPath(p)
}

// agentRemotePath resolves a declared path against the agent's config dir
// when it is relative, leaving ~ and $HOME forms alone for the shell to
// expand.
//
// Only $HOME (and $HOME/...) is home-rooted. Any other $-prefixed name is
// a relative declaration: the probe's shell only expands $HOME, so
// treating "$FOO/bar" as rooted would make the key name a path that
// nothing on the machine has. Resolving it against the config dir keeps
// the key a real path the probe can stat.
func agentRemotePath(a *AgentContract, p string) string {
	if filepath.IsAbs(p) || strings.HasPrefix(p, "~/") || p == "~" ||
		p == "$HOME" || strings.HasPrefix(p, "$HOME/") {
		return p
	}
	return filepath.Join(a.ConfigDir, p)
}

// normalizeAgentPath makes two spellings of the same declared path compare
// equal: "skills" and "skills/", "~/.pi/agent/skills" and its clean form.
//
// The root stays the root: trimming the trailing slash off "/" would leave
// an empty path, which cleans to "." and would name the current directory
// instead of the filesystem root. A path that cleans to "." has no key at
// all: it names the directory the probe runs in, and nothing may be
// hashed against it.
func normalizeAgentPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	p = strings.TrimSuffix(p, "/")
	if p == "" {
		return "/"
	}
	p = filepath.ToSlash(filepath.Clean(p))
	if p == "." {
		return ""
	}
	return p
}

// validateAgentConfigPaths checks the two agent config path lists. They are
// interpolated into a shell script that runs on every machine, so an empty
// entry, a .. segment, or a path declared in both lists is a manifest bug
// and is reported here rather than at probe time.
//
// The two lists are keyed by the SAME canonical key the drift probe uses
// (AgentConfigPathKey). Keying them by their raw spelling would let a
// manifest declare "config.json" as portable and "~/.pi/agent/config.json"
// as machine-local: validation would see two different paths and pass,
// while the probe would resolve both to one and silently drop the portable
// entry. The path would then never be hashed and never reported, and the
// fleet would read clean.
func validateAgentConfigPaths(at string, a *AgentContract) []Problem {
	var problems []Problem
	portable := make(map[string]string, len(a.PortablePaths))
	local := make(map[string]string, len(a.MachineLocalPaths))

	declare := func(kind string, paths []string, into map[string]string) {
		for _, raw := range paths {
			p := strings.TrimSpace(raw)
			if p == "" {
				problems = append(problems, Problem{at,
					fmt.Sprintf("agent %s has an empty path", kind)})
				continue
			}
			for _, seg := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
				if seg == ".." {
					problems = append(problems, Problem{at,
						fmt.Sprintf("agent %s path %q contains a .. segment", kind, p)})
					break
				}
			}
			// A declared path is printed by the probe as "<path>\t<hash>".
			// A TAB or a NEWLINE in the path collides with that delimiter
			// and makes the parsed output ambiguous, so a path carrying one
			// could forge a hash line. Reject every control character: no
			// legitimate config path has one, and the probe's own output
			// format depends on there being none.
			if controlCharIndex(p) >= 0 {
				problems = append(problems, Problem{at,
					fmt.Sprintf("agent %s path %q contains a control character", kind, p)})
				continue
			}
			key := AgentConfigPathKey(a, p)
			if key == "" {
				// The declaration has no canonical path: it names the
				// directory the probe runs in (".") rather than a file or
				// a directory of its own. Reporting it here keeps the
				// manifest honest - the probe would silently skip it.
				problems = append(problems, Problem{at,
					fmt.Sprintf("agent %s path %q does not name a path", kind, p)})
				continue
			}
			if _, ok := into[key]; !ok {
				into[key] = p
			}
		}
	}
	declare("portable_paths", a.PortablePaths, portable)
	declare("machine_local_paths", a.MachineLocalPaths, local)

	// The overlap check walks the keys in sorted order so the reported
	// conflicts are the same on every run: Go randomizes map iteration,
	// and a manifest error that changes order between runs is two bugs to
	// chase instead of one.
	for _, key := range sortedKeys(portable) {
		if other, ok := local[key]; ok {
			declared := portable[key]
			problems = append(problems, Problem{at,
				fmt.Sprintf("agent path %q is declared both portable and machine-local (as %q)", declared, other)})
		}
	}
	return problems
}

// controlCharIndex returns the index of the first control character in s,
// or -1 when there is none. Control characters are the C0 range plus DEL:
// they are what makes the probe's TAB-delimited output ambiguous.
func controlCharIndex(s string) int {
	for i, r := range s {
		if r < 0x20 || r == 0x7f {
			return i
		}
	}
	return -1
}
