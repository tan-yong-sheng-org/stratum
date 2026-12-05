# ADR-007: The laptop is a first-class machine (local origin)

## Status

Accepted - implemented in `87144ee`.

- `config/origins/local/origin.sh` + `origin.toml`: the local origin plugin.
- `config/config.toml`: `[origins.here]` with `lifecycle = "adopted"`, `[machines.laptop]` with `pi` + `codex`.
- The lifecycle question is resolved by ADR-008: the laptop is `adopted`, so `stratum delete` refuses it and the origin's `delete` verb is a hard failure at the source.
- Verified live: `stratum apply --host laptop` exits 0; `pi 1.8.0` and `codex-cli 0.174.0` present; lockfile written.

## Context

The design had assumed the operator's laptop was only the control plane that drove a fleet of remote machines. The user pointed out that the laptop is also an environment that can install coding agents, so it needs to be a target in its own right.

Advisor review on 2026-12-06 raised a sharp counter-argument: remote sandboxes are cattle (disposable, Stratum-owned, safely destroyed), while the laptop is a pet (long-lived, hand-modified, never to be destroyed). Every safety property Stratum has today assumes cattle.

## Decision

Add a `local` origin that runs commands directly on the operator's machine. The laptop is a machine entry like any other, with its own components and agent set.

`clients/` is unaffected: clients link a host into an operator-side control-plane app (T3 Code, Herdr). A coding agent installed on the laptop is a component on the laptop-as-machine, not a client.

The `local` origin must be implemented over a shared execution abstraction, not as SSH with a `localhost` special case. Components must not branch on target type.

## Consequences

- One profile can be shared between a disposable sandbox and the laptop.
- The execution abstraction must own tilde expansion, environment isolation, `$HOME`, sudo behaviour, architecture, and file permissions. These are the most likely source of bugs.
- Destructive operations against a laptop need stricter gating than against a disposable VM.
- Open scope decision: origins need a `lifecycle = "owned" | "adopted"` attribute. Owned origins (instabox, ssh to a fresh box) keep today's semantics. Adopted origins (local, ssh to a host you already use) get adopt-don't-clobber installs, no destructive delete, and a lockfile recording observation rather than intent. Settle this before implementing `local`, because it determines what `delete` and `--purge` may do to a laptop.
