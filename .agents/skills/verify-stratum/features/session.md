# Sessions

A session is a named, long-lived interaction with one machine: a
`terminal`, an `agent`, a `browser` or a `device` session. stratum does
not own the byte path of whatever runs on the machine - the session is
a record on disk plus an event stream, written under the config
directory (`<config-dir>/sessions/<id>.json` and
`<id>.events.jsonl`), so a separate process can watch and drive it
while the process that opened it is gone.

One client drives a session at a time. `session open` and `session
take` print a holder token; a client that does not hold the session
cannot drive it, and its input is ignored - the command does not run
and nothing is written to the stream. The holder token is masked
(`[redacted]`) everywhere except the verbs that mint one.

The verbs read the fleet from `$STRATUM_CONFIG_DIR`, not from a
positional directory argument. The fixture's `testbox` machine sits on
the `local` origin, so every input here really runs on this host.

## Sub-features

- `session-open` records a session and prints its id (12 hex chars) and
  its holder token (16 hex chars) on two lines. (fake)
- `session-list` `session list --json` shows the record with the holder
  masked as `[redacted]`. (fake)
- `session-show` `session show <id> --json` shows the record and its
  events, starting with the `open` event. (fake)
- `session-input` `session input <id> --holder TOKEN <words>` runs the
  session's command with the words appended, returns the output on
  stdout and writes an `input` event to the stream. (fake)
- `session-watch` a second `stratum session watch` process sees the
  events arrive live - the proof that the stream travels over the
  record on disk, not over a held connection. (fake)
- `session-take` `session take <id>` rotates the holder: the old token
  is refused, the new one works. (fake)
- `session-release` `session release <id> --holder TOKEN` drops the
  holder, so any client may drive the session again. (fake)
- `session-close` `session close <id>` writes a `close` event and ends
  the watch; a later input is refused. (fake)
- `session-not-holder` an input from a client that does not hold the
  session exits `1` with `held by another client`, runs nothing and
  leaves no trace in the stream. (fake)
- `session-bad-id` an id that is not a session id (`../../etc/passwd`)
  is refused before anything is read. (fake)
- `session-kinds-agent-browser-device` `agent`, `browser` and `device`
  kinds exist and have default commands (`pi --mode json -p`,
  `agent-device --platform web`); `device` has no default command, so
  `session open` without `--command` for it fails. The script only opens
  `terminal` sessions; the other kinds are `not built` as checks.
- `session-live` the same verbs against a real provider account: `live`
  has no script and no non-`local` fixture origin, so this is `not
  built` as a check.

## How to get to it (user POV)

- `stratum session open --host NAME --kind KIND --name LABEL
  [--command ARG]... [--ttl DURATION] [--json]`
- `stratum session list [--json]`
- `stratum session show <id> [--json]`
- `stratum session input <id> [--holder TOKEN] [--json] [--] <arg>...`
- `stratum session watch <id> [--from SEQ] [--once] [--timeout DURATION]
  [--json]`
- `stratum session take <id> [--json]`
- `stratum session release <id> --holder TOKEN [--json]`
- `stratum session close <id> [--holder TOKEN] [--json]`

`--kind` is one of `terminal`, `agent`, `browser`, `device`. `open`
prints the id on the first line and the holder token on the second;
every other verb that mints a token (`take`) does the same. `--command`
adds one word to the argv each time it is given; the first literal `--`
ends the flags and the words after it join the command. Without
`--command`, the kind's default command is used - `bash -lc` for
`terminal`, `pi --mode json -p` for `agent`, `agent-device --platform
web` for `browser` - and `device` has none, so opening a `device`
session without `--command` is refused. An input's words are appended
to the command: joined into one line for `terminal` and `agent`, kept
as separate argv words for `browser` and `device`.

## Driving it with stratum

Preconditions:

- `scripts/harness.sh` has run and the fixture is at `$FIXTURE`.
- `STRATUM_CONFIG_DIR` is exported as `$FIXTURE` (the script does this;
  a hand-driven session needs `STRATUM_CONFIG_DIR="$FIXTURE"` in front
  of every command, plus `HOME="$FIXTURE_HOME"`).
- `STRATUM_BIN` points at the built binary.

Recipe (`scripts/verify-session.sh`):

- **Open.** `stratum session open --host testbox --kind terminal
  --name verify --command=echo`. Expected: exit `0`; stdout line 1 is
  12 lowercase hex chars (the id), line 2 is 16 lowercase hex chars
  (the holder token).
- **List.** `stratum session list --json`. Expected: exit `0`; stdout
  contains `"id": "<sid>"`, `"kind": "terminal"` and
  `"holder": "[redacted]"` - the token is masked outside the verbs
  that mint it.
- **Show.** `stratum session show <sid> --json`. Expected: exit `0`;
  stdout contains `"type": "open"`.
- **Watch (second process).** Start `stratum session watch <sid> --from
  0 --json` in the background, writing to a file. Expected: after the
  inputs below, the log carries `"type":"input"` events - the events
  travel over the record on disk; there is no connection between the
  writer and the watcher.
- **Input from a non-holder.** `stratum session input <sid> hello
  world` with no `--holder`. Expected: exit `1`, stderr contains
  `held by another client`, and stdout does not echo the words.
- **Input as holder.** `stratum session input <sid> --holder <token>
  hello world`. Expected: exit `0`; stdout contains `hello world` (the
  `echo` command ran with the words appended). The watcher sees the
  `input` event arrive while the session is still open.
- **Take.** `stratum session take <sid>`. Expected: exit `0`; stdout
  line 2 is a new 16-hex token. The old token is then refused
  (`held by another client`); the new token drives the session.
- **Release.** `stratum session release <sid> --holder <new-token>`.
  Expected: exit `0`. A following `session input <sid> hello world`
  with no holder exits `0` and echoes `hello world` - the session is
  open to any client again.
- **Close.** `stratum session close <sid>`. Expected: exit `0`; the
  watcher exits on its own. The stream carries a `close` event, and
  exactly 3 `input` events - the three allowed inputs; the two refused
  inputs (non-holder, old-holder) left no trace.
- **Input after close.** `stratum session input <sid> hello world`.
  Expected: exit `1`, stderr contains `closed`.
- **Bad id.** `stratum session show ../../etc/passwd`. Expected: exit
  `1`; the id fails `ValidID` (lowercase hex only, max 64 chars) before
  any file is read.

## Gotchas

- The verbs take the config directory from `STRATUM_CONFIG_DIR`, not a
  positional `[dir]`. `session open` has no directory argument at all;
  a recipe that passes one fails as an unexpected argument. The script
  exports `STRATUM_CONFIG_DIR="$FIXTURE"` once for the whole run.
- The holder token is the coordination key, not a secret against a
  local reader: it sits in the record in the config directory. Only
  the holder may drive the session; `take` needs no token (a takeover
  is the recovery path for a dead client) and rotates it; `release`
  and `close` honor `--holder` when the session has one.
- `list`, `show`, `take`, `release` and `close` print (or JSON-print)
  the record with the holder masked as `[redacted]`; only `open` and
  `take` print the raw token. A recipe that greps `list --json` output
  for the token finds the mask, by design.
- A session record lives under `<config-dir>/sessions/`; a watch is a
  poll of that file (200 ms), so a watcher sees an event within a
  fraction of a second, not instantly. The script polls for up to 5 s.
- `watch` exits when it sees the `close` event or when the record's
  state is closed; `--once` prints what is there and returns;
  `--timeout` bounds the wait. A watcher started after `close` still
  sees the whole stream from `--from 0`.
- Input timing: `session input` has a 120-second bound
  (`sessionInputTimeout`), the same as the exec verb's default; an
  agent session's captured output is capped at 4 MiB, other kinds at
  the exec default.
- `device` sessions have no default command: `session open --kind
  device` without `--command` fails with `a device session has no
  command to run yet`. `agent` and `browser` defaults name real vendor
  binaries (`pi`, `agent-device`) that the fixture does not provide, so
  opening those kinds locally only proves the record is written - the
  command itself cannot run here.
- The `live` label has no coverage: every case here is `fake` - the
  `local` origin runs the session's command on this host, which proves
  stratum's record/stream/holder plumbing but nothing about a remote
  machine's session. Do not report a `fake` pass as live-verified.
