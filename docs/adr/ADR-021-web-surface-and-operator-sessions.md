# ADR-021: A local web surface, and operator input to a session

## Status

Renumbered on 2026-12-25, from ADR-015. Another ADR-015 (live
verification before shipping) is carried by the branches that hold it, so
two decisions would have shared a number. Develop carries ADR-001 to
ADR-012 only, so the collision is not with develop. The decision itself is
unchanged.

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
rest of fleet admin stays out. The round-10 answer is now in the
repository: it is recorded under "The round-10 answers" below and in
`docs/plan/web-ui.md`.

Superseded on 2026-12-26 by ADR-025
(`docs/adr/ADR-025-surface-write-boundary.md`), which the owner
approved the same day: the clause quoted above - "Everything else in
fleet admin stays out: no apply, no create, no delete and no lifecycle,
ever" - and round-10 answer E ("Write only. The page shows the diff,
and the operator runs plan then apply in the CLI.") no longer hold.
Everything else this ADR decided stands. The scope ADR-025 approves is
not built yet.

Amended on 2026-12-26: three things in this ADR are superseded by what
was built. The session model is the one ADR-020 decides, in
`internal/session`; the surface keeps no second shape. The screen of a
browser session comes from the `agent-device` component on the machine,
not from an origin's signed viewer. And the verb takes no directory
argument: the config directory is the one the CLI reads, so a session
opened in the terminal is live in the surface and one opened in the
surface is drivable from the terminal.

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
surface adds no second source of truth: its buttons write files an
operator already edits - the fleet config, and later a component's own
overlay and a gateway key's three places - and there is no apply, create
or delete button anywhere in it.

`apps` is one screen with three views - Apps, Setup and Code - over the
component kinds the kit already has. An agent is an app, a codebase is a
sync source, and a package is shown under the agent it targets. The split
adds no schema field, no component kind and no top-level area.

The verb takes no directory argument. The config directory is the one the
CLI reads - `$STRATUM_CONFIG_DIR`, else `$XDG_CONFIG_HOME/stratum`, else
`~/.config/stratum` - so a session opened in the terminal is live in this
surface, and one opened here is drivable from the terminal.

### The session schema

A session is one live thing on one machine, with one holder of control.

The shape is not decided here. ADR-020 decides it: one versioned
schema, `config/schema/session.schema.json`, and one Go package,
`internal/session`, that the CLI, the MCP server and this surface all
read and write. The surface keeps no second store and no second shape.

```
session:
  id             string   # hex
  schema_version string   # v1
  kind           string   # terminal | agent | browser | device
  name           string   # what it is doing, in plain words
  host           string   # the machine it runs on
  command        []string # the argv it was opened with
  state          string   # open | closed
  holder         string   # the token of the client that may drive it
  end_reason     string   # closed | expired, empty while it runs
  expires_at     string   # RFC 3339
  created_at     string   # RFC 3339
  updated_at     string   # RFC 3339
```

The event envelope carries the session's life:

```
event:
  seq        number  # monotonic per session, starts at 1
  time       string  # RFC 3339
  type       string  # open | input | take | release | close | error
  command    []string
  exit_code  number
  stdout     string
  stderr     string
  truncated  bool
  end_reason string
```

Three rules hold the schema together:

1. **Control is exclusive and visible.** Exactly one of the agent or the
   operator holds a session. The surface always shows who holds it: the
   holder token is never printed, and the page says `you`, `another
   client` or `free`. Taking control is an explicit act; releasing it is
   an explicit act.
2. **Input goes to the holder.** While the agent holds a session, the
   operator's keystrokes are queued, not applied. While the operator holds
   it, the agent is paused.
3. **The envelope says how it ended.** The end reason is a plain word -
   `closed` or `expired` - and the page shows it next to the session. A
   session that timed out and one the operator closed read differently.

### Operator input, by kind

| Kind | The operator can | Substrate |
| --- | --- | --- |
| terminal | type; the words go to the shell | the session's own command, run on the machine |
| agent | send a message; the message goes to the agent | the session's own command, run on the machine |
| browser | type a command for the browser, and watch the screen | `agent-device` on the machine |
| device | nothing yet | nothing yet |

Every kind is driven the same way. `internal/sessionrun` holds the rule once
and the CLI and this surface both call it: the session names a command, the
operator's words are appended to it, and `apply.Exec` runs it on the
session's machine. The default command is per kind - `bash -lc` for a
terminal, `pi --mode json -p` for an agent, `agent-device --platform web`
for a browser - and the words are joined into one line for a terminal and an
agent, and kept apart for a browser, which takes a command and its
arguments. A session opened in the terminal and a session opened in this
surface are the same kind of thing and run the same program.

The browser kind adds the screen, and the screen comes from the same
component that drives the browser: `agent-device` on the machine. The device
kind has no substrate at all. The device-use and browser work in the
repository (PR #154, `feat/agent-browser-mcp`) is a component and an MCP
tool set, not a frame stream, and it is unmerged and stacked.
**The device kind is therefore declared in the schema and not built.** The
surface says so plainly, on the kind's own row, instead of offering a
button that does nothing.

### The picture of a screen

The browser kind's screen is served as image bytes. The page fetches
`GET /api/sessions/{id}/picture` and draws the bytes into an image element;
the response is `image/png` and the page's JavaScript never holds a path to
the machine. Three things follow from that shape.

- **The picture never reaches the page's script.** The Go layer takes the
  picture on the machine and returns the bytes. The page's own JavaScript
  never reads them, and the file the machine wrote is a path on that
  machine, not a URL the page could fetch. The account's API key never
  leaves the Go layer either: it is read from the origin's `auth.json` and
  used by the plugin script, so no secret is ever in a response body.
- **The response is pinned to this origin.** Every response the listener
  sends carries the same Content-Security-Policy - `default-src 'none'`,
  `script-src 'self'`, `img-src 'self' data:` - and `X-Frame-Options: DENY`,
  so nothing but this surface may load or frame the picture.
- **The token gets there the ordinary way.** The picture is same-origin, so
  the browser sends the `stratum_token` cookie with it and the listener's
  guard accepts it.

The picture comes from the `agent-device` component on the machine: the
listener runs `agent-device --platform web screenshot` there, reads the file
back, and serves it as a PNG. The component is the one that drives the
browser, so the screen and the clicks belong to the same thing. A machine
with no `agent-device` component has no browser session to open, and the
surface says so on the kind's own row.

Who holds the screen is the session's own answer, not the surface's guess.
The holder is the session's `holder` token in `internal/session`, and it
follows the same rule as the terminal and agent kinds: exactly one client
drives a session at a time, and the surface shows who that is.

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

Two screens carry a form that produces that text, and neither adds a write
path. The Machines screen composes it for a new machine - its name, the
origin it lives on, and its default agent - and the Apps screen composes it
for an app on a machine. Proposing writes nothing at all: the server
returns the text it would write, its diff and the hash it checked against,
and the page shows the diff and the CLI command. Saving is the same check,
diff and atomic write described above, so a form cannot land a text the
file's own rules refuse. A form that cannot compose a valid answer says
what is wrong in plain words and writes nothing.

Everything else in fleet admin stays out: no apply, no create, no delete
and no lifecycle, ever. Those are the CLI's job, because a human checks
what a change does to a remote machine there. The surface shows the diff
and the CLI command for each of them, instead of a button that does
nothing.

### The round-10 answers

Round 10 asked seven questions about the write path. The answers are
recorded here so this ADR and the plan cannot drift apart.

| # | The question | The answer |
| --- | --- | --- |
| A | Where does the write-path decision get recorded? | In this ADR, on the web-ui branch, while it is still Proposed and unmerged. |
| D | Where does the surface write the config? | In the files an operator already edits: the fleet `config.toml` and the component's own `config.toml` overlay, edited in place so comments survive. |
| E | Does the surface apply, or only write? | Write only. The page shows the diff, and the operator runs plan then apply in the CLI. |
| F | What does the gateway form write for one key? | The url into the provider's config, the secret name into the fleet table, and the value into `auth.json`. The page shows where a value comes from, never the value itself. |
| G | How is the "never on a cloud VM" rule enforced? | The form warns and asks for a confirm on any machine that is not the laptop. A machine kind field is a follow-up. |
| H | A sync with `targets = "*"` meets an agent that declares no `skills_dir`. What happens? | That agent is skipped, and the surface says so, so only the agents that declare a `skills_dir` receive the tree. |
| I | The kit's portable tree and the operator's own repo both want to write `skills_dir`. Which model? | One writer: the operator's repo is the source, a sync component ships it into `skills_dir`, and `agent-context` stops copying skills. |

D, F, G, H and I are built on this branch. D is the fleet config edit, plus the
two forms that compose its text for a new machine and for an app on a
machine, plus a component's own `config.toml` overlay. The overlay names
its component on the page and takes the path from the kit, so a request
cannot point the editor at a file of its choosing, and it goes through the
same check, diff and save path as the fleet file, so comments in either
file survive the edit. G is the guard on that write: a machine that is not
the operator's own laptop asks for a confirm before anything is composed, so
a gateway or a secret cannot land on a cloud VM by accident. H is a
wildcard sync that skips an agent with no `skills_dir`, with the plan
naming the agents it skipped. I is a kit change rather than a page change:
the shipped `agent-context` component carries its skills copy off, so the
control plane does not write an agent's `skills_dir` at all. One writer
owns it - the operator's own repo is the source, and a sync component
(`kind = "sync"`, `destination = "{target.skills_dir}"`) ships that tree
into the agent - while the copy code stays as the off-switch a machine can
turn the category back on. F is the gateway form, on the Apps screen: for one
key it writes the url into the provider's own `config.toml` overlay, the
secret name into the fleet table `[secrets.<name>]`, and the value into
`auth.json` under `secrets.<name>`, with that file at mode 0600. The page
shows where a value comes from, as `auth.json://secrets.<name>`, and never
the value itself: it is in no answer, no page and no log line. The three
texts are composed in memory and checked before anything is written, and the
write order is the fleet config, then the overlay, then `auth.json` last, so
a refusal leaves the files as they were. The form refuses an address that is
not an address, refuses to replace a value that is already there, and adds
the secret table when the fleet config has none.

One deliberate deviation: the form takes no stale hash from the page. The
compose layers onto the files as they are at write time, so an edit made
elsewhere is kept rather than reported as a conflict it never had.

Answer E is why apply, create, delete and lifecycle never get a button
here.

Answer A was given while this file was still ADR-015. It was renumbered
to ADR-021 by commit `100b895`, after the question was asked; the answer
points at this file.

The questions round 8 left open (Q22 to Q26) are not answered by round 10
and stay open.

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
  one file the CLI reads, so the CLI and the page cannot disagree. The
  guided forms compose that file's text for a new machine or for an app on
  one; they never apply, create, delete or write a secret value, and the page
  shows the CLI command that does. The one form that writes a secret value is
  the gateway form, and it writes it into `auth.json`, never into the config.
- What the surface does not build is as much a decision as what it builds.
  Apply, create, delete and lifecycle stay in the CLI for good, because a
  human checks what a change does to a remote machine there, and the page
  says so with the command to run. A secret value is the surface's job, and
  the gateway form is where it lands: in `auth.json`, out of sight.
- The token rules mean a restart invalidates bookmarked cookies. The cost
  is one copy and paste; the benefit is that no token sits on disk.
- Two claims this ADR makes are proposed, not observed: the session schema
  (it does not exist in the CLI or MCP work) and the device frame source
  (it does not exist at all). Both are marked as such in the code that
  implements them. The browser frame source is the opposite: it was
  observed against a live origin before anything was written to the page.
