#!/usr/bin/env bash
# verify-probe-suite-cases.sh - the cases that test the SUITE itself.
#
# Usage: sourced by verify-probe.sh, never run on its own.
#
# These cases are about the runner, not about the probe. A suite that
# cannot report its own breakage is a suite whose green means nothing:
# every other case in this directory could be skipped, or could fail
# to load, and the tally would still say "0 failed".
#
# The cases drive a COPY of the skill directory, so the real one is
# never modified and never left in a broken state.

# The suite under test, copied into the scratch directory.
#
# The copy is what makes the case honest: the case breaks a file IN
# THE COPY and runs the copy's runner, so the real skill directory
# keeps its contents.
suite_copy() {
  sc_dst="$1"
  mkdir -p "$sc_dst/scripts"
  cp "$SCRIPT_DIR"/*.sh "$sc_dst/scripts/" || return 1
  # The docs are not needed to run the suite, but the copy is a
  # directory, not a file, so the layout is kept.
  mkdir -p "$sc_dst/features"
  [ -d "$SCRIPT_DIR/../features" ] && cp "$SCRIPT_DIR/../features"/*.md "$sc_dst/features/" 2>/dev/null
  # The copy's own suite-cases file is STUBBED OUT.
  #
  # Without this the copy would run this file, which would copy the
  # suite again, which would run this file again - forever. The stub
  # keeps the copy's structure (the runner still sources the file, and
  # the file still loads) while doing nothing, so the copy exercises
  # the driving and verdict cases and this case checks the RUNNER's
  # handling of a case file that will not load.
  printf '# stubbed: the suite-cases file is not run inside a copy of the suite\n' \
    > "$sc_dst/scripts/verify-probe-suite-cases.sh"
  return 0
}

# run_suite_copy <dir> <out-file>
#
# Runs the copied suite. STRATUM_REPO_OVERRIDE points it at the REAL
# repository root: a copy four levels up from <scratch> is not this
# repository, so without the override every case in the copy fails for
# a reason that has nothing to do with the case.
#
# TMPDIR is pointed at THIS suite's work directory, so the copy's own
# scratch and fixture directories stay under it. Left alone, the copy
# inherits the shared temp directory and scatters its leftovers
# there, where nobody can tell them from any other run's.
run_suite_copy() {
  ( cd "$1" && TMPDIR="$WORK" STRATUM_REPO_OVERRIDE="$REPO_ROOT" bash scripts/verify-probe.sh ) > "$2" 2>&1
  return $?
}

# suite_copy_or_stop <dir>
#
# A failed copy is a SETUP failure, not a case result. Without this the
# case would carry on against a directory that was never made, and
# report a misleading result instead of stopping.
suite_copy_or_stop() {
  if ! suite_copy "$1"; then
    printf 'verify-probe: cannot copy the suite into %s\n' "$1" >&2
    exit 2
  fi
}

# ---------------------------------------------------------------------------
# Case 13: a case file that fails to load must STOP the suite.
#
# The runner sources the case files. A source that FAILS is only a
# warning by default, so a missing or syntax-broken case file leaves
# the suite with fewer cases than it should have run - and the tally
# still says "N passed, 0 failed". run-all.sh gates on "0 failed", so
# the whole suite passes with a case file broken.
#
# The runner must exit 2, a SETUP error, not 0.
#
# The control is in the same run and DISAGREES: the same copy, with
# its case files intact, must run and report its cases.
# ---------------------------------------------------------------------------
printf '\n=== a case file that fails to load stops the suite\n'

suite_copy_or_stop "$WORK/suite-good"
good_out="$WORK/suite-good.out"
run_suite_copy "$WORK/suite-good" "$good_out"
good_status=$?
check 'an intact suite copy runs its cases' \
  "$([ "$good_status" -eq 0 ] && echo 0 || echo 1)" "exit status was $good_status"
check_grep 'an intact suite copy reports a case count' \
  '^probe regression: [0-9]+ passed, 0 failed$' \
  "$good_out" "output was: $(tail -5 "$good_out")"

suite_copy_or_stop "$WORK/suite-broken"
# The case file is made unloadable: a syntax error makes the source
# fail, which is the case the runner has to notice.
printf '\nthis is not valid shell (\n' > "$WORK/suite-broken/scripts/verify-probe-driving-cases.sh"
broken_out="$WORK/suite-broken.out"
run_suite_copy "$WORK/suite-broken" "$broken_out"
broken_status=$?
check 'a suite with an unloadable case file exits 2' \
  "$([ "$broken_status" -eq 2 ] && echo 0 || echo 1)" "exit status was $broken_status"
check_grep 'a suite with an unloadable case file says so' \
  'cannot source verify-probe-driving-cases\.sh' \
  "$broken_out" "output was: $(tail -5 "$broken_out")"
check_no_grep 'a broken suite does not print a passing tally' \
  '^probe regression: [0-9]+ passed, 0 failed$' \
  "$broken_out" "output was: $(tail -5 "$broken_out")"

# A MISSING case file is the same failure, and it must also stop the
# suite rather than run fewer cases quietly.
suite_copy_or_stop "$WORK/suite-missing"
rm -f "$WORK/suite-missing/scripts/verify-probe-verdict-cases.sh"
missing_out="$WORK/suite-missing.out"
run_suite_copy "$WORK/suite-missing" "$missing_out"
missing_status=$?
check 'a suite with a missing case file exits 2' \
  "$([ "$missing_status" -eq 2 ] && echo 0 || echo 1)" "exit status was $missing_status"
check_grep 'a suite with a missing case file says so' \
  'cannot source verify-probe-verdict-cases\.sh' \
  "$missing_out" "output was: $(tail -5 "$missing_out")"
