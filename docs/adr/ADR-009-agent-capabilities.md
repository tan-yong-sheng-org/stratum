# ADR-009: Agents declare capabilities, and components ask for them

## Status

Accepted - implemented in `internal/config/agentcontract.go` and `internal/apply/component.go`; verified by the codex component.

## Context

ADR-006 let a machine carry several agents but did not say how a component that wants to act on "the agents" finds them. The first answer was a hardcoded list in each component (`magpie-agent-routing` named `pi,claude,codex,...`; `pi-packages` ran `pi install`), so adding an agent meant editing components that had no business knowing about it. The existing `[agent]` contract held only paths and one command template.

## Decision

An agent declares capabilities in its manifest, and components ask for a capability or a target agent instead of naming a CLI. The kit defines no closed set of names: it knows the ones its own components use - `route`, `packages`, `extensions`, `dotfiles`, `skills`, `mcp`, `hooks` - and carries any other name through. Validation checks only the capabilities the kit knows: one that needs a command must have a template, with `{source}` substituted. `package_remove` is optional and derived from `package` by replacing the install verb; an agent whose verbs do not match must declare it. Install, update and delete resolve the agent's own command and pass it as `STRATUM_COMPONENT_AGENT_COMMAND`. The wildcard target resolves through the machine's `default_agent`; a machine with several agents and no default gets no command rather than a guess.

## Consequences

- Adding an agent is config, not code: `codex` needed no component change.
- A component that wants "whatever can be routed" says `targets = "*"` and the kit resolves it per machine.
- The capability list is open, so two plugins can disagree about a name; the kit does not interpret names it does not know. A fixed enum in the kit was rejected - it makes the kit the arbiter of what an agent can do - and so was resolving capabilities in the shell script.
