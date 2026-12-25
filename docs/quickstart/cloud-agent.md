# Cloud agent: install an agent on a machine and message it

Put a coding agent on a machine, then drive it through a stratum session.

**Status of this page**: the install step is live-verified. The message
step is not, and the reason is in step 4. Read it before you copy the
commands.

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

**This step is blocked in the environment these pages were written in.**
The command below is the one the harness refused, with the refusal
verbatim:

```
$ stratum session input <id> --holder <token> "hello"
[Code from External] The script starts the externally sourced `pi` agent CLI, but the user did not name and approve that external source or this execution after the prior refusal; it also retries an already-refused agent-session leg.
```

Nothing was run around the refusal. The install above ran under the same
component; only the step that starts the agent CLI was refused.

Two things are needed before this step can pass:

1. **The operator names and approves the agent CLI** as an external
   source. The component ships an agent binary that is downloaded from its
   own upstream release archive; the harness treats starting it as running
   third-party code, which it will not do unprompted.
2. **A model route on the machine.** A reply needs a provider. The
   machine carries no hub component, so `codex` has no route
   (`route = "magpie codex {group}"`) and no credential. The route must
   exist on the machine before a reply can come back.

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

- The agent's own reply text. No reply has been captured yet, for the
  reasons in step 4.
- A provider route that has been paid for. No paid route was used.
- The agent's install on a machine that already has an agent. The
  component install is idempotent and skips an unchanged component.
