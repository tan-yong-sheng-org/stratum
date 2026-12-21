# ADR-006: Multiple coding agents per machine

## Status

Accepted - implemented in `931778a` (agents are components with `kind = "agent"`; per-machine `default_agent`; resolution order in `internal/config/agents.go`).

## Context

The config carried a singular global `kit.coding_agent = "pi"`, which read as "one coding agent per fleet". In practice one remote VM and one client laptop can each install several coding agents.

## Decision

Agents are components with `kind = "agent"`, so a machine's component list may hold zero, one or many of them; there is no `agents = [...]` machine key. The global `kit.coding_agent` is retired and an optional `default_agent` may be set per profile and overridden per machine. An agent is resolved from the explicit CLI agent, then the machine's default, then the profile's default, then the single agent installed on the machine - and otherwise the command names the agent, because there is no safe fallback when several are installed. Agent-aware components resolve their targets dynamically: `targets = "*"` means every installed agent and skips silently when none is present, and a named target that is not installed is a validation error.

## Consequences

- One source of truth for what is installed: the component set. No parallel ordering, delta or lockfile machinery for agents.
- Agent version skew becomes real: pin versions in the per-machine lockfile and treat update as an explicit per-agent operation.
- The `[agent]` contract grows capability flags over time. Leave room for them, but do not implement them yet (ADR-009).
