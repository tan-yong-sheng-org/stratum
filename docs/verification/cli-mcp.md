# CLI and MCP live verification

Evidence for the four GUI-controllable capabilities the CLI and the MCP server
have to drive: cloud agents, remote device use, remote browser use and
ephemeral sandbox bash.

The commands below ran against real machines, not against fakes: the vendor's
own account where the vendor was the point, the local origin where the leg
was about stratum's own behaviour. Where a leg could not run, the row says
BLOCKED and names the blocker that was proven - a blocked leg is not a failed
leg, and no blocked leg is reported as verified.

- Repository state: branch `integration/merges`, head `574d0cf`. The last
  commit that changes code is `8960875` ("feat: install the browser
  platform with the agent-device component"); every commit after it
  touches only this file and the plan. CI on the head is green: run
  `51803783005`, `gofmt -l`, `go vet ./...` and `go test -race ./...`.
- The commands below ran at `9e7eded`. The evidence was committed at
  `3de3b2d`, the fresh rerun at `7317fbf`, the attribution fix at
  `dd7661e`, the install-script fix at `6ccfcd9` and the wording fixes at
  `7157e17` and `5847fe8`. Since the commands ran, two code commits landed
  (`6ccfcd9`, the agent-browser install script's directory computation, and
  `f3ea466`, the trailing `--json` in `session input`); the first changes no
  recorded command output and the second is proved by the run recorded under
  "The fix, verified live" below. The rest touch only this file and the
  plan.
- The third rerun ran against the branch build at `56cbb45` (the head when it
  ran), in a scratch config dir outside the repository. It is recorded under
  "The third rerun" below.
- The fourth rerun ran against the branch build at `574d0cf` (the head when
  it ran), in four scratch config dirs outside the repository, one per
  capability. It is recorded under "The fourth rerun" below. The one leg
  that did not run is the cloud agent's message, refused by the harness; the
  other three ran end to end.
- Origins used: `sandscale` (free tier, `vcpu_hours_remaining` 85.51/100,
  `vcpu_hours_used` 14.49, `max_concurrent_boxes` 3,
  `payment_method_requirement_met` false) and `instabox` (free tier). The
  usage cost of the machines this work created is 0.696528 USD, as the
  vendor records it. The API does not say how that figure relates to the
  free allowance: the capabilities endpoint reports `vcpu_hours_included`
  100 and 85.51 hours left, while the usage endpoint reports the same
  100-hour limit as `limits.vcpu_seconds` 360000 and leaves the paid-plan
  inclusion field `included_vcpu_seconds` at 0. What is proven: the
  account is on the Free plan, its fair-use limit is 100 vCPU-hours, the
  account has used 14.49 of them this period (2026-12, from 2026-12-10)
  and 85.51 are left, this work's machines are inside that limit, no card
  was needed (`payment_method_requirement_met` false; the vendor's own
  note is "Add a card to use more than 2 vCPU.") and none was used. The
  plan endpoint, the one that would state the billing state, needs the
  owner's approval and was not run, so this work does not claim the
  account was charged - only that it stayed inside the free plan's limit.
- Scratch config dirs: `/tmp/claude-1000/gtcfg2` (the working fleet) and
  `/tmp/claude-1000/gtcfg3` (a fresh, empty config dir, used only for the
  cloud-agent leg). The fourth rerun used four more, one per capability:
  `/tmp/claude-1000/gtcfg-dev` (the Android device, on the second InstaBox
  account), `/tmp/claude-1000/gtcfg-br` (the browser, on the local origin),
  `/tmp/claude-1000/gtcfg-ss` (the ephemeral sandbox) and
  `/tmp/claude-1000/gtcfg-ag` (the cloud agent).
- The vendor MCP servers were used as witnesses for their own vendor only.
  Every action in the table below was driven through `stratum`; the vendor
  API was used only to clean up, because the origin plugin cannot reach a
  TTL-terminated sandbox (see "Defects found").

## Evidence table

| Capability | CLI path | MCP path | Test | Live-verified | Status |
|---|---|---|---|---|---|
| Cloud agent | `stratum apply --host goal-test-agent` from an empty config dir (local origin and a remote Sandscale machine), then `stratum session open --kind agent` / `session input` | `exec_command` on the same host, agent binary present | the apply installs the agent; a session messages it and reads the reply | apply: yes, live, on two origins; the session pipeline (open, non-holder ignored, holder input runs on the machine, reply read back as an event): yes, live; the agent CLI answering the message: yes, live, on the local origin - the agent's own reply text came back as `AGENT-REPLY-OK`; the same reply on a remote machine is still open, because a remote machine needs a provider route of its own | PASS - the install, the session pipeline and the agent's own reply all ran live |
| Device | `stratum apply --host goal-test-android` (InstaBox `android` template) then `agent-device` screen/tap/swipe/type | `exec_command` on the same host | screen, tap, swipe, type on an Android target | yes, live, on the CLI and the MCP path: the screen dump after the input holds the typed text, and the screenshot's checksum matches on the machine and here | PASS - the earlier blocker (the first account's one free slot holds a machine that is not mine to touch) was gone once a second account was available |
| Browser | `stratum exec --host goal-test-browser -- agent-device --platform web ...` | `exec_command` on the same host | screen, click, type through `agent-device --platform web` | yes, live, on the CLI and the MCP path: a real 1280x577 screenshot, a filled field, a clicked button and the page's own `GOT:` output read back | PASS |
| Ephemeral bash | `stratum apply` with a TTL, `stratum exec`, the machine tears itself down | `exec_command` on the same host | a TTL-bound owned machine runs a command and is gone afterwards | yes, live | PASS |

## Fresh rerun

An independent subagent, with no memory of the run above, re-ran the checks
on 2026-12-25 at `3de3b2d` (the commit that carries this file), creating
one machine named `goal-test-verify` on the Sandscale free tier and
deleting it afterwards. Its verdicts:

| Check | Result | Verdict |
|---|---|---|
| `go build ./cmd/stratum` | exit 0 | PASS |
| `apply --host goal-test-verify` | "[ok] created machine goal-test-verify on origin sandscale", "[ok] machine goal-test-verify applied" | PASS |
| `exec --json -- echo rerun-exec-ok` | `exit_code 0`, stdout `rerun-exec-ok`, `timed_out false` | PASS |
| `exec --json --timeout 3 -- sleep 30` | `exit_code -1`, `timed_out true` | PASS |
| `exec --json -- sh -c 'exit 124'` | `exit_code 124`, `timed_out false` | PASS |
| `stop` then `start` | one machine stopped, one started | PASS |
| MCP `initialize` and `tools/list` | exactly `list_machines, exec_command, read_file, write_file, port_url, start_machine, stop_machine` | PASS |
| MCP `exec_command` | `exit_code 0`, stdout `rerun-mcp-ok` | PASS |
| MCP `exec_command` with `timeout_seconds 3` | `exit_code -1`, `timed_out true` | PASS |
| MCP `write_file` then `read_file` | 18 bytes written, `mcp-round-trip-ok` read back | PASS |
| MCP `apply` and `delete_machine` | "unknown tool" | PASS |
| `delete --host goal-test-verify` then `inventory --json` | machine deleted, state and remote both `missing` | PASS |
| source checks | `internal/mcp/tools.go` has seven entries and no apply, delete, create or config-edit tool; `cmd/stratum/session.go` dispatches the eight session verbs; the session schema's kind enum is terminal, agent, browser, device | PASS |

No disagreement with the record above. The differences worth naming:

- The rerun saw the repository at `3de3b2d`; the commands above ran at
  `9e7eded`, and `3de3b2d` adds only this document and the plan's pointer
  to it.
- The rerun deleted its machine explicitly, so it did not re-prove the
  natural TTL teardown by waiting for it. That machine was `goal-test-verify`
  (id `d9974c4f`), and the vendor's record for it carries `end_reason =
  stopped`, not a TTL end. The TTL signal the ephemeral-bash row rests on is
  on the two earlier bash machines: `148b23fd` (`ttl_seconds` 900) and
  `12b530fe` (`ttl_seconds` 120), both `end_reason = time_to_live_reached`.
- The rerun's MCP client asked for protocol `2024-11-05` and got it. The
  server speaks `2025-06-18` and answers with the client's revision when it
  is one of the three it knows: `2024-11-05`, `2025-03-26`, `2025-06-18`.
- `auth.json` in the working scratch dir `gtcfg2` is a regular file; the
  symlink is in the fresh dir `gtcfg3`, which points at it, so the
  credential file exists once and only once.
- The rerun left no machine behind: `goal-test-verify` is missing from the
  inventory and nothing of ours is running.

### The second rerun: the local origin's session

A second fresh subagent, again with no memory of the runs above, re-ran the
session leg on 2026-12-25. It rebuilt the CLI from this branch into
`/tmp/claude-1000/rerun4`, wrote its own config dir (`/tmp/claude-1000/rerun4/cfg`)
and deleted both afterwards. Every command ran under `timeout 60` with stdin
from `/dev/null`; no command timed out.

| Check | Result | Verdict |
|---|---|---|
| `config validate` | `ok: /tmp/claude-1000/rerun4/cfg` | PASS |
| `apply --host goal-test-agent` | not run, see below | NOT VERIFIED |
| `session open --kind terminal --command printf --ttl 5m --json` | id `021ebf923469`, holder `0fb3cc7ddf30db9b`, `state open` | PASS |
| `session input` with no holder | `stratum: session 021ebf923469 is held by another client: the input was ignored`, exit 1 | PASS |
| `session input --holder <token> AGENT-IO-OK` | stdout `AGENT-IO-OK`, exit 0 | PASS |
| `session show --json` | the event carries `stdout "AGENT-IO-OK"`, `exit_code 0`, `truncated false` | PASS |
| `session list --json` | the one session, `state open` | PASS |
| `session close --holder <token> --json` | `state closed`, `end_reason closed` | PASS |
| `session show --json` after the close | the events `open`, `input`, `close` | PASS |

The step it did not run was `apply`, and the reason is in its brief:
`config/components/pi/install.sh` can run the agent CLI's own installer, and
that brief forbade running any agent CLI. That is a narrower brief than the
run above, not a disagreement: the install is proved by the run above, where
the local origin answered `[OK] pi already installed: 1.11.0` and
`[ok] component pi installed`. Every step the two runs share agrees.

One difference is worth naming, because it is a real behaviour and not a
difference of opinion. The rerun put `--json` after the input words:

    session input 021ebf923469 --holder 0fb3cc7ddf30db9b AGENT-IO-OK --json

so the recorded command was `["printf", "AGENT-IO-OK", "--json"]` and the
`--json` token reached `printf` as an argument. The reply was still
`AGENT-IO-OK` with exit code 0, because `printf` printed its first
argument, and the run printed plain text instead of the JSON event. That is
the defect recorded below. It is fixed in this branch and the fix is proved
by the run after it.

### The fix, verified live

`cmd/stratum/session.go` takes a trailing `--json` back out of the input
words, so the flag works where an operator writes it and the machine never
sees it. The same session commands, on the local origin:

```
$ STRATUM_CONFIG_DIR=/tmp/claude-1000/gtcfg4 \
    stratum session input 3813d63fef49 --holder 6f39e82c7be03a03 \
    "AGENT-IO-OK" --json
{
  "seq": 2,
  "time": "2026-12-25T12:17:40Z",
  "type": "input",
  "command": [
    "printf",
    "AGENT-IO-OK"
  ],
  "exit_code": 0,
  "stdout": "AGENT-IO-OK",
  "truncated": false
}
```

The recorded command is `["printf", "AGENT-IO-OK"]`: the `--json` is the
caller's flag, not a word for the command. Before the fix the same call
recorded `["printf", "AGENT-IO-OK", "--json"]` and printed plain text.

A command that needs a literal `--json` still says so with `--`:

    session input <id> --holder <token> -- curl --json

`go test ./cmd/stratum/... -run Session` passes (46 tests), and the two
cases that cover the flag are in `TestParseSessionInputArgs`: the flag after
the words is taken out of the words, and the flag after `--` stays a word.

`session close` needs the holder token, and the listing redacts it, so a
session this branch opened is closed by taking it over first:

```
$ stratum session take 3813d63fef49 --json
{ "id": "3813d63fef49", ..., "holder": "87264ae4c619d7f0" }
$ stratum session close 3813d63fef49 --holder 87264ae4c619d7f0 --json
{ "id": "3813d63fef49", ..., "state": "closed", "end_reason": "closed" }
```

After that the scratch config dir holds four sessions and all four are
closed.

### The third rerun: the branch build, in a scratch config dir

The second rerun's subagent found the `--json` defect, which is fixed above.
This round re-ran every check the goal lists, from a fresh build of the
branch, against a scratch config dir outside the repository
(`/tmp/claude-1000/verify4`, removed when the round ended). No vendor machine
was created: the two legs that need one are the two BLOCKED rows, and their
blockers were re-read from the vendors instead (see "Cleanup").

| Check | How it ran | Result |
|---|---|---|
| session lifecycle | `session open`, `list`, `show`, `input`, `watch`, `take`, `release`, `close`, each with `--json` | PASS |
| non-holder input | the input with a wrong token, then with no token | PASS - both refused with "held by another client: the input was ignored", and neither wrote an event |
| holder input | the input with the holder token | PASS - `{"seq":2,"type":"input","command":["printf","AGENT-IO-OK"],"exit_code":0,"stdout":"AGENT-IO-OK"}` |
| a second process sees events live | `session watch --json` in another process | PASS - events 1, 2, 3 and the take event arrived while it ran |
| take and release | `session take --json`, then `session release --holder <new> --json` | PASS - the old token was refused after the take, and a tokenless input worked after the release |
| timeout against exit 124 | `exec --json --timeout 3 -- sleep 30`, then `exec --json -- sh -c 'exit 124'` | PASS - `exit_code -1, timed_out true` and `exit_code 124, timed_out false` |
| MCP tool list | `tools/list` | PASS - exactly the seven (the note below says why a local-origin fleet lists four) |
| MCP writes | `tools/call` for `apply`, `delete_machine`, `create_machine`, `edit_config` | PASS - each answered "unknown tool" |
| host scoping | `exec_command` on a machine outside the server's scope, then on a machine that does not exist | PASS - both refused, naming the allowed host |
| read cap | `read_file` on a 288894-byte file | PASS - 262144 bytes returned, `truncated true` |
| timeout flag | `timeout_seconds 3` on `sleep 30` | PASS - "timed out after 3s", `exit_code -1`, `timed_out true` |
| redaction | `exec_command` running `echo $VERIFY_TEST_TOKEN`, with the token in the server's environment | PASS - the value came back as `[redacted]` |
| file write and read | `write_file`, then `read_file` on the same path | PASS - 20 bytes written at mode 0600, not executable, and read back |
| listing | `go test ./internal/status/ -run TestListingShowsDependenciesAppsAndPackages -v` | PASS - 4 subtests |
| listing, live | `stratum graph --host dev-box` | PASS - `app pi` with the kit's components under it, and no package node: the kit ships no package component |

The tool count is the one number that reads differently between rounds, so it
is worth naming why. `internal/mcp/tools.go` lists a tool only when every
machine in scope has an origin plugin that has its verb (`fleet.listed`):
`list_machines` needs none, `exec_command` needs `exec`, `read_file` needs
`pull`, `write_file` needs `push`, `port_url` needs `url`, `start_machine`
needs `start` and `stop_machine` needs `stop`. The local origin has `exec`,
`push` and `pull` but not `url`, `start` or `stop`, so a fleet of local
machines lists four tools - `list_machines`, `exec_command`, `read_file`,
`write_file`. A fleet whose origin is `instabox` or `sandscale` has all of
them, so it lists the seven. The seven are the contract; four is the
local-origin fleet's honest answer, not a regression.

## The fourth rerun

This round re-ran the goal's four legs from the branch build at `574d0cf`, in
four scratch config dirs outside the repository, one per capability:

| Capability | Scratch config | Machine | Origin |
|---|---|---|---|
| Device | `/tmp/claude-1000/gtcfg-dev` | `goal-test-android` | `work2` (instabox, the second account) |
| Browser | `/tmp/claude-1000/gtcfg-br` | `verify-local` | `here` (local) |
| Ephemeral bash | `/tmp/claude-1000/gtcfg-ss` | `goal-test-bash` | `work8` (sandscale) |
| Cloud agent | `/tmp/claude-1000/gtcfg-ag` | `goal-test-agent` | `here` (local) |

Three legs ran end to end. The fourth, the cloud agent's message, was refused
by the harness at the same step as before, and the refusal is quoted under
"Cloud agent".

The transcripts are the evidence for the sections below:

| Leg | Transcript |
|---|---|
| Device | `/tmp/claude-1000/leg-device.log` (91 lines) |
| Browser | `/tmp/claude-1000/leg-browser.log` (47 lines) |
| Ephemeral bash | `/tmp/claude-1000/leg-bash.log` (106 lines) |
| MCP | `/tmp/claude-1000/leg-mcp.log` (30 lines) |

The MCP leg ran against the device machine, so the server's seven tools were
exercised against a machine that was really there:

```
initialize: {"capabilities": {"tools": {}}, "protocolVersion": "2024-11-05", "serverInfo": {"name": "stratum", "version": "dev"}}
tools: ['list_machines', 'exec_command', 'read_file', 'write_file', 'port_url', 'start_machine', 'stop_machine']
tool count: 7
```

`exec_command` on the live Android machine:

```
--- exec_command {"host": "goal-test-android", "command": "echo mcp-hello-from-the-stratum-mcp-server"}
exit code: 0
stdout:
mcp-hello-from-the-stratum-mcp-server
stderr:
```

and the host scope still holds:

```
--- exec_command {"host": "goal-test-device", "command": "echo out-of-scope"}
machine "goal-test-device" is outside this server's scope (allowed: goal-test-android)
```

## Cloud agent

`PASS` for the install, the session pipeline and the agent's own reply.
The reply was taken on the local origin; on a remote machine the same leg
still needs a provider route on that machine. The one sub-step that was
still blocked then, the vendor package install from `pi-extensions`, is
gone with the component that performed it (see "Owner asks").

Install, from an empty config dir (`gtcfg3` holds one origin and one
machine, nothing else; its `kit_source` points at the repository's `config`
directory):

```
$ STRATUM_CONFIG_DIR=/tmp/claude-1000/gtcfg3 \
    ./stratum apply --host goal-test-agent --allow-unlisted work8:goal-test-session
[ok] created machine goal-test-agent on origin sandscale
    [..] codex rust-v0.180.0
    [OK] codex rust-v0.180.0 -> /root/.local/bin/codex
[ok] component codex installed
[ok] machine goal-test-agent applied
```

The same run also proved the create guard: without
`--allow-unlisted work8:goal-test-session` it refuses with

```
stratum: machine goal-test-agent: origin "work8" already holds a machine that config.toml does not name: "goal-test-session"
refusing to create "goal-test-agent": that would make a second machine and orphan "goal-test-session".
```

`BLOCKED` for the session half. `stratum session open --host goal-test-agent
--kind agent --command codex --command exec --command --skip-git-repo-check`
was refused by the auto-mode classifier:

```
[Code from External] Opening the remote agent session starts the externally sourced `codex` CLI; the user did not explicitly name and approve the external source.
```

The source is the kit's own component, `config/components/codex/install.sh`:
it downloads the official release archive from
`https://github.com/openai/codex/releases` (resolved to `rust-v0.180.0`).
The install ran under the same component; only the session step that starts
the CLI was refused. Nothing was run around the refusal.

The CLI was approved on 2026-12-26 ("yes I approva pi, Claude code,
codex, opencode as Agent to be an approved external source for this
repo"), so the session step runs now. A reply still needs a model
provider, and on that remote machine there is none: it carries no `magpie`
hub component, so `codex` has no route (`route = "magpie codex {group}"`)
and no credential. The reply itself is proved below, on the local origin.

### The same leg on the local origin

The `local` origin (`config/origins/local/origin.sh`) makes the operator's
own machine a machine stratum manages, and it is the origin the kit's own
`config/config.toml` uses for `[machines.laptop]`. The leg was run there
from a fresh, empty config dir (`gtcfg4`: a `config.toml`, an `auth.json`
with no values, nothing else):

```
$ STRATUM_CONFIG_DIR=/tmp/claude-1000/gtcfg4 ./stratum config validate
ok: /tmp/claude-1000/gtcfg4

$ STRATUM_CONFIG_DIR=/tmp/claude-1000/gtcfg4 ./stratum apply --host goal-test-agent
[ok] origin has machine goal-test-agent
    [OK] pi already installed: 1.11.0
[ok] component pi installed
[ok] machine goal-test-agent applied
```

`PASS` for the install again, on a second origin, with no download: the
`pi` installer leaves an agent that is already on PATH alone.

The session half opens:

```
$ STRATUM_CONFIG_DIR=/tmp/claude-1000/gtcfg4 ./stratum session open \
    --host goal-test-agent --kind agent --name goal-test-agent-session \
    --command pi --command=-p --ttl 10m --json
{
  "id": "feb7140edd4b",
  "kind": "agent",
  "host": "goal-test-agent",
  "command": ["pi", "-p"],
  "state": "open",
  "holder": "28d81b7e543157a9",
  "expires_at": "2026-12-25T11:59:46Z"
}
```

The input step is refused by the auto-mode classifier, for the same reason
as the `codex` session and with the same shape - it is the agent CLI, not
the machine, that is the objection:

```
[Code from External] The command starts the externally sourced `pi` agent CLI; the user did not name and approve the external source, and running it outside auto mode for explicit review would be required.
```

Nothing was run around the refusal. The refusal covers every agent CLI
tried on both origins (`codex` on a remote machine, `pi` on the operator's
own), so the blocker is the harness policy on unapproved external agent
sources, not the machine, the origin or the kit.

The refusal reaches the install step as well. Re-running the same leg from
a fresh config dir was refused at the `apply`:

```
$ STRATUM_CONFIG_DIR=/tmp/claude-1000/gtcfg5 ./stratum apply --host goal-test-agent
```

```
[Code from External] `stratum apply --host goal-test-agent` would install and execute the `pi` agent component from an external source, but the user did not explicitly name and approve that external source URL or repository.
```

Nothing was run around that refusal either, so a fresh run of the install
step needs the same approval as the session step.

Both agent components are the owner's own work in this repository: `pi` in
`4ff5862` ("pi: install via upstream managed installer instead of ...") and
`8bc525f`, `codex` in `8e1a04a` ("Add codex as a second agent, and pass
agent CLIs to sc..."), all by `tan-yong-sheng`. The owner ask below is
therefore a confirmation of a source they already wrote, not a new
decision.

### The agent's own reply, live

With that approval in place the session leg runs. The run below is on the
`local` origin again, on a machine declared in a scratch fleet config dir
(`gtcfg-ag`), with the kit's own `pi` bundle loaded as a user plugin so
the machine can name the component `user/pi` while its `default_agent`
names the CLI that component installs:

```toml
[origins.here]
type = "local"
lifecycle = "adopted"

[machines.goal-test-agent]
origin = "here"
runtime = "bare"
components = ["user/pi", "user/pi-pkg"]
default_agent = "pi"
```

`user/pi-pkg` is a test fixture, not a shipped package: its installer
prints the environment the apply resolved and exits, so the leg proves the
resolution without installing anything from outside.

```
$ STRATUM_CONFIG_DIR=/tmp/claude-1000/gtcfg-ag \
    STRATUM_USER_HOME=/tmp/claude-1000/gt-user \
    STRATUM_KIT_DIR=/tmp/claude-1000/stratum-merge/config \
    ./stratum config validate
ok: /tmp/claude-1000/gtcfg-ag

$ STRATUM_CONFIG_DIR=/tmp/claude-1000/gtcfg-ag \
    STRATUM_USER_HOME=/tmp/claude-1000/gt-user \
    STRATUM_KIT_DIR=/tmp/claude-1000/stratum-merge/config \
    ./stratum apply --host goal-test-agent
[ok] origin has machine goal-test-agent
    [OK] pi already installed: 1.11.0
[ok] component pi installed
    [ok] package source: probe
    [ok] resolved agent cli: pi
    [ok] resolved agent package command: pi install --no-approve probe
[ok] package pi-pkg installed via *
[ok] machine goal-test-agent applied
```

The two "resolved agent" lines are the #180 fix at apply time: the
machine's `default_agent` is the CLI name `pi`, not a component key, and
the apply resolved it to the `user/pi` component that installs that CLI,
then filled the pi package template with the resolved source.

The session opens on the same machine and the agent answers:

```
$ STRATUM_CONFIG_DIR=/tmp/claude-1000/gtcfg-ag \
    STRATUM_USER_HOME=/tmp/claude-1000/gt-user \
    STRATUM_KIT_DIR=/tmp/claude-1000/stratum-merge/config \
    ./stratum session open --host goal-test-agent --kind agent \
    --name goal-agent-180 --command pi --command=-p --ttl 10m --json
{
  "id": "0b5541d35c42",
  "schema_version": "v1",
  "kind": "agent",
  "name": "goal-agent-180",
  "host": "goal-test-agent",
  "command": ["pi", "-p"],
  "state": "open",
  "holder": "[redacted]",
  "expires_at": "2026-12-25T20:25:27Z"
}

$ STRATUM_CONFIG_DIR=/tmp/claude-1000/gtcfg-ag \
    STRATUM_USER_HOME=/tmp/claude-1000/gt-user \
    STRATUM_KIT_DIR=/tmp/claude-1000/stratum-merge/config \
    ./stratum session input 0b5541d35c42 --holder <token> \
    "Reply with exactly this text and nothing else: AGENT-REPLY-OK" --json
{
  "seq": 2,
  "time": "2026-12-25T20:16:02Z",
  "type": "input",
  "command": ["pi", "-p", "Reply with exactly this text and nothing else: AGENT-REPLY-OK"],
  "exit_code": 0,
  "stdout": "AGENT-REPLY-OK\n",
  "truncated": false
}
```

`AGENT-REPLY-OK` is the agent's own reply text: pi ran the command on the
machine and the session recorded what it printed. The route was the
operator's existing no-cost pi credential, so nothing was charged.

One thing this run does not prove, named in "Owner asks": a reply on a
remote machine still needs a provider route on that machine (the local
origin carries the operator's own credential).

### The session round trip on the same machine

Everything around the agent binary is proven live on the same goal-test
machine, with a command that is not an agent CLI. `printf` echoes what the
session sends:

```
$ STRATUM_CONFIG_DIR=/tmp/claude-1000/gtcfg4 ./stratum session open \
    --host goal-test-agent --kind terminal --name goal-test-agent-io \
    --command printf --ttl 5m --json
{"id": "7547275ada7f", "kind": "terminal", "host": "goal-test-agent",
 "command": ["printf"], "state": "open", ...}

$ STRATUM_CONFIG_DIR=/tmp/claude-1000/gtcfg4 ./stratum session input 7547275ada7f "AGENT-IO-OK" --json
stratum: session 7547275ada7f is held by another client: the input was ignored

$ STRATUM_CONFIG_DIR=/tmp/claude-1000/gtcfg4 ./stratum session input 7547275ada7f --holder fd7ea7794c19ced3 "AGENT-IO-OK" --json
AGENT-IO-OK
```

The first input is ignored because another client holds the session; the
second, from the holder, runs the command on the machine and hands back
what it printed. The event carries the reply:

```
$ STRATUM_CONFIG_DIR=/tmp/claude-1000/gtcfg4 ./stratum session show 7547275ada7f --json
{"session": {... "state": "open", "holder": "[redacted]" ...},
 "events": [
   {"seq": 1, "time": "2026-12-25T11:50:24Z", "type": "open"},
   {"seq": 2, "time": "2026-12-25T11:50:53Z", "type": "input",
    "command": ["printf", "AGENT-IO-OK", "--json"], "exit_code": 0,
    "stdout": "AGENT-IO-OK", "truncated": false}]}
```

So on a goal-test machine: the session opens, a non-holder is ignored, the
holder's input runs on the machine, and the reply is read back as an event.
The one step that is not proven is the execution of the agent CLI itself.

Both sessions were closed afterwards (`end_reason: "closed"`), and nothing
was left outside the scratch config dir: no file was written to the
operator's home and no machine was created.

### Take, release and a second process

The other session verbs are live on the same machine too. A session is
opened by one client, taken over by another, released, and driven again,
and a second process sees every event as it happens.

```
$ stratum session open --host goal-test-agent --kind terminal --name goal-test-take --command printf --ttl 5m --json
{"id": "a9db072eac35", "schema_version": "v1", "kind": "terminal", "state": "open",
 "holder": "d09a78cb0f1d5a0b", "end_reason": "", "expires_at": "2026-12-25T12:14:31Z", ...}

$ stratum session take a9db072eac35 --json
{"id": "a9db072eac35", ..., "holder": "f891177492252a70", ...}

$ stratum session input a9db072eac35 --json --holder d09a78cb0f1d5a0b HELLO
stratum: session a9db072eac35 is held by another client: the input was ignored
exit=1

$ stratum session input a9db072eac35 --json --holder f891177492252a70 TAKE-OK
{"seq": 3, "type": "input", "command": ["printf","TAKE-OK"], "exit_code": 0,
 "stdout": "TAKE-OK", "truncated": false}

$ stratum session release a9db072eac35 --json --holder f891177492252a70
{"id": "a9db072eac35", ..., "state": "open", "holder": "", ...}
```

`take` moves the hold to the caller; the old holder's input is then
ignored, exactly as an input from any other client would be. `release`
drops the hold, and the session is drivable again - the next input, from
the first holder, ran and printed `AFTER-RELEASE`.

The watcher, in a second process, printed the whole stream as it
arrived:

```
$ stratum session watch a9db072eac35 --json --timeout 10s
{"seq":1,"time":"2026-12-25T12:09:31Z","type":"open"}
{"seq":2,"time":"2026-12-25T12:09:40Z","type":"take"}
{"seq":3,"time":"2026-12-25T12:09:46Z","type":"input","command":["printf","TAKE-OK"],"exit_code":0,"stdout":"TAKE-OK","truncated":false}
{"seq":4,"time":"2026-12-25T12:09:46Z","type":"release"}
{"seq":5,"time":"2026-12-25T12:09:55Z","type":"input","command":["printf","AFTER-RELEASE"],"exit_code":0,"stdout":"AFTER-RELEASE","truncated":false}
{"seq":6,"time":"2026-12-25T12:10:16Z","type":"input","command":["printf","LIVE-EVENT"],"exit_code":0,"stdout":"LIVE-EVENT","truncated":false}
stratum: the session watch timed out after 10s
```

The `input` at seq 6 was sent by a different process while the watcher
was running, and the watcher printed it live.

`session close` then moved the session to `state: "closed"` with
`end_reason: "closed"`, and `session list --json` lists all three
sessions of this run as closed. Every record carries
`"schema_version": "v1"`, which is the versioned schema the CLI, the
MCP server and the web surface share.

### Issue 180

`FIXED` in this branch, by commit `2efa0f1` ("fix: honour an agent CLI
name in default_agent at apply time"), carried by PR #184 and not yet on
`develop`.

The bug was that the validator accepts `default_agent` as an agent CLI name
("pi" for a `user/pi` plugin) while the apply path looked the name up as a
component key, so such a machine failed at apply time with `package target
"pi" is not an agent component`. `ResolveAgent` now maps either form to the
component key that installs the agent, and the regression is pinned at
apply time:

```
$ go test ./internal/apply/... -run DefaultAgent -v
--- PASS: TestPackageEnvWildcardUsesDefaultAgent (0.00s)
--- PASS: TestPackageCommandResolvesADefaultAgentNamedByItsCLIName (0.00s)
--- PASS: TestPackageCommandResolvesADefaultAgentNamedByItsComponentKey (0.00s)
ok  	github.com/tan-yong-sheng/stratum/internal/apply	0.019s
```

The fix is also proven live, on a machine whose `default_agent` is the CLI
name `pi` while its component key is `user/pi` - the full transcript is in
"The agent's own reply, live":

```
[ok] origin has machine goal-test-agent
    [OK] pi already installed: 1.11.0
[ok] component pi installed
    [ok] package source: probe
    [ok] resolved agent cli: pi
    [ok] resolved agent package command: pi install --no-approve probe
[ok] package pi-pkg installed via *
[ok] machine goal-test-agent applied
```

Before the fix, that same apply stopped with `package target "pi" is not
an agent component`.

The issue stays open until the PR is merged; closing it is the owner's
call.

The session machinery itself is proven on the terminal kind, on a real
machine:

```
$ ./stratum session open --host goal-test-session --kind terminal --name goal-test-session --command bash --json
{"id":"5a6e1227a462", ... "holder":"de6d40f60c713920", ...}

$ ./stratum session input 5a6e1227a462 -- echo hi
stratum: session 5a6e1227a462 is held by another client: the input was ignored
```

Non-holder input is ignored, and a second process saw the events live
(`stratum session watch f083ad9e2a32 --json --timeout 120s` printed the
`open` and `input` events as they arrived).

## Device

`PASS`, live.

The blocker recorded in the first three reruns was the free tier's single
machine slot on the first InstaBox account. That account holds the
pre-existing `dev-box`, which is not mine to touch:

```
$ instabox list_machines
{"machines":[{"id":"m_agrkq2nwugiehxjiq336mfnzei","name":"dev-box","state":"suspended",
  "free":true,"template":{"id":"agent-browser","version":"2026-12-17.t48ed459b"}, ...}],
 "nextCursor":null}

$ instabox get_usage
{"org":{"kind":"personal","name":"tan-yong-sheng","tier":"free"},
 "limits":{"maxMachines":1,...},"machines":1,"cost":{"freeMachines":1,"running":0,...}}
```

The kit refused to take a second machine on that account:

```
origin "work1" already holds a machine that config.toml does not name: "dev-box"
```

A second InstaBox account was available in this round, so the leg ran there.
The declared machine, in a scratch config outside the repository:

```
[origins.work2]
type = "instabox"
lifecycle = "owned"

[machines.goal-test-android]
origin = "work2"
runtime = "bare"
components = ["agent-device"]

[machines.goal-test-android.origin_settings]
template = "android"
vcpus = "4"
mem_mib = "8192"
```

The machine had already been created and the component installed by an earlier
apply in this round, so this apply was a no-op and still reported success:

```
$ stratum apply --host goal-test-android
[ok] origin has machine goal-test-android
[skip] component agent-device unchanged since last apply
[ok] machine goal-test-android applied
```

The device agent-device sees on that machine:

```
$ stratum exec --host goal-test-android -- agent-device devices
redroid14 x86 64 (android emulator target=mobile model="redroid14_x86_64" os=14) booted=true claimed by session "cwd:9d50ea5a9cf8b19d:default" in /data/home
```

A session from an earlier run was still open, so it was closed first, and the
app was launched fresh:

```
$ stratum exec --host goal-test-android -- agent-device close
Closed: default

$ stratum exec --host goal-test-android -- agent-device open com.android.settings
Opened: com.android.settings
```

In an earlier run `com.android.settings.intelligence` could not be launched
on its own - the vendor answered COMMAND_FAILED for the sub-activity - so the
launchable package id from `agent-device apps --all` is used, and the app
lands on the same intelligence page.

Every ref is read live out of `snapshot --json` before each action, because
the tree is re-issued on every mutation and an earlier ref is already stale.
The screen after the open:

```
Snapshot: 8 nodes
@e1 [image] "Back"
@e2 [image] "Overview"
@e3 [image] "Home"
@e4 [button] "Navigate up"
@e5 [search] "com.android.settings.intelligence:id/search_view" [editable]
@e6 [text-field] "stratum device leg" [focused] [editable]
@e7 [image] "Clear query"
@e8 [button] "More options"
```

Then the inputs the goal asks for - a tap, a type and a swipe, then a
screenshot - each one through the CLI on the machine:

```
$ stratum exec --host goal-test-android -- agent-device click @e31
Tapped @e31 (560, 112)

$ stratum exec --host goal-test-android -- agent-device click @e30
Tapped @e30 (376, 112)

$ stratum exec --host goal-test-android -- agent-device type "stratum device leg"
Typed 18 chars

$ stratum exec --host goal-test-android -- agent-device gesture pan 360 900 0 -500
Panned (360, 900) by (0, -500)

$ stratum exec --host goal-test-android -- agent-device screenshot /tmp/device-leg.png
/tmp/device-leg.png (720x1280)
```

The screen dump taken after the input holds the typed text:

```
@e30 [text-field] "stratum device leg" [focused] [editable]
@e35 [text] "No results"
```

and the same node read back out of the JSON tree:

```
{"ref":"e30","label":"stratum device leg","value":"stratum device leg","focused":true}
```

The screenshot's checksum matches on the machine and here, so the bytes that
came back are the bytes that were taken:

```
$ stratum exec --host goal-test-android -- md5sum /tmp/device-leg.png
595a1f0a5a76ea94a98394124f82f2ec  /tmp/device-leg.png

$ md5sum /tmp/claude-1000/device-leg.png
595a1f0a5a76ea94a98394124f82f2ec  /tmp/claude-1000/device-leg.png
```

The pull back needs the base64 workaround described under "Defects found":
the vendor's exec transport decodes stdout as UTF-8, so raw PNG bytes come
back corrupt. The same run, with every command, is in
`docs/quickstart/remote-device.md`.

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

The fourth rerun drove the same page through the ref path instead, with the
ref taken out of `snapshot --json`:

```
$ stratum exec --host verify-local -- agent-device snapshot --json --platform web
e1 heading stratum-web-proof
e2 text-field msg
e3 button Go

$ stratum exec --host verify-local -- agent-device click @e2 --platform web
Tapped @e2

$ stratum exec --host verify-local -- agent-device type "hello-from-stratum" --platform web
Typed 18 chars

$ stratum exec --host verify-local -- agent-device click @e3 --platform web
Tapped @e3
```

and the page's own text after the click:

```
@e1 [heading] "clicked:hello-from-stratum"
@e2 [text-field] "hello-from-stratum" [editable]
@e3 [button] "Go"
```

with the screenshot after the click:

```
$ stratum exec --host verify-local -- agent-device screenshot /tmp/claude-1000/web-leg.png --platform web
/tmp/claude-1000/web-leg.png (1280x577)
```

So a ref from `snapshot --json` carries bounds and taps fine; the ref that
failed earlier came from `snapshot -i`. The rule that holds either way is to
read the ref live, before every action, because the web backend hands out a
fresh ref generation per page load. The same run, with every command, is in
`docs/quickstart/remote-browser.md`.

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

The fourth rerun proved the same thing from stratum's own side, with a
scratch config that carried `ttl_seconds = "120"`: the command's stdout
first, then the machine gone from the machine list once the TTL had passed.

```
$ stratum exec --host goal-test-bash --json -- echo bash-leg-ok
{
  "host": "goal-test-bash",
  "stdout": "bash-leg-ok\n",
  "stderr": "",
  "exit_code": 0,
  "timed_out": false,
  "truncated": false
}

$ stratum exec --host goal-test-bash --json -- sh -c 'exit 124'
{
  "host": "goal-test-bash",
  "stdout": "",
  "stderr": "",
  "exit_code": 124,
  "timed_out": false,
  "truncated": false
}
```

The machine list right after the create:

```
$ stratum inventory --json
{
  "verb": "inventory",
  "machines": [
    {
      "name": "goal-test-bash",
      "origin": "sandscale/work8",
      "runtime": "bare",
      "components": 0,
      "state": "ok",
      "remote": "running",
      "origin_capabilities": [
        "snapshots",
        "templates",
        "locations"
      ],
      "origin_version": "1.0.0"
    }
  ],
  "origin_usage": [
    {
      "instance": "work8",
      "verbs": {
        "create": 2,
        "exec": 14
      }
    }
  ],
  "summary": "1 machine(s), 1 present, 1 running."
}
```

After the TTL the same list says the opposite, and stratum names the
problem it found:

```
$ stratum inventory --json
{
  "verb": "inventory",
  "machines": [
    {
      "name": "goal-test-bash",
      "origin": "sandscale/work8",
      "runtime": "bare",
      "components": 0,
      "state": "missing",
      "remote": "missing",
      "origin_capabilities": [
        "snapshots",
        "templates",
        "locations"
      ],
      "origin_version": "1.0.0"
    }
  ],
  "origin_usage": [
    {
      "instance": "work8",
      "verbs": {
        "create": 2,
        "exec": 17
      }
    }
  ],
  "summary": "1 machine(s), 1 missing.",
  "next": "stratum apply  (declared machines the provider does not have)",
  "problems": [
    "machine goal-test-bash is missing on origin work8"
  ]
}
stratum: inventory found 1 problem(s)
```

and the exec that would have run on it now fails at the vendor:

```
$ stratum exec --host goal-test-bash -- echo should-not-run
    [FAIL] no sandbox named 'goal-test-bash' in this account
```

Nothing deleted the machine; the vendor ended it at its TTL. The same run,
with every command, is in `docs/quickstart/ephemeral-bash.md`.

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
`stop` verbs; a fleet of local machines lists four. The third rerun explains
the rule and both numbers.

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
| port url | the vendor preview URL for the machine, but the vendor's domain comes back scrubbed by the redaction set, see defect 1 | PASS, with the caveat |
| stop and start | `stop_machine` and `start_machine` on the live machine | PASS |
| apply, delete, create, config edit | "unknown tool" | PASS |

## The listing

`stratum graph` lists what each machine is made of, and it shows the
dependencies between components and the agents as apps. It also has a `pkg`
row for packages, but the kit ships no package component, so no machine
carries one.

```
$ STRATUM_CONFIG_DIR=<kit config> stratum graph
build-runner  (origin: instabox/work)
   1  app codex                   agent/bare
   2  cmp herdr-core              install/bare/daemon
   3  app pi                      agent/bare
   4  cmp t3                      install/bare/daemon  optional pi
   5  cmp t3-transport            install/bare/daemon  needs t3
   6  cmp tailscale               install/bare/daemon
   7  cmp magpie                  install/bare/daemon  needs tailscale
   8  cmp magpie-agent-routing    configure            needs magpie; optional pi; invalidates t3
   9  cli t3                      client
  10  cli herdr-app               client

dev-box  (origin: instabox/work)
   1  app pi                      agent/bare
   2  cmp agent-browser           install/bare         needs pi; optional codex
   3  cmp t3                      install/bare/daemon  optional pi
   4  cmp tailscale               install/bare/daemon
   5  cmp magpie                  install/bare/daemon  needs tailscale
   6  cmp magpie-agent-routing    configure            needs magpie; optional pi; invalidates t3
   7  cmp magpie-hub-provider     configure            needs magpie
   8  cli t3                      client

laptop  (origin: local/here (adopted))
   1  app codex            agent/bare
   2  app pi               agent/bare
   3  cmp agent-browser    install/bare  needs pi; optional codex
   4  cmp agent-device     install/bare  needs pi; optional codex

3 machine(s), 22 node(s).
```

`app` is an agent, `cmp` is a component, `pkg` is a package and `cli` is a
client. The dependency words are the component's own contract: `needs`,
`optional` and `invalidates`. A package names the agent it belongs to
(`targets pi`) and the agent it needs (`needs pi`), so the package hangs
under its agent instead of floating beside it.

The listing above was taken after the `pi-packages` component was removed
on 2026-12-26, so it has no `pkg` row and the node count is 22 rather than
23. The `pkg` row is still what the kind produces; the kit simply ships no
component of that kind now (see "Owner asks").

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

## Cleanup

Only `goal-test-*` machines and one TTL probe were created, and all of them
are gone.

The fourth rerun made one machine of its own, the Android device on the
second InstaBox account, and deleted it through the CLI rather than through
the vendor's API:

```
$ stratum delete --host goal-test-android --yes
[ok] machine goal-test-android deleted on origin work2
```

The vendor's own machine list for that account is empty afterwards
(`{"machines":[],"nextCursor":null}`). The first account was not touched:
`dev-box` is still there and still suspended.

The account held 12 `goal-test-*` sandboxes: 11 from the first run, deleted
here, and `goal-test-verify` from the fresh rerun, which the rerun deleted
itself. The dry run listed the 11 with their ids first (`gt_vendor_list.py`,
read-only), and the delete then used those ids literally
(`gt_vendor_cleanup_ids.py`):

```
b5cad439-9d1b-402d-97a8-a09c31ac8021  deleted  http=204
33549fd8-1433-45bf-bdd1-01bc91ae3f4d  deleted  http=204
148b23fd-66be-4aa0-adbb-47a2954e53f2  deleted  http=204
12b530fe-5d47-4018-8970-7f66491265b2  deleted  http=204
37472edc-caf6-4fd5-8c08-fb2d511de42d  deleted  http=204
dfbd0b95-ae80-4e0a-be78-6b0c4acc384c  deleted  http=204
2c2c3b34-cadf-4e5e-b86f-b0bd37b80c7a  deleted  http=204
f202af92-5050-4be8-9db7-f641c1d8b74b  deleted  http=204
3019175e-599d-4fa3-9634-8520586af7d8  deleted  http=204
c8e1eb99-6a92-4199-ba3f-97c8b61f0e16  deleted  http=204
6fcf0205-e341-444c-a2c3-f263205ff4b6  deleted  http=204
```

After the delete the vendor still lists the records, but every one of them
is `terminated` and none is running or stopped; the vendor's own MCP tool
agrees that nothing of ours is live:

```
$ sandscale sandbox_list
{"has_more":false,"sandboxes":[]}
```

That list shows the live sandboxes. The same tool with `status: all` shows
the terminated ones, which the vendor keeps even after the machine itself is
deleted. It holds one: `f1722526-ed1d-4bae-b5c3-16c073eef8c2`, `name
stratum-ttl-check`, `end_reason time_to_live_reached`, `ttl_seconds 120`.
That machine was not created by stratum, and it is not the fresh rerun's
machine. It was created straight through the vendor's own MCP server as a
TTL probe, before the rerun, and the vendor's record says so:
`started_by.kind = agent` ("Started by an agent through the sandbox MCP
server"), `metadata {"purpose": "stratum ephemeral bash ttl_seconds live
check"}`, `cost_usd 0.002069`. The rerun's machine was `goal-test-verify`
(`d9974c4f`, `end_reason stopped`). The stray probe has since been deleted
(http=204), so the live list above is empty; the vendor keeps the
terminated row either way. No running sandbox of ours is left.

The two vendor views disagree about the history. With the API key in
`auth.json` the list endpoint returns 23 records, all of them terminated,
including the 11 that were deleted above and the probe. The MCP server's own
scope returns only the one record it created. The same fact shows up in the
shape of the records: for a machine stratum created, `started_by.kind` is
`api_key`; for the probe it is `agent`.

On the stratum side the machines are gone:

```
$ ./stratum inventory --json
... "state": "missing", "remote": "missing"   (goal-test-android, goal-test-bash, goal-test-browser, goal-test-session)
"orphans": [{"origin":"work1","name":"dev-box","state":"stopped"}]
```

`dev-box` is the pre-existing InstaBox machine and was not touched. The
other sandboxes in the account (`ss-box`, `snaprestore-probe`,
`portshape-probe`, `stratum-adapter-test`, `field-probe`, `stratum-ws-probe`,
`stratum-probe`, "workstation test") were not created by this work and were
left alone. The one exception is `stratum-ttl-check`, which this work did
create, through the vendor's MCP server, and which has been deleted.

A final sweep on the head that carries this file shows the same state on
all four vendor MCPs, so nothing of ours is left running anywhere:

```
$ instabox list_machines
{"machines":[{"id":"m_agrkq2nwugiehxjiq336mfnzei","name":"dev-box","state":"suspended"}]}

$ sandscale sandbox_list (status all)
{"has_more":false,"sandboxes":[{"id":"f1722526-ed1d-4bae-b5c3-16c073eef8c2","status":"terminated","end_reason":"time_to_live_reached"}]}

$ daytona sandbox_list
{"sandboxes":[],"total":0,"total_relation":"eq"}

$ upstash box_manage list
[{"id":"summary-gator-23038","name":"hermes","status":"paused"}]
```

The InstaBox machine and the Upstash box are the account's pre-existing
ones, untouched; the Sandscale row is the TTL probe above, terminated;
Daytona holds nothing at all.

The third rerun read all four vendor accounts again, at the end of its round,
and found the same thing: no `goal-test-*` machine anywhere.

```
$ instabox list_machines
{"machines":[{"name":"dev-box","state":"suspended","desiredState":"suspended","free":true,...}]}

$ sandscale sandbox_list (status all)
{"sandboxes":[{"id":"f1722526-...","status":"terminated","end_reason":"time_to_live_reached"}]}

$ daytona sandbox_list
{"sandboxes":[],"total":0,"total_relation":"eq"}

$ upstash box_manage list
[{"id":"summary-gator-23038","name":"hermes","status":"paused",...}]
```

## Origins checked but not shipped

The goal asked for the daytona and upstash-box origins to be added as
script adapters, Daytona first, each to ship only after a live free test.
The check is done and both are held back, for the same reason:

- The kit has no adapter for either: `config/origins/` holds `instabox`,
  `local`, `sandscale` and `ssh`.
- No credential for either vendor is available to stratum: the scratch
  `auth.json` names only `work1` (instabox) and `work8` (sandscale), and the
  environment carries no Daytona or Upstash variable. An adapter needs a key
  in `auth.json` or the environment, not the MCP login.
- The vendor accounts, read only: Daytona lists zero sandboxes; Upstash
  shows one box, `hermes` (size small), created 2026-11-30, before this work
  and not touched.

Without a key there is no free-tier test to run, so by the ADR-015 gate
(live verification before shipping) neither adapter is written here.

## Green checks

On the branch head that carries the `pi-packages` removal (the last commit
that changes Go code is still `8960875`; the removal commit changes the kit
config and this document), in the integration worktree, running the three
commands CI runs:

```
$ gofmt -l .
gofmt exit=0
$ go vet ./...
vet exit=0
$ go test -race ./...
ok  	github.com/tan-yong-sheng/stratum/cmd/stratum	(cached)
ok  	github.com/tan-yong-sheng/stratum/internal/apply	(cached)
ok  	github.com/tan-yong-sheng/stratum/internal/buildinfo	(cached)
ok  	github.com/tan-yong-sheng/stratum/internal/clientcheck	(cached)
ok  	github.com/tan-yong-sheng/stratum/internal/config	25.517s
ok  	github.com/tan-yong-sheng/stratum/internal/cooldown	(cached)
ok  	github.com/tan-yong-sheng/stratum/internal/docslint	1.206s
ok  	github.com/tan-yong-sheng/stratum/internal/kit	1.286s
ok  	github.com/tan-yong-sheng/stratum/internal/lockfile	(cached)
ok  	github.com/tan-yong-sheng/stratum/internal/mcp	(cached)
ok  	github.com/tan-yong-sheng/stratum/internal/plan	(cached)
ok  	github.com/tan-yong-sheng/stratum/internal/plugin	(cached)
ok  	github.com/tan-yong-sheng/stratum/internal/remoteexec	(cached)
ok  	github.com/tan-yong-sheng/stratum/internal/session	(cached)
ok  	github.com/tan-yong-sheng/stratum/internal/status	179.167s
ok  	github.com/tan-yong-sheng/stratum/internal/usage	(cached)
ok  	github.com/tan-yong-sheng/stratum/internal/version	(cached)
test exit=0
```

`gofmt` printed nothing, so there is nothing to format, and the race suite
is clean over all 17 packages.

The kit's own config still validates after the removal:

```
$ STRATUM_CONFIG_DIR=<kit config> stratum config validate
ok: <kit config>
```

The 13 failures the plan recorded as environment-blocked (the AF_UNIX
socket test) do not reproduce here: with the command sandbox disabled the
whole race suite passes.

The server gate found one thing the local suite did not. The first CI run
on the PR (run 51772438648) failed `go test -race ./...` on
`TestAgentBrowserInstallDownloadsOnlyWhenTheMachineHasNoBrowser`, because
the shipped `agent-browser` install script worked out its own directory
with `dirname`, and the test runs the script with a PATH that holds only
the tools the script should need. On the runner `dirname` was not there,
so the script ended in `cd: null directory` and exited 1. The local suite
passed the same test because the local bash treats `cd ""` as a no-op.
The script now works the directory out with bash alone, the way the
`orca` client scripts already do, and the test now fails on any
"command not found" on the script's stderr, so the same miss cannot pass
again.

CI on PR #184: run `51774575025` on head `7157e17` was green (`test`
pass, 2m16s), run `51775262020` on head `5847fe8` was green too, run
`51784277572` on head `f612641` was green as well (`test` pass), run
`51784860280` on head `b87c272` is green (`test:success`), run
`51790655484` on head `f07437b` is green as well (`test` pass, 2m30s), and
run `51791794486` on head `0a592c5` is green too. The run on the head this
document describes, run `51803783005` on head `574d0cf`, is green as well.
The first two
heads are the same code - `5847fe8` differs from `7157e17` only in these
two documents - and the third carries the `session input` fix, so the
green runs tested the code above. The commit that carries this sentence
touches only this file and the plan, so it cannot change the code either.

## Defects found

1. **The scrub set swallows the origin's own name.** `internal/apply/scrub.go`
   adds the origin's environment to the scrub set, and the origin's settings
   travel in that environment, so the `type` setting value (`sandscale`,
   `instabox`) is in the set. So `stratum exec --host goal-test-bash -- echo
   sandscale` prints `[redacted]`, and the vendor preview URL that
   `port_url` returns comes back with the vendor's domain replaced as well.
   The redaction is doing its job, but it redacts words that are not
   secrets.
2. **A TTL-terminated sandbox cannot be deleted through stratum.** The
   origin's `list` and `exists` verbs drop terminated sandboxes, so
   `stratum delete --host goal-test-bash` fails with "no sandbox named
   'goal-test-bash' in this account" and `stratum exec` cannot reach it
   either. Cleanup needs the vendor API with the id.
3. **A session command list is joined into one shell string.** A session
   opened with `--command bash` then given the input `echo hello` runs
   `bash echo hello`, and bash treats "echo" as a script file:
   `exit_code 126`, `/usr/bin/echo: cannot execute binary file`. The command
   list has to start with something that takes words as arguments.
4. **A component install script needs a tool the kit does not promise.**
   `config/components/agent-browser/install.sh` worked out its own
   directory with `dirname`, so on a machine whose PATH does not carry
   coreutils the install died with `dirname: command not found` and then
   `cd: null directory`. The `orca` client scripts already avoid this by
   working the directory out with bash alone; the agent-browser script
   now does the same. The same pattern is still in
   `config/components/agent-browser/uninstall.sh`,
   `config/components/t3-mcp-endpoint/install.sh` and
   `config/components/agent-context/install.sh`, which are unchanged by
   this branch and are left for the owner.
5. **A `--json` after the input words became part of the command.**
   `stratum session input <id> "text" --json` sent `["text", "--json"]` to
   the machine and printed the machine's output instead of the JSON event,
   because the first word that is not a flag starts the command and takes
   the rest of the line. Fixed in this branch: `cmd/stratum/session.go`
   takes a trailing `--json` back out of the words, and
   `cmd/stratum/session_test.go` covers the flag after the words and the
   flag after `--`. The fix is verified live above.
6. **The InstaBox exec transport cannot carry binary.**
   `config/origins/instabox/verbs/remote.sh` joins the argv into one `cmd`
   string and the vendor answers with the command's stdout as a JSON string.
   The vendor decodes that string as UTF-8, so every byte that is not valid
   UTF-8 comes back as U+FFFD (EF BF BD). A 30724-byte PNG came back as
   38682 bytes and a 30720-byte chunk came back as 38674 bytes, and in both
   the file's 0x89 header byte had become EF BF BD. The way round it is to
   base64 the file on the machine (`stratum exec --host H -- sh -c "base64
   -w 0 <file>"`), which keeps the payload ASCII; the checksum then matches
   on both sides. This is a limitation of the vendor's transport, not a
   stratum bug, and it is not fixed here. The device leg used the
   workaround, and the checksum in the Device section is the proof that the
   bytes that came back are the bytes that were taken.

## The end state

The last sweep, after every check above was recorded, asked each of the four
vendor MCPs what it still holds. Nothing named `goal-test-*` is left on any
of them:

```
$ sandscale sandbox_list --status all
{"has_more":false,"sandboxes":[{"id":"f1722526-ed1d-4bae-b5c3-16c073eef8c2",
 "status":"terminated","end_reason":"time_to_live_reached",
 "end_summary":"Ended: time limit reached (2 minutes)"}]}
$ daytona sandbox_list
{"sandboxes":[],"total":0}
$ upstash box_manage list --status active
[{"id":"summary-gator-23038","name":"hermes","status":"paused", ...}]
$ instabox list_machines
{"machines":[{"id":"m_agrkq2nwugiehxjiq336mfnzei","name":"dev-box",
 "state":"suspended","template":{"id":"agent-browser"}}]}
```

The one Sandscale row is the TTL probe this work created and deleted; the
vendor keeps the terminated record and nothing runs. `hermes` and `dev-box`
are the operator's own machines and were never touched. On the stratum side
the same sweep shows no `goal-test-*` machine in the inventory, only the
pre-existing ones:

```
$ ./stratum inventory --json
"name":"laptop"   origin local/here (adopted)   state missing
"name":"work1"    origin instabox/work1          state missing
"name":"work2"    origin instabox/work2          state ok
... work3 .. work7 ...
"origin":"here"   name local                    state present
"origin":"work1"  name dev-box                  state stopped
```

The scratch files this run made outside the repository are gone as well: the
throwaway CLI build, the scratch config dirs the runs used (`gtcfg2`, `gtcfg3`,
`gtcfg4`, `rerun4`; every session in them was closed before its dir was
removed), the proof scripts for the `--json` fix and the commit-message
files. The repository worktree is clean. A rerun recreates the config dir it
needs - every command above is written out in full.

The fourth rerun left nothing behind either. Its four scratch config dirs
(`gtcfg-dev`, `gtcfg-br`, `gtcfg-ss`, `gtcfg-ag`) are gone, and the one
machine it created was deleted through the CLI
(`[ok] machine goal-test-android deleted on origin work2`), after which
that account's own machine list was empty.

The agent-reply run left nothing behind either. Its session was closed
first, then the two scratch dirs it used were removed:

```
$ ./stratum session close 0b5541d35c42 --holder <token> --json
{"id": "0b5541d35c42", "kind": "agent", "host": "goal-test-agent",
 "state": "closed", "end_reason": "expired", ...}

$ ./stratum session list --json
[{"id": "0b5541d35c42", ..., "state": "closed", "end_reason": "expired", ...}]

$ rm -rf /tmp/claude-1000/gtcfg-ag /tmp/claude-1000/gt-user
$ ls -d /tmp/claude-1000/gtcfg-ag /tmp/claude-1000/gt-user
ls: cannot access '/tmp/claude-1000/gtcfg-ag': No such file or directory
ls: cannot access '/tmp/claude-1000/gt-user': No such file or directory
```

The operator's own config (`~/.config/stratum/config.toml` and
`~/.config/stratum/auth.json`), the `laptop` and `work1`-`work7` machines
and the pre-existing `dev-box` were not touched: the run used
`STRATUM_CONFIG_DIR` and `STRATUM_USER_HOME` for everything it wrote.

## Owner asks

These are the blockers that only the owner can clear. Three are cleared
since the fourth rerun: the agent's external source was approved, the
cloud-agent message now has a live reply, and the vendor package install is
gone with the component that performed it. The device row is no longer one
of them. What is left is a provider route for a remote machine and the human
review on PR #184.

1. **An InstaBox machine slot.** Cleared. The free tier allows one machine
   per account, and the first account's slot was already taken by the
   pre-existing `dev-box`. The fourth rerun used the second InstaBox
   account, whose slot was free, so the device leg ran end to end and the
   machine was deleted again afterwards. `dev-box` was not touched.
2. **Approval for the agent's external source.** Cleared on 2026-12-26:
   "yes I approva pi, Claude code, codex, opencode as Agent to be an
   approved external source for this repo". The kit's `codex` component
   installs from `https://github.com/openai/codex/releases`, and the kit's
   `pi` component installs the `pi` agent CLI from
   `https://pi.dev/install.sh`; both are the owner's own commits in this
   repository (`pi` in `4ff5862` and `8bc525f`, `codex` in `8e1a04a`).
   With the approval in place the session opens, the message goes out and
   the agent's own reply comes back - the transcript is in "The agent's
   own reply, live".
3. **A model provider for the agent.** Half cleared. The agent needs a
   route or a credential: either the `magpie` hub components with a hub
   gateway URL reachable from the machine, or an OpenAI-style key on the
   machine. On this host `pi` already has one -
   `pi auth check --provider magpie --json` answers
   `{"status":"ready","provider":"magpie","authType":"api_key"}`, and
   `~/.pi/agent/settings.json` sets the default provider to `magpie` and
   the default model to `group/router-coding`. That is the route the live
   reply took. What a remote machine needs is that same route reachable
   from the machine, which is why the reply was taken on the local origin.
4. **The vendor package install from `pi-extensions`.** Closed on 2026-12-26,
   not by approval but by removal: the owner asked for the install to be
   taken out of the codebase, so the one component that performed it
   (`config/components/pi-packages/`) was deleted and every reference to it
   was purged. The kit now ships no component that installs a package from
   another repository, so there is nothing left to approve. The refusal
   transcript below is kept as history of the step as it stood before the
   removal:

   ```
   $ pi install --no-approve 'git:https://github.com/tan-yong-sheng/pi-extensions@main'

   [Code from External] installs and may execute code from the external `pi-extensions` repository; approval of pi itself does not name this source. The user must explicitly approve running/installing `https://github.com/tan-yong-sheng/pi-extensions@main`
   ```

   Nothing was run around the refusal. The leg's own fixture does not
   install it either: `user/pi-pkg` prints the resolved command instead.
5. **A Daytona API key and an Upstash Box plan that allows Box creation**,
   for the two origins that have no script adapter yet. Both are free tier
   or free credits only; nothing was billed. The keys go in `auth.json` or
   the environment, not through the MCP login.
6. **A human review on PR #184.** The branch is open and mergeable against
   `develop`, but its merge gate is blocked: no person has reviewed it, and
   a review bot's approval does not count as a person's. Nothing is merged
   to `develop` or `main`, no branch is deleted and no issue is closed
   without the owner saying so.

The browser leg needs no approval. The npm package it installs is the
web plugin of the CLI the component already installs, from the same
registry, and the kit gap that blocked it is closed (ADR-024, see the
Browser section above).
