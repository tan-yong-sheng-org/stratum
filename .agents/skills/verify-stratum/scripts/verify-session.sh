#!/usr/bin/env bash
# verify-session.sh - the `stratum session` verbs, driven end to end.
#
# A session is a local record and an event stream. This script proves the
# record is written, that an input reaches the machine and lands in the
# stream, and that a SECOND process sees that input arrive - which is the
# point of the layer: a separate UI process observes a session and sends
# it input, over a record on disk, not over a held connection.
#
# The contract:
#   open -> a record with an id, a kind, a host and a command
#   list --json -> the record
#   show --json -> the record and its events
#   input -> the remote command runs with the input appended, the output
#     comes back on stdout, and the event is written to the stream
#   close -> a close event, and a later input is refused
#   an id that is not an id -> refused
#
# The fixture's testbox machine sits on the local origin, so every input
# here really runs on this host.

set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=harness.sh
STRATUM_VERIFY_SCRIPT=1 . "$SCRIPT_DIR/harness.sh"
# shellcheck source=lib.sh
. "$SCRIPT_DIR/lib.sh"

F=session

# The session verbs read the fleet from the config directory the
# environment names, not from a positional argument.
export STRATUM_CONFIG_DIR="$FIXTURE"

# open a session on the fixture's testbox machine. The command is echo,
# so the input comes back as the output and the event carries both.
expect_exit "$F" open 0 -- "$STRATUM_BIN" session open --host testbox --kind terminal --name verify --command=echo
expect_stdout "$F" open "^[0-9a-f]{12}$"

SID="$(head -n 1 "$(step_dir "$F")/open.stdout")"

# list --json carries the record.
expect_exit "$F" list 0 -- "$STRATUM_BIN" session list --json
expect_stdout "$F" list "\"id\": \"$SID\""
expect_stdout "$F" list "\"kind\": \"terminal\""
expect_stdout "$F" list "\"host\": \"testbox\""

# show --json carries the record and its events.
expect_exit "$F" show 0 -- "$STRATUM_BIN" session show "$SID" --json
expect_stdout "$F" show "\"type\": \"open\""

# A second process watches the same session. It only reads, and it sends
# nothing: the only way its log can carry an input event is if the
# process that sent the input wrote it to the shared record.
OBS_LOG="$RUN_DIR/observer.log"
(
  i=0
  while [ "$i" -lt 100 ]; do
    if "$STRATUM_BIN" session show "$SID" --json 2>/dev/null | grep -q '"type": "input"'; then
      break
    fi
    i=$((i + 1))
    sleep 0.1
  done
  "$STRATUM_BIN" session show "$SID" --json > "$OBS_LOG" 2>&1 || true
  exit 0
) &
OBS_PID=$!

# The input reaches the machine: the command runs with the input
# appended, and the output comes back on stdout.
expect_exit "$F" input 0 -- "$STRATUM_BIN" session input "$SID" hello world
expect_stdout "$F" input "hello world"

wait "$OBS_PID" || true
expect_file "$F" observer "$OBS_LOG" '"type": "input"'
expect_file "$F" observer "$OBS_LOG" 'hello world'

# close writes the close event and prints the id.
expect_exit "$F" close 0 -- "$STRATUM_BIN" session close "$SID"
expect_stdout "$F" close "$SID"

# A closed session takes no more input.
expect_exit "$F" input-closed 1 -- "$STRATUM_BIN" session input "$SID" again
expect_stderr "$F" input-closed "stratum: "

# An id that is not an id is refused, and no file outside the session
# directory is read.
expect_exit "$F" bad-id 1 -- "$STRATUM_BIN" session show ../../etc/passwd
expect_stderr "$F" bad-id "stratum: "

summary "$F"
