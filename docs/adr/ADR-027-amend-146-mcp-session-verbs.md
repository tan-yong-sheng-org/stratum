# ADR-027: amend #146 -- MCP session verbs for the ADR-020 session model

## Status

Draft -- amendment to the #146 resolution (2026-12-22), approved by the
owner in chat on 2026-12-26, following the ADR-026 amendment. Recorded in
the repo and posted to GitHub issue #146 as a comment for the record.

## Context

ADR-020 defines one session model -- `terminal`, `agent`, `browser`,
`device` -- shared across the CLI, MCP, and web surfaces. Today only the
CLI implements it (`stratum session open|input|watch|take|release|close|
list|show`, verified live against the `pi` agent CLI on 2026-12-26). The
MCP surface, per #146 and extended by ADR-026, is a fleet-verb layer:
`list_machines`, `exec_command`, `read_file`, `write_file`, `port_url`,
`start_machine`, `stop_machine`, plus the ADR-026 device-input verbs and
the capped sandbox create/delete. None of those can open, feed, or close
a session, so an MCP client cannot drive cloud agents, remote browsers,
or remote devices as sessions -- the three capability pillars from the
delegation on #144.

The owner was asked directly whether MCP session verbs are in scope and
answered yes on 2026-12-26. This ADR is the authority record for that
widening; it does not reopen any other #146 decision.

## Decision

Add session verbs to the MCP surface, mirroring the CLI session model:

- `session_open` -- kinds `terminal`, `agent`, `browser`, `device`;
  requires a declared machine name and a session name; optional TTL,
  capped at 4 hours. The `agent` kind may only run agent commands the
  machine's components declare (pi, codex, claude, opencode) -- never an
  arbitrary command line.
- `session_input` -- send input to an open session; requires the
  session's holder token, so a second client cannot hijack a held
  session.
- `session_watch` -- read session output/events.
- `session_take` / `session_release` -- holder transfer, same semantics
  as the CLI.
- `session_list` / `session_show` / `session_close` -- discovery and
  teardown; close is allowed on any session the server itself opened or
  that is unheld.

Safeguards carried over from #146 and ADR-026:

- Nothing runs on undeclared machines; the same machine-scoping rule the
  seven fleet verbs get applies.
- Sandbox-backed sessions inherit the ADR-026 caps: lifetime at most 4
  hours, at most 2 per account.
- Every tool carries honest annotations (read vs. write) in its schema,
  same as the existing surface.
- A single config flag gates the whole session surface; default off.
- The surface stays stdio-only; the #146 reopening trigger (a hosted
  transport) is unchanged and still open.

Explicitly out of scope: no `apply`, no config edits, no machine
create/delete beyond the ADR-026 capped sandbox verbs, no new axes.

## Consequences

- The agent-facing surface grows from fleet verbs plus device-input verbs
  to include the full session lifecycle. An MCP client can now do
  everything the CLI's `stratum session` can, within the caps above.
- #146's "no create/delete" line keeps its ADR-026 exception and gains no
  new one: session verbs create *sessions*, not machines, except where a
  session is sandbox-backed and then ADR-026's caps apply unchanged.
- Agent sessions over MCP run real agent CLIs and burn real tokens on the
  operator's accounts -- the same cost the CLI already carries, now
  reachable by any connected MCP client. The config flag is the brake.
- Q3's reasoning is unchanged: consent is the operator starting the
  server; the stdio pipe cannot ask and wait.

## Alternatives considered

- **Keep sessions CLI-only, expose only fleet verbs over MCP.** Rejected
  by the owner: the point of the four capability pillars is that an MCP
  client (another agent, a script) can drive them without shelling out.
- **One coarse `session_exec` tool instead of the lifecycle verbs.**
  Rejected: the CLI model's holder-token, watch, and take/release
  semantics exist to make shared sessions safe; collapsing them into one
  call would drop that safety for no simplicity gain -- the verbs map
  one-to-one onto code that already exists.

## Open questions

- Whether `browser` and `device` session kinds over MCP need additional
  per-capability gating (e.g. only machines whose components declare a
  browser or device capability) beyond the declared-machine rule. The
  CLI enforces this at component resolution; the MCP layer should reuse
  the same check rather than re-implement it.
- Token/cost visibility: agent sessions over MCP have no spend meter.
  ADR-026's cap reasoning (a bound is enough for this leg) is assumed to
  carry over, but a session TTL does not bound token spend inside it.
