# ADR-020: one session model for the CLI, the MCP server and the web

## Status

Accepted - 2026-12-25. It extends ADR-017, which it does not undo, and
absorbs the web surface's session ADR, renumbered ADR-021. The code lands
with it: `internal/session` is the store, `config/schema/session.schema.json`
is the published schema, `cmd/stratum/session.go` is the CLI verb.

## Context

ADR-017 made a session a local record plus an event stream, so that a
process other than the one driving the session can see it. That is the
right shape, and the CLI and the MCP server now share it.

The web surface (PR #182, branch `feat/web-ui`) was built against the
same problem and reached a different shape. Its ADR, which was numbered
ADR-015 and collided with the live-verification policy of #160, defines
its own session and its own event:

```
session: id, kind, machine, title, control, state, started_at,
         ends_at, ended_reason, input_mode
event:   seq, t, type, text
```

Its states are `starting`, `running`, `ended` and `failed`. Its
`control` field names the client that may drive the session. Its events
carry a `text` field and a type drawn from `output`, `input`, `control`,
`state` and `error`.

Two shapes for one thing means the surfaces cannot share a session. A
session the CLI opened is invisible to the web, and a session the web
opened is invisible to the CLI. The operator's terminal and the
operator's browser would be looking at two different fleets.

The kinds are the other half of the problem. The product wants four: a
shell on a machine, a coding agent on a machine, a browser on a machine
and a device on a machine. They have to be the same four names in every
surface, or a session cannot be described once and rendered three ways.

## Decision

There is one session model. It is published as a versioned JSON schema,
`config/schema/session.schema.json`, and implemented in one Go package,
`internal/session`. The CLI, the MCP server and the web surface all
read and write that shape. No surface keeps a second store.

**The kinds are `terminal`, `agent`, `browser` and `device`.** A
terminal is a shell on a machine; an agent is a coding agent on a
machine; a browser is a browser on a machine; a device is a device on a
machine. The web's `kind` names are carried over unchanged.

**The holder is a token.** `open` mints it, `take` rotates it, `release`
drops it, and a client that does not hold the session cannot drive it.
The token is the web's `control` field, with one difference: it is a
secret, not a display name. Every view masks it as `[redacted]`, and the
event stream does not carry it at all. The web's rule that control is
exclusive and visible becomes: control is exclusive, and visible only to
its holder.

**The token is a coordination token, not a secret against a local
reader.** It sits in the session record, in the operator's config
directory, so a process that can read that directory can read it. What
the token buys is that two clients that share a fleet do not drive the
same session by accident. `take` is therefore a deliberate takeover: a
new client may take a session it does not hold, and the previous
holder's token stops working. That is what makes a session recoverable
when the client that held it died, and it is why `take` does not require
the token it replaces.

**The events are appended to a file.** `open`, `input`, `take`,
`release`, `close` and `error`, each with a sequence number and a time.
An `input` event carries the command, the exit code and the output.

**The end reason is `closed` or `expired`.** A session that was closed by
its holder is `closed`; one that outlived its lifetime is `expired`. An
empty end reason means the session is still open.

**Expiry is a field.** `expires_at` is set when a session is opened with
a lifetime and is empty when it has none.

The web's fields map onto the published schema as follows.

| Web field | Published field |
|---|---|
| `machine` | `host` |
| `title` | `name` |
| `control` | `holder` (a masked token) |
| `state` (`starting`, `running`, `ended`, `failed`) | `state` (`open`, `closed`) plus `end_reason` |
| `started_at` | `created_at` |
| `ends_at` | `expires_at` |
| `ended_reason` | `end_reason` |
| `input_mode` | dropped |
| event `t` | event `time` |
| event `text` | event `stdout` and `stderr` |

The web's `failed` state folds into `state: closed` with the failure in
the last event, because a failure is a reason the session ended, not a
state it rests in. `input_mode` is dropped: the exec path is
line-oriented today, so the field would name a distinction the code does
not yet make. It comes back when a substrate needs it, and the schema
version moves with it.

**A record carries its schema version.** `schema_version` is `v1`. A
surface that reads a record whose version it does not know refuses it
rather than guessing at the fields. The schema is versioned so that the
web surface can land after the CLI, not with it.

## Consequences

- A session opened by the CLI shows up in the web surface, and one
  opened in the web surface is drivable from the terminal. That is the
  point of the decision.
- The web branch has to be rewired onto `internal/session`: it keeps the
  screens, and it drops its own session store. Until it is, the web
  surface is the one place where the two models coexist, and the plan
  marks PR #182 for rework on exactly that ground.
- The duplicate ADR-015 is gone. ADR-015 is the live-verification policy;
  the web surface's ADR is ADR-021.
- The device kind is declared but not yet backed by an origin that offers
  a device screen to watch and type into. The surfaces say so plainly
  rather than pretending, which is the same honesty ADR-021 set out.

## Alternatives considered

- **Keep two schemas and translate between them.** Rejected: a
  translation is a second set of semantics to keep true, and the failure
  is silent - a session that half-migrates looks alive on one surface and
  dead on the other.
- **Let the web keep its own store and have the CLI read it.** Rejected:
  the same problem with the direction reversed, and the CLI would depend
  on a branch that is not merged.
- **Make the CLI depend on the web's Go types.** Rejected: the CLI and
  the MCP server are the older surfaces and the web is newer and larger.
  The shared model belongs in a package both can take.

## Open questions

- The web surface's own `input_mode` has no equivalent yet. When the
  exec path grows a substrate that is not line-oriented, the schema gains
  the field and the version moves to `v2`.
- The device kind has no origin behind it yet. The kind is published so
  the surfaces can agree on the name; the origin lands on its own
  schedule.
