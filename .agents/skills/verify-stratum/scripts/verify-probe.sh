#!/usr/bin/env bash
# verify-probe.sh - regression tests for probe-shell-leak.sh itself.
#
# Usage: scripts/verify-probe.sh
#
# The probe is the check that says "sourcing harness.sh changes
# nothing". When the probe itself is wrong it does not fail loudly: it
# reports a clean harness as clean, or a leaking harness as clean, or
# a clean harness as a leak. Every case below is a way the probe was
# wrong at some point, kept so it cannot go back.
#
# The tests drive the real probe script as a child process and read its
# exit status and its two output streams. Nothing here mocks the probe:
# a mocked probe would only prove the mock works.
#
# This file is the runner: it sets up, hands over to the case files,
# and prints the tally. The cases are split by what they test, so each
# file stays small enough to change safely:
#
#   verify-probe-driving-cases.sh  how the probe starts its children
#   verify-probe-verdict-cases.sh  what the probe concludes
#
# The framework both case files use - running the probe, recording a
# verdict - lives in verify-probe-lib.sh.

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
. "$SCRIPT_DIR/verify-probe-lib.sh"

# The harness under test has to work before any case can mean
# anything. If it cannot, the suite stops with the harness's own
# complaint instead of reporting every case as a probe failure.
require_working_harness

# The case files are sourced, and a source that FAILS is a setup
# error, not a warning.
#
# Without this check a missing or syntax-broken case file is only a
# warning: the suite then prints "N passed, 0 failed" with FEWER cases
# than it should have run, and run-all.sh - which gates on "0 failed" -
# passes. A suite that silently runs half its cases is worse than one
# that stops, because the tally looks like a pass.
#
# The exit code is 2, not 1, so it reads as a setup failure rather than
# as a case that failed.
. "$SCRIPT_DIR/verify-probe-driving-cases.sh" || {
  printf 'verify-probe: cannot source verify-probe-driving-cases.sh\n' >&2
  exit 2
}
. "$SCRIPT_DIR/verify-probe-verdict-cases.sh" || {
  printf 'verify-probe: cannot source verify-probe-verdict-cases.sh\n' >&2
  exit 2
}
. "$SCRIPT_DIR/verify-probe-suite-cases.sh" || {
  printf 'verify-probe: cannot source verify-probe-suite-cases.sh\n' >&2
  exit 2
}

printf '\nprobe regression work dir: %s\n' "$WORK"
printf 'probe regression: %s passed, %s failed\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ]
