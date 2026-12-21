# ADR-011: One machine identity, and no patch verb

## Status

Partially implemented - 2026-12-08. The `create` guard (decision 4) ships in `internal/apply/createguard.go` with the `--allow-unlisted INSTANCE:NAME` flag on `apply` and `update`. The `rename` verb (decision 2) does not exist yet.

## Context

A machine has two names - the key in `config.toml` and the name the origin knows it by - and nothing enforced that they match. `ensureOrigin` read "no such machine" from the origin as "create it", so on 2026-12-07 a config that named seven instances where the vendor held two produced an 80-step `plan` and would have created a second paid machine on `apply`, while the original kept billing and stayed unreachable by `status`, `update` and `delete`.

## Decision

1. One identity: the config machine key IS the vendor-side name. Where an origin can rename, the kit renames; it never resolves a mismatch by creating a second machine.
2. Identity changes go through an origin `rename` verb, an optional verb in the same tier as `snapshot` and `secrets`. An absent optional verb must not degrade into `create`.
3. No `patch` lifecycle verb. Change what a machine runs with a component that has `probe` and `install`, change identity with `rename`, make a one-off change with `apply --component NAME --force` or a script outside stratum.
4. `create` is guarded on owned origins (ADR-008): `apply` lists the origin first, and if it holds a machine the config does not name, it refuses to create, names both machines, and takes an explicit flag to proceed. Adopted origins are untouched. The guard is a refusal, not a repair - guessing which name the operator meant is the inference that produced the incident.

## Consequences

- `rename` maps to `PATCH /v1/machines/{id}` on instabox: the ID, port URLs and SSH certificates survive, and the guest hostname follows at the next start or resume.
- The lockfile is keyed by machine name (ADR-003), so a rename leaves no records and the next `apply` runs that machine's components in full (ADR-010). The cost is one idempotent apply.
- `plan` cannot see any of this - it reads the config, never the vendor inventory - so the guard is the only safety net until `inventory` exists. The naming scheme is not changed here: positional and role names are both acceptable, but a config may not change scheme without renaming the machines it already owns.
