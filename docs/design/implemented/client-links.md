# What is implemented: client link health

A client link is a record stratum writes when a client registers itself
with a remote service: the T3 client writes an environment id into
`<state>/client-links/t3/<machine>.json`. Nothing read that record back,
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
- Unreachable peers, unreadable records and failed list commands stay
  details: unverifiable is not known to be wrong. A missing environment is
  drift and exits nonzero.
- The colours follow the row state: a missing link is drift (yellow), a
  live unreachable peer a failure (red), an unverifiable link yellow. A
  missing link stays drift through every settle pass.
- `Doc.ClientRecordDir` resolves the record directory for apply and
  status alike, so a namespaced client key cannot make them disagree.

Verified against a temporary fleet with a stub `t3`: present -> `linked`,
empty list -> `missing` (drift, exit 1), unreachable + token-bearing
`lastError` -> `fail` with the token redacted, no record -> `not linked`
(exit 0), `t3` off PATH -> `unknown`.
