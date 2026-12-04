# ADR-008: Origins carry a lifecycle: owned or adopted

## Status

Proposed — evidence assembled and advisor-reviewed; the choice between the two values is still the user's to make; approval and implementation pending.

## Context

ADR-007 makes the laptop a first-class machine through a `local` origin. That forces a question the design had not asked: not every machine Stratum touches is disposable.

Advisor review on 2026-12-06 named the distinction sharply. Remote sandboxes (instabox) are cattle: created by Stratum, owned by Stratum, safe to destroy. The laptop is a pet: long-lived, hand-modified, holding work that exists nowhere else. Every safety property in the kit today assumes cattle.

The same distinction applies to `ssh` origins. An `ssh` target can be a fresh box Stratum just provisioned, or a host the operator has used for years. The origin type alone does not tell us which.

Today the kit has no way to express this. `stratum delete --purge` behaves the same against a disposable sandbox and against a machine that might be the operator's own workstation.

## Decision

Pending. Two options are on the table.

### Option A: `lifecycle = "owned" | "adopted"` on the origin

Each origin instance declares whether Stratum owns the machine's lifecycle.

- `owned` (instabox, ssh to a fresh box): Stratum may create, configure, update and delete. Today's semantics are unchanged.
- `adopted` (local, ssh to a host already in use): Stratum adopts what it finds. Installs must not clobber existing configuration. `delete` is refused unless the operator passes an explicit override. The lockfile records observation (what was found) rather than intent (what Stratum meant to do).

Cost: one new field, plus gating in `delete` and install paths. The `local` origin cannot be implemented until this is settled, because it determines what `delete --purge` may do to a laptop.

### Option B: no lifecycle attribute; gate destructive verbs on the origin type

`local` is simply never destructible, and `delete` against it is always refused. `ssh` stays cattle because the operator is expected to point it only at disposable boxes.

Cost: smaller change, but it bakes the assumption into the origin type rather than the machine. An operator who later wants to manage a long-lived ssh host has no way to say so, and the laptop rule is a special case rather than a principle.

## Consequences

- Option A is more general and matches the advisor's framing; it costs one field and a handful of conditionals.
- Option B is smaller but leaves the pet case unexpressed for ssh, and makes `local` a special case in the delete path.
- Either way, the `local` origin (ADR-007) must not ship before this is decided.
- The lockfile (ADR-003) behaves differently under the two options: under A, an adopted machine's lockfile records observed state; under B the distinction is implicit in the origin type.

## Open questions

- Does `adopted` also relax the preflight gates, or only destructive verbs?
- Should `adopted` change how `update` behaves (never touch a file the operator may have edited by hand)?
- Is there a third state, such as `managed` (Stratum owns it but the operator also uses it), or are two enough?
