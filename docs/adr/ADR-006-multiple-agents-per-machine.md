# ADR-006: Multiple coding agents per machine

## Status

Accepted - implemented in `931778a` (agents are components with `kind = "agent"`; per-machine `default_agent`; resolution order in `internal/config/agents.go`).

## Context

The original config carried a singular global `kit.coding_agent = "pi"`, which read as "one coding agent per fleet". In practice one remote VM and one client laptop can each install multiple coding agents (pi, Claude Code, Codex) in its environment.

Two web-hosted advisors (Claude and ChatGPT) reviewed the proposal on 2026-12-06 and agreed on the core: agents stay components, and no new top-level axis is introduced.

## Decision

Agents are components with `kind = "agent"`. A machine's component list may contain zero, one, or many agent-kind components. There is no `agents = [...]` machine key.

The singular global `kit.coding_agent` is retired. An optional `default_agent` may be set per profile and overridden per machine. Resolution order:

```
explicit CLI agent
  -> machine.default_agent
  -> profile.default_agent
  -> (exactly one agent installed on the machine) -> use it
  -> error: name the agent explicitly
```

There is no silent arbitrary fallback when several agents are installed and no default is configured.

Agent-aware components resolve their targets dynamically against the agent-kind components present on the machine. `targets = "*"` means every installed agent-kind component and skips silently when none is present; an explicitly named target that is not installed is a validation error.

## Consequences

- One source of truth for what is installed: the component set. No parallel ordering, delta, graph, or lockfile machinery for agents.
- A shared profile can list several agents and still apply cleanly on heterogeneous machines.
- The `[agent]` contract must grow capability flags over time (supports_mcp, supports_skills, supports_hooks). Do not implement them yet; leave room.
- Agent version skew becomes real: pin versions in the per-machine lockfile and treat update as an explicit per-agent operation.
- One authoritative writer per managed file or directory. Agent-aware components must never assume they own an agent's config directory.
