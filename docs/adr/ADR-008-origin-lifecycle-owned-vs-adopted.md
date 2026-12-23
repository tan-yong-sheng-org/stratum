# ADR-008: Origins carry a lifecycle: owned or adopted

## Status

Partially implemented - 2026-12-06. Option A (`lifecycle = "owned" | "adopted"` on the origin instance) is the accepted decision. The field is in `internal/config`; the delete refusal, the create-guard exemption and the status label are in `internal/apply` and `internal/status`. Two of the three adopted promises below have not been built yet: installs do not yet avoid clobbering what they find, and the lockfile does not yet record observation rather than intent.

## Context

ADR-007 makes the laptop a first-class machine, which forces a question the design had not asked: not every machine Stratum touches is disposable. Sandboxes are cattle - created by Stratum, safe to destroy. The laptop is a pet: long-lived, hand-modified, holding work that exists nowhere else. Without a way to express that, `stratum delete --purge` treats a disposable sandbox and the operator's own workstation alike.

## Decision

Each origin instance declares `lifecycle = "owned"` (the default) or `"adopted"`. `owned` means Stratum may create, configure, update and delete, which is today's semantics, so existing configs keep working. `adopted` means Stratum adopts what it finds: installs must not clobber existing configuration, `delete` is refused unless the operator passes an explicit override, and the lockfile (ADR-003) records observation rather than intent. Option B (no field; gate destructive verbs on the origin type) was rejected - it leaves the pet case unexpressed for `ssh` and makes `local` a special case in the delete path.

## Consequences

- The `local` origin is `adopted` by construction: a laptop is never owned by Stratum.
- The default is `owned`, so no existing config changes behaviour on upgrade.
