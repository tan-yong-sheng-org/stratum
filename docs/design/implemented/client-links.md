# What is implemented: client link health

A client link is a record stratum writes when a client registers itself
with a remote service: the T3 client writes an environment id into
`<state>/client-links/t3/<machine>.json` (a source-qualified client
keeps its own directory - see "Separate record directories per client
source" below). Nothing read that record back,
so a link unlinked by hand, a revoked credential, or an offline peer left
every verb green. This entry records what reads it and what that reading
means.

## Client link health in status (2026-12-08)

`status` reads the record (environment id only) and asks
`t3 environment list --json` whether the environment still exists:

- `internal/status/client_links.go`: `ClientLinkHealth` per declared t3
  client with state `not_linked`, `present`, `missing` or `unknown`. The
  environment list is parsed tolerantly and bounded by a 30s timeout.
- `MachineRow.ClientLinks` renders as a LINKS column plus a detail line.
  A missing environment is drift; a live peer that cannot be reached is a
  failure. `--live` adds `status` and `lastError`, redacted.
- The environment status is untrusted text: it is redacted, bounded, and
  restricted to a token shape before it reaches the JSON report or the
  detail line. An empty status means the CLI did not say, so it is
  unverifiable rather than wrong, and it does not fail the report.
- The problems list, the row verdict and the rendered label share one
  `LinkUnreachable` predicate, so a status cannot be a problem in one
  place and a detail in another.
- Unreachable peers, unreadable records and failed list commands stay
  details: unverifiable is not known to be wrong. A missing environment is
  drift and exits nonzero.
- The colours follow the row state: a missing link is drift (yellow), a
  live unreachable peer a failure (red), an unverifiable link yellow. A
  missing link stays drift through every settle pass.
- `Doc.ClientRecordDir` resolves the record directory for apply and
  status alike, so a namespaced client key cannot make them disagree.

## Separate record directories per client source (2026-12-08)

The record directory was named after the plugin's own directory, so two
clients with the same plugin name from different sources shared one
directory: `user/t3` and `fleet/t3` both resolved to
`client-links/t3`, and linking one overwrote the other's record.

The directory now follows the client key:

- `Doc.ClientRecordSegment` resolves the directory name under
  `client-links/`. A source-qualified key gets a qualified name
  (`user-t3`, `fleet-t3`); an unqualified key keeps the bare name, so an
  installed fleet keeps its records where they already are.
- The record is written by the client's own link script, so the script
  has to know the directory. `apply` and `delete` pass it as
  `STRATUM_CLIENT_RECORD_DIR`, and the kit's client scripts read it. The
  scripts fall back to the old hardcoded path when the variable is
  absent, so a script run by hand still works and an older script keeps
  working.
- A client bundle ejected before this change hardcodes the old path and
  ignores the variable. Such a client keeps the bare directory, because
  its record is written there and a different directory would make the
  record unfindable and the link would be repeated on every apply. The
  config check reports the collision and names the fix (re-eject the
  plugin), rather than letting one link silently overwrite another.
- The record, hash sidecar and sweep helpers all use the qualified
  segment, so a qualified client's records survive the sweep that clears
  a deleted machine's records.

Verified with the real scripts and a stub `t3`: two source-qualified
clients write their records into their own directories, and with no
variable the scripts still write and remove `client-links/t3`.

## The doctor client links check (2026-12-08)

`doctor` groups its findings into one check per subject, so the link
health status already reports becomes one `client links` check:

- The check fails only for a link whose environment is absent from the
  environment list. That is the one finding the control plane confirms.
- An unreachable peer, a failed environment-list command and a record
  without an id stay details: doctor must not fail a healthy fleet
  because the client could not be asked.
- The check is skipped entirely when no machine declares a t3 client, so
  it never appears as a meaningless pass.

Verified: a missing environment fails the `client links` check and the
doctor run; a failing environment list leaves the check ok with a detail
explaining why the link is unverified.

Verified against a temporary fleet with a stub `t3`: present -> `linked`,
empty list -> `missing` (drift, exit 1), unreachable + token-bearing
`lastError` -> `fail` with the token redacted, no record -> `not linked`
(exit 0), `t3` off PATH -> `unknown`.
