# ADR-010: Skip unchanged components on apply

## Status

Accepted - implemented in `internal/apply/skip.go`, with the rule table in `skip_test.go`, wired into `applyMachine`; `apply --force` added.

## Context

ADR-003 records what was applied per machine, including a config hash, but the record was read-only in practice: `apply` re-ran every install script on every run. So a re-apply of an unchanged fleet reinstalled everything, and `apply` could not answer "is anything different from what I deployed?".

## Decision

`apply` skips a component's install step when the lockfile proves the component is already in the declared state: the record's kind and config hash must match the component as it is configured now, and an unknown hash never counts as unchanged. `--force` re-runs everything. `configure` and `sync` kinds always run: they are convergence steps, and skipping them would turn `apply` into "install what is missing". Client links sit outside this decision - a link is a control-plane fact and re-linking refreshes the pairing token (ADR-012 amends this).

## Consequences

- A second `apply` on an unchanged fleet is a no-op for installs; editing one component's config re-runs that component and skips the rest.
- Reality drift is not repaired by plain `apply`: the hash compares desired configuration, not observed host state. `status --live` reports it and `apply --force` repairs it - the deliberate trade.
- `version = "latest"` components are skipped while their config is unchanged; `stratum update` remains the update path. The skip does not skip the config merge or secret staging, so a rotated secret still reaches the host.
