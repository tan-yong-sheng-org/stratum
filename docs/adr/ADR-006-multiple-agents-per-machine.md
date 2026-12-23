# ADR-006: Multiple coding agents per machine

## Status

Accepted - implemented in `931778a` (agents are components with `kind = "agent"`; per-machine `default_agent`; resolution order in `internal/config/agents.go`).

## Context

The config carried a singular global `kit.coding_agent = "pi"`, which read as "one coding agent per fleet"; in practice one remote VM and one client laptop can each install several coding agents.

## Decision

Agents are components with `kind = "agent"`, so a machine's component list may hold zero, one or many of them, and there is no `agents = [...]` machine key. The global `kit.coding_agent` is retired; a per-profile `default_agent` may be overridden per machine. An agent is resolved from the explicit CLI agent, then the machine's default, then the profile's default, then the single agent installed on the machine - and otherwise the command names the agent, because with several installed there is no safe fallback. Sync components resolve their targets dynamically: `targets = "*"` means every installed agent and skips silently when none is present, and a named target that is not installed is a validation error. A configure component takes its agents from `[config].agents` instead - `targets` is not a configure field - where every entry of the manifest list must name an agent component. The effective list is that list merged with the component's own overlay and the machine's per-machine overrides; `"*"` expands at apply time to the agents installed on that machine, and the merged list is not re-validated. A package component names one agent instead: `targets = "*"` hands it to the machine's default agent, and with several agents and no default the install fails rather than guess.

## Consequences

- One source of truth for what is installed: the component set. No parallel ordering, delta or lockfile machinery for agents.
- Agent version skew becomes real: pin versions in the per-machine lockfile and treat update as an explicit per-agent operation.
- The `[agent]` capability contract is implemented (ADR-009): an open vocabulary, validated only for the names the kit knows.
