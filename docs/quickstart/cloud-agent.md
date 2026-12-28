# Cloud agent: install an agent on a machine and message it

Put a coding agent on a machine, then drive it through a stratum session.

**Status of this page**: every step below is live-verified. The install
ran on a Sandscale machine; the message and the agent's own reply ran on
the `local` origin. The transcripts are in
[../verification/cli-mcp.md](../verification/cli-mcp.md).

## 1. Declare the machine

The agent is a component on a machine, like any other. The run below used
the `codex` component on a Sandscale machine:

```toml
[origins.work8]
type = "sandscale"
lifecycle = "owned"

[machines.goal-test-agent]
origin = "work8"
runtime = "bare"
components = ["codex"]
```

## 2. Apply it

```
$ stratum apply --host goal-test-agent --allow-unlisted work8:goal-test-session
[ok] created machine goal-test-agent on origin sandscale
    [..] codex rust-v0.180.0
    [OK] codex rust-v0.180.0 -> /root/.local/bin/codex
[ok] component codex installed
[ok] machine goal-test-agent applied
```

`--allow-unlisted` is needed only when the origin already holds a machine
the config does not name. Without it the create guard refuses:

```
stratum: machine goal-test-agent: origin "work8" already holds a machine that config.toml does not name: "goal-test-session"
refusing to create "goal-test-agent": that would make a second machine and orphan "goal-test-session".
```

## 3. Open the agent session

A session is a recorded, long-lived interaction with one machine. The
agent session records the agent's command and every message sent to it.

The transcript below uses `pi` on the `local` origin; the install above
used `codex` on a Sandscale machine. Both are kit components, and the
session is the same either way.

```
$ stratum session open --host goal-test-agent --kind agent --name goal-test-agent-session \
    --command pi --command=-p --ttl 10m --json
{"id":"f083ad9e2a32","kind":"agent","name":"goal-test-agent-session","host":"goal-test-agent",
 "state":"open","holder":"<token>","schema_version":"v1",...}
```

`session open` prints the session id and a holder token. The token is the
key: one client drives a session at a time, and input from a client that
does not hold the session is ignored.

`--command` may be repeated; the arguments after the first are the ones
passed to the command. `--command=-p` passes `-p` as a flag rather than as
the word `-p`.

## 4. Send a message and read the reply

The agent answers. The run below is on the `local` origin - the operator's
own machine, adopted by stratum - because that is where the model
credential already was; a remote machine needs a route of its own.

```
$ stratum session open --host goal-test-agent --kind agent \
    --name goal-agent-180 --command pi --command=-p --ttl 10m --json
{"id":"0b5541d35c42","kind":"agent","host":"goal-test-agent",
 "command":["pi","-p"],"state":"open","holder":"<token>","schema_version":"v1",...}

$ stratum session input 0b5541d35c42 --holder <token> \
    "Reply with exactly this text and nothing else: AGENT-REPLY-OK" --json
{"seq":2,"type":"input","exit_code":0,"stdout":"AGENT-REPLY-OK\n","truncated":false}
```

`AGENT-REPLY-OK` is the agent's own reply text: the CLI ran on the machine
and the session recorded what it printed. The words are appended to the
session's command, so the same session runs the same program with a
different message.

Two things had to be true before this step passed, and both are worth
knowing before you copy it:

1. **The agent CLI has to be an approved source.** The harness treats
   starting a downloaded agent CLI as running third-party code. The owner
   approved `pi`, `codex`, `Claude Code` and `opencode` for this
   repository on 2026-12-26; before that, this exact step was refused.
2. **The machine needs a model route.** A reply needs a provider. The
   local origin carries the operator's own credential, so the reply came
   back there. The remote machine in step 1 carries no hub component, so
   `codex` has no route (`route = "magpie codex {group}"`) and no
   credential, and it answers nothing until it has one.

## 5. Follow the reply

```
$ stratum session watch <id> --from 1
```

The event stream is a file on disk, so a watcher only has to poll it; there
is no connection between the process that writes it and the process that
reads it. `session watch --json` prints the events as JSON.

```
$ stratum session show <id> --json
```

The holder token is redacted in every verb that does not mint one.

## 6. Hand the session on, or let it go

```
$ stratum session release <id> --holder <token>
$ stratum session take <id>
```

`take` mints a new holder token and prints it; `release` drops the holder
so any client may drive the session again. `close` ends it.

## 7. The same thing through the MCP server

The MCP server exposes `exec_command`, so the agent's own CLI can be run
on the machine through the server as well. The server does not open
sessions: it has no session tool, by design. A session is driven from
the CLI or from the web surface, not through stdio MCP.

## What this page does not cover

- The agent's own reply on a remote machine. The reply on this page came
  from the operator's own host, where the credential already was.
- A vendor package install from a third-party repository. The kit's one
  component that did that, `pi-packages`, was removed on 2026-12-26 at the
  owner's request, so nothing the kit ships installs a package from another
  repository.
- A provider route that has been paid for. No paid route was used.
- The agent's install on a machine that already has an agent. The
  component install is idempotent and skips an unchanged component.
