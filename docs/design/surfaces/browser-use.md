# Remote browser use

Remote browser use is a session kind that drives a real browser on a fleet
machine: open a page, snapshot the DOM, click and fill by element ref, and
capture the screen as a PNG. The operator wants to watch a browser running
on a remote host, click and type into it, and read what it prints, without
SSH-ing into the machine.

It works today on CLI and Web. The CLI drives it through `stratum session`
verbs and `stratum exec`; the Web surface opens a browser session from the
Sessions screen and shows the screen plus the element refs. MCP does not
expose a browser tool at all, so an agent cannot reach this capability over
MCP. The Web surface's machine picker hides the kind when no machine
declares `agent-device` in its `components`, even though a machine can run
a browser session without that declaration.

## At a glance

| Surface | Status | What you can do | Proof |
| --- | --- | --- | --- |
| CLI | partial | Open a browser session and send it agent-device commands (open, snapshot, click, fill, get, screenshot). No dedicated browser verbs; you type the command words after `session input`. | `cmd/stratum/session.go:422` (runSessionInput), `internal/sessionrun/sessionrun.go:48` (default command) |
| MCP | unsupported | No browser tool. The MCP server offers list_machines, exec_command, read_file, write_file, port_url, start_machine, stop_machine only. | `internal/mcp/tools.go:74` (allTools) |
| Web | partial | Open a browser session from the Sessions screen, watch the screen (PNG), snapshot, click/fill via element refs, and type commands. The picker marks browser unavailable when no machine declares `agent-device`. | `internal/webui/webui.go:532` (apiStartSession), `internal/webui/state.go:1077` (KindInfo for browser), `internal/webui/assets/app.js:1949` (browserMarkup) |

## The two browser components

| Component | What it is | Which surfaces use it | Proof |
| --- | --- | --- | --- |
| `agent-device` | Installs the `agent-device` CLI (0.22.8) which drives a browser through its managed web platform. Declares `capabilities = ["device"]`, not `browser`; the web platform is a side effect of the install. | CLI (`session` default command, `exec`), Web (default command, screenshot path, availability check) | `config/components/agent-device/component.toml:81` (capabilities), `internal/sessionrun/sessionrun.go:48`, `internal/webui/sessions.go:262` |
| `agent-browser` | Installs headless Chromium over CDP plus a browser MCP server (`agent-browser mcp`). Declares `capabilities = ["browser"]`. | Not used by sessions. Registers an MCP server on agents on the machine; the stratum MCP server does not call it. | `config/components/agent-browser/component.toml:46` (capabilities), `config/components/agent-browser/component.toml:64` (mcp_command), `docs/design/implemented/agent-browser-mcp.md` |

## CLI

### What it does

The CLI has no browser-specific verbs. A browser session is a `session` of
kind `browser`: `stratum session open --kind browser --host NAME` records a
session whose command is `agent-device --platform web`. The operator then
runs `stratum session input <id> -- <words>` to send agent-device commands
(`open https://...`, `snapshot`, `click @e1`, `fill @e2 text`, `get text`,
`screenshot /tmp/x.png`). `stratum exec --host NAME -- agent-device
--platform web <cmd>` runs one browser command without a session.

### What it does not do

- No `stratum browser` verb or subcommand.
- No picture endpoint; the operator reads stdout/stderr or takes a
  screenshot to a file on the machine.
- No availability check: `session open --kind browser` succeeds even if the
  machine has no `agent-device` or no browser platform; the failure shows up
  later when `session input` runs and the remote command exits non-zero.
- No MCP path to a browser.

### Commands

| Command | What it does | Flags or arguments that matter | Proof |
| --- | --- | --- | --- |
| `stratum session open --kind browser --host NAME [--name LABEL] [--command ARG]... [--ttl DURATION]` | Records a browser session. Default command is `agent-device --platform web`. | `--kind browser`; `--command` overrides the base argv; `--ttl` bounds the session. | `cmd/stratum/session.go:187` (runSessionOpen), `internal/sessionrun/sessionrun.go:48` |
| `stratum session input <id> [--holder TOKEN] [--json] -- <words>` | Runs the session's command with the words appended on the machine. For browser, words stay separate (not joined). | Words are argv, not a shell line; `--` ends flags; `--json` prints the event. | `cmd/stratum/session.go:422`, `internal/sessionrun/sessionrun.go:65` (inputArgs) |
| `stratum session watch <id> [--from SEQ] [--once] [--timeout DURATION]` | Follows the session's event stream. | Polls the JSONL file; no live connection. | `cmd/stratum/session.go:464` |
| `stratum exec --host NAME -- agent-device --platform web <cmd>` | Runs one agent-device browser command on the machine without a session. | Direct exec path; output is stdout/stderr/exit code. | `cmd/stratum/exec.go:36` (runExec) |

## MCP

| Tool | Arguments | What it does | Proof |
| --- | --- | --- | --- |
| (none) | - | The MCP server has no browser tool. `allTools` lists seven tools: list_machines, exec_command, read_file, write_file, port_url, start_machine, stop_machine. | `internal/mcp/tools.go:74` |

An agent can still reach a browser indirectly: `exec_command` can run
`agent-device --platform web ...` on a machine that has the CLI, but that is
a shell command, not a browser tool with typed arguments.

## Web UI

### Where it shows up

The Sessions screen lists four kinds: terminal, agent, browser, device. The
browser row carries a one-line description and, when no machine qualifies,
a note explaining what is missing. The machine picker marks each machine
with a `Browser` flag. The work surface for a browser session shows the PNG
screen, a refresh button, a list of clickable element refs, a fill row, and
a command input that accepts `open`, `snapshot`, `click`, `fill`, `get`.

### What the operator actually sees

- Sessions screen: "A live picture of a machine's browser. You watch it,
  click it, and type into it." plus, when unavailable, "A browser session
  needs the agent-device component on the machine. No machine in this fleet
  declares it yet: add it to a machine's components in the fleet config."
- Machine picker: each machine row has a browser flag derived from
  `hasAgentDevice`.
- Work surface: `<img>` for the screen, "Snapshot" and "Get text" buttons,
  a refs list parsed from the last snapshot's stdout, a "Fill" row
  (ref + text), and a text input whose placeholder says "Type a command:
  open, snapshot, click, fill, get".
- After any `input` event on a browser session, the page fetches
  `GET /api/sessions/{id}/picture` and swaps the image.

### What is missing

- The kind is hidden (marked unavailable) when no machine's `components`
  list contains the literal string `agent-device`. A machine that has the
  CLI installed but does not declare the component is treated as unable to
  run a browser session, even though `sessionrun.DefaultCommand` and the
  picture path would work.
- The start-session API does not make the same check: `POST /api/sessions`
  accepts `kind: "browser"` for any reachable machine and only fails later
  when the remote `agent-device` command exits non-zero. The screen's
  availability and the API's acceptance disagree.
- No video or live stream; the screen is a PNG refreshed on demand.
- The `device` kind is listed but always unavailable: "No origin in this
  fleet offers a device screen to watch and type into yet."

## Gaps

| Gap | Status | Why it is open | Where it gets decided |
| --- | --- | --- | --- |
| Web screen hides browser kind unless a machine declares `agent-device` in `components` | partial | `hasAgentDevice` checks the declared component list, not whether the CLI is actually on the machine. A machine with the binary but no declaration is marked unable. | `internal/webui/state.go:1112` (hasAgentDevice), `internal/webui/state.go:1093` (anyBrowser) |
| `POST /api/sessions` does not check `agent-device` availability | partial | The API accepts `kind: "browser"` for any machine whose origin answers; the failure surfaces only when `agent-device` runs and exits non-zero. The screen and the API disagree. | `internal/webui/webui.go:532` (apiStartSession) - no component check |
| MCP has no browser tool | unsupported | The MCP tool list is fixed at seven fleet/exec tools; no session or browser tool was added. | `internal/mcp/tools.go:74` (allTools) |
| `agent-browser` component is not the browser session driver | partial | `agent-browser` installs headless Chromium plus an MCP server for agents; it does not speak the `agent-device --platform web` command contract the sessions use. The plan says "never call agent-browser directly" for remote browser use. | `docs/plan/cli-mcp.md` (Remote browser use row), `config/components/agent-browser/component.toml:46` |
| No live screen stream; PNG only | partial | The picture endpoint returns a single PNG per request; there is no websocket or MJPEG stream for the screen itself. | `internal/webui/sessions.go:250` (picture), `internal/webui/assets/app.js:2428` (refreshPicture) |
| Browser session on a machine without the web platform fails late | partial | `session open` does not probe `agent-device web doctor` or check node >= 24; the first `session input` is where the operator learns the platform is missing. | `internal/sessionrun/sessionrun.go:91` (Run has no preflight), `config/components/agent-device/component.toml:25` (node 24 requirement) |
