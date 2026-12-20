# Does stratum need a human-facing surface beyond the CLI

Status: open
Type: grilling
Blocked by: 01-research-peer-landscape.md, 02-research-stratum-evidence.md

## Question

Does stratum need a human-facing surface beyond the CLI at all, and if so which one: a web UI, a read-only MCP or JSON surface, a CLI that renders better in a browser, or neither?

This question exists because the two research tickets changed the frontier. The peer landscape shows the dominating job in comparable tools is live-state visibility, and that MCP surfaces already cover fleet administration in Coder and Fleet.dev, while the visibility job can also be served by rendering the existing JSON envelopes. The repo's own evidence says the same: ADR-011 names `inventory` as "the intended web UI its first view", and the mutating verbs have no structured output, no fleet-wide progress and no rollback registry.

Decide the destination of this effort with that in hand: whether the answer is a web UI spec, a read-only MCP surface over the existing verbs, a CLI that renders better in a browser, or a recorded decision to keep the CLI and build nothing.

Facts are the agent's job; the decision is yours.
