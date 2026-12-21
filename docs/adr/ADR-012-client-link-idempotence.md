# ADR-012: Skip already-linked clients on apply

## Status

Accepted - implemented in `internal/apply/client.go` (`clientLinked`, the `applyClient` force parameter) and a fail-closed rewrite of `config/clients/t3/unlink.sh`.

## Context

ADR-010 keeps client links outside the component skip - a link is a control-plane fact and re-linking refreshes the pairing token - so `apply` re-ran every client's link verb. In practice the t3 link verb shells out to a CLI that the T3 Code server refuses while it runs (`ServerOwnsDatabaseError`), so every `apply` reached the t3 step, failed and exited 1 even though the machine was already linked: `apply` could not converge, the one thing it exists to do.

## Decision

`apply` skips a client whose link record exists and prints `[skip] client <name> already linked`; `--force` re-runs every client link, as it already does for component installs. A missing record means link again, which is one idempotent link run. The record lives at `<state>/client-links/<client>/<machine>.json`, is written only after the link is confirmed, and its directory is passed to the client scripts through the environment so two same-named clients do not collide. `unlink.sh` fails closed: when the client cannot list its environments it exits non-zero and keeps the record. A record is cleared when the machine it describes stops being that machine - on create and on delete.

## Consequences

- `apply` is idempotent for clients, and no longer depends on the T3 Code server's database being reachable.
- This amends ADR-010: client links do participate in skip, on link-record evidence rather than the component lockfile, so refreshing a pairing token takes `--force`.
- The skip is not existence-only: stratum hashes the merged client settings next to the record, so a changed port, access level, label or public URL re-links. A link removed out of band leaves a stale record until `--force` or the client's `unlink` verb runs; the record is stratum's source of truth and the client's `status` verb shows the real state.
