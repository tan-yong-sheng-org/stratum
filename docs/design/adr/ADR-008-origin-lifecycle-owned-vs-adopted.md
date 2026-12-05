# ADR-008: Origins carry a lifecycle: owned or adopted

## Status

Accepted - 2026-12-06. Option A (`lifecycle = "owned" | "adopted"` on the origin instance). Implementation: the field, its validation and the delete gating land with this decision; the `local` origin (ADR-007) builds on it.

## Context

ADR-007 makes the laptop a first-class machine through a `local` origin. That forces a question the design had not asked: not every machine Stratum touches is disposable.

Advisor review on 2026-12-06 named the distinction sharply. Remote sandboxes (instabox) are cattle: created by Stratum, owned by Stratum, safe to destroy. The laptop is a pet: long-lived, hand-modified, holding work that exists nowhere else. Every safety property in the kit today assumes cattle.

The same distinction applies to `ssh` origins. An `ssh` target can be a fresh box Stratum just provisioned, or a host the operator has used for years. The origin type alone does not tell us which.

Today the kit has no way to express this. `stratum delete --purge` behaves the same against a disposable sandbox and against a machine that might be the operator's own workstation.

## Decision

**Option A.** Each origin instance declares whether Stratum owns the machine's lifecycle.

```toml
[origins.work]
type = "instabox"
lifecycle = "owned"   # default when omitted

[origins.personal]
type = "altare"
lifecycle = "adopted"
```

- `owned` (the default): Stratum may create, configure, update and delete. Today's semantics are unchanged, so an existing config keeps working without edits.
- `adopted`: Stratum adopts what it finds. Installs must not clobber existing configuration. `delete` is refused unless the operator passes an explicit override. The lockfile (ADR-003) records observation (what was found) rather than intent (what Stratum meant to do).

Option B (no field; gate destructive verbs on the origin type) was rejected. It leaves the pet case unexpressed for `ssh` origins, and makes `local` a special case in the delete path rather than a consequence of a stated principle.

## Consequences

- The `local` origin (ADR-007) is `adopted` by construction: a laptop is never owned by Stratum.
- `adopted` changes what `delete` may do, and therefore what `--purge` means there. `delete` against an adopted origin is refused by default and requires an explicit override.
- Under the lockfile (ADR-003), an adopted machine's lockfile records observed state, so `status` can tell "the operator changed this" from "Stratum never applied this".
- The default is `owned`, so no existing config changes behaviour on upgrade.

## Open questions

- Does `adopted` also relax the preflight gates, or only destructive verbs? For now it gates destructive verbs only; the preflight gates are unchanged.
- Should `adopted` change how `update` behaves (never touch a file the operator may have edited by hand)? Not yet decided.
- Is there a third state, such as `managed` (Stratum owns it but the operator also uses it)? Two states are enough for now; a third is a follow-up if a real case appears.
