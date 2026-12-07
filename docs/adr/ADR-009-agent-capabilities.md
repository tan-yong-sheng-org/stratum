# ADR-009: Agents declare capabilities, and components ask for them

## Status

Accepted - implemented in `internal/config/agentcontract.go` and
`internal/apply/component.go`; verified by the codex component.

## Context

ADR-006 let a machine carry several agents. It did not say how a component
that wants to act on "the agents" finds them. The first answer was a
hardcoded list: `magpie-agent-routing` named `pi,claude,codex,...` in its
install script, and `pi-packages` ran `pi install` directly. Both are wrong
in the same way - they know one agent's name and CLI, so adding a second
agent means editing a component that has no business knowing about it.

The contract that already existed (`[agent]` in a component manifest) held
only paths and one command template. It described where an agent keeps its
state, not what it can be asked to do.

## Decision

An agent declares **capabilities** in its manifest, and components ask for
a capability or a target agent instead of naming a CLI.

```toml
[agent]
cli = "codex"
config_dir = "~/.codex"
route = "magpie codex {group}"
package = "codex plugin install {source}"
package_remove = "codex plugin remove {source}"
capabilities = ["route", "packages", "mcp"]
```

The kit defines no closed set of capability names. It knows the ones its
own components use - `route`, `packages`, `extensions`, `dotfiles`,
`skills`, `mcp`, `hooks` - and carries any other name through unchanged, so
a plugin can add its own without a kit change. Validation checks only the
capabilities the kit knows: a capability that needs a template must have
one.

A capability that needs a command declares it as a template with `{source}`
substituted. `package_remove` is optional; when absent the kit derives it
from `package` by replacing the install verb, which covers the common
`cli install ... {source}` shape. An agent whose verbs do not match must
declare `package_remove`.

Package install, update and delete resolve the agent's own command and
pass it to the script as `STRATUM_COMPONENT_AGENT_COMMAND`, so a package
component is not written against one agent's command line. The wildcard
target resolves through the machine's `default_agent`; a machine with
several agents and no default gets no command rather than a guess.

## Consequences

- Adding an agent is config, not code: a manifest with a contract and an
  install script. `codex` is the proof - it needed no change to any
  component.
- A component that wants to "route whatever can be routed" says
  `targets = "*"` or `agents = ["*"]` and the kit resolves it per machine.
- The capability list is open, so two plugins can disagree about what a
  name means. That is accepted: the kit does not interpret names it does
  not know, and a component that needs a specific behaviour should name
  the agent or declare its own capability.
- `agent_clis` is passed alongside `agents` so a script that must run the
  agent's executable uses the contract's `cli`, not the component name.

## Alternatives considered

**A fixed enum of capabilities in the kit.** Rejected: it makes the kit the
arbiter of what an agent can do, and every new agent capability becomes a
kit release. The open set keeps the kit out of that business.

**Resolve capabilities in the shell script.** Rejected: the script would
need to know every agent's layout, which is the case statement the contract
exists to remove.

## Open questions

- ~~Should `stratum status` show the capability report per machine?~~
  Resolved: yes. `stratum status` prints a `capabilities` line per machine
  from `AgentCapabilities` - each capability with the agents that provide
  it, sorted by name. A machine with no agent declares nothing and gets no
  line.
- ~~Should a capability be able to carry parameters (e.g.
  `mcp:config.toml`)?~~ Resolved: no. The contract's path fields cover the
  current cases, and no component needs a parameterised capability. If one
  appears, the manifest can grow a parameters field then; adding it now
  would be scaffolding for a case that does not exist.
