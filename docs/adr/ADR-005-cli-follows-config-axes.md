# ADR-005: CLI verbs follow the config axes

## Status

Superseded - never accepted. The CLI shipped with a different taxonomy
(`plan`, `apply`, `update`, `delete`, `graph`, `status`, `inventory`,
`doctor`, `start`, `stop`, `snapshot`, plus `config`, `kit` and `plugin`
subcommands), not the noun-per-axis list below. The decision below was
never approved, so it is not a constraint on future work; keep this ADR
as the record of the proposal that was not taken.

## Context

The CLI is growing beyond read-only inspection. The command surface should mirror the config model instead of inventing a separate taxonomy.

## Decision

Keep the CLI centered on the existing nouns:

- `config`
- `machine`
- `component`
- `client`
- `link`
- `plugin`
- `lock`
- `secret`
- `origin`
- `account`
- `daemon`

Machine/component/client scoping stays explicit via `--host` and `--component`.

## Consequences

- The CLI stays aligned with `config.toml` and plugin manifests.
- Operators can reason about commands using the same vocabulary as the repo.
- Future additions have a natural home.
