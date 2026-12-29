# CLI and MCP live verification

Evidence for the four GUI-controllable capabilities the CLI and the MCP server
have to drive: cloud agents, remote device use, remote browser use and
ephemeral sandbox bash.

The commands below ran against real machines, not against fakes: the vendor's
own account where the vendor was the point, the local origin where the leg
was about stratum's own behaviour. Where a leg could not run, the row says
BLOCKED and names the blocker that was proven - a blocked leg is not a failed
leg, and no blocked leg is reported as verified.

- Repository state: branch `integration/merges`. The last commit that changes
  code is `f3ea466` ("fix: take a trailing --json back out of the session
  input words"); every commit after it touches only this file and the
  plan.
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
  cloud-agent leg).
- The vendor MCP servers were used as witnesses for their own vendor only.
  Every action in the table below was driven through `stratum`; the vendor
  API was used only to clean up, because the origin plugin cannot reach a
  TTL-terminated sandbox (see "Defects found" in [cli-mcp-closeout.md](cli-mcp-closeout.md)).

## Evidence table

| Capability | CLI path | MCP path | Test | Live-verified | Status |
|---|---|---|---|---|---|
| Cloud agent | `stratum apply --host goal-test-agent` from an empty config dir (local origin and a remote Sandscale machine), then `stratum session open --kind agent` / `session input` | `exec_command` on the same host, agent binary present | the apply installs the agent; a session messages it and reads the reply | apply: yes, live, on two origins; the session pipeline (open, non-holder ignored, holder input runs on the machine, reply read back as an event): yes, live; the agent CLI answering the message: no. A rerun of the apply step is refused by the harness now too | BLOCKED - the install and the session pipeline PASS, but the agent CLI's own answer is refused by the harness, so the leg is not proved end to end |
| Device | `stratum apply --host goal-test-android` (InstaBox `android` template) then `agent-device` screen/tap/swipe/type | `exec_command` on the same host | screen, tap, swipe, type on an Android target | no | BLOCKED - the free tier allows one machine and it is taken |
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
blockers were re-read from the vendors instead (see "Cleanup" in [cli-mcp-closeout.md](cli-mcp-closeout.md)).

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
| listing, live | `stratum graph --host dev-box` | PASS - `app pi` with `pkg pi-packages` under it |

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

The cloud-agent and device legs are in
[cli-mcp-cloud-agent-and-device.md](cli-mcp-cloud-agent-and-device.md); the
browser, bash and sequence legs are in
[cli-mcp-browser-bash-and-sequences.md](cli-mcp-browser-bash-and-sequences.md);
the cleanup, the defects and the owner asks are in
[cli-mcp-closeout.md](cli-mcp-closeout.md).
