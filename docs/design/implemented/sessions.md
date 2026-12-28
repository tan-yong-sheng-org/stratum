# What is implemented: sessions

A session is a named, long-lived interaction with one machine: a browser,
a device, a terminal, an agent. stratum records the session locally and
does not own the byte path of whatever runs on the machine - the repo is
explicit about this in `cmd/stratum/ssh.go` ("stratum is not in the byte
path and holds no session"). A session is a record of an interaction, not
the interaction.

The record and its event stream live in the config directory, so a
separate process can read them while the CLI that wrote them is gone.
That is what a UI needs: it observes the sessions and sends input to
them, and it cannot do that through the stdio MCP server, which carries
one request at a time.

The decisions are in
[`../../adr/ADR-017-session-record-and-event-stream.md`](../../adr/ADR-017-session-record-and-event-stream.md)
and
[`../../adr/ADR-020-one-session-model-for-cli-mcp-and-web.md`](../../adr/ADR-020-one-session-model-for-cli-mcp-and-web.md).

## One model, three surfaces

The record shape is published as a JSON schema,
`config/schema/session.schema.json`, and implemented in one Go package,
`internal/session`. The CLI, the MCP server and the web surface read and
write that shape. No surface keeps a second store, so a session opened by
the CLI is visible to the web and one opened in the web is drivable from
the terminal.

The schema is versioned. Every record carries `schema_version`, and a
reader that does not know the version refuses the record rather than
guessing at the fields. The version is `v1`.

## Where the files live

Under the config directory the CLI already uses for local records (the
same one `internal/config/clientrecord.go` writes `client-links/` into):

```
<config-dir>/sessions/<id>.json            the record
<config-dir>/sessions/<id>.events.jsonl     the event stream, one JSON object per line
```

The config directory is the one the CLI uses elsewhere:
`$STRATUM_CONFIG_DIR`, then `$XDG_CONFIG_HOME/stratum`, then
`~/.config/stratum`. The session verb takes no `[dir]` argument, so it
uses the environment and the default.

The id is 12 hex characters, drawn at random. It is the file name, so it
has to be filesystem safe: only lower case hex is accepted, and an id
that is not one is refused before it reaches a path.

## The record

One session, as `internal/session.Record` writes it:

| field | type | what it is |
| --- | --- | --- |
| `id` | string | the session id, 12 hex characters; also the file name |
| `schema_version` | string | the version of this shape, `v1` |
| `kind` | string | `browser`, `device`, `terminal` or `agent` |
| `name` | string | the label the operator gave it |
| `host` | string | the machine the session is on |
| `command` | array of string | the argv its input is appended to |
| `state` | string | `open` or `closed` |
| `holder` | string | the token of the client that may drive it; empty when nobody holds it |
| `end_reason` | string | `closed`, `expired`, or empty while the session is open |
| `expires_at` | string | when an open session expires; empty when it has no lifetime |
| `created_at` | string | when the session was opened |
| `updated_at` | string | when the record last changed |

The holder is a secret. `open` prints it once, `take` prints the new one
it mints, and every other verb and every view masks it as `[redacted]`.
The event stream does not carry it at all.

## The event stream

One event per line, in order, each with a sequence number and a time:

| field | type | what it is |
| --- | --- | --- |
| `seq` | integer | the position in the stream, from 1 |
| `time` | string | when it happened, in UTC |
| `type` | string | `open`, `input`, `take`, `release`, `close` or `error` |
| `command` | array of string | the argv of an `input` event |
| `exit_code` | integer | the exit code of an `input` event |
| `stdout` | string | what the command wrote to standard output |
| `stderr` | string | what it wrote to standard error |
| `truncated` | boolean | whether either stream was cut short |
| `end_reason` | string | `closed` or `expired`, on the closing event |

An `input` event is written only when the input was accepted. The input
of a client that does not hold the session is refused and leaves no trace
in the stream.

## The verbs

`stratum session` has eight verbs:

| verb | what it does |
| --- | --- |
| `open` | records a session and prints its id and its holder token |
| `list` | lists the session records, newest first |
| `show` | shows one session and its event stream |
| `input` | runs the session's command with the words appended, on the session's machine |
| `watch` | follows the session's event stream as it grows |
| `take` | hands the session to a new holder and prints the new token |
| `release` | drops the holder, so any client may drive the session again |
| `close` | closes the session |

Every verb takes `--json`, which prints the machine-readable shape
instead of the table. `list --json` prints an array of records, `show
--json` prints the record and its events, and `watch --json` prints one
event object per line.

`input` takes the words to run after the id and the flags. A word that
starts with a dash goes after a `--`:

```
stratum session input abc123 --holder 7f3c... -- ls -la
```

## The holder rule

A session is held by one client at a time. `open` mints the token, `take`
rotates it and prints the new one, `release` drops it, and `close` needs
it too. A client that does not hold the session cannot drive it: the
input is refused, the command does not run, and the stream does not
change.

One rule governs all of it, in `internal/session.Authorize`: a session
with no holder is open to any client, and a session with a holder is
open to that holder.

## Watching from another process

The stream is a file, so the process that watches it is not the process
that writes it. `watch` follows the file, polling it every 200
milliseconds, and `--from` resumes from a sequence number the caller
already saw. `--once` prints what is there and stops; `--timeout` gives
up after a duration.

A second process that runs `stratum session watch <id>` sees the events
as they are written, whether or not it is the client that made them.

## For a web consumer

A web front end reads the same two files the CLI reads, so it does not
need a new API. The record at `<config-dir>/sessions/<id>.json` is
replaced whole: stratum writes a temporary file and renames it over the
old one, so a reader sees either the old record or the new one and never
half of either. The event stream at `<id>.events.jsonl` only grows;
stratum opens it in append mode and writes one JSON object per line.

A consumer can therefore read the record whenever it likes and tail the
stream for the events after it. Every event carries a `seq` that starts
at 1 and only goes up within one session, so a consumer keeps the last
`seq` it saw and asks for the rest with `stratum session watch <id>
--from <seq>`. `--once` returns a snapshot instead of following the
stream.

The holder token is the one thing a consumer cannot read back. `open` and
`take` print it once, and every view masks it as `[redacted]`, so a
consumer that drives a session has to keep the token it was given and
send it with every `stratum session input <id> --holder <token>`.

The field names and their types are in
[config/schema/session.schema.json](../../config/schema/session.schema.json).
