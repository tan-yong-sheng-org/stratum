# Remote device use

Remote device use is watching a screen on a machine stratum manages and
driving it - clicks, keys, taps - from the CLI, the MCP server, or the
web UI. It comes in three forms: a Linux desktop on a remote machine, an
Android phone or tablet on instabox, and any other screen source a
provider might offer. None of the three is usable today: the `device`
session kind is declared in the schema and the web surface names it, but
no origin wired to a stratum surface produces a frame source stratum can
watch, and no driver reaches the screen through any surface. The one
substantial piece of substrate that exists - the instabox origin's
`desktop` verb - has no caller in the code.

## At a glance

| Surface | Status | What you can do | Proof |
| --- | --- | --- | --- |
| CLI | unsupported | `session open --kind device` parses, then fails with "a device session has no command to run yet" unless `--command` is given; there is no device verb and no way to watch or drive a screen | `cmd/stratum/session.go:127`, `cmd/stratum/session.go:192`, `internal/sessionrun/sessionrun.go:44` |
| MCP | unsupported | The server offers seven machine tools and no session or device tool at all | `internal/mcp/tools.go:74` |
| Web | unsupported | The device kind is listed and then forced unavailable; `POST /api/sessions` answers 501 "A device screen is not built yet" | `internal/webui/assets/app.js:1576`, `internal/webui/webui.go:546`, `internal/webui/state.go:1083` |

## What each device form would need

A working device session needs two things that do not have to come from
the same place: a frame source that produces a picture of the screen,
and a driver that accepts clicks and keys. The browser session kind
works because `agent-device --platform web` on the machine does both.
For device use, neither half is wired to a surface for any of the three
forms.

| Form | Frame source exists? | Driver exists? | Status | Proof |
| --- | --- | --- | --- | --- |
| Linux desktop on a remote machine | Partial: the instabox origin's `desktop` verb reports screen state and mints a signed viewing link through the provider API (`stream` takes a TTL and a view flag), but no stratum code calls the verb | Partial: the same verb's interactive link (`viewOnly` false) and `takeover`/`handback` are the provider-side control path, again with no caller | Planned | `config/origins/instabox/origin.toml:48`, `config/origins/instabox/verbs/desktop.sh:105`, `internal/apply/originverb.go:44` |
| Android phone or tablet on instabox | No: nothing in stratum produces a picture of an Android screen; the instabox "android" template exists only as a free-plan machine option and no machine declares it | Partial: the `agent-device` component drives a real Android device over adb, but it is installed only on `laptop` (the local origin), requires adb already on PATH, and no surface invokes it for device use | Planned | `config/components/agent-device/component.toml:81`, `config/config.toml:246`, `config/config.toml:209` |
| Any other screen a provider offers | No mechanism: the sandscale origin notes a `builtin:desktop` template but declares no verb for it | No mechanism | Unsupported | `config/origins/sandscale/origin.toml:68`, `config/schema/origin.schema.json:31` |

## CLI

### What it does

The `session` command group accepts `--kind device` because the kind is
in the session schema's enum, and `session open` will create a session
record for it if the operator supplies `--command` explicitly. That is
the whole of it: the record is a name, a host, a command and a TTL, and
nothing about a device screen is special-cased.

### What it does not do

There is no device verb, no screen watch, no click or key injection, and
no default command for the kind. `sessionrun.DefaultCommand` covers
terminal, browser and agent only; for device it returns no command, so
`session open --kind device` without `--command` fails with "a device
session has no command to run yet". Even a device session opened with an
explicit `--command` would just run that command on the host - it would
not produce a watchable screen or accept pointer input through stratum.

### Commands

| Command | Device use |
| --- | --- |
| `stratum session open --kind device --command ...` | Creates a session record only; no screen, no driver |
| `stratum session open --kind device` (no `--command`) | Fails: no default command for the kind |
| `stratum exec <host> -- agent-device ...` | Can run agent-device by hand on a host that has it, outside the session model |

## MCP

The MCP server exposes seven tools - `list_machines`, `exec_command`,
`read_file`, `write_file`, `port_url`, `start_machine`, `stop_machine` -
and nothing session-shaped (`internal/mcp/tools.go:74`). There is no
device tool, no screen tool, and no session tool, so remote device use
is unsupported on this surface. `exec_command` could in principle run
`agent-device` on a host that carries the component, the same way it
could run any CLI, but that is a raw command channel, not the
watch-and-drive capability this chapter is about.

## Web UI

### Where it shows up

The session-kind picker lists four kinds including "Device"
(`internal/webui/assets/app.js:91,95`), and the state payload computes a
describe line for it: "A live picture of a phone or tablet that you can
click and type into." (`internal/webui/state.go:1084`).

### What the operator actually sees

The device kind is forced unavailable in the page regardless of what the
server reports - `kindsOf` pins `available: false` with the note "No
origin in this fleet offers a device screen to watch and type into yet."
(`internal/webui/assets/app.js:1573-1591`, `internal/webui/state.go:1083-1086`).
If a session of kind device were posted anyway, `POST /api/sessions`
answers 501 with "A device screen is not built yet, so a device session
cannot be opened." (`internal/webui/webui.go:546-548`). The picture
endpoint only serves the browser kind - `picture` refuses every other
kind with "a %s session has no screen to watch" and screenshots through
`agent-device --platform web` (`internal/webui/sessions.go:254-262`).

### What is missing

Everything past the label: no frame source to display, no input path for
a device session, and no origin verb call anywhere in the web package.
The instabox `desktop` verb that once fed a dedicated desktop viewer
(`internal/webui/desktop.go`, added in efabff7) was deleted in bb4fd9d
when the surface moved to the one session model, and nothing replaced it.

## Gaps

| Gap | Status | Why it is open | Where it gets decided |
| --- | --- | --- | --- |
| No caller for the instabox `desktop` verb | planned | `OriginVerb`/`OriginHasVerb` exist in `internal/apply/originverb.go:22,44` with zero callers in HEAD; the verb's status/ensure/takeover/handback/stream/revoke actions are unreachable from every surface | The web-ui plan's "Decided, not built" section points remote device use at TailRemote as a component or origin verb (`docs/plan/web-ui.md:309-317`); the cli-mcp plan names Android screen/tap/swipe/type as the target (`docs/plan/cli-mcp.md:21`) |
| No frame source for an Android screen | planned | `agent-device` drives Android over adb but produces no picture stratum can show; it is installed only on the local `laptop` machine, not on any instabox machine (`config/config.toml:246` vs `:144`) | Same plans; ADR-021 leaves the device kind BLOCKED until a substrate exists (`docs/adr/ADR-021-web-surface-and-operator-sessions.md:376`) |
| No default command or driver path for `session.KindDevice` | planned | The kind is declared (`internal/session/session.go:49`, `config/schema/session.schema.json:44`) but `sessionrun.DefaultCommand` has no device case (`internal/sessionrun/sessionrun.go:44-54`) | ADR-020 declares the kind ahead of any origin that backs it (`docs/adr/ADR-020-one-session-model-for-cli-mcp-and-web.md:121`) |
| MCP has no session or device surface | unsupported | The tool list is seven machine-level tools; adding device use means new tools, not wiring (`internal/mcp/tools.go:74`) | `docs/plan/cli-mcp.md` scopes MCP parity for remote device use as planned work |
| Other providers' screens have no mechanism | unsupported | The origin schema admits a `desktop` verb (`config/schema/origin.schema.json:31`) and sandscale notes a `builtin:desktop` template (`config/origins/sandscale/origin.toml:68`), but no origin other than instabox implements the verb and none is called | Per-provider verb implementation; nothing scheduled |
