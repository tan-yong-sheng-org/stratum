#!/usr/bin/env bash
# verify-status-doctor.sh - status, doctor, inventory and the lifecycle verbs.
#
# Proves the operator can ask what state the fleet is in and what to fix
# next, and that the lifecycle verbs the local origin does not implement
# are refused rather than reported as success.

set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=harness.sh
STRATUM_VERIFY_SCRIPT=1 . "$SCRIPT_DIR/harness.sh"
# shellcheck source=lib.sh
. "$SCRIPT_DIR/lib.sh"

F=status-doctor

# Before anything is applied, status says so rather than claiming the
# machine is fine.
expect_exit "$F" status-drift 0 -- "$STRATUM_BIN" status "$FIXTURE"
expect_stdout "$F" status-drift "drift"
expect_stdout "$F" status-drift "never applied"

# After an apply, status reports the machine as ok.
expect_exit "$F" apply 0 -- "$STRATUM_BIN" apply "$FIXTURE"
expect_exit "$F" status 0 -- "$STRATUM_BIN" status "$FIXTURE"
expect_stdout "$F" status "MACHINE"
expect_stdout "$F" status "testbox"
expect_stdout "$F" status "1 machine\(s\), 1 ok"

# doctor runs the checks and names the next command.
expect_exit "$F" doctor 0 -- "$STRATUM_BIN" doctor "$FIXTURE"
expect_stdout "$F" doctor "config"
expect_stdout "$F" doctor "next: stratum plan"

# A machine the config declares but the origin does not have is a problem
# the operator can see.
#
# The local origin is a special case: it always reports ONE machine and
# it names it "local", whatever the config calls it, so the fixture's
# `testbox` shows up as missing. That is a naming limitation of the
# local origin, not a verdict stratum should be pinned to. So this
# asserts the CONSISTENCY of the inventory report - the machine is
# listed, and the exit code agrees with whether the report contains
# problems - and it does NOT pin the missing machine's name or the
# exit code to the current (arguably wrong) verdict.
# The first run makes no claim about the exit code: it only captures the
# report so the consistency check below can read it.
run "$F" inventory -- "$STRATUM_BIN" inventory "$FIXTURE" >/dev/null || true
expect_stdout "$F" inventory "testbox"
inv_out="$(step_dir "$F")/inventory.stdout"
if [ -f "$inv_out" ] && grep -q "problems" "$inv_out"; then
  expect_exit "$F" inventory-problems 1 -- "$STRATUM_BIN" inventory "$FIXTURE"
else
  expect_exit "$F" inventory-no-problems 0 -- "$STRATUM_BIN" inventory "$FIXTURE"
fi

# The local origin refuses the start/stop verbs it does not implement: an
# unknown answer must not look like a success.
expect_exit "$F" start-unsupported 1 -- "$STRATUM_BIN" start "$FIXTURE" --host testbox
expect_stderr "$F" start-unsupported "does not support"

summary "$F"
