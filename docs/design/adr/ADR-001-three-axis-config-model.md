# ADR-001: Keep the three-axis config model

## Status

Accepted — implemented in `config/` and `internal/config`.

## Context

Stratum needs to describe both how machines come into existence and what runs on them. Early sketches risked collapsing these into a single "service" or "provider" model.

## Decision

Keep three explicit axes:

- `origins/` — how a machine comes to exist and how to reach it.
- `components/` — what is on the target host, discriminated by `kind`.
- `clients/` — control-plane plugins that link hosts into operator-side apps.

## Consequences

- Naming stays honest: `origin` avoids the overloaded word `provider`.
- Component `kind` absorbs install/agent/sync/configure/package without inventing new top-level axes.
- Client plugins stay separate from component plugins because they live on the operator side, not the target host.
