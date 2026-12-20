# Does the MCP admin boundary in issue #119 stand

Status: open
Type: grilling
Blocked by: 03-grilling-human-surface.md, 04-grilling-admin-verbs.md

## Question

Issue #119 keeps fleet administration out of the MCP surface because the caller is an agent. Coder and Fleet.dev put fleet administration in their MCP surfaces. The difference is the calling context: stdio with the operator's own credentials versus a hosted multi-tenant endpoint with per-client auth.

Decide whether stratum's rule stands as written, whether it needs to be stated more precisely (per-transport rather than per-surface), and what would have to be true before admin verbs could be exposed over MCP at all.

If the answer changes #119, that is a follow-up issue on the MCP spec, not a change to this map's tickets.

This is related to but not the same as ticket 04: a human surface and an agent surface are different callers and may carry different scopes.

Facts are the agent's job; the decision is yours.
