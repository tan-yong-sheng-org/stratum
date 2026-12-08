# ADR-002: Separate fleet config from user plugin home

## Status

Accepted - both halves implemented.

- **User plugin home:** `~/.stratum` user plugin home, namespaced `user/<key>`
  resolution, namespaced shadowing of built-ins, in `4b8d725`. See
  `internal/config/config.go` (`loadUserPlugins`).
- **Built-in relocation:** built-ins load from the kit home
  (`~/.stratum/kit/{origins,components,clients,schema}`), resolved by
  `KitDir`/`SchemaDir` in `internal/config/kit.go`. Fleet config directories
  that still carry plugin directories are treated as self-contained, so the
  repo checkout and unmigrated fleet configs keep working.
- **Pending:** plugin maintenance verbs (`eject|new|diff|reset|source`) are
  ADR-004/005 and not yet implemented.

### Directory layout

```
~/.config/stratum/     fleet state only
  config.toml          machines, origins, secrets refs
  auth.json            credentials
  locks/<machine>.toml recorded component versions
  client-ssh/          per-client SSH config
  machine.env          generated per-machine env

~/.stratum/kit/        built-in plugin code (installed kit)
  origins/ components/ clients/ schema/

~/.stratum/plugins/    user plugin code
  origins/ components/ clients/
```

## Context

Stratum needs a place for fleet-authored config and credentials, but also a place for user-authored plugin bundles and local overrides. Mixing them makes precedence, backups, and repair workflows ambiguous.

## Decision

Split the on-disk layout:

- `~/.config/stratum/` - fleet config, auth, lockfile, history.
- `~/.stratum/kit/` - the built-in plugin code that ships with the kit.
- `~/.stratum/plugins/` - user plugin code, overrides, backups.

Built-in plugins stay with the kit installation. User plugins shadow built-ins only by explicit namespaced resolution.

## Consequences

- Fleet config remains credential-bearing and machine-managed.
- User plugin work is isolated and easy to eject/reset.
- AI-assisted repair can be bounded to local overrides without touching fleet config.
