# The `stratum web` plan

Status: being built on `feat/web-ui` (PR #182, base `develop`). This file
describes what the surface does today. Anything marked "planned" is not
built yet.

ADR-025 (`docs/adr/ADR-025-surface-write-boundary.md`) is Accepted as of
2026-12-26. It approves the fleet-write scope: apply, create, delete,
start, stop, install, update, uninstall. The scope is approved, not
built. No web route writes any of those today, and no check proves one
has run. The two sections near the end of this file say what the surface
does instead, and what the CLI still owns.

`stratum web` is a local GUI. It starts from the stratum binary, serves
127.0.0.1 only, and reads the same Go layer the CLI reads. There is no second
backend and no new front end framework: the page is plain HTML, CSS and
JavaScript embedded in the binary (`internal/webui/webui.go:36-37`).

## Where this plan comes from

| Source | What it settles here |
| --- | --- |
| PR #182 (`feat/web-ui`) | the branch this work continues; the surface, the session schema and the operator input |
| PR #171 | the first-run flow: one clear next action per screen, empty/loading/error states |
| PR #167 | the read-only redesign proposal; where the screen's state comes from |
| PR #158 | the four-screen prototype the surface replaces |
| Issue #130 | the four observed states, and the line between "origin did not answer" and "machine is gone" |
| Issue #131 | the token's lifecycle: minted per run, never on disk, cookie after the first load |
| Issue #120 | the local, loopback-only, read-only surface this extends |
| PR #175 | the CLI/MCP session package (`internal/session`, `internal/sessionrun`, `cmd/stratum/session.go`). It is on this branch but not yet on `origin/develop`; see "Session schema" below |
| ADR-020 | the one session model the CLI, the MCP server and this surface share |
| ADR-021 | the write boundary: the surface writes config text, it never applies. Superseded on 2026-12-26 by ADR-025 for the apply, create, delete and lifecycle clause only |
| ADR-025 (Accepted 2026-12-26) | the fleet-write boundary: apply, create, delete, start, stop, install, update, uninstall. Approved, not built |

## Screens

Four screens. `apps` is one screen with three views.

| Screen | Route in the page | What it is for |
| --- | --- | --- |
| Home | `#home` | what the fleet is, and the one next action |
| Machines | `#machines` | the declared machines: plan, status, doctor |
| Apps | `#apps` | one screen, three views: Apps, Setup, Code |
| Sessions | `#sessions` | the live sessions, and how to drive them |

The routes live in `internal/webui/assets/app.js:84-89` (`SCREENS`) and
`internal/webui/assets/app.js:1280-1283` (the three Apps views). The hash
router is `screenFromHash` at `internal/webui/assets/app.js:348-353`.

### Apps is one screen with three views

- **Apps** - the installs and the agents. An agent is an app. The internal
  kinds are not shown.
- **Setup** - the configure work that is re-applied every time.
- **Code** - the code sources. A codebase is a sync source.

Packages appear under the agent they target, not in the Apps list. The
dependencies (what comes after what, and what is required) are shown on the
item. Daemon or foreground is an execution concern, shown as a label on the
item and not a separate list.

No schema field, no component kind and no top-level area is added for this
split. The split is a view over the component kinds the kit already has:
`install` and `agent` are Apps, `configure` is Setup, `sync` is Code, and
`package` is shown under its target agent (`internal/webui/state.go:680-695,783-793`).

## States per screen

Every screen has a real empty state, a real loading state and a real error
state.

| Screen | Empty | Loading | Error |
| --- | --- | --- | --- |
| Home | "No machines yet" with the next step | "Looking at the fleet" | the origin's own words, with the CLI command to retry |
| Machines | "No machines in the fleet yet" | "Asking the origins" | per machine: did not answer / gone / probe failed, each with its own next step |
| Apps | "The kit ships nothing yet" | "Reading the kit" | the kit did not load, with the CLI command |
| Sessions | "No sessions running" | "Looking for sessions" | the session is gone, with the reason it ended |

A machine row carries an `observed` value, per issue #130: `not_probed`,
`observed`, `unreachable`, `probe_failed` (`internal/status/report.go:27-34`).
`missing` stays a state (`internal/status/report.go:14-19`). The surface
never confuses "the origin did not answer" with "the machine is gone": the
first is a question about the origin, the second is a fact about the
machine (`internal/webui/state.go:901-905`).

## What the surface does today

The surface is a read-mostly GUI over the same Go layer the CLI reads. It
serves the page, the CSS and the JavaScript from the binary
(`internal/webui/webui.go:36-37`), binds to loopback only
(`internal/webui/webui.go:41,113,119`), and mints a per-run token that is never
written to disk (`internal/webui/webui.go:11-14`).

### Reads

| Call | Method and path | What it returns |
| --- | --- | --- |
| Home | `GET /api/home` | counts, the next action, the issues that need a look (`internal/webui/webui.go:432-444`) |
| Apps | `GET /api/apps` | the components, grouped into the Apps, Setup and Code views (`internal/webui/webui.go:446-453`, `internal/webui/state.go:689`) |
| Machines | `GET /api/machines` | the declared machines, with reach and observed state (`internal/webui/webui.go:455-467`) |
| Machine detail | `GET /api/machines/{name}` | one machine: plan items, doctor checks, next step (`internal/webui/webui.go:469-503`) |
| Sessions | `GET /api/sessions` | the live sessions, the kinds the surface can open, the machines a session can start on (`internal/webui/webui.go:505-530`) |
| Session picture | `GET /api/sessions/{id}/picture` | a screenshot of a browser session, 30s timeout (`internal/webui/sessions.go:30,255-275`) |
| Session live | `GET /ws/sessions/{id}` | the WebSocket that streams events for one session (`internal/webui/webui.go:181`) |
| Fleet config | `GET /api/config` | the fleet `config.toml` text and its hash (`internal/webui/configedit.go:32-50`) |
| Component config | `GET /api/components/{key}/config` | one component's own `config.toml` overlay (`internal/webui/overlay.go:59-88`) |

All of them are behind the same guard: loopback host only, the per-run token
(#131), and a foreign `Origin` header refused on HTTP and on the WebSocket
(`internal/webui/webui.go:9-14,232,262`).

### Writes that exist today

Three writes are approved and built (Round 10, ADR-021):

1. **The fleet `config.toml`.** The Home screen carries a text editor
   (`internal/webui/assets/app.js:487-502`). The operator edits the file's
   text in place, so comments survive. `POST /api/config/validate` checks
   the text without touching the file
   (`internal/webui/configedit.go:93-107`), and `POST /api/config/save`
   writes it atomically with a hash check
   (`internal/webui/configedit.go:109-153`, `internal/webui/configedit.go:176-200`).

2. **A component's own `config.toml` overlay.** The Apps screen opens an
   editor for a component that declares settings of its own
   (`internal/webui/overlay.go:59-150`). Same check-diff-save path, same
   atomic write, same hash guard.

3. **Live session control.** Take control, release control, send input,
   stop a session (`internal/webui/webui.go:175-181`,
   `internal/webui/sessions.go:137-204`). The page never sees the holder
   token; it sees the words `you`, `another client` or `free`
   (`internal/webui/sessions.go:23-27`).

Two proposal endpoints compose fleet config text without writing it:

- `POST /api/fleet/machine` proposes adding a machine
  (`internal/webui/fleetedit.go:90-121`). It returns the new text, the
  diff, the hash, and the CLI commands `stratum plan` and
  `stratum apply <name>` (`internal/webui/fleetedit.go:120`).
- `POST /api/fleet/app` proposes putting an app on a machine
  (`internal/webui/fleetedit.go:156-190`). Same shape, same commands.

Both refuse to write. The operator saves the proposed text through
`POST /api/config/save`, the same path every other fleet config edit uses.

### The apply chain

Today the surface writes config text and never applies it. ADR-025 approves
the surface applying it; that work is not built, so the chain from an edit
to a machine that exists is still:

1. The operator edits the fleet `config.toml` (Home editor,
   `internal/webui/assets/app.js:487-502`), or a machine/app form composes
   the text (`internal/webui/fleetedit.go:90-190`).
2. `POST /api/config/save` writes the file atomically
   (`internal/webui/configedit.go:109-153`).
3. The operator runs `stratum plan` in a terminal to see what would change.
4. The operator runs `stratum apply` to make it real.
5. The inventory cache holds the old answer for up to 10 seconds
   (`internal/webui/webui.go:50`, `internal/webui/webui.go:365-399`).
6. The machine appears on the Machines screen after the cache expires.

The surface tells the operator about steps 3 and 4 in exactly two places:
the machine form (`internal/webui/assets/app.js:939-940`) and the app form
(`internal/webui/assets/app.js:982-983`). Both say the machine or app is
not created until `stratum plan` and `stratum apply` run. The Home config
editor, the largest write surface, carries no such warning
(`internal/webui/assets/app.js:487-502`). The `machineNext` helper names
the CLI commands for a machine that is missing, drifted or blocked
(`internal/webui/state.go:1019-1043`), but that is per-machine guidance,
not a warning at the point of edit.

This was deliberate under ADR-021, which recorded that the surface writes
and the CLI applies: "no apply, no create, no delete and no lifecycle,
ever. Those are the CLI's job"
(`docs/adr/ADR-021-web-surface-and-operator-sessions.md:297-298`). ADR-025
supersedes exactly that clause, and round-10 answer E, as of 2026-12-26:
the surface is allowed to apply once the scope is built. Until then the
chain above stays as it is.

## The jargon, in plain names

The audit found 42 terms the surface uses that a new operator would not
guess. The table below maps each one to the plain name the prose uses, and
to where the jargon lives in the code. Repo vocabulary that `GLOSSARY.md`
fixes is kept where the glossary already defines it.

| Jargon | Plain name | Where it lives |
| --- | --- | --- |
| origin | account or provider account | `internal/webui/assets/app.js:163`, `internal/webui/state.go:540` |
| fleet | your setup | `internal/webui/state.go:203`, `internal/webui/assets/app.js:461` |
| component | app or piece | `internal/webui/state.go:689`, `GLOSSARY.md:17` |
| kit | the installed plugins | `internal/webui/state.go:437` |
| adopt / own | created here / already there | `internal/webui/state.go:597,600` |
| reach | how the account answered | `internal/webui/assets/app.js:161`, `internal/webui/state.go:907` |
| runtime | where apps run | `internal/webui/assets/app.js:196`, `internal/webui/state.go:883` |
| bare / podman | directly on the machine / in a container | `internal/webui/assets/app.js:196` |
| drift | out of date | `internal/webui/state.go:457,512`, `internal/webui/assets/app.js:216`, `GLOSSARY.md:79` |
| probe | check | `internal/webui/state.go:498`, `internal/webui/assets/app.js:1554` |
| observed | last checked | `internal/webui/assets/app.js:281`, `internal/webui/state.go:884` |
| plan | what would change | `internal/webui/state.go:1022,1035`, `internal/webui/assets/app.js:940` |
| apply | make it real | `internal/webui/state.go:343,1022`, `internal/webui/assets/app.js:940` |
| doctor | checks | `internal/webui/assets/app.js:1538` |
| overlay | its own settings file | `internal/webui/overlay.go:1-30`, `docs/adr/ADR-021-web-surface-and-operator-sessions.md:88` |
| gateway | connection | `internal/webui/assets/app.js:1205`, `internal/webui/state.go:76` |
| holder | who is driving it | `internal/webui/assets/app.js:235`, `internal/webui/sessions.go:159` |
| take / release | take control / let go | `internal/webui/assets/app.js:243`, `internal/webui/sessions.go:169` |
| another client | someone else | `internal/webui/assets/app.js:235` |
| terminal / agent / browser / device | shell / assistant / browser view / phone view | `internal/webui/assets/app.js:91`, `internal/session/session.go:48-51` |
| agent (session kind vs component kind) | the collision is real: `agent` means both a session kind and a component kind | `internal/webui/state.go:860`, `internal/webui/assets/app.js:91` |
| secret values | keys it needs | `internal/webui/assets/app.js:1503`, `internal/webui/state.go:626` |
| auth.json | the secrets file | `internal/webui/state.go:664` |
| config.toml | the settings file | `internal/webui/state.go:441,666` |
| end_reason | how it ended | `internal/webui/sessions.go:36` |
| expires_at | ends in | `internal/webui/sessions.go:230`, `internal/webui/assets/app.js:221` |
| config hash | version of the file you saw | `internal/webui/configedit.go:139` |
| line diff | what would change | `internal/webui/assets/app.js:591`, `GLOSSARY.md:55` |
| gone / no_answer / unknown / local / running / stopped | removed / silent / cannot tell / this computer / on / off | `internal/webui/assets/app.js:161`, `internal/webui/state.go:907-923` |
| ok / drift / blocked / missing / skipped / fail / observed | fine / out of date / cannot run / absent / not run / failed / checked | `internal/webui/state.go:498`, `internal/webui/assets/app.js:216` |
| Needs a look | things to fix | `internal/webui/assets/app.js:461` |
| From the machine | what the machine said | `internal/webui/assets/app.js:1515` |
| Answers | checks it ran | `internal/webui/assets/app.js:1554` |
| not on any machine | not installed anywhere | `internal/webui/assets/app.js:1384` |
| needs: | requires | `internal/webui/assets/app.js:1386` |
| runs in the background | runs by itself | `internal/webui/assets/app.js:1389` |
| (adopted) | not shown | `internal/webui/state.go:597` |
| Run: stratum apply | run this in a terminal | `internal/webui/state.go:1022,343,375` |
| WebSocket | live link | `internal/webui/assets/app.js:2183,2340` |
| picture | screen image | `internal/webui/sessions.go:261`, `internal/webui/assets/app.js:2428` |
| fleet config vs config.toml | one name: the settings file | `internal/webui/assets/app.js:487`, `internal/webui/state.go:441` |

## Dead interactions and slow paths

These are places where the surface looks like it does something it does
not, or where it is slower than it should be. Each is named with the file
and line that proves it.

- **Start session has no pending state.** `startSession` fires the POST and
  clears the error flash, but the button is not disabled and no spinner
  shows. A double-click starts two sessions
  (`internal/webui/assets/app.js:2466-2490`).

- **The Sessions list is never polled.** `tick()` clears itself when there
  is no live session (`internal/webui/assets/app.js:2272-2278`), and
  `refreshList` is only called from `closeWork`
  (`internal/webui/assets/app.js:2301`). A session that ends while the
  operator is on another screen stays on the list until the page reloads.

- **Device kind is a permanent fixture.** `DEVICE_NOTE` is a hardcoded
  string (`internal/webui/assets/app.js:1576`), and `kindsOf` always pushes
  the device kind with `available: false` regardless of what the server
  says (`internal/webui/assets/app.js:1587-1591`). The server also refuses
  device sessions with 501 (`internal/webui/webui.go:544-548`).

- **Browser availability is decided twice, differently.** The server-side
  `hasAgentDevice` checks whether the machine declares the `agent-device`
  component (`internal/webui/state.go:1112-1127`). The client-side
  `apiStartSession` checks only whether the machine's reach is `gone` or
  `no_answer` (`internal/webui/webui.go:525-577`, specifically `:555-566`).
  A machine that declares the component but is unreachable passes the
  client check and fails later.

- **Inventory runs one `exec.Command` per origin, in serial, with no
  context or timeout.** `captureOrigin` calls `exec.Command("bash", script,
  "list")` with no `context.Context` and no timeout
  (`internal/status/inventory.go:292-297`). The origin loop at
  `internal/status/inventory.go:102-140` runs each origin in turn. The
  whole report is cached for 10 seconds (`internal/webui/webui.go:50`,
  `internal/webui/webui.go:392-399`), so a slow origin blocks every screen
  that reads inventory for up to 10 seconds, and a hung origin blocks
  forever.

- **Browser picture has a 30-second timeout and no progress indicator.**
  `pictureTimeout` is 30s (`internal/webui/sessions.go:30`), the endpoint
  is `internal/webui/sessions.go:255-275`, and the fetch is
  `internal/webui/assets/app.js:2428-2462`. The picture refreshes when the
  session opens and after each browser input
  (`internal/webui/assets/app.js:1796,1996`), but nothing on screen says a
  picture is being taken, so a slow picture looks like a broken one.

- **Live connection failure is one sentence.** The WebSocket error path
  sets one line of text and stops
  (`internal/webui/assets/app.js:2218-2226`); the helper that shows it is
  `internal/webui/assets/app.js:2340-2343`. Nothing retries on its own.
  The `Reconnect` button sits on the bar the whole time
  (`internal/webui/assets/app.js:1750`), so the operator has to decide
  whether the session is still alive.

## Approved in ADR-025, not built

ADR-025 (`docs/adr/ADR-025-surface-write-boundary.md`) was accepted on
2026-12-26 and approves a fleet-write boundary: apply, create, delete,
start, stop, install, update, uninstall. None of these are built today.
The surface writes config text and the CLI applies it. The table below
says what the surface does instead.

| Approved capability | What the surface does today |
| --- | --- |
| Apply a plan from the page | Shows the diff and the CLI command; the operator runs `stratum plan` and `stratum apply` in a terminal (`internal/webui/state.go:1019-1043`) |
| Create a machine from the page | Composes the config text; the operator saves it and runs the CLI (`internal/webui/fleetedit.go:90-121`) |
| Delete a machine or component | Not built; edit the config and run `stratum plan` |
| Start, stop, restart services | Not built; `stratum apply <machine>` does it |
| Install, update, uninstall an app | Not built; edit the config and run `stratum plan` then `stratum apply` |

## What the CLI owns today

ADR-025 supersedes ADR-021's round-10 answer E as of 2026-12-26: the
surface is allowed to apply, create, delete and drive lifecycle, once
that scope is built. Until then the CLI still owns all of it, because
that is where a human checks what a change does to a remote machine. The
page shows the diff and the command, and the operator runs it in the
CLI.

| Not built in the surface yet | The CLI command that does it |
| --- | --- |
| Apply the plan to a machine | `stratum apply <machine>` |
| Create a machine, an origin or a component | edit the config, then `stratum plan` |
| Delete a machine or a component | edit the config, then `stratum plan` |
| Lifecycle: start, stop or restart a machine's services | `stratum apply <machine>` |

## Decided, not built

- Remote device use and remote browser use point at TailRemote
  (https://github.com/LewisOrton/tailremote): a 0.5 MB native remote
  desktop host (macOS/Windows/Linux) that streams the machine's actual
  screen over Tailscale/LAN via WebRTC to any browser. It covers the
  human-visible GUI surface the web UI's device and browser views need;
  `agent-browser`/`agent-device` remain the agent-side drivers. Not yet
  evaluated against a stratum origin - adopting it means either a new
  component or an origin verb, decided when the device/browser views are
  built.

## Session schema

The session model is `internal/session` and it is the one model
(ADR-020, accepted 2026-12-25). The CLI verb is `cmd/stratum/session.go`;
the web surface drives the same package through `internal/sessionrun`
(`internal/webui/sessions.go:139,212`), so a session opened in the CLI
runs the same program as a session opened in the browser. The web surface
keeps no session store of its own.

The published shape is `config/schema/session.schema.json`. The record
carries `id`, `kind`, `name`, `host`, `command`, `state`, `holder`,
`end_reason`, `expires_at`, `created_at` and `updated_at`
(`internal/session/session.go:107-118`); the event stream is the file on
disk that the watch verb polls.

## How this is verified

- `gofmt -l`, `go vet ./...` and `go test -race ./...` pass.
- The assets are served by the binary. No CDN, no remote font, no remote
  script.
- Security: the listener refuses a non-loopback host, refuses a foreign
  `Origin` on HTTP and on the WebSocket, and refuses a request without the
  per-run token. The signed viewer link and the origin's API key never reach
  the page's script, the DOM or a log line.
- Browser: the end-to-end script drives the built binary against a fake
  origin at 360, 768 and 1280 pixels, in light and in dark, with the keyboard
  only. It checks for overflow, for visible focus, and for console errors.
- Guided edits: the same script fills in the two fleet forms, checks that a
  proposal writes nothing to the file, saves it, and checks that the file
  then holds the new machine or app and still holds what was there before.
- A component's own settings: the same script opens the settings editor from an
  app card, checks a valid edit, saves it, and checks that the file in the
  temporary kit now holds the edit. It then checks that broken text is
  refused, that the save button is off, and that the broken text never lands
  on disk.
- Live: `docs/verification/web-ui.md` records what was driven against real
  machines, and what stayed fake-only or blocked, with the reason.
