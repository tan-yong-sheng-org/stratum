# ADR-012: Skip already-linked clients on apply

## Status

Accepted - implemented in `internal/apply/clientlink.go` (the `applyClient` force parameter), `internal/apply/clientrecord.go` (`clientLinked`) and a fail-closed rewrite of `config/clients/t3/unlink.sh`.

## Context

ADR-010 keeps client links outside the component skip - a link is a control-plane fact and re-linking refreshes the pairing token - so `apply` re-ran every client's link verb. In practice the t3 link verb shells out to a CLI that the T3 Code server refuses while it runs (`ServerOwnsDatabaseError`), so every `apply` reached the t3 step, failed and exited 1 even though the machine was already linked: `apply` could not converge, the one thing it exists to do.

## Decision

`apply` skips a client whose link record exists and prints `[skip] client <name> already linked`; `--force` re-runs every client link, as it already does for component installs. A missing record means link again, which is one idempotent link run. The record lives at `<state>/client-links/<client>/<machine>.json`, where `<client>` is the record directory segment: the bare plugin name for an unqualified client, and `<source>-<name>` for a source-qualified key such as `user/t3` (`client-links/user-t3`). The record is written only after the link is confirmed, and its directory is passed to the client scripts through the environment so two same-named clients do not collide; a legacy bundle that ignores `STRATUM_CLIENT_RECORD_DIR` keeps the bare directory, and the config check reports the collision. `unlink.sh` fails closed: when the client cannot list its environments it exits non-zero and keeps the record. On create the record is kept and only its hash is invalidated; on delete it is swept, except when the unlink could not confirm that the link is gone.

## Consequences

- `apply` is idempotent for clients, and no longer depends on the T3 Code server's database being reachable.
- This amends ADR-010: client links do participate in skip, on link-record evidence rather than the component lockfile, so refreshing a pairing token takes `--force`.
- The skip is not existence-only: stratum hashes the merged client settings next to the record, so a changed port, access level, label or public URL re-links. A record made before stratum kept hashes adopts the current settings as its baseline, so a port changed before that first apply is not applied - `--force` re-links when the old settings are uncertain. A link removed out of band leaves a stale record until `--force` or the client's `unlink` verb runs.
