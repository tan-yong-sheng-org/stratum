# ADR-007: The laptop is a first-class machine (local origin)

## Status

Accepted - implemented in `87144ee`; the `local` origin plugin lives in `config/origins/local/`. ADR-008 resolves the lifecycle: the laptop is `adopted`, so `stratum delete` refuses it.

## Context

The design assumed the operator's laptop was only the control plane driving a fleet of remote machines. It is also an environment that can install coding agents, so it needs to be a target in its own right.

## Decision

Add a `local` origin that runs commands directly on the operator's machine; the laptop is a machine entry like any other, with its own components and agent set. `clients/` is unaffected - clients link a host into an operator-side control-plane app (T3 Code, Herdr), while a coding agent on the laptop is a component on the laptop-as-machine. The origin runs over a shared execution abstraction, not SSH with a `localhost` special case, and components must not branch on target type.

## Consequences

- One profile can be shared between a disposable sandbox and the laptop.
- The execution abstraction must own tilde expansion, environment isolation, `$HOME`, sudo, architecture and permissions: the most likely source of bugs.
- Destructive operations against a laptop need stricter gating than against a sandbox. That gating is ADR-008.
