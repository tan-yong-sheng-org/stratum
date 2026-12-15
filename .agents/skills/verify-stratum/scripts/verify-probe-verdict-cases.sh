#!/usr/bin/env bash
# verify-probe-verdict-cases.sh - the cases that test what the probe
# CONCLUDES from what its children reported.
#
# Usage: sourced by verify-probe.sh, never run on its own.
#
# These cases are about the verdict text and the exit status: a
# harness that hangs at exit must be reported as a hang at exit, and a
# harness that aborts while being sourced must be reported as that
# abort and nothing else. A probe that reaches the right conclusion
# but labels it wrongly sends the reader to the wrong cause.
#
# The cases that test how the probe starts its check children live in
# verify-probe-driving-cases.sh.

# ---------------------------------------------------------------------------
# Case 9: a harness that hangs AT EXIT must be reported, and the probe
# must still finish.
#
# The fixture has to hang in the EXIT trap, not during the source. A
# fixture that blocks in the SOURCE reaches the source-bound kill
# instead, and the "hang at exit" branch is never reached at all - so
# the case would pass while the branch went untested. The fixture that
# blocks in the source is case 7's job, and case 7 asserts it.
# ---------------------------------------------------------------------------
printf '\n=== a harness that hangs at exit is reported\n'
run_probe "$WORK/hang.out" "$PROBE" "$FIXTURE_HANG_AT_EXIT" "SOURCE_BOUND=5" "RESOURCE_BOUND=5"
status=$?
check_grep 'a hanging harness produces a verdict' 'EXIT TRAP NOT CHECKED|LEAK DETECTED' \
  "$WORK/hang.out" "output was: $(tail -5 "$WORK/hang.out")"
check_grep 'a harness that hangs at exit is reported as a hang at exit' \
  '^LEAK: sourcing the harness twice makes the shell hang at exit$' \
  "$WORK/hang.out" "output was: $(tail -8 "$WORK/hang.out")"
check 'a hanging harness does not hang the probe' "$([ "$status" -ne 124 ] && echo 0 || echo 1)" "exit status was $status"

# ---------------------------------------------------------------------------
# Case 10: a harness whose source FAILS, but whose shell SURVIVES, must
# be reported once, as the abort it is.
#
# An aborting harness never reaches the end of the source, so it never
# prints "REACHED END". The probe used to read that absence as a
# separate failure AFTER sourcing, so one setup failure was reported
# twice: once as the abort, and once as a leak that happened once the
# source had returned. The abort is a setup failure, not a leak.
#
# The fixture here FAILS the source with a command, so the source
# returns non-zero and the shell survives. The fixture that TERMINATES
# the shell is case 10b's job: the two are different probe branches.
# ---------------------------------------------------------------------------
printf '\n=== a harness that aborts while being sourced is reported once\n'
run_probe "$WORK/abort.out" "$PROBE" "$FIXTURE_ABORT_COMMAND"
status=$?
check_grep 'an aborting harness is reported as an abort' \
  '^LEAK: the harness aborted while being sourced' \
  "$WORK/abort.out" "output was: $(tail -5 "$WORK/abort.out")"
check_no_grep 'an aborting harness is NOT also reported as a post-source failure' \
  'LEAK: the shell was aborted by a failing command after sourcing' \
  "$WORK/abort.out" "output was: $(tail -5 "$WORK/abort.out")"
check 'an aborting harness exits 1' "$([ "$status" -eq 1 ] && echo 0 || echo 1)" "exit status was $status"

# ---------------------------------------------------------------------------
# Case 10b: a harness that TERMINATES the sourcing shell must be
# reported as the termination it is.
#
# `exit 1` in the harness kills the shell outright, so the source line
# never returns and the child leaves its "source not finished" marker
# behind. The probe must say the harness terminated the shell - not
# that the source returned non-zero, because it did not return at all.
#
# This case exists because the two abort shapes are different: with
# only the surviving-shell fixture, the "terminated the shell" branch
# was never reached, and the suite passed without exercising it.
# ---------------------------------------------------------------------------
printf '\n=== a harness that terminates the sourcing shell is reported as that\n'
run_probe "$WORK/abort-exit.out" "$PROBE" "$FIXTURE_ABORT"
status=$?
check_grep 'a terminating harness is reported as terminating the shell' \
  '^LEAK: the harness terminated the shell while being sourced' \
  "$WORK/abort-exit.out" "output was: $(tail -5 "$WORK/abort-exit.out")"
check 'a terminating harness exits 1' "$([ "$status" -eq 1 ] && echo 0 || echo 1)" "exit status was $status"

# ---------------------------------------------------------------------------
# Case 11: a harness that turns on NOUNSET while being sourced must be
# reported as a nounset leak.
#
# The child turns nounset OFF before it sources anything, so the only
# way the child can report "NOUNSET ON" is a harness that turned it on.
# Without a fixture that really does that, the nounset branch of the
# verdict is dead code: deleting it leaves the suite green.
# ---------------------------------------------------------------------------
printf '\n=== a harness that turns on nounset is reported as a nounset leak\n'
run_probe "$WORK/nounset.out" "$PROBE" "$FIXTURE_NOUNSET"
status=$?
check_grep 'a nounset leak is reported as a nounset leak' \
  '^LEAK: the harness turned on nounset in the caller shell$' \
  "$WORK/nounset.out" "output was: $(tail -8 "$WORK/nounset.out")"
check_grep 'a nounset leak is reported on stderr too' \
  '^LEAK DETECTED: sourcing the harness changed the caller shell$' \
  "$WORK/nounset.out.err" "stderr was: $(tail -8 "$WORK/nounset.out.err")"
check 'a nounset leak exits 1' "$([ "$status" -eq 1 ] && echo 0 || echo 1)" "exit status was $status"

# ---------------------------------------------------------------------------
# Case 12: a harness that turns on PIPEFAIL while being sourced must be
# reported as a pipefail leak.
#
# The child's shell starts with pipefail OFF, so the probe sees a CHANGE
# and not a state the child was in already. Without a fixture that
# really turns pipefail on, the pipefail branch of the verdict is dead
# code: deleting it leaves the suite green.
# ---------------------------------------------------------------------------
printf '\n=== a harness that turns on pipefail is reported as a pipefail leak\n'
run_probe "$WORK/pipefail.out" "$PROBE" "$FIXTURE_PIPEFAIL"
status=$?
check_grep 'a pipefail leak is reported as a pipefail leak' \
  '^LEAK: the harness changed pipefail in the caller shell$' \
  "$WORK/pipefail.out" "output was: $(tail -8 "$WORK/pipefail.out")"
check_grep 'a pipefail leak is reported on stderr too' \
  '^LEAK DETECTED: sourcing the harness changed the caller shell$' \
  "$WORK/pipefail.out.err" "stderr was: $(tail -8 "$WORK/pipefail.out.err")"
check 'a pipefail leak exits 1' "$([ "$status" -eq 1 ] && echo 0 || echo 1)" "exit status was $status"
