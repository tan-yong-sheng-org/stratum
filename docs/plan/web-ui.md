# The `stratum web` plan

Status: being built on `feat/web-ui` (PR #182, base `develop`).

`stratum web` is a local GUI. It starts from the stratum binary, serves
127.0.0.1 only, and reads the same Go layer the CLI reads. There is no second
backend and no new front end framework: the page is plain HTML, CSS and
JavaScript embedded in the binary.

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
| PR #175 | the CLI/MCP session package (not on `develop` yet; see "Session schema" below) |

## Screens

Four screens. `apps` is one screen with three views.

| Screen | Route in the page | What it is for |
| --- | --- | --- |
| Home | `#home` | what the fleet is, and the one next action |
| Machines | `#machines` | the declared machines: plan, status, doctor |
| Apps | `#apps` | one screen, three views: Apps, Setup, Code |
| Sessions | `#sessions` | the live sessions, and how to drive them |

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
`package` is shown under its target agent.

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
`observed`, `unreachable`, `probe_failed`. `missing` stays a state. The
surface never confuses "the origin did not answer" with "the machine is
gone": the first is a question about the origin, the second is a fact about
the machine.

## API calls

All of them are behind the same guard: loopback host only, the per-run token
(#131), and a foreign `Origin` header refused on HTTP and on the WebSocket.

| Call | Method and path | What it returns |
| --- | --- | --- |
| Home | `GET /api/home` | counts, the next action, the issues that need a look |
| Apps | `GET /api/apps` | the components, grouped into the Apps, Setup and Code views |
| Machines | `GET /api/machines` | the declared machines and their observed state |
| Machine | `GET /api/machines/{name}` | one machine: status, the plan steps, the doctor checks |
| Sessions | `GET /api/sessions` | the live sessions, with the holder of control |
| Start a session | `POST /api/sessions` | a new session of one kind on one machine |
| Session input | `POST /api/sessions/{id}/input` | keystrokes, a message, a click or a swipe |
| Session control | `POST /api/sessions/{id}/control` | take or release control |
| Stop a session | `DELETE /api/sessions/{id}` | close a session |
| Session picture | `GET /api/sessions/{id}/picture` | the screen of a browser session, as a nested document |
| Session events | `GET /ws/sessions/{id}` | the event stream of one session |
| Config | `GET /api/config` | the fleet config's text and the hash of its bytes |
| Check a config | `POST /api/config/validate` | the problems in a proposed text; nothing is written |
| Save a config | `POST /api/config/save` | saves a checked text; a stale hash is refused |

### `GET /api/machines/{name}`

The machine page answers in one document, so the operator does not have to
wait for a second answer before the plan, the checks and the next step
appear together.

| Field | What it holds |
| --- | --- |
| `name` | the machine |
| `origin`, `origin_name` | the origin key, and the same place said the way the operator says it |
| `runtime` | the runtime the machine runs under |
| `state` | `ok`, `drift`, `blocked`, `missing`, `skipped` or `fail` |
| `observed` | `not_probed`, `observed`, `unreachable` or `probe_failed` |
| `reach` | how well the origin answers: `local`, `running`, `stopped`, `gone`, `no_answer` or `unknown` |
| `components` | how many components the machine carries |
| `missing`, `notes` | what is not on the machine, and what the origin said |
| `sessions` | how many sessions are running on it |
| `gone` | true when the provider does not have the machine |
| `probes` | one row per component probe: `component` and `ok` |
| `plan` | the plan steps for this machine: `kind`, `target`, `action`, `detail`, `owners` |
| `doctor` | the checks: `subject`, `state`, `summary`, `details` |
| `next` | the one thing to do about this machine, as a sentence |
| `observed_at` | when the page was answered |

## Approved writes

Round 10 retires the read-only rule and allows the operator to edit the fleet
config. Two writes are approved and built:

1. **The operator-edited fleet config.** Edit the file's text in place, so
   comments survive. Check it, see the line diff, then save it. An invalid
   text never reaches the file. A text that was checked against a file that
   has since changed never reaches the file either. The file is written
   atomically, in the same directory, with its mode kept.
2. **Live session control.** Take control, release control, send input, stop
   a session. Already built on this branch.

## Blocked pending the Round 10 answer

The full Round 10 answer is not in the repository and is not recoverable from
the session record. Until it is given, these stay unbuilt, and the surface
says so in plain words and shows the CLI command instead:

| Not built | The CLI command that does it |
| --- | --- |
| Apply the plan to a machine | `stratum apply <machine>` |
| Create a machine, an origin or a component | edit the config, then `stratum plan` |
| Delete a machine or a component | edit the config, then `stratum plan` |
| Lifecycle: start, stop or restart a machine's services | `stratum apply <machine>` |
| Secrets, in `auth.json` or in the environment | the CLI's own secret handling |
| A component's own config overlay | edit the config |

No other write is guessed at.

## Session schema

The CLI/MCP goal's session package is PR #175, `internal/session`, and it is
not on `develop` yet. This branch does not port it. The web surface's own
`internal/webui/session.go` is the in-memory driver for the live sessions,
and the tests use a fake with the record shape that package defines
(`id`, `kind`, `name`, `host`, `command`, `state`), so the contract is
pinned without a second session model being invented here.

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
- Live: `docs/verification/web-ui.md` records what was driven against real
  machines, and what stayed fake-only or blocked, with the reason.
