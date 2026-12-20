## Destination

A spec for stratum's human-facing surface that is ready to implement: the single operator job it serves, the surface it exposes, where it runs, and how it relates to the machine-scoped MCP server in issue #119.

The surface is not yet decided to be a web UI. The two research tickets moved the frontier: peer tools are dominated by live-state visibility rather than approval, and the visibility job can be served by rendering the JSON envelopes stratum already emits. This map decides which surface, then specifies it. If the answer is "no new surface, keep the CLI", that is a valid destination and the map says so.

## Notes

Domain: stratum manages fleets of coding-agent hosts. Vocabulary in use: machine, origin (instabox, altare, ssh, local), component, client, stack, plan, apply, snapshot, lockfile, agent capability. Read the relevant ADR in docs/adr before deciding anything; ADR-005 (CLI follows config axes), ADR-008 (origin lifecycle owned vs adopted) and ADR-011 (machine identity) constrain a UI.

Skills every session should consult: grilling and domain-modeling for conversations, research for evidence, codebase-design for module shape. Decisions that are hard to reverse, surprising and contested belong in docs/adr.

Standing preferences: stratum stays CLI-first; Go code never calls a vendor API directly, every remote action goes through an origin script; plan before apply; no speculative scaffolding; ASCII-only user-facing text.

## Decisions so far

<!-- one line per closed ticket, linking the ticket that holds the detail -->

- [Peer fleet tool web UI landscape](issues/01-research-peer-landscape.md): the dominating operator job across 18 comparable tools is live-state visibility (12 of 18), not approval (4) and not multi-user; MCP surfaces are added after the UI, to serve agents, and no tool was found where MCP was the reason a UI was built.
- [Stratum's own evidence for a human surface](issues/02-research-stratum-evidence.md): the read-only verbs already emit one shared JSON envelope, the mutating verbs emit no structured output and have no fleet-wide progress or rollback registry, and ADR-011 names `inventory` as the intended web UI's first view.

## Not yet specified

- Identity and auth for a served surface. Depends on who the users are.
- Where fleet state comes from: live probes or cached snapshots, and how long history is kept.
- Whether the surface ships inside the stratum binary or as a separate process.
- Frontend stack, and how the surface is packaged and served.
- Whether apply progress is streamed, and over what mechanism.
- Audit trail of who changed what, and when.
- Whether the surface reads the machine-operation layer directly or consumes an HTTP API.
- Mobile and responsive scope.
- Whether snapshot rollback is in the first version.

## Out of scope

- Adding a streamable HTTP transport to the MCP server in issue #119. That issue stays stdio-only; HTTP MCP would be a separate effort with its own auth and per-token scope decisions.
- Building the surface itself. This map produces decisions and a spec, not code.
- Replacing the CLI for routine single-host work.
- Agent-facing MCP hubs and writing MCP server config into agent files: magpie owns that.
