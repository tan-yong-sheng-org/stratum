# The web surface contract

This file is the journey-level contract for `stratum web`. It sits above
the documents that describe the parts:

- [`../plan/web-ui.md`](../plan/web-ui.md) - what the surface does today:
  the four screens, the reads and writes, and the named dead interactions.
- [`surfaces.md`](surfaces.md) and [`surfaces/`](surfaces/) - what each
  capability does on each surface (CLI, MCP, Web).
- [`capability-matrix.md`](capability-matrix.md) - what works today, per
  domain.

The rule this file adds: a journey is done when its acceptance criteria
pass - the visible result and the persisted value both check out - not
when its screen renders. Where today falls short, the criterion says so
and points at the plan's dead-interactions list.

## The operator's loop

The operator opens the page to answer one question - what needs my
attention - acts on the answer, and leaves knowing two things: what
changed on disk, and what still needs the CLI. Every journey below serves
that loop. A screen that renders but cannot complete its journey is a
broken journey, whatever it looks like.

## Journeys

| # | Journey | Entry | Happy path | Failure paths | End state | Today |
| --- | --- | --- | --- | --- | --- | --- |
| J1 | Orient: what needs attention | Open the URL `stratum web` printed (token once, cookie after - issue #131) | Home shows machine/app/live-session counts, one next action, and the issues needing a look; the next action routes to the screen that resolves it | Origin silent: the error carries the origin's own words and the CLI retry. Config unreadable: error state, not a blank page. Empty fleet: "no machines yet" and the add-machine form is one click away on Machines | The operator knows the single next thing, or that nothing needs doing | implemented |
| J2 | Check a machine | Machines row -> Open -> detail | Row shows reach, observed, drift, sessions; detail shows plan items, doctor checks, probes, and the sessions on it | Each bad state has its own words and its own next step: gone / did not answer / state unknown / probe failed / never probed / missing secrets. Detail 404 returns to the list | The operator knows whether to start it, fix drift, wait, or replace it; the next step names the CLI command | implemented for reads; start/stop/apply stay CLI-owned (ADR-025 approved, not built) |
| J3 | Put an app on a machine, add a machine | Apps view -> app form; Machines -> machine form | Form -> "Show the change" -> proposal with note, diff, problems, commands -> confirm when warned -> save via `POST /api/config/save` -> operator runs the shown CLI commands -> the machine or app appears after the inventory refresh | Invalid input: problems listed, `ok` false, no text offered. File changed mid-edit: the hash guard refuses the save. Warning: the proposal requires an explicit confirm | `config.toml` on disk holds exactly the shown text; nothing is applied - the surface writes text, the CLI applies (ADR-021) | partial: compose and save work; the apply chain is manual |
| J4 | Hand-edit the fleet file or a component's settings | Home config editor; component card -> overlay editor | Load text -> edit -> validate -> save -> atomic write; the overlay edits the component's own `config.toml` next to its `component.toml` | Broken TOML: the checker reports the problems and the broken text never lands. Concurrent change: refused by the hash guard | The file on disk is the saved text; the effect still needs `stratum plan` / `stratum apply` | implemented |
| J5 | Open and drive a terminal session | Sessions -> Terminal -> pick machine -> Start | `POST /api/sessions` creates the record -> the WebSocket streams events -> typed lines run as fresh remote execs (120s cap) -> output streams back -> Stop closes the record | Machine gone or silent: 409 before any record exists. Held by another client: take/release moves the holder. WebSocket drop: an error sentence; no auto-reconnect today (AC-X.2). TTL expiry: `end_reason=expired` | The record is closed with an `end_reason`; the event stream on disk is the history; the CLI sees the same record (one store, ADR-020) | implemented, with gaps: Start has no pending state, the list is not polled |
| J6 | Talk to an agent | Sessions -> Agent -> pick machine -> Start | Record created -> a message runs the model -> the parsed reply and tool calls render; the cost warning shows before the first send | Machine cannot run an agent: must refuse clearly before the record exists. Held, expired, WebSocket drop: same as J5 | Same record lifecycle as J5; every message is a paid model run, and the surface says so | partial: the machine's `default_agent` decides which agent runs; the picker does not say which that is, and the session cannot install or change the agent app |
| J7 | Watch and drive a browser | Sessions -> Browser -> pick machine -> Start | Record created -> live screen as PNG plus element refs -> snapshot, click, fill -> close | No machine declares `agent-device`: the kind is unavailable and the note names the fix. Machine declares it but is unreachable: today the client check passes and the session fails later. Picture slow: 30s timeout with no progress | Same record lifecycle as J5 | partial: availability is decided twice, differently (see dead interactions) |
| J8 | Hand a session between clients | Sessions list shows holder "another client" -> Take control | Take rotates the holder token -> the operator drives -> release hands it back | Take on a closed session: 409. Take is a takeover - it rotates the holder token unconditionally on an open session (`internal/session/session.go:247-269`), and the page offers it only when another client holds the session; release is holder-only (`internal/session/session.go:275-296`). The token never leaves the server process; the page sees only the words you / another client / free | The record's holder names the current driver; a CLI `session watch` on the same record reflects it | implemented |
| J9 | Device session | Sessions -> Device (listed, no Start button) | n/a - unsupported | `POST /api/sessions` answers 501 "A device screen is not built yet"; no record is created | No record exists; the kind stays honestly unavailable | unsupported; direction undecided (TailRemote named, not evaluated) |

## State inventory

### Per screen

Every screen carries the same four screen-level states. The copy for each
lives in [`../plan/web-ui.md`](../plan/web-ui.md) "States per screen";
this table fixes what each state must contain, not how it reads.

| Screen | Loading | Empty | Error | Ready |
| --- | --- | --- | --- | --- |
| Home | spinner while the payload loads | zero counts, and the next action still names one thing | the failing read named in plain words, with the CLI retry where one exists | counts, one next action, the issues list |
| Machines | "Asking the origins" | no machines: the add-machine form is the content | per-origin failure distinct from per-machine failure | rows with reach/observed/drift/next step, then the machine form |
| Machine detail | spinner | n/a - a detail exists only for a named machine | 404 returns to the list; probe failures are rows, not page errors | plan items, doctor checks, probes, sessions on the machine |
| Apps | spinner | per-view empty copy (Apps / Setup / Code each have their own) | catalog read failure named | cards grouped by the active view; packages under their agent |
| Sessions | spinner | no sessions: the kind picker is the content | start errors render inline under the Start buttons | session rows plus the open session's work surface |

### Machine states

A machine row and its detail are built from four independent axes. The
surface must never collapse two of them into one word - "the origin did
not answer" and "the machine is gone" are different facts
(`internal/status/report.go:22-25`).

| Axis | Values | Source |
| --- | --- | --- |
| reach | `local`, `running`, `stopped`, `gone`, `no_answer`, `unknown` | `internal/webui/state.go:907-926` (`reachOf`) |
| observed | `not_probed`, `observed`, `unreachable`, `probe_failed` | `internal/status/report.go:27-34` |
| state (drift) | `ok`, `drift`, `blocked`, `missing`, `skipped`, `fail` | `internal/status/report.go:13-20` |
| gone | boolean, set when the provider does not list the machine | `internal/webui/state.go:104` |

Plus the per-row facts the list carries: sessions on the machine, missing
secret names, notes, and when the inventory was last observed
(`ObservedAt`).

### Session states

| Field | Values | Notes |
| --- | --- | --- |
| kind | `terminal`, `agent`, `browser`, `device` | `internal/session/session.go:48-55`; device is refused with 501 |
| state | `open`, `closed` | `internal/session/session.go:72-73` |
| end_reason | `closed`, `expired` | empty while open; `internal/session/session.go:82-84` |
| holder | `you`, `another client`, `free` | words only; the token never reaches the page (`internal/webui/sessions.go:23-27`) |
| expiry | `expires_at`, `time_left_seconds` | set from the server's TTL flag; zero means no expiry (`internal/webui/webui.go:68-70,90-92`) |

### Kind availability

| Kind | Available when | Today |
| --- | --- | --- |
| terminal | always - any machine that answers | implemented |
| agent | the machine runs an agent component (`default_agent` decides which) | partial - the picker does not mark per-machine agent availability |
| browser | some machine declares `agent-device` (kind level); that machine declares it (row level) | partial - the two checks disagree (`internal/webui/state.go:1112-1127` vs `internal/webui/webui.go:555-566`) |
| device | never | unsupported - 501 |

Component-level states inside the work surface - composer busy and
error-keeps-text, picture loading and stream-stopped, long content at
narrow widths - are enumerated per surface and state in the redesign
prototype's `states.csv` (branch `docs/ui-redesign`,
`prototypes/web-ui/states.csv`). They are acceptance-criteria candidates
for J5-J7 when those journeys are next touched; this file does not
duplicate them.

## Acceptance criteria

Each criterion is a journey step. "Visible" is what the page shows;
"persisted" is what the store, the config file, or the CLI reports. A
criterion that cannot name both is not a criterion.

### J1 Orient

- **AC-1.1** When the operator opens Home on a fleet with issues, the page
  names one next action and lists the remaining issues. Visible: the
  action's title routes to the screen that resolves it. Persisted: the
  counts equal what `stratum status` reports for the same config dir -
  machines, apps, live sessions.
- **AC-1.2** When an origin does not answer, Home's error state carries
  the origin's own words and the CLI retry command. Visible: the message,
  not a bare status code. Persisted: the config file is untouched and the
  origin's last answer is unchanged.
- **AC-1.3** When the fleet has no machines, Home still produces a next
  action and Machines shows the add-machine form as the content. Visible:
  the form. Persisted: `config.toml` gains nothing until the operator
  saves a proposal.

### J2 Machines

- **AC-2.1** A machine row's reach, observed and drift words match the
  fields `GET /api/machines` returns for it. Visible: the row. Persisted:
  `stratum status --json` reports the same machine state.
- **AC-2.2** A machine the provider does not list shows `gone`, never
  "did not answer". Visible: the gone wording and its own next step.
  Persisted: the origin's machine list lacks it.
- **AC-2.3** Machine detail's next step names a CLI verb that exists.
  Visible: the command. Persisted: `stratum <verb> --help` resolves.

### J3 Guided fleet edits

- **AC-3.1** "Show the change" writes nothing. Visible: note, diff,
  problems, commands. Persisted: `config.toml`'s hash is unchanged.
- **AC-3.2** Saving a clean proposal lands the shown text on disk.
  Visible: the saved confirmation and the file's new contents in the
  editor. Persisted: `config.toml` parses under `config validate` and
  contains the new machine or app block.
- **AC-3.3** A proposal with problems cannot be saved. Visible: the
  problem sentences and `ok: false`. Persisted: `config.toml` unchanged.
- **AC-3.4** A file that changed between compose and save is refused.
  Visible: the refusal names the conflict. Persisted: the newer on-disk
  content survives - the save does not clobber it.
- **AC-3.5** After the CLI apply runs, the machine or app appears on its
  screen without restarting `stratum web`. Visible: the new row or card.
  Persisted: the inventory cache expires (10s,
  `internal/webui/webui.go:50`) and the origin's list contains it.

### J4 Hand edits

- **AC-4.1** A saved overlay edit lands in the component's own
  `config.toml`. Visible: the saved text. Persisted: the file parses and
  `stratum config validate` accepts the kit dir.
- **AC-4.2** Broken TOML never reaches disk. Visible: the checker's
  problems. Persisted: the file's bytes are unchanged.

### J5 Terminal session

- **AC-5.1** Start on a reachable machine creates exactly one record.
  Visible: the session opens in the work surface. Persisted:
  `GET /api/sessions` lists it and `stratum session list` shows the same
  record - one store, two readers.
- **AC-5.2** A typed line produces output and a recorded event. Visible:
  the streamed reply. Persisted: the session's event stream on disk holds
  the `input` event.
- **AC-5.3** Start on a gone or silent machine creates nothing.
  Visible: the 409's reason under the Start buttons. Persisted: no
  session record exists afterwards.
- **AC-5.4** Stop closes the record. Visible: the row leaves the live
  list. Persisted: `state=closed`, `end_reason=closed` in the record the
  CLI reads.
- **AC-5.5** *(gap today)* Start shows a pending state until the record
  exists, so a double-click cannot open two sessions. Today: fails -
  `startSession` does not disable the button
  (`internal/webui/assets/app.js:2466-2490`).
- **AC-5.6** *(gap today)* The Sessions list reflects a session that ended
  elsewhere - CLI close, expiry - without a page reload. Today: fails -
  nothing polls the list while no session is live
  (`internal/webui/assets/app.js:2272-2301`).

### J6 Agent session

- **AC-6.1** Before the first message, the surface names which agent will
  run. Visible: the agent's name on the session or picker. Persisted:
  the record's command targets that agent's CLI.
- **AC-6.2** A machine with no agent refuses before the record exists.
  Visible: the reason. Persisted: no record.
- **AC-6.3** The Agent kind's description says each message runs a model
  and costs money, on the Sessions picker before Start. Visible: the
  describe line on the Agent row (`internal/webui/state.go:1076`,
  rendered at `internal/webui/assets/app.js:1643`). Persisted: n/a - a
  read-side rule; the assertion is that the operator saw the cost before
  any model run.

### J7 Browser session

- **AC-7.1** The kind picker and the Start path agree on availability.
  Visible: a machine marked browser-capable can actually start one.
  Persisted: `POST /api/sessions` accepts what the picker offered.
  Today: fails - availability is decided twice, differently.
- **AC-7.2** The picture endpoint answers with image bytes for an open
  browser session. Visible: the rendered screen. Persisted: the record
  exists and the endpoint's content-type is an image type.
- **AC-7.3** A picture that exceeds the timeout says so and offers a
  retry. Today: fails - 30s silent timeout
  (`internal/webui/sessions.go:30`, `internal/webui/assets/app.js:2428-2462`).

### J8 Session handover

- **AC-8.1** Take on a session held by another client moves the holder.
  Visible: the holder words change to "you". Persisted: the record's
  holder token rotated - a CLI `session watch` sees the new holder.
- **AC-8.2** The holder token appears nowhere in the page's DOM, script
  or storage. Visible: only the words. Persisted: the API payloads carry
  words, never the token (`internal/webui/sessions.go:34-35`).

### J9 Device session

- **AC-9.1** The kind is listed, marked unavailable, with a reason; the
  API refuses with 501; no record is created. Visible: the note, no Start
  button. Persisted: `GET /api/sessions` gains nothing after the refused
  POST. Today: holds - the honest-unavailable contract is met.

### Cross-cutting

- **AC-X.1** Every screen's error state names what failed and offers a
  next step; no screen shows a bare status code as its whole error.
- **AC-X.2** *(gap today)* A dropped WebSocket reconnects and re-syncs
  the session's state on its own. Today: fails - one sentence, no
  auto-retry (`internal/webui/assets/app.js:2218-2226,2340-2343`).
- **AC-X.3** The per-run token never lands on disk or in the DOM; after
  the first load the cookie carries the session (issue #131). Persisted:
  no token file exists under the config dir.

## Outside this contract

- **Fleet writes** (apply, create, delete, start, stop, install, update,
  uninstall): approved by ADR-025 on 2026-12-26, not built. When routes
  land, each must prove the action ran - a rendered "done" is not the
  persisted value. See the plan's "Approved in ADR-025, not built" table.
- **Device sessions**: unsupported on every surface; the direction
  (TailRemote) is named but not evaluated. J9 freezes the honest-refusal
  contract until that decision lands.
- **CLI/MCP parity**: which verbs each surface owes is the surfaces maps'
  job, not this file's.
- **The wider journey set**: the redesign proposal (PR #167, closed as
  superseded by PR #182 - see `docs/plan/cli-mcp.md`) defined three
  personas and seven journeys - first-time setup, install-with-progress,
  connect-an-existing-machine, ephemeral sandbox, watch-an-execution,
  browse-the-estate, recover-from-a-failure - under a different navigation
  architecture (`docs/design/redesign/` on branch `docs/ui-redesign`).
  This contract binds the four-screen surface that shipped. If the
  navigation is ever reopened, that proposal's journey maps and its
  prototype's `states.csv` are the starting inventory, not this file's
  nine rows.
