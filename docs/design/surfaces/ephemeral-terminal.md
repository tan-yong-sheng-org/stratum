# Ephemeral terminal

An ephemeral terminal is a `terminal`-kind session: a named record plus an
event stream that lets the operator run shell commands on one fleet machine.
`stratum session open --kind terminal` records the session with the base
command `bash -lc`; each `session input` appends the typed line and runs it
as one fresh remote exec through `apply.Exec`, capped at 120 seconds.
stratum is not in the byte path: the session is a record of an interaction,
not a held shell, so nothing persists between inputs but the record itself
(`docs/design/implemented/sessions.md`, "A session is a record of an
interaction, not the interaction").

"Ephemeral" carries two meanings here, and they are enforced by different
things. The session record can expire on a TTL the operator sets. The
machine the session runs on can itself be temporary - created for one job
and deleted by the vendor when its lifetime runs out. Machine lifetime is a
fleet-config property of the origin, not a feature of any surface; this
chapter is about the session.

The capability works today on the CLI and in the web UI through the shared
session model (`internal/session`, ADR-020). The MCP server can run a
shell command on a machine one-shot through `exec_command`, but it has no
session tools at all: no record, no holder, no event stream, no expiry.

## At a glance

| Surface | Status | What you can do | Proof |
| --- | --- | --- | --- |
| CLI | implemented | Open a terminal session, send lines, watch the event stream, take/release the holder, close it; `exec` runs a one-shot command with no session at all | `cmd/stratum/session.go:187`, `cmd/stratum/session.go:422`, `internal/sessionrun/sessionrun.go:91`, `cmd/stratum/exec.go:36` |
| MCP | partial | `exec_command` runs `bash -lc 'cmd'` on a machine and returns the output, but every call is independent: no session record, no holder, no stream, nothing expires | `internal/mcp/tools.go:102`, `internal/mcp/tools.go:74` |
| Web | implemented | Open a terminal session from the Sessions screen, type lines into the work surface, watch output live over a websocket, take/release/close; sessions carry a TTL set at `stratum web` start | `internal/webui/webui.go:532`, `internal/webui/webui.go:678`, `internal/webui/assets/app.js:2368` |

## Two meanings of ephemeral

| Meaning | What expires | Who enforces it | Proof |
| --- | --- | --- | --- |
| Session TTL | The session record: `expires_at` passes, the record derives to `state=closed`, `end_reason=expired` | stratum, at read time - expiry is derived, not swept | `internal/session/session.go:126` (`Record.Expired`), `internal/session/session.go:383` (`derive`), `internal/session/session.go:81-85` (end reasons) |
| Machine TTL | The fleet machine itself: the vendor deletes the sandbox when its lifetime runs out | The origin's vendor, from origin settings such as sandscale `ttl_seconds`; a maximum lifetime, not an idle timer | `config/origins/sandscale/origin.toml:72-80`, `config/origins/README.md:52`, `docs/design/proposals/ephemeral-bash.md` section 1.1 |

The session TTL is opt-in on every surface. `session open` takes `--ttl`
(`cmd/stratum/session.go:154`) and stores `expires_at` only when it is
positive (`internal/session/session.go:222-224`). `stratum web` takes
`--session-ttl` and applies it to every session the page opens
(`cmd/stratum/web.go:32-44`, `internal/webui/webui.go:532`). A session with
no TTL never expires.

The machine TTL is not a session concept and no surface sets it. It lives
in the origin's settings: sandscale declares `ttl_seconds` as the sandbox's
maximum lifetime (`config/origins/sandscale/origin.toml:72-80`), and the
instabox origin declares no lifetime setting at all. When the vendor deletes
the machine, the session record remains - inputs to it fail because the
host is gone, not because the session expired.

## CLI

### What it does

`stratum session` is seven verbs over the record store under
`<config-dir>/sessions/` (`internal/session/session.go:178`). For the
terminal kind the default command is `bash -lc`
(`internal/sessionrun/sessionrun.go:47`), so a session opened with no
`--command` runs a shell line per input.

Each `session input` is a fresh exec, not a continuation: the words are
joined into one line for terminal and agent kinds
(`internal/sessionrun/sessionrun.go:65-74`), appended to the session's base
argv, and run through `apply.Exec` with a 120-second cap
(`internal/sessionrun/sessionrun.go:91-114`, `internal/sessionrun/sessionrun.go:20`).
stdout and stderr come back on the terminal, the remote exit code becomes
the local one, and an `input` or `error` event lands in the stream. There
is no pty: a program that needs a terminal does not get one
(`docs/design/capability-matrix.md`, "An interactive terminal on a
machine" - `stratum ssh` is the surface for that).

The holder rule is one holder at a time. `open` and `take` mint and rotate
the holder token; `input` and `close` refuse a caller that does not hold
the session, and the command does not run
(`internal/session/session.go:247`, `internal/session/session.go:275`,
`internal/session/session.go:303`, `internal/sessionrun/sessionrun.go:99-101`).
`release` drops the holder so any client may drive it. Every non-`open`
view masks the token as `[redacted]` (`cmd/stratum/session.go:660`).

### Commands

| Command | What it does | Flags or arguments that matter | Proof |
| --- | --- | --- | --- |
| `stratum session open` | Records a terminal session and prints its id and holder token | `--host`, `--kind terminal`, `--name`, `--command` (repeatable; default `bash -lc`), `--ttl DURATION`, `--json` | `cmd/stratum/session.go:187`, `cmd/stratum/session.go:98` |
| `stratum session input` | Runs the session's command with the words appended, on the machine | `--holder TOKEN`, `--json`; words after the id, `--` for dash-words; fixed 120s cap, no timeout flag | `cmd/stratum/session.go:422`, `cmd/stratum/session.go:295`, `cmd/stratum/session.go:42` |
| `stratum session watch` | Follows the event stream as it grows | `--from SEQ` (resume cursor), `--once`, `--timeout`, `--json`; polls every 200ms | `cmd/stratum/session.go:464`, `cmd/stratum/session.go:48` |
| `stratum session show` | Prints one session record and its event stream | `--json` | `cmd/stratum/session.go:385` |
| `stratum session list` | Lists session records, newest first | `--json` | `cmd/stratum/session.go:344` |
| `stratum session take` | Rotates the holder token and prints the new one | `--json` | `cmd/stratum/session.go:554`, `internal/session/session.go:247` |
| `stratum session release` | Drops the holder so any client may drive the session | `--holder TOKEN`, `--json` | `cmd/stratum/session.go:585`, `internal/session/session.go:275` |
| `stratum session close` | Closes the session with `end_reason=closed` | `--holder TOKEN`, `--json` | `cmd/stratum/session.go:621`, `internal/session/session.go:492` |
| `stratum exec` | Runs one command on a machine with no session record at all | `--host`, `--cwd`, `--timeout SECONDS`, `--json` | `cmd/stratum/exec.go:36`, `cmd/stratum/exec.go:224` |

`stratum exec` is the zero-state version of the same capability: one
command, streamed back, exit code preserved, optional timeout. Reach for
it when nothing needs to outlive the call; reach for `session` when the
operator needs a named, holdable, expiring record of repeated commands.

## MCP

The MCP server exposes machine verbs only; no tool opens, drives, watches
or closes a session (`internal/mcp/tools.go:74`).

| Tool | Arguments | What it does | Proof |
| --- | --- | --- | --- |
| `exec_command` | `host`, `command` (string or argv), `cwd`, `timeout_seconds` | Runs a command on the machine through a login shell and returns stdout, stderr and exit code | `internal/mcp/tools.go:102` |

An MCP client can approximate a terminal by calling `exec_command` with
`bash -lc '<line>'` per call. That works as a one-shot remote command, but
it is not a session: nothing is recorded in the session store, there is no
holder, no event stream, no `watch`, and no TTL - the "ephemeral" here is
only that the process ends when the command does. There is no way to keep
a session alive across MCP calls because there is no session to keep.

## Web UI

### Where it shows up

Sessions live on the Sessions screen of `stratum web`, which lists every
kind - terminal, agent, browser, device - with a machine picker and a Start
button per kind (`internal/webui/state.go:1046-1084`,
`internal/webui/assets/app.js:1740`). Starting a terminal session opens a
work surface: an input line labelled "Type a line" / "Run", an event log,
and a Take/Release button that flips with the holder
(`internal/webui/assets/app.js:1864`, `internal/webui/assets/app.js:1894`,
`internal/webui/assets/app.js:2347`).

The page talks to `POST /api/sessions` to start
(`internal/webui/webui.go:532`), `POST /api/sessions/{id}/input` to send
words (`internal/webui/webui.go:588`), `POST /api/sessions/{id}/control`
for take/release (`internal/webui/webui.go:615`), `DELETE
/api/sessions/{id}` to close (`internal/webui/webui.go:643`), and a
hand-written websocket at `/ws/sessions/{id}` for live events
(`internal/webui/webui.go:678`). All of them drive the same
`internal/session` store and `sessionrun.Run` the CLI uses
(`internal/webui/sessions.go:137`, `internal/webui/sessions.go:211`), so a
session opened in the terminal is drivable from the page and vice versa.

### What the operator actually sees

The list shows open and closed sessions with the machine, kind, holder
word ("you", "another client", "free"), time left and end reason
(`internal/webui/sessions.go:87-109`, `internal/webui/assets/app.js:221-262`).
Input is enabled only while the session is open and the page holds it
(`internal/webui/assets/app.js:1864`). Output lands as `term-out` blocks
labelled sent / err / note (`internal/webui/assets/app.js:1916`).

The websocket replays the full event history on connect, then streams new
events as the store's watcher sees them - the server polls the store every
200ms and pings every 30s (`internal/webui/webui.go:678-740`,
`internal/webui/webui.go:55-57`). A dropped connection shows "The live
connection closed. Reconnect to see more." and a Reconnect button reopens
the socket; because history is replayed from sequence zero each time,
nothing printed during the gap is lost
(`internal/webui/assets/app.js:2183-2239`). While a session is live the
page also re-reads it every 5 seconds so holder and end-reason changes
show up (`internal/webui/assets/app.js:2244-2278`).

Every session the page opens gets the server's `--session-ttl`
(`internal/webui/sessions.go:137-157`); the creator holds it automatically.
On shutdown the server releases the holders it took but leaves the sessions
open, so the CLI can pick them up (`internal/webui/webui.go:140-147`,
`internal/webui/sessions.go:192`).

### What is missing

- The session list is not polled while a session is live: `refreshList`
  returns early when `live` is set, so a session opened from the CLI or
  another client does not appear until the live view closes
  (`internal/webui/assets/app.js:2262-2267`, `internal/webui/assets/app.js:2272-2278`).
- The Start button sends only `kind` and `machine`; the API accepts a
  `command` field but the page never offers it, so a web terminal session
  always runs `bash -lc`
  (`internal/webui/assets/app.js:2466-2471`, `internal/webui/webui.go:524-530`).
- The `device` kind is refused with 501 and the `agent`/`browser` kinds
  have their own gaps; this chapter covers `terminal` only
  (`internal/webui/webui.go:546-550`).

## Gaps

| Gap | Status | Why it is open | Where it gets decided |
| --- | --- | --- | --- |
| Each `session input` is a fresh one-shot `bash -lc` exec, not a held shell | implemented | The record stores argv and every input re-runs it; there is no pty, so cwd, env and running processes do not persist between inputs, and a program that needs a terminal fails | `internal/sessionrun/sessionrun.go:91-114`, `docs/design/implemented/sessions.md` ("A session is a record of an interaction, not the interaction"); `stratum ssh` (`cmd/stratum/ssh.go`) is the interactive path |
| MCP has no session tools | unsupported | The server exposes only machine verbs; a session record, holder and event stream are CLI/web concepts the MCP layer never reads | `internal/mcp/tools.go:74-207`; `docs/design/capability-matrix.md` ("A session an agent can open and keep" - unsupported) |
| Fixed 120s cap per input, no flag to change it | partial | `sessionrun.Timeout` bounds every run and `session input` parses no `--timeout`; `stratum exec --timeout` exists but sessions cannot use it | `internal/sessionrun/sessionrun.go:20`, `cmd/stratum/session.go:42`, `cmd/stratum/exec.go:224` |
| Terminal output capped at 64 KiB per stream | partial | `execOutputCap` is the default for terminal sessions; the 4 MiB `AgentOutputCap` applies to the agent kind only, so long terminal output is truncated | `internal/apply/exec.go:29`, `internal/sessionrun/sessionrun.go:31`, `internal/sessionrun/sessionrun.go:110-113` |
| Session TTL is opt-in everywhere and the web default is misdocumented | partial | `session open` without `--ttl` and `stratum web` without `--session-ttl` (code default zero = never expires) produce sessions that never end; the help text claims a 15m default the code does not implement | `internal/session/session.go:222-224`, `cmd/stratum/web.go:23`, `cmd/stratum/main.go:197`, `internal/webui/webui.go:68-70` |
