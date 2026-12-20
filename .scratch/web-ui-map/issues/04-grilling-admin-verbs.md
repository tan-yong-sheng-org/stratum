# Does the human surface own fleet-admin operations

Status: open
Type: grilling
Blocked by: 03-grilling-human-surface.md

## Question

Does the human surface own fleet-admin operations, or stay machine-scoped like the MCP server in issue #119?

Stratum's admin surface is apply, update, delete, create, config edits, component install, snapshot, inventory and doctor. Issue #119 deliberately keeps those out of the MCP surface because the caller is an agent. Decide whether the human surface exposes them, which of them, and what confirmation and rollback affordance each mutating action gets in a browser.

Answer with the constraint that the surface is operator-facing: a browser cannot prompt a terminal, so any destructive action needs a designed confirmation, and the audit story follows from that choice.

Evidence to bring: apply aborts at the first failing machine (`internal/apply/apply.go:63-69`, issue 49), `delete` has an owned-versus-adopted gate (ADR-008), and `create` has an unlisted-machine guard (ADR-011).

Facts are the agent's job; the decision is yours.
