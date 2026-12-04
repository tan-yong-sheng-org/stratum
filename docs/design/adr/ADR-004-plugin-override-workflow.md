# ADR-004: Eject/reset plugin overrides instead of in-place mutation

## Status

Proposed — captured in the Stratum CLI/config artifact v5; approval and implementation pending.

## Context

OpenCLI-style local overrides are useful, but silently mutating bundled plugins makes upgrades and debugging painful. Stratum needs a safer workflow for user-owned plugin variants.

## Decision

Support explicit plugin maintenance verbs:

- `plugin eject`
- `plugin new`
- `plugin diff`
- `plugin validate`
- `plugin reset`
- `plugin source`

Overrides are whole-bundle copies under `~/.stratum`, not file overlays.

## Consequences

- Local customization is visible and reversible.
- `doctor` can warn when a user shadow hides a built-in.
- Repair workflows can be bounded to local plugin copies.
