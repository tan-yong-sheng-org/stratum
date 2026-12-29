# CLI and MCP live verification: the cleanup and the closeout

The cleanup of every machine this work created, the green checks, the
defects found, the end state and the owner asks. The evidence table, the
fresh reruns, the cloud-agent and device legs and the browser, bash and
sequence legs are in [cli-mcp.md](cli-mcp.md),
[cli-mcp-cloud-agent-and-device.md](cli-mcp-cloud-agent-and-device.md) and
[cli-mcp-browser-bash-and-sequences.md](cli-mcp-browser-bash-and-sequences.md).

## Cleanup

Only `goal-test-*` machines and one TTL probe were created, and all of them
are gone.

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

With the branch's code as of `f3ea466` (its last code commit), in the
integration worktree:

```
$ gofmt -l .            # no output
$ go vet ./...          # no output
$ go test -race ./...   # ok: 1906 passed in 17 packages, exit 0
$ go test ./internal/mcp/...    # ok: 41 passed in 1 package
$ go test ./cmd/stratum/...     # ok: 176 passed in 1 package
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
run `51791794486` on head `0a592c5` is green too.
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
   flag after `--`. The fix is verified live in [cli-mcp.md](cli-mcp.md).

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

## Owner asks

These are the blockers that only the owner can clear. They are the reason
the device and cloud-agent-message rows are BLOCKED.

1. **An InstaBox machine slot.** The free tier allows one machine and it is
   the pre-existing `dev-box`. Freeing it (or a second machine on a paid
   plan) unblocks the device leg.
2. **Approval for the agent's external source.** The kit's `codex`
   component installs from `https://github.com/openai/codex/releases`, and
   the kit's `pi` component installs the `pi` agent CLI from
   `https://pi.dev/install.sh`. The auto-mode classifier refuses to
   install either component and to start either CLI in a session - on a
   remote machine and on the operator's own machine alike - until the
   source is named and approved. Both components are the owner's own
   commits in this repository (`pi` in `4ff5862` and `8bc525f`, `codex` in
   `8e1a04a`), so this is a confirmation, not a new decision. This is the
   only thing between the cloud-agent row and a full PASS: the session
   pipeline around it is live.
3. **A model provider for the agent.** `codex` needs a route or a
   credential: either the `magpie` hub components with a hub gateway URL
   reachable from the machine, or an OpenAI-style key on the machine.
4. **A Daytona API key and an Upstash Box plan that allows Box creation**,
   for the two origins that have no script adapter yet. Both are free tier
   or free credits only; nothing was billed. The keys go in `auth.json` or
   the environment, not through the MCP login.
5. **A human review on PR #184.** The branch is open and mergeable against
   `develop`, but its merge gate is blocked: no person has reviewed it, and
   a review bot's approval does not count as a person's. Nothing is merged
   to `develop` or `main`, no branch is deleted and no issue is closed
   without the owner saying so.

The browser leg needs no approval. The npm package it installs is the
web plugin of the CLI the component already installs, from the same
registry, and the kit gap that blocked it is closed (ADR-024, see the
Browser section in
[cli-mcp-browser-bash-and-sequences.md](cli-mcp-browser-bash-and-sequences.md)).
