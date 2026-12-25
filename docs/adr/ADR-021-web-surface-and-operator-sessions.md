# ADR-021: A local web surface, and operator input to a session

## Status

Renumbered on 2026-12-25, from ADR-015. The develop branch already
carries an ADR-015 (live verification before shipping), so two decisions
would have shared a number. The decision itself is unchanged.

Proposed, and being built. The decision is in force on the `feat/web-ui`
branch: the surface, the session schema and the operator input it allows
are implemented, and the ADR lands with them. It extends the read-only
local surface of issue #120 with one thing: an operator may drive a live
session. It decides the open questions in issue #130 (where the surface's
state comes from) and issue #131 (the token's lifecycle).

The browser kind is built, on top of the screen one origin in the kit
offers. The device kind is not: no origin offers a device screen to watch
and type into, so the surface says so plainly instead of pretending.

Amended on 2026-12-25: the read-only rule is retired. Round 10 of the
boundary work retires it, and the surface now edits the fleet config. The
rest of fleet admin stays out, and the full Round 10 answer is not in the
repository, so the amendments below build the two writes that are named
and mark the rest as blocked. The plan is `docs/plan/web-ui.md`.

## Context

Issue #120 settles that stratum's human surface is local, read-only and
served by the stratum binary: a local HTTP listener on 127.0.0.1 started by
a new verb, a token on the first load and a header afterwards, and a page
that reads the machine-operation layer in-process, the same layer `status`
and `doctor` use. Issue #124 keeps every fleet-admin operation out of the
surface. Issue #125 keeps it to one operator on one laptop: no login, no
roles, no credential store.

That is enough to watch a fleet. It is not enough to work with one. Three
jobs want the operator to reach into a running thing:

- a shell on a machine, where the operator types commands;
- a coding agent on a machine, where the operator sends it a message;
- a browser or a device on a machine, where the operator clicks, types and
  swipes.

The prototype built for issue #158 shows the four screens this surface
should have (`home`, `apps`, `machines`, `sessions`), but it runs on mock
data, and it is explicit that the backend it needs does not exist.

### The session schema does not exist

Issue #120's notes say the live layer needs `stratum session list --json`, a
live event channel, a typed event envelope, frame delivery and a session
with a bounded lifetime. Reading the CLI and MCP work on every branch in
the repository finds none of it. What exists is:

- the machine-scoped MCP server (issue #119, PR #152): `list_machines`,
  `exec_command`, `read_file`, `write_file`, `port_url`, `start_machine`.
  Tools over machines, with no session between the operator and the machine;
- the exec and ssh work (PR #166, PR #170): `internal/remoteexec` builds
  the argv for a script on a target and PR #170 forwards a command's input
  to the origins that can carry it. That is the substrate for operator
  input, and it is not merged.

There is no session type, no event envelope and no lifetime anywhere in
the tree, and no device frame source either. So this ADR defines the
schema, and it says so: the shape below is proposed here, not read from
the CLI or MCP work. The one frame source that does exist, an origin's own
screen, was found in the origin plugin rather than in this tree.

## Decision

### The surface

`stratum web` starts the listener. It serves four screens - `home`,
`apps`, `machines`, `sessions` - and a small JSON API that reads the same
Go layer the CLI reads: `internal/status` for what is there, `internal/config`
for what is declared, `internal/plan` for what a machine should have. The
surface adds no second source of truth and no fleet-admin operation: the
only button that changes anything outside a live session is "Save" on the
fleet config, and there is no apply, create or delete button anywhere in
it.

`apps` is one screen with three views - Apps, Setup and Code - over the
component kinds the kit already has. An agent is an app, a codebase is a
sync source, and a package is shown under the agent it targets. The split
adds no schema field, no component kind and no top-level area.

### The session schema

A session is one live thing on one machine, with one holder of control.

```
session:
  id            string   # s-<random hex>
  kind          string   # terminal | agent | browser | device
  machine       string   # the machine it runs on
  title         string   # what it is doing, in plain words
  control       string   # agent | operator
  state         string   # starting | running | ended | failed
  started_at    string   # RFC 3339
  ends_at       string   # RFC 3339, empty when the session has no end
  ended_reason  string   # plain words, empty while it runs
  input_mode    string   # bytes | line | none
```

The event envelope carries the session's life:

```
event:
  seq   number  # monotonic per session, starts at 1
  t     string  # RFC 3339
  type  string  # output | input | control | state | error
  text  string  # the payload, absent for control events
```

Three rules hold the schema together:

1. **Control is exclusive and visible.** Exactly one of the agent or the
   operator holds a session. The surface always shows who holds it. Taking
   control is an explicit act; releasing it is an explicit act.
2. **Input goes to the holder.** While the agent holds a session, the
   operator's keystrokes are queued, not applied. While the operator holds
   it, the agent is paused.
3. **The envelope says how it ended.** `ended_reason` is a sentence, not a
   code. A session that timed out, that lost its machine, and that was
   closed by the operator read differently.

### Operator input, by kind

| Kind | The operator can | Substrate |
| --- | --- | --- |
| terminal | type; the keystrokes go to the shell's stdin | `origin exec` with a pipe |
| agent | send a message; the message goes to the agent's stdin | `origin exec` with a pipe |
| browser | click, type, take and release control | the origin's `desktop` verb and its signed viewer |
| device | click, type, swipe, take and release control | a frame source |

`internal/remoteexec` and the origin `exec` verb are the substrate for the
first two. The browser kind is built on the `desktop` verb that one origin
in the kit (instabox) offers: it reports whether a machine has a screen
running, takes and releases that screen for a person, and mints a signed
link to a viewer that shows the screen and carries clicks and typing back
to it. The device kind has no such substrate. The device-use and browser
work in the repository (PR #154, `feat/agent-browser-mcp`) is a component
and an MCP tool set, not a frame stream, and it is unmerged and stacked.
**The device kind is therefore declared in the schema and not built.** The
surface says so plainly, on the kind's own row, instead of offering a
button that does nothing.

### The picture of a screen

The browser kind is served as a nested same-origin document. The page's
iframe points at `GET /api/sessions/{id}/picture`, which is this origin;
that document holds an inner iframe whose source is the provider's signed
viewer URL. Three things follow from that shape.

- **The signed link never reaches the page's script.** The Go layer writes
  it into the picture document's HTML. The page's own JavaScript never
  reads it, and it is not in the session JSON, so it is not in the DOM,
  the console, or the browser's history. The account's API key never
  leaves the Go layer either: it is read from the origin's `auth.json`
  and used by the plugin script, so no secret is ever in a response body.
- **The picture document is pinned to one origin.** Its
  Content-Security-Policy names exactly the provider's origin in
  `frame-src` and nothing else, and it sets `X-Frame-Options: SAMEORIGIN`
  so only this surface may frame it. The main page may frame only its own
  origin (`frame-src 'self'`).
- **The token gets there the ordinary way.** The picture document is
  same-origin, so the browser sends the `stratum_token` cookie with it
  and the listener's guard accepts it.

Who holds the screen is the machine's answer, not the surface's guess. The
listener polls the origin's `status` verb and reads the controller from
it; the hold lapses on its own after roughly half a minute, so the
surface re-reads it, and mints a new link when the holder changes or the
old link is close to expiry. The link is short-lived and bound to one
machine. Asking for it again is what the surface does whenever the
picture needs to be reloaded.

### Where the state comes from (#130)

A list is computed from disk; a single machine is probed when it is opened.

- The list pages read the config and the origins' `list` verb. This is one
  vendor round trip per origin, not per machine.
- Opening a machine probes that machine: `status.Live(d, "<machine>")`.
- A machine row carries an `observed` field, with these values:
  - `not_probed` - the machine is declared; nobody asked the origin yet;
  - `observed` - the origin answered and the machine is there;
  - `unreachable` - the origin did not answer;
  - `probe_failed` - the origin answered and the machine is there, but a
    component on it failed its probe.
- `missing` stays a `state`, as issue #130 requires: the machine is
  declared but the origin says it is not there.

`unreachable` and `missing` are the two answers the surface must never
confuse. "The origin did not answer" is a question about the origin, and
the operator should retry. "The machine is gone" is a fact about the
machine, and the operator should remove it. The row says which.

History: the surface keeps no history of its own. The last known state of
an unreachable machine is whatever the CLI's own report says, and a
machine that is gone says so.

### The token's lifecycle (#131)

The token is a local convenience lock. It is not an identity system.

1. **Generated** with `crypto/rand`, 32 bytes, hex. It is minted once per
   run of the listener.
2. **Handed over** by printing the URL on the terminal that started the
   listener: `http://127.0.0.1:8790/?token=<token>`. The token is printed
   once and never again.
3. **Stored** nowhere on disk. A token that outlives its process would be
   a secret at rest with no benefit: one operator, one laptop, one
   listener. The first load with the token sets a cookie, so the operator
   can bookmark the plain URL from then on.
4. **Expires** with the process. A restart mints a new token and a new
   first-load URL; the old one stops working. The cookie from the old
   process fails the new listener, and the listener answers with the
   first-load instruction.
5. **Refuses** everything without the token: 401, with no body that names
   a machine, a component or a secret. The token is accepted in the
   `Authorization: Bearer` header, in the `stratum_token` cookie, or in
   the query string of the first load only.

The listener also refuses a foreign `Origin` header on every request, and
refuses to serve any path other than the four screens, their assets and the
API. A request from another site cannot read the fleet, because a browser
will not add the token to a cross-site request and the listener would
refuse the `Origin` anyway.

### Fleet admin: the config edit only

The surface edits the fleet config, and nothing else changes state outside
a session that is already running.

The config edit is a write with three rules:

1. The operator edits the file's own text, so its comments survive.
2. Nothing is written until the text has been checked. A text that does not
   load never reaches the file.
3. The check is against the file the operator was shown. If the file has
   changed since, the save is refused. The operator never silently
   overwrites somebody else's edit.

The file is written atomically, in the same directory, with its mode kept.

Everything else in fleet admin stays out: no apply, no create, no delete,
no lifecycle, no secrets, no component overlay. Those need the full Round
10 answer, which is not in this repository. Until it is given, the surface
shows the CLI command for each of them instead of a button that does
nothing.

## Consequences

- The four screens in the prototype become real: `home` shows the next
  action computed from what the fleet actually is, `apps` shows the
  components the kit ships with the kinds hidden behind plain categories,
  `machines` shows the declared machines and, when probed, whether they
  answered, and `sessions` shows the live sessions and nothing else.
- The operator can drive a shell, a coding agent and a screen on a machine.
  This is new capability, and it is the first thing stratum allows that a
  second actor could want. It is bounded by the control rule: the surface
  shows who holds the session at all times, and taking control is explicit.
- A browser session is a real screen of a real machine, not a picture of
  one. The operator clicks and types into the machine's own desktop, and
  the effect lands there. Whether the machine's own agent also drives that
  screen is the machine's business, not the surface's; the surface only
  shows who holds it.
- A device session stays BLOCKED. The schema is ready for it; the substrate
  is not, and no amount of surface work changes that.
- The surface inherits the CLI's vocabulary. It says `machine`, `origin`,
  `component`, `session`; it does not say `host`, `plugin` or `node`.
- The operator can edit the fleet config in the browser now. The file is the
  CLI's file, in the CLI's format, with its comments intact, and the same
  `config validate` rules decide whether a text is allowed to land. The
  surface does not become a second place to declare a fleet: it edits the
  one file the CLI reads, so the CLI and the page cannot disagree.
- What the surface does not build is as much a decision as what it builds.
  Apply, create, delete, lifecycle, secrets and component overlays stay in
  the CLI until the full Round 10 answer says otherwise, and the page says
  so with the command to run.
- The token rules mean a restart invalidates bookmarked cookies. The cost
  is one copy and paste; the benefit is that no token sits on disk.
- Two claims this ADR makes are proposed, not observed: the session schema
  (it does not exist in the CLI or MCP work) and the device frame source
  (it does not exist at all). Both are marked as such in the code that
  implements them. The browser frame source is the opposite: it was
  observed against a live origin before anything was written to the page.
