# ADR-002: Separate fleet config from user plugin home

## Status

Proposed — captured in the Stratum CLI/config artifact v5; approval and implementation pending.

## Context

Stratum needs a place for fleet-authored config and credentials, but also a place for user-authored plugin bundles and local overrides. Mixing them makes precedence, backups, and repair workflows ambiguous.

## Decision

Split the on-disk layout:

- `~/.config/stratum/` — fleet config, auth, lockfile, history.
- `~/.stratum/` — user plugin code, overrides, plugin lockfile, backups.

Built-in plugins stay with the kit installation. User plugins shadow built-ins only by explicit namespaced resolution.

## Consequences

- Fleet config remains credential-bearing and machine-managed.
- User plugin work is isolated and easy to eject/reset.
- AI-assisted repair can be bounded to local overrides without touching fleet config.
