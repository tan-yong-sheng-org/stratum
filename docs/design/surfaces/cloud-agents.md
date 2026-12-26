# Cloud agents

A cloud agent is a coding agent running on a machine stratum manages: the
config declares the machine and an agent-kind component on it, `stratum
apply` installs that component on the host, and a session is how the
operator talks to it. An agent session runs the agent's CLI on the machine
with the operator's words appended, and every message runs a model, so it
costs money. The capability works today on the CLI and in the web UI
through the shared session model; the MCP server can only run one-shot
commands and knows nothing about sessions or agent components.

## At a glance

| Surface | Status | What you can do | Proof |
| --- | --- | --- | --- |
| CLI | implemented | Install an agent component with `apply`, probe it with `status --live`, and drive it in a session with `session open/input/watch/take/release/close`; `exec` runs any command on the host | `cmd/stratum/session.go:55`, `internal/sessionrun/sessionrun.go:91`, `docs/design/implemented/cloud-agents.md` |
| MCP | partial | `exec_command` can run an agent CLI on a host and return its output, but there is no session record, no holder, no event stream and no agent-component awareness | `internal/mcp/tools.go:102`, `internal/mcp/server.go:9` |
| Web | partial | Open an agent session on a machine, send messages, watch the parsed reply and tool calls, take/release/close it; cannot pick which agent runs, cannot install or change the agent app | `internal/webui/webui.go:176`, `internal/webui/sessions.go:137`, `internal/webui/assets/app.js:2045` |

## Which agent runs

A machine names the agent it uses in `default_agent`
(`internal/config/config.go:209`). The agent is a component with
`kind = "agent"`, and its CLI name is the contract's `cli` field
(`internal/config/agentcontract.go:78`). Two ship today: `pi`
(`config/components/pi/component.toml:15,38`) and `codex`
(`config/components/codex/component.toml:16,43`). The kit ships no
`claude-code` component, so a machine naming `claude` does not validate
today.

The session runner does not read the machine's choice. `DefaultCommand`
returns one fixed argv - `pi --mode json -p` - for every agent session
(`internal/sessionrun/sessionrun.go:50-51`), so `default_agent` is read
by the package env and by the CLI's machine listing
(`cmd/stratum/main.go:303`) and ignored by the thing that actually runs
the agent. The start request does take a `command` field
(`internal/webui/webui.go:529`), but the new-machine form is where the
page names an agent (`internal/webui/assets/app.js:1079`), so no session
form can say which agent it wants.

Issue #180 covers a different failure on the same field: a
`default_agent` written as an agent CLI name passes validation and then
fails at apply time. That is the apply path's lookup, not the session
runner's fixed default.

### Target: Claude Code as the default agent

Claude Code is the target default agent, because it is the most widely
supported coding agent CLI. Four pieces of work, none of it done:

1. **A `claude-code` agent component.** `kind = "agent"`, `cli = "claude"`,
   and the contract paths Claude Code keeps its state in (`~/.claude`,
   `~/.claude/settings.json`, `~/.claude/skills`). Claude Code has no
   extensions directory, so that contract field stays empty. Per ADR-015
   the component lands in `config/` only after a live test against a real
   Claude Code login.
2. **The session runner resolves the machine's agent.** `DefaultCommand`
   takes the machine and returns the agent component's CLI with that
   agent's output flag, instead of returning pi's argv.
3. **A second dialect in the web parser.** `agentItems` keys on
   `obj.message`, `obj.role`, `tool_execution_start`,
   `tool_execution_end` and `error`
   (`internal/webui/assets/app.js:2042-2086`), which is pi's JSON-lines
   shape. Claude Code's `--output-format stream-json` is also JSON lines,
   but its tool calls arrive as `tool_use`/`tool_result` content blocks
   inside a message, so today they are dropped and the reply shows with
   no tool calls.
4. **An agent picker on the session form.** The kit already lists the
   agent components a machine carries
   (`internal/webui/state.go:806-822,860`), but the session form has no
   agent field, so it cannot name one.

Status: planned on all four. The fixed `pi` argv stays the implemented
row it replaces, and this decision is recorded in ADR-025 for approval
rather than settled here.

**Cost.** Every message in an agent session runs a model, so a Claude
Code default makes a paid model the default for every new machine. The
first-run next action has to name the agent and say that a message costs
a model run. Nothing in this work spends one.

## CLI

### What it does

The full path from config to a running agent exists. Two components ship
with `kind = "agent"`: `pi` (`config/components/pi/component.toml:15`,
`[agent] cli = "pi"` at line 38) and `codex`
(`config/components/codex/component.toml:16`, `cli = "codex"` at line 43).
An agent is an install that also declares an agent contract - where it
keeps state, how it is pointed at a gateway, what it can be asked to do -
so other components ask the contract rather than naming a CLI
(`internal/config/agentcontract.go:10`). A machine carries agents in its
`components` list and names a `default_agent`
(`internal/config/config.go:209`); `default_agent` is what apply uses when
it resolves agent packages for the machine.

`stratum apply` installs the agent component on the host: the component's
files are pushed through the origin's `push` verb and its `install.sh`
runs through `exec` (`docs/design/implemented/cloud-agents.md`, steps 4-6;
`internal/apply/component.go`). `stratum status --live` probes the agent
on the host with the component's own `probe` string (`pi --version`,
`codex --version`). `stratum exec` runs any command on the host and hands
back stdout, stderr and the exit code (`cmd/stratum/exec.go:36`).

A session is the way to talk to the agent. `stratum session open --host
NAME --kind agent --name LABEL` records a session in the config directory
(`cmd/stratum/session.go:187`). With no `--command`, the kind's base
command runs: for `agent` that is `pi --mode json -p`
(`internal/sessionrun/sessionrun.go:50-51`). `session input <id> words`
appends the words to that argv and runs it on the machine through
`sessionrun.Run` (`cmd/stratum/session.go:422`,
`internal/sessionrun/sessionrun.go:91`); the remote's stdout and stderr go
to the terminal and the outcome lands in the session's event stream.
`session watch` follows the stream as it grows (`cmd/stratum/session.go:464`),
`session show` prints the record and its events (`cmd/stratum/session.go:385`),
and `list` shows every session.

### What it does not do

- It does not check that the host exists or carries an agent before
  `session open` writes the record: `runSessionOpen` never loads the
  config, it only validates kind, name and host strings
  (`cmd/stratum/session.go:187-214`). A typo'd host fails later, at the
  first `input`.
- It does not pick the agent for a session. The default command is always
  `pi`; a machine whose `default_agent` is `codex` still gets a `pi`
  session unless the operator passes `--command` (`--command` is parsed
  at `cmd/stratum/session.go:145-153`). `default_agent` is read by apply's
  package resolution, not by sessions.
- It does not hold an agent process open. A session is a record plus an
  event stream; each `input` is a fresh run of the base argv with the new
  words appended (`internal/sessionrun/sessionrun.go:102-114`). Whether
  the agent remembers earlier turns is the agent's own business (pi keeps
  state under `~/.pi/agent`, per its contract).
- It cannot create, update or delete the agent app itself from the
  session verbs; installing, upgrading and removing a component is
  `apply`/`delete`/`update` against config, not a session operation.

### Commands

| Command | What it does | Flags or arguments that matter | Proof |
| --- | --- | --- | --- |
| `stratum apply` | Installs the agent component on the machine's host | machine name; `--dry-run` plans only | `cmd/stratum/main.go:79` |
| `stratum status --live` | Probes each component on the host, including the agent's `probe` | `--live` | `docs/design/implemented/cloud-agents.md` step 8 |
| `stratum exec --host NAME` | Runs one command on the host, streams its output back | `--cwd`, `--timeout`, `--json` | `cmd/stratum/exec.go:36` |
| `stratum session open` | Records an agent session and prints its id and holder token | `--host`, `--kind agent`, `--name`, `--command` (repeatable, overrides the `pi` default), `--ttl`, `--json` | `cmd/stratum/session.go:187` |
| `stratum session input` | Runs the session's command with the words appended, on the machine | `--holder TOKEN` (required to drive it), `--json`; words after the id, `--` for dash-words | `cmd/stratum/session.go:422` |
| `stratum session watch` | Follows the event stream as it grows | `--from SEQ`, `--once`, `--timeout`, `--json` | `cmd/stratum/session.go:464` |
| `stratum session show` | Prints one session record and its event stream | `--json` | `cmd/stratum/session.go:385` |
| `stratum session take` | Rotates the holder token and prints the new one | `--json` | `cmd/stratum/session.go:554` |
| `stratum session release` | Drops the holder so any client may drive the session | `--holder TOKEN`, `--json` | `cmd/stratum/session.go:585` |
| `stratum session close` | Closes the session | `--holder TOKEN`, `--json` | `cmd/stratum/session.go:621` |
| `stratum session list` | Lists session records, newest first | `--json` | `cmd/stratum/session.go:344` |

The holder token is the lock: `open` and `take` mint and print it, every
other view masks it as `[redacted]`, and `Authorize` refuses input from a
client that does not hold the session - the command does not run and
nothing is written to the stream (`cmd/stratum/session.go:11-13`,
`internal/session/session.go:303`,
`docs/design/implemented/sessions.md` "The holder rule").

## MCP

The MCP server (`stratum mcp`, `cmd/stratum/mcp.go`) exposes seven tools,
filtered by what the origins in scope support (`internal/mcp/server.go:9`).
None of them is session- or agent-aware: there is no tool to open, watch,
take or close a session, and no tool that knows an agent component exists.

| Tool | Arguments | What it does | Proof |
| --- | --- | --- | --- |
| `list_machines` | none | Lists managed machines with origin and supported verbs | `internal/mcp/tools.go:76` |
| `exec_command` | `host`, `command` (string or argv), `cwd`, `timeout_seconds` | Runs a command on the machine through a login shell and returns stdout, stderr and exit code | `internal/mcp/tools.go:102` |
| `read_file` | `host`, `path` | Reads a file on the machine, capped at 256 KiB | `internal/mcp/tools.go:131` |
| `write_file` | `host`, `path`, `content` | Writes a file on the machine | `internal/mcp/tools.go:148` |
| `port_url` | `host`, `port` | Builds the URL that reaches a port on the machine | `internal/mcp/tools.go:165` |
| `start_machine` | `host` | Starts a machine through its origin | `internal/mcp/tools.go:180` |
| `stop_machine` | `host` | Stops a machine through its origin | `internal/mcp/tools.go:194` |

An MCP client can drive an agent only by calling `exec_command` with the
agent's CLI, for example `pi --mode json -p "..."`. That works as a
one-shot remote command - the output comes back in the tool result - but
it is not a session: nothing is recorded in the session store, there is no
holder, no event stream, and no `watch`. Installing or updating the agent
on the host is not reachable either; the server has no apply verb.

## Web UI

### Where it shows up

Sessions live on the Sessions screen (`stratum web`), which lists every
kind - terminal, agent, browser, device - with a machine picker and a Start
button per available kind (`internal/webui/state.go:1065-1084`,
`internal/webui/assets/app.js:1620-1648`). Agents also appear on the Home
screen's "Add a machine" form, where the Agent select offers every
`kind = "agent"` component in the config (`internal/webui/state.go:859-865`,
`internal/webui/assets/app.js:951-957`), and on the Apps screen, where "a
program and a coding agent are both apps" (`internal/webui/assets/app.js:1288`).

### What the operator actually sees

An agent session shows as a conversation. The input line reads "Type a
message, then press Enter" (`internal/webui/assets/app.js:1895`). The
machine's JSON-lines output is parsed by `agentItems`: assistant messages
become chat bubbles, `tool_execution_start`/`tool_execution_end` lines
become "tool: ..." lines, errors get their own style, and non-JSON lines
pass through as plain output (`internal/webui/assets/app.js:2042-2086`).
Events stream to the page over `/ws/sessions/{id}`
(`internal/webui/webui.go:181`, `internal/webui/ws.go`).

The surface drives sessions through the same code the CLI uses:
`POST /api/sessions` opens one (`internal/webui/webui.go:532`),
`POST /api/sessions/{id}/input` runs `sessionrun.Run`
(`internal/webui/webui.go:588`, `internal/webui/sessions.go:211-217`),
`control` takes or releases the holder (`internal/webui/webui.go:615`,
`internal/webui/sessions.go:159-176`), and `DELETE` closes it
(`internal/webui/webui.go:643`, `internal/webui/sessions.go:179-186`). The
holder token stays inside the web process; the page sees only "you",
"another client" or "free" (`internal/webui/sessions.go:22-27`,
`internal/webui/sessions.go:100-107`). A session opened in the terminal is
live in the page and one opened in the page is drivable from the terminal,
because both read the same store (`internal/webui/sessions.go:3-8`).

Two limits shape what the operator sees for agents. First, the agent kind
is always marked available: `sessionsPayload` sets `Available: true` for
every kind and only checks `agent-device` for browser sessions
(`internal/webui/state.go:1071-1084`, `hasAgentDevice` at
`internal/webui/state.go:1117-1128`). An agent session can be started on a
machine with no agent installed; it fails at the first message. Second,
the session's command is the shared default `pi --mode json -p`
(`internal/sessionrun/sessionrun.go:50-51`): the start API accepts a
`command` field (`internal/webui/webui.go:525-530`) but the page never
sends one (`internal/webui/assets/app.js:2471`), so the web cannot choose
codex or any other agent. `POST /api/sessions` does refuse the `device`
kind with HTTP 501 (`internal/webui/webui.go:546-550`) and refuses a
machine whose origin reports it gone or silent
(`internal/webui/webui.go:556-570`).

For putting an agent on a machine, the surface composes config text and
nothing else: "Add a machine" and the Apps screen's app form return the
fleet-config text they would write, its diff and the hash, and the change
is saved through the same `POST /api/config/save` path as every other edit
(`internal/webui/fleetedit.go:85-124`, `internal/webui/fleetedit.go:359-392`).
The proposal names the CLI commands that carry it out - `stratum plan`,
`stratum apply <machine>` - because the surface never applies
(`internal/webui/fleetedit.go:16-17`, `internal/webui/fleetedit.go:124`).
The machine form can set `default_agent` when the app is an agent
(`internal/webui/fleetedit.go:389-392`).

### What is missing

- No agent picker for sessions: the web always runs the `pi` default, and
  the page offers no way to name codex or pass a custom command.
- No availability check for the agent kind: only browser sessions check
  the machine's components.
- No apply, create, delete or lifecycle for the agent app: the surface
  writes config proposals; installing, upgrading or removing the agent on
  a host stays in the CLI (`internal/webui/fleetedit.go:16-17`). ADR-021
  states this as "no apply, no create, no delete and no lifecycle, ever"
  and that rule is under reconsideration in a parallel workstream.
- No agent-session-specific affordances beyond the message box: no
  permission prompts, no plan/review toggles, no cost display - the page
  parses whatever JSON lines the agent prints.

## Gaps

| Gap | Status | Why it is open | Where it gets decided |
| --- | --- | --- | --- |
| An agent session always runs `pi --mode json -p`; the machine's `default_agent` (e.g. `codex`) is ignored | partial | `sessionrun.DefaultCommand` hardcodes pi and no surface passes the machine's agent choice; `--command` is the only override | `internal/sessionrun/sessionrun.go:50-51`; session model in `docs/adr/ADR-020-one-session-model-for-cli-mcp-and-web.md` |
| No surface can create, update or delete the agent app itself | partial | The web composes config text only and never applies (`internal/webui/fleetedit.go:16-17`); MCP has no component or apply verb (`internal/mcp/tools.go:74`); install/upgrade/remove is `stratum apply`/`delete`/`update` on the CLI | `docs/adr/ADR-021-web-surface-and-operator-sessions.md` (the "no apply, no create, no delete and no lifecycle, ever" rule, under reconsideration); `docs/plan/web-ui.md` |
| The web offers the agent kind with no availability check | partial | `sessionsPayload` marks only browser sessions unavailable when `agent-device` is missing (`internal/webui/state.go:1071-1084`); `apiStartSession` checks machine reach, not components (`internal/webui/webui.go:556-570`) | `internal/webui/state.go` `sessionsPayload`; web UI plan |
| MCP has no session tools | unsupported | The server exposes only machine verbs; a session record, holder and event stream are CLI/web concepts the MCP layer never reads (`internal/mcp/server.go:1-12`, `internal/mcp/tools.go:74-207`) | MCP surface scope; no ADR found - unverified whether planned |
| `session open` does not verify the host exists in the config | partial | `runSessionOpen` writes the record without loading the doc (`cmd/stratum/session.go:187-214`); the web's reach check returns "unknown" for an unlisted machine and lets it through (`internal/webui/state.go:1132-1142`) | `cmd/stratum/session.go`; session schema in `config/schema/session.schema.json` |
| Each `session input` is a fresh one-shot run, not a held agent process | implemented | The record stores argv and every input re-runs it (`internal/sessionrun/sessionrun.go:102-114`); conversation continuity is whatever the agent keeps in its own `config_dir` | `docs/design/implemented/sessions.md` ("A session is a record of an interaction, not the interaction"); `internal/session/session.go:15-17` |
| No `claude-code` agent component ships | planned | The kit's only `kind = "agent"` components are `pi` and `codex`, so a machine naming `claude` as its `default_agent` does not validate today | `config/components/pi/component.toml:15`; `config/components/codex/component.toml:16`; ADR-015 (`docs/adr/ADR-015-live-verification-before-shipping.md`) |
| The session runner does not read the machine's `default_agent` | partial | `DefaultCommand` returns one fixed argv for every agent session; issue #180 covers the *apply* path's lookup of the same field, not this one | `internal/sessionrun/sessionrun.go:50-51`; issue #180 |
| The web parses only pi's JSON-lines shape | partial | `agentItems` keys on `tool_execution_start`/`tool_execution_end`; a second dialect for Claude Code's `stream-json` is not written | `internal/webui/assets/app.js:2042-2086` |
