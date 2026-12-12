#!/usr/bin/env bash
# verify-status-doctor.sh - status, doctor, inventory and the lifecycle verbs.
#
# Proves the operator can ask what state the fleet is in, what to fix
# next, and what the provider account holds that the config does not.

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
# the operator can see: the local origin never creates machines.
expect_exit "$F" inventory 1 -- "$STRATUM_BIN" inventory "$FIXTURE"
expect_stdout "$F" inventory "missing"

# The local origin refuses the start/stop verbs it does not implement: an
# unknown answer must not look like a success.
expect_exit "$F" start-unsupported 1 -- "$STRATUM_BIN" start "$FIXTURE" --host testbox
expect_stderr "$F" start-unsupported "does not support"

summary "$F"
