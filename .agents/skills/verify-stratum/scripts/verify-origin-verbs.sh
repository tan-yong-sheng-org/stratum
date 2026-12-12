#!/usr/bin/env bash
# verify-origin-verbs.sh - the local origin's shell verbs.
#
# The origin plugins are shell scripts whose exit codes are the contract
# the Go kit calls them with: 0 ok, 1 "no" (exists only), 2 error. These
# verbs are driven directly, the way the kit drives them.
#
# This feature lives in config/origins/local/origin.sh.

set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=harness.sh
STRATUM_VERIFY_SCRIPT=1 . "$SCRIPT_DIR/harness.sh"
# shellcheck source=lib.sh
. "$SCRIPT_DIR/lib.sh"

F=origin-verbs
ORIGIN="$FIXTURE/origins/local/origin.sh"

# exists is always true: the operator's machine is there.
expect_exit "$F" exists 0 -- bash "$ORIGIN" exists testbox

# list names the one machine.
expect_exit "$F" list 0 -- bash "$ORIGIN" list testbox
expect_stdout "$F" list "testbox"

# info reports the host facts.
expect_exit "$F" info 0 -- bash "$ORIGIN" info testbox
expect_stdout "$F" info "type: local"

# exec runs a command on the machine.
expect_exit "$F" exec 0 -- bash "$ORIGIN" exec testbox -- echo hello-origin
expect_stdout "$F" exec "hello-origin"

# push copies a file into place, and pull copies it back out.
printf 'payload\n' > "$RUN_DIR/payload.txt"
expect_exit "$F" push 0 -- bash "$ORIGIN" push testbox "$RUN_DIR/payload.txt" "$RUN_DIR/pushed.txt"
expect_file "$F" push "$RUN_DIR/pushed.txt" "payload"
expect_exit "$F" pull 0 -- bash "$ORIGIN" pull testbox "$RUN_DIR/pushed.txt" "$RUN_DIR/pulled.txt"
expect_file "$F" pull "$RUN_DIR/pulled.txt" "payload"

# create is refused: the machine already exists. Exit code 2 (error), not 1.
expect_exit "$F" create-refused 2 -- bash "$ORIGIN" create testbox
expect_stderr "$F" create-refused "cannot create machines"

# delete is refused: stratum does not destroy the operator's own host.
expect_exit "$F" delete-refused 2 -- bash "$ORIGIN" delete testbox
expect_stderr "$F" delete-refused "cannot delete a machine"

# exec with no command is an error, not a silent success.
expect_exit "$F" exec-empty 2 -- bash "$ORIGIN" exec testbox --
expect_stderr "$F" exec-empty "exec needs a command"

summary "$F"
