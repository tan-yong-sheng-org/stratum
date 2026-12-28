# Surface feature maps

Four maps, one per use case the operator wants stratum to serve: cloud
agents, remote device use, remote browser use, and an ephemeral sandbox
terminal. Each map answers the same four questions about one capability:

- What does it do on the CLI?
- What does it do over MCP?
- What does it do in the web UI?
- What is still missing, and where does each gap get decided?

Every status in these maps is one of four words, and they mean the same
thing in every row of every table:

| Status | Meaning |
| --- | --- |
| implemented | It works today, end to end, and the proof column names the code that does it |
| partial | Part of it works, and the row says which part |
| planned | The design is decided and the code is not written |
| unsupported | There is no mechanism, and the row says why |

A map never says a capability is "implemented as designed". If the design
is decided and the code is missing, the status is planned. If the code
exists and only half of it works, the status is partial.

## The maps

| Map | Use case | CLI | MCP | Web |
| --- | --- | --- | --- | --- |
| [Cloud agents](surfaces/cloud-agents.md) | A coding agent running on a machine stratum manages, talked to through a session | implemented | partial | partial |
| [Remote browser use](surfaces/browser-use.md) | A real browser on a fleet machine: open, snapshot, click, fill, screen as PNG | partial | unsupported | partial |
| [Remote device use](surfaces/device-use.md) | Watching and driving a screen: a Linux desktop, an Android device | unsupported | unsupported | unsupported |
| [Ephemeral terminal](surfaces/ephemeral-terminal.md) | A named shell record on one machine, with an event stream and a TTL | implemented | partial | implemented |

Read the map for the capability you are working on. The other three are
one click away, because the gaps in one often explain a gap in another:
the MCP server has no session tool at all, which is the same fact in three
of these maps.

## What the maps share

One session model. `internal/session` holds the record, the event stream
and the holder rule (ADR-020). The CLI verb is `cmd/stratum/session.go`;
the web surface drives the same package through `internal/sessionrun`
(`internal/webui/sessions.go:139,212`). There is no second backend and no
mock data anywhere in these maps: a session opened in the browser runs the
same program on the same machine as a session opened in the terminal.

One security posture. The web surface binds to loopback only, mints a
per-run token, checks the Host and Origin headers, and serves no CDN
assets (`internal/webui/webui.go:113,119,225,262`). The operator may
drive sessions and write fleet config, component overlays and the gateway
key; the gateway key's value goes to `auth.json` and is never displayed.
Apply, create, delete and lifecycle stay in the CLI.

## Where these sit

- [`web-surface.md`](web-surface.md) - the journey-level contract for the
  web UI: entry, happy path, failure paths and end state per journey, the
  state inventory, and the acceptance criteria that prove each journey
  finished (visible result and persisted value both).
- `docs/design/capability-matrix.md` - what works today per domain, with
  the file that proves it.
- `docs/plan/cli-mcp.md` - the plan of record for the CLI and the MCP
  server, with a verdict per open pull request.
- `docs/plan/web-ui.md` - the plan of record for the web surface.
- `docs/adr/` - why, not what. ADR-021 is the web surface and the operator
  sessions; ADR-025 is the write boundary the surfaces run on.

Where a map and a plan disagree, the map wins: a map describes what the
code does, and a plan describes what it is meant to do next.
