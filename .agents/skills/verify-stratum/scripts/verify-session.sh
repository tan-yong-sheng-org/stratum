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
#   open -> a record with an id, a kind, a host and a command, plus a
#     holder token; the token is the second line of the output
#   list --json -> the record, with the holder masked
#   show --json -> the record and its events
#   input -> the session's command runs with the words appended, the
#     output comes back on stdout, and the event is written to the stream
#   watch -> a second process sees the events arrive, live
#   take -> the holder rotates: the old token stops working
#   release -> the holder is dropped, so any client may drive the session
#   close -> a close event, and a later input is refused
#   an input from a client that does not hold the session -> ignored, and
#     it leaves no trace in the stream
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
expect_stdout "$F" open "^[0-9a-f]{16}$"

# The id is the first line and the holder token the second.
OPEN_OUT="$(step_dir "$F")/open.stdout"
SID="$(head -n 1 "$OPEN_OUT")"
HOLDER="$(sed -n 2p "$OPEN_OUT")"

# list --json carries the record. The holder is masked: the token is the
# key that drives the session, so only the verbs that mint one print it.
expect_exit "$F" list 0 -- "$STRATUM_BIN" session list --json
expect_stdout "$F" list "\"id\": \"$SID\""
expect_stdout "$F" list "\"kind\": \"terminal\""
expect_stdout "$F" list "\"holder\": \"\[redacted\]\""

# show --json carries the record and the events that are in it so far.
expect_exit "$F" show 0 -- "$STRATUM_BIN" session show "$SID" --json
expect_stdout "$F" show "\"type\": \"open\""

# A second process follows the stream. It writes to a file, because the
# point is that the events travel over the record on disk: there is no
# connection between the process that writes them and this one.
WATCH_LOG="$RUN_DIR/session-watch.jsonl"
WATCH_ERR="$RUN_DIR/session-watch.err"
printf 'cmd: %s\n' "$STRATUM_BIN session watch $SID --from 0 --json" > "$RUN_DIR/session-watch.cmd"
"$STRATUM_BIN" session watch "$SID" --from 0 --json > "$WATCH_LOG" 2> "$WATCH_ERR" &
WATCH_PID=$!

# An input from a client that does not hold the session is ignored: the
# command does not run and nothing is written to the stream.
expect_exit "$F" input-not-holder 1 -- "$STRATUM_BIN" session input "$SID" hello world
expect_stderr "$F" input-not-holder "held by another client"
expect_no_stdout "$F" input-not-holder "hello world"

# The holder drives the session: the session's command runs with the
# words appended, and the output comes back on stdout.
expect_exit "$F" input 0 -- "$STRATUM_BIN" session input "$SID" --holder "$HOLDER" hello world
expect_stdout "$F" input "hello world"

# The watcher is a separate process: it must have seen the input arrive
# while the session was still open.
live=0
for _ in $(seq 1 50); do
  if grep -q '"type":"input"' "$WATCH_LOG"; then
    live=1
    break
  fi
  sleep 0.1
done
if [ "$live" = 1 ]; then
  ok "$F" watch-live "a second process saw the input arrive in the stream"
else
  bad "$F" watch-live "the watch log carries no input event after 5s"
fi

# take rotates the holder: the old token stops working, the new one does.
expect_exit "$F" take 0 -- "$STRATUM_BIN" session take "$SID"
expect_stdout "$F" take "^[0-9a-f]{16}$"
NEW_HOLDER="$(sed -n 2p "$(step_dir "$F")/take.stdout")"

expect_exit "$F" input-old-holder 1 -- "$STRATUM_BIN" session input "$SID" --holder "$HOLDER" hello world
expect_stderr "$F" input-old-holder "held by another client"

expect_exit "$F" input-new-holder 0 -- "$STRATUM_BIN" session input "$SID" --holder "$NEW_HOLDER" hello world
expect_stdout "$F" input-new-holder "hello world"

# release drops the holder, so any client may drive the session again.
expect_exit "$F" release 0 -- "$STRATUM_BIN" session release "$SID" --holder "$NEW_HOLDER"
expect_exit "$F" input-after-release 0 -- "$STRATUM_BIN" session input "$SID" hello world
expect_stdout "$F" input-after-release "hello world"

# close ends the session and the watch with it.
expect_exit "$F" close 0 -- "$STRATUM_BIN" session close "$SID"
wait "$WATCH_PID" 2> /dev/null || true

# The stream carries the three inputs that were allowed and none of the
# two that were refused.
inputs="$(grep -c '"type":"input"' "$WATCH_LOG" || true)"
if [ "$inputs" = 3 ]; then
  ok "$F" stream "the stream carries 3 input events, and no trace of the 2 refused inputs"
else
  bad "$F" stream "the stream carries $inputs input events, want 3"
fi
if grep -q '"type":"close"' "$WATCH_LOG"; then
  ok "$F" stream-close "the stream carries the close event"
else
  bad "$F" stream-close "the stream carries no close event"
fi

# A closed session takes no more input.
expect_exit "$F" input-after-close 1 -- "$STRATUM_BIN" session input "$SID" hello world
expect_stderr "$F" input-after-close "closed"

# An id that is not an id is refused.
expect_exit "$F" bad-id 1 -- "$STRATUM_BIN" session show ../../etc/passwd

summary "$F"
