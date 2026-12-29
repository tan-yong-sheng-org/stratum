# CLI and MCP live verification: the browser, bash and the sequences

The browser leg, the ephemeral bash leg, the per-origin sequence, the MCP
sequence and the listing. The evidence table, the fresh reruns, the cloud
agent and the device legs are in [cli-mcp.md](cli-mcp.md) and
[cli-mcp-cloud-agent-and-device.md](cli-mcp-cloud-agent-and-device.md); the
cleanup, the defects and the owner asks are in
[cli-mcp-closeout.md](cli-mcp-closeout.md).

## Browser

`PASS`, live.

The blocker recorded earlier was not a missing capability. The plugin was
installed at the version agent-device 0.22.8 wants, and the backend behind
it was already set up:

```
$ agent-device plugins list
@agent-device/web@0.22.8 (web)

$ agent-device web doctor --json
{"success": true, "data": {"status": {"version": "0.39.0",
  "binaryPath": "~/.agent-device/tools/agent-browser/0.39.0/package/node_modules/.bin/agent-browser",
  "browserMode": "managed", "nodeMajor": 24, "nodeSupported": true, ...}}}
```

`agent-device web doctor` also printed the backend's own checks: the Chrome
for Testing build 159.0.8154.112 the backend drives, node 24, ffmpeg for
recording, and no active daemons. What was stale was the daemon itself: it
had been running for a day and a half and had registered `"plugins": []`
before the web plugin was installed, so it refused every web command with
`INVALID_ARGS` and the reason `daemon-plugin-set-stale`. Its own hint says
to finish the sessions and restart the daemon. No session was open, so:

```
$ agent-device daemon status
Daemon running (pid 930235, 0.22.8, socket) for ~/.agent-device.
No providers registered.

$ agent-device daemon stop
Daemon stopped (graceful).
```

After that the web platform worked, and every command below ran through
stratum on the local origin machine `verify-local`. The local origin runs
on this host, so the browser was the one on this host; the remote machine's
plugin install was refused by the classifier, so the leg ran where the
browser was rather than where the remote was. The fixture is a local HTML
file with one text field, one button and one output line.

The screen:

```
$ stratum exec --host verify-local -- agent-device --platform web screenshot --json
{"success": true, "data": {"path": "/tmp/agent-device-screenshot-ovh0NT/screenshot.png",
  "width": 1280, "height": 577}}
```

The PNG is the rendered page: 1280 by 577 pixels of the real page, not a
blank frame.

The typing, then the click, then the proof that the click did something:

```
$ stratum exec --host verify-local -- agent-device --platform web fill 'label="message"' "hello" --settle --json
{"success": true, "data": {"x": 101, "y": 124, "text": "hello",
  "message": "Filled 5 chars", "targetKind": "selector",
  "selector": "label=\"message\"", ...}}

$ stratum exec --host verify-local -- agent-device --platform web click 'label="message"' --json
{"success": true, "data": {"x": 101, "y": 124,
  "message": "Tapped label=\"message\" (101, 124)", ...}}

$ stratum exec --host verify-local -- agent-device --platform web type " world" --json
{"success": true, "data": {"text": " world", "delayMs": 0, "message": "Typed 6 chars"}}

$ stratum exec --host verify-local -- agent-device --platform web click "Send" --settle --json
{"success": true, "data": {"x": 221, "y": 124,
  "message": "Tapped text=\"Send\" (221, 124)", ...}}

$ stratum exec --host verify-local -- agent-device --platform web wait text "GOT:hello world" 3000 --json
{"success": true, "data": {"waitedMs": 117, "text": "GOT:hello world"}}
```

The last line is the verification, not an assertion: the page reads the
field and writes it out, so the text `GOT:hello world` can only be there
because the typing and the click both landed.

The MCP path drives the same browser. `stratum mcp --host verify-local`
was fed four `exec_command` requests (fill the field, click the button,
wait for the text, take the screen) and answered all four:

```
{"jsonrpc":"2.0","id":3,"result":{"content":[{"type":"text","text":"exit code: 0\nstdout:\n{
  \"success\": true,\n  \"data\": {\n    \"x\": 101,\n    \"y\": 124,\n    \"text\": \"mcp-browser\",\n
    \"message\": \"Filled 11 chars\", ...
{"jsonrpc":"2.0","id":5,"result":{"content":[{"type":"text","text":"exit code: 0\nstdout:\n{
  \"success\": true,\n  \"data\": {\n    \"waitedMs\": 112,\n    \"text\": \"GOT:mcp-browser\" ...
```

The MCP screenshot is the same page with the MCP-written value in the field
and `GOT:mcp-browser` under the button.

Two things worth recording. First, refs from `snapshot -i` carry no bounds
on the web platform in 0.22.8 - `click @e3` fails with `Ref @e3 has no
usable bounds` - so the drive used the selector forms the backend resolves
at runtime (`label="message"`, `text="Send"`). That is an agent-device
quirk, not a stratum one. Second, `agent-browser` was never called
directly: the only agent-device commands run are the ones above, and the
agent-browser in the transcript is the backend agent-device drives and
reports on.

### ### The kit gap this found

The leg only worked because this host's agent-device home already had the
web plugin in it. The kit's `agent-device` component installed the CLI and
nothing else, so a machine the kit built could not run the browser leg at
all. `config/components/agent-device/install.sh` now installs the plugin,
stops a stale daemon, sets the backend up and checks it (ADR-024, commit
`8960875`). Two live runs of the changed script on this host:

```
$ bash config/components/agent-device/install.sh 0.22.8
    [OK] agent-device already installed: 0.22.8
    [OK] a device tool (adb or xcrun) is on PATH
    [OK] the agent-device web plugin is installed: 0.22.8
    [OK] the browser backend is set up
    [OK] the browser backend check passed
exit=0

$ AGENT_DEVICE_HOME=<fresh dir> bash config/components/agent-device/install.sh 0.22.8
    [OK] agent-device already installed: 0.22.8
    [OK] a device tool (adb or xcrun) is on PATH
    [..] installing the agent-device web plugin
@agent-device/web@0.22.8 (web)
    [OK] the browser backend is set up
    [OK] the browser backend check passed
exit=0
```

The second run started with a home that had no plugin in it, so the
install branch ran: the plugin landed at 0.22.8, pinned to the CLI's own
version, and the doctor passed afterwards. The fresh home ended up holding
the plugin, its manifest and the sync record, and nothing else.

What these runs do not cover: a host with no agent-device state at all.
The backend download lands in the default home (`agent-device web doctor`
reports `installDir` under `~/.agent-device/tools/`, not under
`AGENT_DEVICE_HOME`), so the setup step in the second run had nothing to
download. The run that would have exercised a virgin machine was refused by
the auto-mode classifier, which reads the script as installing an
externally sourced npm package. The plugin install is covered; the backend
download on a virgin machine is not.

## Ephemeral bash

`PASS`, live.

The machine is an owned sandbox with a TTL, per
`docs/design/proposals/ephemeral-bash.md`:

```
[machines.goal-test-bash.origin_settings]
template = "builtin:base"
ttl_seconds = "900"
network = "none"
```

The run on the live machine:

```
$ ./stratum exec --host goal-test-bash -- echo bash-leg-ok
bash-leg-ok
```

The teardown is the vendor's own TTL, observed in the account:

```
148b23fd-66be-4aa0-adbb-47a2954e53f2  name=goal-test-bash  status=terminated  end_reason=time_to_live_reached  ttl_seconds=900  started=2026-12-25T08:15:25Z  terminated=2026-12-25T08:30:41Z
12b530fe-5d47-4018-8970-7f66491265b2  name=goal-test-bash  status=terminated  end_reason=time_to_live_reached  ttl_seconds=120  started=2026-12-25T08:09:50Z  terminated=2026-12-25T08:12:13Z
```

Both machines stopped themselves at their TTL, with no delete call at that
moment; the delete came later, during cleanup, and only removed the
terminated record. The TTL the vendor enforced is the TTL stratum asked for:
the origin puts `ttl_seconds` on the vendor's create body, so the vendor
enforces it and stratum only records that it happened.

## The per-origin sequence (sandscale, free tier)

Every verb ran against a live machine, `goal-test-agent`:

```
$ ./stratum exec --host goal-test-agent --json -- echo cli-exec-ok
{"host":"goal-test-agent","stdout":"cli-exec-ok\n","stderr":"","exit_code":0,"timed_out":false,"truncated":false}

$ ./stratum exec --host goal-test-agent --json --timeout 3 -- sleep 30
{"host":"goal-test-agent","stdout":"","stderr":"","exit_code":-1,"timed_out":true,"truncated":false}

$ ./stratum exec --host goal-test-agent --json -- sh -c 'exit 124'
{"host":"goal-test-agent","stdout":"","stderr":"","exit_code":124,"timed_out":false,"truncated":false}
cli exit status=124

$ ./stratum stop --host goal-test-agent --yes
[ok] goal-test-agent: stop on origin work8 (sandscale)
1 machine(s) stop.

$ ./stratum start --host goal-test-agent
[ok] goal-test-agent: start on origin work8 (sandscale)
1 machine(s) start.

$ ./stratum delete --host goal-test-agent --yes
[ok] machine goal-test-agent deleted on origin work8
```

The timeout and the remote exit 124 are told apart: `--timeout 3` gives
`exit_code -1` with `timed_out true`, a command that exits 124 gives
`exit_code 124` with `timed_out false` (and the CLI itself exits 124, so
`--json` is what makes the two cases readable by a script).

File read and write ran through the MCP server, on the same host - the CLI
has no file verb.

## The MCP sequence

One `stratum mcp` session, driven by a real MCP client over stdio
(JSON-RPC 2.0, newline delimited), against the live `goal-test-agent`
machine.

```
initialize: {"capabilities":{"tools":{}},"protocolVersion":"2025-06-18","serverInfo":{"name":"stratum","version":"dev"}}
tools/list: ["list_machines","exec_command","read_file","write_file","port_url","start_machine","stop_machine"]
```

Seven machine tools, and nothing else: `apply`, `delete_machine`, `create`
and config edits are not there. Calling them anyway:

```
--- tools/call delete_machine
"unknown tool"
--- tools/call apply
"unknown tool"
```

The count is seven because that fleet's origin has the `url`, `start` and
`stop` verbs; a fleet of local machines lists four. The third rerun, in
[cli-mcp.md](cli-mcp.md), explains the rule and both numbers.

| Check | Result | Verdict |
|---|---|---|
| exec, exit code and streams | `exit_code 0`, stdout `mcp-exec-ok` | PASS |
| a failing command | `exit_code 3`, stdout `out`, stderr `err`, `isError true` | PASS |
| timeout flag | `timeout_seconds 3` on `sleep 30` -> `exit_code -1`, `timed_out true`, "timed out after 3s" | PASS |
| redaction | `echo <token>` -> stdout `[redacted]`; `printenv` of a token that is not on the machine -> `exit_code 1` | PASS |
| host scoping | `exec_command` on `goal-test-browser` -> `machine "goal-test-browser" is outside this server's scope (allowed: goal-test-agent)` | PASS |
| file write | "wrote 19 bytes to /tmp/gt-mcp-proof.txt on goal-test-agent (mode 0600, not executable)" | PASS |
| file read | the same 19 bytes back | PASS |
| read cap | a 400000 byte file -> `bytes: 400000`, `truncated: true`, content 262144 characters | PASS |
| port url | the vendor preview URL for the machine, but the vendor's domain comes back scrubbed by the redaction set, see defect 1 in [cli-mcp-closeout.md](cli-mcp-closeout.md) | PASS, with the caveat |
| stop and start | `stop_machine` and `start_machine` on the live machine | PASS |
| apply, delete, create, config edit | "unknown tool" | PASS |

## The listing

`stratum graph` lists what each machine is made of, and it shows the three
things the goal asks for without any schema change: the dependencies
between components, the agents as apps, and the packages under the agent
that installs them.

```
$ STRATUM_CONFIG_DIR=<kit config> stratum graph
dev-box  (origin: instabox/work)
   1  app pi                      agent/bare
   3  pkg   pi-packages           package/bare         needs pi; targets pi
   2  cmp agent-browser           install/bare         needs pi; optional codex
   4  cmp t3                      install/bare/daemon  optional pi
   5  cmp tailscale               install/bare/daemon
   6  cmp magpie                  install/bare/daemon  needs tailscale
   7  cmp magpie-agent-routing    configure            needs magpie; optional pi; invalidates t3
   8  cmp magpie-hub-provider     configure            needs magpie
   9  cli t3                      client

3 machine(s), 23 node(s).
```

`app` is an agent, `cmp` is a component, `pkg` is a package and `cli` is a
client. The dependency words are the component's own contract: `needs`,
`optional` and `invalidates`. A package names the agent it belongs to
(`targets pi`) and the agent it needs (`needs pi`), so the package hangs
under its agent instead of floating beside it.

```
$ go test ./internal/status/ -run TestListingShowsDependenciesAppsAndPackages -v
--- PASS: TestListingShowsDependenciesAppsAndPackages (0.00s)
    --- PASS: .../an_agent_is_an_app (0.00s)
    --- PASS: .../the_other_agent_is_an_app_too (0.00s)
    --- PASS: .../a_plain_install_is_not_an_app (0.00s)
    --- PASS: .../a_package_belongs_to_the_agent_that_installs_it (0.00s)
ok  	github.com/tan-yong-sheng/stratum/internal/status	0.044s
```

No schema file changed for this: the listing reads the component and
agent contracts that already exist (`internal/config/agentcontract.go`),
so `config/schema/*.json` is untouched.

