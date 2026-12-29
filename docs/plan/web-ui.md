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
config. Three writes are approved and built:

1. **The operator-edited fleet config.** Edit the file's text in place, so
   comments survive. Check it, see the line diff, then save it. An invalid
   text never reaches the file. A text that was checked against a file that
   has since changed never reaches the file either. The file is written
   atomically, in the same directory, with its mode kept.

   The Machines screen carries a form that composes that text for a new
   machine, and the Apps screen carries one that puts an app on a machine.
   Both ask the server for the text they would write, show the diff and the
   CLI command, and save through the same path, so they add no second write.

   A machine that does not live on the operator's own laptop asks for a
   confirm first. A gateway or a secret must never land on a cloud VM, so
   the surface warns and waits. Nothing is composed and nothing is written
   until the confirm comes, and a machine on the laptop needs no confirm.
2. **A component's own config overlay.** The `config.toml` that sits next to
   a component's manifest, edited in place, so its comments survive. The
   page names the component and the path comes from the kit, never from the
   request. Check it, see the line diff, then save it. The same rules hold:
   an invalid text never reaches the file, and a file that changed since it
   was shown never does either. A component that has no overlay yet is
   offered a template, and its file is created, but only when no file has
   appeared in the meantime.

   The Apps screen carries the button that opens this editor, on every card
   whose component declares settings of its own.
3. **Live session control.** Take control, release control, send input, stop
   a session. Already built on this branch.

## The Round 10 answers

Round 10 asked seven questions about the write path. All seven are
answered, and `docs/adr/ADR-021-web-surface-and-operator-sessions.md`
records them under "The round-10 answers".

| # | The question | The answer |
| --- | --- | --- |
| A | Where does the write-path decision get recorded? | In ADR-021, on the web-ui branch, while it is still Proposed and unmerged. |
| D | Where does the surface write the config? | The files an operator already edits: the fleet `config.toml` and the component's own `config.toml` overlay, edited in place so comments survive. |
| E | Does the surface apply, or only write? | Write only. The page shows the diff, and the operator runs plan then apply in the CLI. |
| F | What does the gateway form write for one key? | The url into the provider's config, the secret name into the fleet table, and the value into `auth.json`. The page shows where a value comes from, never the value itself. |
| G | How is the "never on a cloud VM" rule enforced? | The form warns and asks for a confirm on any machine that is not the laptop. A machine kind field is a follow-up. |
| H | A sync with `targets = "*"` meets an agent that declares no `skills_dir`. What happens? | That agent is skipped, and the surface says so, so only the agents that declare a `skills_dir` receive the tree. |
| I | The kit's portable tree and the operator's own repo both want to write `skills_dir`. Which model? | One writer: the operator's repo is the source, a sync component ships it into `skills_dir`, and `agent-context` stops copying skills. |

The questions round 8 left open (Q22 to Q26) are not answered by round 10
and stay open.

D is built on this branch, both halves. The fleet `config.toml` and a
component's own `config.toml` overlay are both edited in place, so their
comments survive, and both go through the same check, diff and save path. The
overlay names its component on the page and takes the path from the kit, so
a request cannot point the editor at a file of its choosing.

G is built on this branch. A machine that is not the operator's own
laptop asks for a confirm before anything is composed: a gateway or a
secret must never land on a cloud VM, and the surface cannot know
whether the operator means it. A machine kind field is a follow-up.

F is built on this branch, as a form on the Apps screen. For one key it
writes the url into the provider's own `config.toml` overlay, the secret
name into the fleet table `[secrets.<name>]`, and the value into
`auth.json` under `secrets.<name>`, with that file at mode 0600. The page
shows where a value comes from, as `auth.json://secrets.<name>`, and
never the value itself: it is in no answer, no page and no log line. The
three texts are composed in memory and checked before anything is
written, and the write order is the fleet config, then the overlay, then
`auth.json` last, so a refusal leaves the files as they were. The form
refuses an address that is not an address, refuses to replace a value
that is already there, and adds the secret table when the fleet config
has none.

One deliberate deviation: the form takes no stale hash from the page.
The compose layers onto the files as they are at write time, so an edit
made elsewhere is kept rather than reported as a conflict it never had.

H is built on this branch. A sync whose `targets` is `*` skips an agent
that declares no `skills_dir`, and `stratum plan` names the agents it
skipped, so only the agents that declare a `skills_dir` receive the tree.
The destination table both the plan and the apply read lives in
`internal/config/syncdest.go`.

I is built on this branch, in the kit rather than in the page. The shipped
`agent-context` component now carries its skills copy off, so the control
plane does not write an agent's `skills_dir` at all. One writer owns it:
the operator's own repo is the source, and a sync component (`kind =
"sync"`, `destination = "{target.skills_dir}"`) ships that tree into the
agent. The copy code stays as the off-switch, so a machine that wants the
kit's portable tree can turn the category back on.

## Section skeleton

Proposed 2026-12-29, not built. The four screens above stay the source of
truth. This is how the agreed skeleton lands on them, not a second set of
screens: Home and Sessions are not touched.

| Section | Subsection | Lands on | Status |
| --- | --- | --- | --- |
| Apps | the screen itself | the Apps screen, three views: Apps, Setup, Code | built on this branch |
| Apps | wizard | the Apps and Machines forms | the proposal flow is built; a guided step wizard is not |
| Apps | update | a component's version | `internal/apply/update.go` has `RunUpdate`; the page does not surface it |
| Apps | rollback | - | not built; snapshot restore is deliberately absent |
| Machines | the screen itself | the Machines screen | built on this branch |
| Machines | Resources | a subsection of Machines | proposed; origin and account usage only |
| Machines | Backups | a subsection of Machines | snapshot save and list exist in the CLI; restore does not |
| Machines | Terminal | a subsection of Machines | in flight on this branch, via `internal/session` and the WebSocket route |
| Machines | Security check | a subsection of Machines | `stratum doctor` exists in the CLI; there is no page route for it |
| Panel | Settings | the config editor | built on this branch |
| Panel | Private access | client links | `internal/clientcheck` and `ssh-config` exist in the CLI; there is no page route for them |

The two forms on the Apps and Machines screens are a proposal flow, not a
wizard. Each asks the server for the text it would write, shows the line
diff and the CLI command, and saves through `POST /api/config/save`. A
guided wizard is a different thing: it asks its questions in a fixed order
and composes the text from the answers, and none of that is built.

### What the skeleton leaves out

Sites, Firewall and the VPN mesh are not part of this. None of the three
has a backend verb, a capability or a config field: stratum has no DNS or
ACME surface, no host network control, and no user or role model to hang a
VPN mesh on. The capability matrix records "access control beyond the
vendor's" as unsupported. Adding any of the three is a product decision
about turning stratum into a PaaS, not a section on a page, and each one
would need new origin verbs and a public-exposure boundary before it could
be drawn at all.

### Resources is origin and account usage

Resources answers one question: is there headroom on this origin or this
account? It does not answer "is this machine idle", and the section is not
named as if it did. The numbers come from the `usage` verb's JSON, the same
path the create preflight already reads: `internal/apply/quota.go` parses
`machines`, `snapshots`, `storedBytes` and `allocatedDiskGiB` against the
limits `maxMachines`, `maxSnapshots`, `maxStoredGiB` and `maxRunning`. The
page shows the counts against the limits, so the operator can see where a
new machine would fit on this origin and which other origin or account to
move to when this one is full. That is the question this section answers;
the idle half of it is the note below.

Only instabox declares the `usage` verb. The other origins have no usage
call, so their Resources subsection says "not reported" and never zero: a
zero would read as "this account is empty" when the truth is "nobody asked".
A usage call that fails is a warning with the command to retry, the same
way the create preflight treats it, because a quota that cannot be read is
not a refusal.

The MCP side of the same question belongs to `docs/plan/cli-mcp.md` or to a
follow-up. The `list_machines` tool in `internal/mcp/tools.go` returns the
name, the origin, the address and the verbs; it carries no usage today.

### Out of scope: per-machine telemetry

Per-machine telemetry - CPU, memory, disk, and an idle signal per machine -
is out of scope for this section, and nothing in the kit produces it. The
`info` verb returns the vendor's raw body
(`config/origins/instabox/verbs/lifecycle.sh`), and no CPU, memory or disk
field is parsed or normalized anywhere in Go, so there is nothing stable to
draw a meter from. Instabox declares a `metrics` capability, but no Go code
reads it: it is a label in the schema, not a feature. The `local` and `ssh`
origins have no vendor API at all, so any per-machine number would exist
for one origin and be missing for the rest. Stratum does have an idle
notion today, but it is not a measurement: the MACHINE scope in
`internal/cooldown` means one sandbox is asleep or idle. A real per-machine
idle signal is a separate proposal, and it needs three things this section
does not have - a normalized verb every origin can answer the same way, a
staleness model that says how old a reading may be, and a polling design
that does not turn the web surface into a monitoring daemon.

## What stays in the CLI

Answer E settles these: the surface writes, it never applies. The page
shows the diff and the command, and the operator runs it in the CLI,
because that is where a human checks what a change does to a remote
machine.

| Not built, and never will be | The CLI command that does it |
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

The CLI/MCP goal's session package is PR #175, `internal/session`, and it is
not on `develop` yet. This branch ports it. The web surface drives the live
sessions through `internal/session` and runs the command through
`internal/sessionrun`, the same layer the CLI uses, so there is no second
session model and no mock data behind the page.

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
- Formal verification: the state machine to model is `internal/session`,
  not the browser code, which renders server state and holds none of its
  own. The properties to state are the holder rule and the closing rule.
  See `docs/design/implemented/sessions.md`.
