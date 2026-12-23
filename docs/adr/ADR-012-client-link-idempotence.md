# ADR-012: Skip already-linked clients on apply

## Status

Accepted - implemented in `internal/apply/clientlink.go` (`applyClient`
force parameter) and `internal/apply/clientrecord.go` (`clientLinked`),
plus a fail-closed rewrite of
`config/clients/t3/unlink.sh`.

## Context

ADR-010 records that client links sit outside the component skip: "A
client link is a control-plane fact, not host state, and re-linking
refreshes the pairing token." `apply` therefore re-ran every selected
client's link verb on every run.

That stopped being true in practice. The t3 link verb shells out to
`t3 environment list --json`, and the T3 Code server owns
`~/.t3/userdata` and refuses every CLI call while it runs
(`ServerOwnsDatabaseError`). So once the server was up, every
`stratum apply` reached the t3 step, failed, and exited 1 - even though
the machine was already linked and nothing needed to change. `apply`
could not converge, which is the one thing it exists to do.

stratum already keeps a per-client link record:
`<state>/client-links/<client>/<machine>.json`. `link.sh` writes it only
after the link is confirmed registered, and `unlink.sh` removes it. The
record is the only stratum-side evidence that a link exists, which makes
it the natural idempotence signal - the same role the lockfile plays for
components in ADR-003/ADR-010.

## Decision

`apply` skips a client whose link record exists and prints
`[skip] client <name> already linked`. `--force` re-runs every client
link, matching how `--force` already re-runs every component install.

A missing record means link again. Records predate nothing here - links
made before recording existed simply have no record, pay one link run,
and gain a record. The cost of a false negative (record lost while the
link lives) is one idempotent link run.

The record is only trustworthy if unlink cannot destroy it on unknown
state, so `unlink.sh` now fails closed: when `t3 environment list`
fails or returns output that is not a JSON array, the script exits
non-zero and keeps the record. Previously an empty or failed list was
treated as "nothing linked", the fallback match found nothing, and the
record was deleted - after which the next apply would have tried to
re-link a machine whose real link state was unknown.

## Consequences

- `apply` is idempotent for clients. A fleet apply no longer depends on
  the T3 Code server's database being reachable, and the exit-1-at-t3
  failure mode is gone.
- This amends ADR-010: client links now do participate in skip, but on
  link-record evidence rather than the component lockfile. Re-linking
  to refresh a pairing token requires `--force`.
- The skip is not existence-only. Stratum stores a hash of the merged
  client settings next to the record, so a changed port, access level,
  label or public URL re-links. A record made before stratum kept hashes
  adopts the current config as its baseline instead of forcing a
  re-link of the whole fleet on the first apply.
- A link record is cleared when the machine it describes stops being that
  machine: on a create (the host is new) and on a delete (the host is
  gone). A record that outlived its host would make `apply` skip the
  link and report success while the client points at a dead machine.
- herdr-app uses the same `client-links/<client>/<machine>.json`
  convention and benefits from the same skip; `hc machine add` is
  idempotent-safe when `--force` does run it.
- Accepted trade-off: if a link is removed out-of-band (for example
  `t3 environment unlink` run by hand), the stale record makes `apply`
  skip re-linking until `--force` or the client's `unlink` verb runs.
  The record is stratum's source of truth; the client's `status` verb
  remains the way to see the real state.
- Known limitation (resolved): the record directory used to be keyed by
  the plugin's own name (the basename of its kit directory), and the
  client scripts hardcoded the same name. Two registrations of
  same-named clients from different sources (for example the built-in
  `t3` and a user plugin also named `t3`, enabled together) shared one
  record directory, so their records collided. The fix belongs in the
  script contract (pass the record directory via env), and that is what
  now happens: `apply` and `delete` pass `STRATUM_CLIENT_RECORD_DIR`,
  and the kit's client scripts read it. A source-qualified client keeps
  its records in `client-links/<source>-<client>`, so two of them no
  longer collide. A client bundle ejected before this change hardcodes
  the old path; it keeps the bare directory, and the config check reports
  the collision so the operator can re-eject it.
