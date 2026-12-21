# ADR-003: One lockfile per machine

## Status

Accepted - implemented in `8529e4b`.

## Context

`apply` kept no durable record of what it had installed, so nothing could tell a re-apply from a first apply, and drift had nowhere to live.

## Decision

Each machine gets an atomic lockfile at `<config-dir>/locks/<machine>.toml` recording the component, a config hash and the kit version. Each component's record carries that component's own hash, over the merged config - the manifest's `[config]` plus the component overlay plus per-machine overrides - and deliberately excludes secrets. The merge itself lives in `Doc.ComponentConfig`. Fleet state stays in the config dir and plugin code in the plugin home (ADR-002). `delete --uninstall-only` empties the lockfile; `delete` removes it.

## Consequences

- Three kinds of drift are distinguishable: `config` (the component's merged config no longer matches its recorded hash), `unrecorded` (the config asks for a component the lockfile has never applied) and `stale` (the lockfile records a component the config no longer asks for).
- Comparison never touches the machine: `status --live` probes reality, and updates have a baseline to compare against.
