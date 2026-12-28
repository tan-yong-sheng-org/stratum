# ADR-017: a session is a local record and an event stream, not a held connection

## Status

Accepted - 2026-12-23. The code lands with it: `internal/session` holds
the store, `cmd/stratum/session.go` the verb, and
`docs/design/implemented/sessions.md` the schema.

## Context

The product wants a UI process that watches sessions and sends input to
them: a browser on a machine, a device, a terminal, an agent. The UI is
a separate process from the CLI that manages the fleet.

The stdio MCP server cannot serve that. It is one request at a time on
stdio: the protocol occupies the stream, a client holds the pipe for the
life of its request, and there is no place for a second process to read
what happened. An observer that is not the requester sees nothing.

So a session has to be visible from outside the process that drives it.
Two properties follow from that:

- The record has to outlive the process that made it. A UI that starts
  after the CLI has exited still has to see the sessions.
- The events have to be readable while they are being written. The UI
  polls the same files the CLI writes.

The repo is already explicit about the other half of the problem.
`cmd/stratum/ssh.go` says "stratum is not in the byte path and holds no
session": the exec path runs a command on a machine through an origin
and hands back the output, and the session belongs to whoever is on the
other end. What is missing is the record of what was run and what came
back, kept where another process can read it.

## Decision

A session is a named, long-lived interaction with one machine. stratum
records it locally and does not own the byte path of whatever runs on
the machine.

The record is one JSON file per session, and its event stream is one
file beside it:

- `<config-dir>/sessions/<id>.json` - the record.
- `<config-dir>/sessions/<id>.events.jsonl` - the event stream, one JSON
  object per line, appended.

The config directory is the one the CLI already uses for local records
(`internal/config/clientrecord.go`, `d.Dir/client-links/...`): the
`[dir]` argument, then `$STRATUM_CONFIG_DIR`, then
`$XDG_CONFIG_HOME/stratum`, then `~/.config/stratum`. The session verb
takes no `[dir]` argument - its subcommands already have a positional of
their own, the session id - so it uses the environment and the default.

Who writes them: the CLI, and only the CLI. `stratum session open`
writes the record and the `open` event, `stratum session input` appends
the result of the command it ran, `stratum session close` appends the
`close` event and marks the record closed. The files are the whole
channel between the CLI and whatever watches the sessions.

The record's fields are `id`, `kind`, `name`, `host`, `command`,
`state`, `created_at` and `updated_at`. The event's are `time`, `type`,
`command`, `exit_code`, `stdout`, `stderr` and `truncated`. The full
schema is in `docs/design/implemented/sessions.md`.

The id is 12 hex characters, drawn at random. It is the file name, so it
has to be filesystem safe; only lower case hex is accepted, so an id can
never reach outside the sessions directory.

stratum does NOT own the byte path. It holds no connection to the
machine and no session open: a session is a record of an interaction,
not the interaction itself.

Input goes through the exec verb. `stratum session input <id> <arg>...`
runs `record.command + <arg>...` on `record.host` through the existing
exec path (`apply.Exec`), so the argv is passed as argv and is never
interpolated into a shell. The result - the exit code, stdout, stderr,
and whether the output hit the cap - is appended to the event stream.
The command is bounded by the exec path's own limits: 64 KiB per
stream, and 120 seconds for one input.

Nothing else is a session. A `terminal` session is a record of a terminal
interaction, not a pty stratum holds; the same is true of a browser and
of a device.

## Consequences

- A separate process can observe a session: it reads the record and the
  stream out of the config directory, and it sends input by running the
  `session input` command.
- The stream is append only, so a reader can follow it while it grows,
  and a reader that misses a line misses it for good. There is no
  compaction.
- The state a session is in is what the CLI last wrote. If the CLI is
  killed between the command running and the event being written, the
  command ran and the stream does not say so.
- The record is the operator's, not stratum's: it can be read, copied or
  deleted by hand. A record that is not valid JSON is reported, not
  skipped.
- The session id is not a secret. Anyone who can read the config
  directory can name a session, and `session input` runs a command on a
  machine the operator's own config already names. It carries exactly
  the authority of the config directory itself.
- `session open` does not check that the machine exists. The config
  directory is the record; the machine is checked when the first input
  runs.

## Alternatives considered

**A daemon that holds the sessions.** Rejected: it is what this
decision refuses. stratum would keep the connections and the UI would
talk to it, which puts stratum back in the byte path and adds a
long-lived process to run, secure and observe. The record buys most of
what the UI needs without any of that.

**The MCP server.** Kept for what it is: the right shape for a client
that drives the fleet, the wrong shape for an observer, because stdio
carries one request at a time.

**Writing the events into the config's own state files.** Rejected: the
config directory holds the fleet's state, and a session stream is not
fleet state. A directory of its own keeps a reader that only wants
sessions from having to parse the rest.

**One file per session, with the events inside it.** Rejected: a reader
that wants only the record would have to read the whole stream, and the
stream is the part that grows.

## Open questions

- The stream has no compaction and no reader cursor. A session that runs
  for a long time grows a file that is read from the start every time.
  Whether the UI needs a cursor, or the stream needs a size bound, is
  not settled.
- The record says which machine a session is on and what its input is
  appended to. Whether it should also name the component or application
  the session belongs to (a browser session for one component, say) is
  not settled.
