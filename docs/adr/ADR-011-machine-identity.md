# ADR-011: One machine identity, and no patch verb

## Status

Partially implemented - 2026-12-08: the `create` guard (decision 4) ships in `internal/apply/createguard.go` with the `--allow-unlisted INSTANCE:NAME` flag; the `rename` verb (decision 2) does not exist yet.

## Context

A machine has two names - the key in `config.toml` and the name the origin knows it by - and nothing enforced that they match, so `ensureOrigin` read "no such machine" as "create it"; a config naming seven instances where two vendor-side names differed would have created a second paid machine (`internal/apply/createguard_test.go`).

## Decision

1. The config machine key IS the vendor-side name; where an origin can rename, the kit renames, and it never resolves a mismatch by creating a second machine.
2. Identity changes go through an origin `rename` verb, an optional verb in the same tier as `snapshot` and `secrets`; an absent optional verb must not degrade into `create`.
3. No `patch` lifecycle verb: change what a machine runs with a component that has `probe` and `install`, change identity with `rename`, make a one-off change with `apply --component NAME --force`.
4. `create` is guarded on owned origins (ADR-008): before creating, `apply` and `update` list the origin and refuse when it holds a machine the config does not name, naming both machines and taking an explicit flag to proceed; adopted origins are untouched. The guard is a refusal, not a repair - guessing which name the operator meant is the inference that produced the incident. The `list` output is read as either a JSON array of objects with a `name` field or plain lines, one name each; anything else - an empty output, a JSON object, an entry with no name - is an error, not an empty list.

## Consequences

- `rename` maps to `PATCH /v1/machines/{id}` on instabox: the ID, port URLs and SSH certificates survive, and the guest hostname follows at the next start.
- The lockfile is keyed by machine name (ADR-003), so a rename leaves no records and the next `apply` runs that machine's components in full (ADR-010).
- `plan` cannot see any of this - it reads the config, never the vendor inventory - while `inventory` compares declared machines with each provider account; the create guard protects `apply` and `update` when a create is attempted. The naming scheme is not changed here: positional and role names are both acceptable, but a config may not change scheme without renaming the machines it already owns.
