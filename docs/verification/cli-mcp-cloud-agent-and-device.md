# CLI and MCP live verification: the cloud agent and the device

The cloud-agent leg and the device leg, driven through `stratum`. The
evidence table, the fresh reruns, the browser and bash legs, the MCP
sequence and the closeout are in [cli-mcp.md](cli-mcp.md),
[cli-mcp-browser-bash-and-sequences.md](cli-mcp-browser-bash-and-sequences.md)
and [cli-mcp-closeout.md](cli-mcp-closeout.md).

## Cloud agent

`PASS` for the install, `BLOCKED` for the message and the reply.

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

Even with the CLI approved, a reply needs a model provider: the machine
carries no `magpie` hub component, so `codex` has no route
(`route = "magpie codex {group}"`) and no credential. The reply leg needs
both the approval and a provider, so it stays blocked on two counts.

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
agent CLIs to sc..."), all by `tan-yong-sheng`. The owner ask in
[cli-mcp-closeout.md](cli-mcp-closeout.md) is therefore a confirmation of a
source they already wrote, not a new decision.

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

`BLOCKED`. The InstaBox account is on the free tier and allows one machine:

```
$ instabox list_machines
{"machines":[{"id":"m_agrkq2nwugiehxjiq336mfnzei","name":"dev-box","state":"suspended",
  "free":true,"template":{"id":"agent-browser","version":"2026-12-17.t48ed459b"}, ...}],
 "nextCursor":null}

$ instabox get_usage
{"org":{"kind":"personal","name":"tan-yong-sheng","tier":"free"},
 "limits":{"maxMachines":1,...},"machines":1,"cost":{"freeMachines":1,"running":0,...}}
```

The single machine is `dev-box`, which existed before this work and is not
mine to touch, so the device leg has no target. The kit refuses to create a
second one:

```
origin "work1" already holds a machine that config.toml does not name: "dev-box"
```

The `android` template and the size settings are already in the config
(`[machines.goal-test-android.origin_settings] template = "android"`,
`vcpus = "4"`, `mem_mib = "8192"`), so nothing is missing on the stratum
side. The blocker is the free tier's one machine slot.

The third rerun read the same account again and the limit has not moved:
`limits.maxMachines` is still 1, `machines` is still 1 and `cost.running` is
0, so the blocker is the account's current state, not a stale reading.

