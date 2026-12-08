# ADR-005: CLI verbs follow the config axes

## Status

Proposed - captured in the Stratum CLI/config artifact v4/v5; approval and implementation pending.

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
