# ADR-002: Plugin code lives in the plugin home, fleet state in the config dir

## Status

Accepted - implemented in `internal/config` (`loadUserPlugins`, `KitDir`, `SchemaDir`).

## Context

A plugin is two different things: code the kit loads, and state describing the fleet. Keeping both in one directory let a user edit a file that silently changed what stratum did to a machine.

## Decision

Two homes. Fleet state lives in `~/.config/stratum/` (its layout is in `config/README.md`); plugin code lives in `~/.stratum/`, where a user copy is registered as `user/<key>` and the built-in kit sits in `~/.stratum/kit/{origins,components,clients,schema}`. A `user/` copy shadows the built-in of the same name only when the config names it with the `user/` prefix; a bare name resolves to the built-in.

## Consequences

- A user edit cannot silently change a machine: plugin code is loaded as declared, and overrides are decided in ADR-004.
- The legacy single-home config still loads unchanged: when the config dir carries plugin directories, stratum treats it as its own kit home instead of migrating files.
