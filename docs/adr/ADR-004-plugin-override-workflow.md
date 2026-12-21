# ADR-004: Plugin overrides are ejected copies

## Status

Partially implemented - `eject`, `diff` and `reset` ship in `cmd/stratum/plugin.go`; `new`, `validate` and `source` are not built.

## Context

A user who wants to change a bundled plugin needs somewhere to put the change that does not mutate the kit. Editing the kit in place hides the change from `plan` and from `git diff`.

## Decision

Overrides are whole-bundle copies in the plugin home (ADR-002), registered as `user/<key>`, which shadows the built-in only when the config names the copy with the `user/` prefix. Three verbs: `plugin eject <axis>/<name> [key]` copies the bundle to `user/<key>`, rewriting only the manifest `name`, and fails if it is already ejected; `plugin diff` reads only and exits 0 when the plugin is not ejected; `plugin reset` deletes the copy. None of them edits config, so `config validate` flags a config that still names a copy whose files are gone; `stratum plugin list` shows what was ejected.

## Consequences

- Customisation is visible and reversible: the copy lives in the user's home, in git if they choose, and `reset` removes it.
- `doctor` can warn about an ejected plugin that shadows a built-in.
- `new`, `validate` and `source` are the natural next step; they are not part of this decision.
