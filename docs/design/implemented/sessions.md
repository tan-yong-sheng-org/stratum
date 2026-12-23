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

The decision is in
[`../../adr/ADR-017-session-record-and-event-stream.md`](../../adr/ADR-017-session-record-and-event-stream.md).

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
| `kind` | string | `browser`, `device`, `terminal` or `agent` |
| `name` | string | the label the operator picked |
| `host` | string | the machine the session is on |
| `command` | array of strings | the argv prefix that input is appended to; may be empty |
| `state` | string | `open` or `closed` |
| `created_at` | string | RFC 3339 UTC |
| `updated_at` | string | RFC 3339 UTC, the last time the session moved |

The record as it was written when the session opened:

```json
{
  "id": "c8479c502b38",
  "kind": "browser",
  "name": "demo",
  "host": "box",
  "command": [
    "/bin/echo"
  ],
  "state": "open",
  "created_at": "2026-12-23T15:01:54Z",
  "updated_at": "2026-12-23T15:01:54Z"
}
```

## The event stream

One line per event, appended to `<id>.events.jsonl`. The stream is
append only: a reader can follow it while it grows.

| field | type | what it is |
| --- | --- | --- |
| `time` | string | RFC 3339 UTC |
| `type` | string | `open`, `input`, `close` or `error` |
| `command` | array of strings | the argv that was run; only for `input` and `error` |
| `exit_code` | number | the command's exit status; only for `input` |
| `stdout` | string | what the command printed; only for `input` |
| `stderr` | string | what the command printed on stderr; only for `input` and `error` |
| `truncated` | boolean | the output hit the exec path's cap; only for `input` |

`exit_code` and `truncated` are omitted when they do not apply, so an
`open` event is only a time and a type, and an `input` event always
carries its exit code - including the zero that says the command
worked.

The three lines of this session's stream, as they sit on disk:

```
{"time":"2026-12-23T15:01:54Z","type":"open"}
{"time":"2026-12-23T15:02:07Z","type":"input","command":["/bin/echo","hello","world"],"exit_code":0,"stdout":"hello world\n","truncated":false}
{"time":"2026-12-23T15:02:07Z","type":"close"}
```

An `error` event is written when the command could not be run at all: the
machine is not in the config, the origin refused, the config does not
validate. Its `stderr` says why, and the CLI also fails, so the failure
is not only in the stream.

## The commands

```
stratum session open --host NAME --kind KIND --name LABEL [--command ARG]
stratum session list [--json]
stratum session show <id> [--json]
stratum session input <id> <arg>...
stratum session close <id>
```

`open` writes the record and the `open` event and prints the new id.
`--command` may be repeated, and each one adds a word to the argv, so
`--command agent-browser --command=--session --command demo` records
`["agent-browser", "--session", "demo"]`. A word that starts with a dash
is written inline (`--command=--session`), because a value that looks
like a flag is refused. The first literal `--` ends the flags, and the
words after it join the argv.

`input` runs `record.command` with the given words appended, on
`record.host`, through the exec path. The words after the id are argv,
even when they start with a dash; a leading `--` is the separator and is
dropped. The command is bounded by the exec path's own limits: 64 KiB per
stream, and 120 seconds for one input. The remote's stdout and stderr
go to the matching streams, and the remote's exit code becomes the
CLI's, the way `stratum exec` does it. An input to a closed session is
refused.

`close` appends the `close` event and marks the record closed. Closing a
closed session writes nothing new, so a retried close is not a second
event in the stream.

## What the commands print

`stratum session list --json` prints a JSON array of the records, newest
first:

```
[
  {
    "id": "c8479c502b38",
    "kind": "browser",
    "name": "demo",
    "host": "box",
    "command": [
      "/bin/echo"
    ],
    "state": "open",
    "created_at": "2026-12-23T15:01:54Z",
    "updated_at": "2026-12-23T15:01:54Z"
  }
]
```

`stratum session show <id> --json` prints the record and its event
stream:

```
{
  "session": {
    "id": "c8479c502b38",
    "kind": "browser",
    "name": "demo",
    "host": "box",
    "command": [
      "/bin/echo"
    ],
    "state": "open",
    "created_at": "2026-12-23T15:01:54Z",
    "updated_at": "2026-12-23T15:02:07Z"
  },
  "events": [
    {
      "time": "2026-12-23T15:01:54Z",
      "type": "open"
    },
    {
      "time": "2026-12-23T15:02:07Z",
      "type": "input",
      "command": [
        "/bin/echo",
        "hello",
        "world"
      ],
      "exit_code": 0,
      "stdout": "hello world\n",
      "truncated": false
    }
  ]
}
```

Without `--json`, `list` prints a table of the records and `show` prints
the record's fields and its events:

```
$ stratum session list
ID            KIND     NAME  HOST  STATE   CREATED               UPDATED
c8479c502b38  browser  demo  box   closed  2026-12-23T15:01:54Z  2026-12-23T15:02:07Z

$ stratum session show c8479c502b38
id       c8479c502b38
kind     browser
name     demo
host     box
state    closed
command  /bin/echo
created  2026-12-23T15:01:54Z
updated  2026-12-23T15:02:07Z

events
TIME                  TYPE   EXIT  COMMAND
2026-12-23T15:01:54Z  open   -     -
2026-12-23T15:02:07Z  input  0     /bin/echo hello world
2026-12-23T15:02:07Z  close  -     -
```

## What is not there

- stratum does not hold a session open. It records what it was asked to
  do and what came back; the bytes belong to the machine and to whoever
  is driving them.
- `session open` does not check that the machine exists. The record says
  which machine the session is on; the machine is checked when the first
  input runs.
- There is no way to delete a session. A record and its stream are files
  in the config directory, and the operator can remove them by hand.
- The stream is never compacted, and there is no cursor in it.
