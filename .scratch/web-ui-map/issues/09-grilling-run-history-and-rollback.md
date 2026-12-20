# Does fleet-wide run history and a rollback point come first

Status: open
Type: grilling
Blocked by: 04-grilling-admin-verbs.md

## Question

The durable half of "review and approval" is not a human gate, it is a fleet-wide diff plus a persisted record of what ran and what to revert to. Decide whether that is in scope for the first version of the surface, and what it looks like.

Evidence:

- Apply aborts at the first failing machine (`internal/apply/apply.go:63-69`, issue 49), so the operator loses the state of the machines after the failure point.
- `snapshot list` prints the vendor's raw output (`internal/apply/snapshot.go:59-64`) with no registry of which snapshot belongs to which machine.
- There is no run history anywhere in the Go implementation.
- The previous bash kit's web console was removed, and it had the same missing pieces (`references/GUIDE.md:765`).
- Peers show the same pattern: durable state and the rollback point live with the tool that performs the change, not in a separate UI.

Facts are the agent's job; the decision is yours.
