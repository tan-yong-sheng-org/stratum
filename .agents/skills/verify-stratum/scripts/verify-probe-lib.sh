#!/usr/bin/env bash
# verify-probe-lib.sh - setup and assertions for verify-probe.sh.
#
# Usage: sourced by verify-probe.sh, never run on its own.
#
# This file knows HOW to run the probe and how to record a verdict. It
# knows nothing about any particular case: the cases, and what each one
# is a regression against, live in verify-probe.sh next to it.

set -uo pipefail

# SCRIPT_DIR stays the directory of the SCRIPT that sourced this file:
# verify-probe.sh sets it before sourcing, so both files resolve their
# sibling fixtures from the same place.
: "${SCRIPT_DIR:?verify-probe.sh must set SCRIPT_DIR before sourcing this}"

PROBE="${PROBE_OVERRIDE:-$SCRIPT_DIR/probe-shell-leak.sh}"
HARNESS="$SCRIPT_DIR/harness.sh"

# The check child that goes with the probe under test.
#
# The child is part of the probe: it is the thing that reports the
# process group. When PROBE_OVERRIDE points at an OLDER probe, the
# child from THIS directory would be a different implementation from
# the one that probe actually runs, and the suite would be comparing
# mismatched halves - the old probe against the new child - and would
# pass for the wrong reason. So the child is taken from the probe's
# own directory, and falls back to this one when the probe sits
# elsewhere.
PROBE_DIR="$(cd "$(dirname "$PROBE")" && pwd)"
CHILD="$PROBE_DIR/probe-child.sh"
[ -f "$CHILD" ] || CHILD="$SCRIPT_DIR/probe-child.sh"

# The repository root, so a mutated copy of the probe still builds the
# CLI from THIS repository. Four levels up from scripts/: scripts ->
# verify-stratum -> skills -> .agents -> the repository root.
REPO_ROOT="$(cd "$SCRIPT_DIR/../../../.." && pwd)"

PASS=0
FAIL=0

# A directory for the throwaway fixtures. It is NOT removed at the end:
# removing files needs approval, and a leftover temp directory is
# harmless next to a wrong verdict.
WORK="$(mktemp -d "${TMPDIR:-/tmp}/stratum-probe-regress.XXXXXX")"

# run_probe <out-file> <probe-script> <harness> [env assignments...]
#
# Runs the probe with stdout and stderr kept SEPARATE, because the
# probe's contract says the verdict appears on both streams. A test
# that only reads stdout would miss a verdict that was printed on the
# wrong stream.
run_probe() {
  rp_out="$1"
  rp_probe="$2"
  rp_harness="$3"
  shift 3
  # STRATUM_REPO is passed explicitly because a mutated copy of the
  # probe lives outside the skill directory, and the probe would
  # otherwise resolve the repo root relative to ITS OWN location and
  # point the harness at a directory that is not this repository.
  env STRATUM_REPO="$REPO_ROOT" "$@" bash "$rp_probe" "$rp_harness" > "$rp_out" 2> "$rp_out.err"
  return $?
}

# run_probe_with_child <out> <child-script> [env assignments...]
#
# Runs the probe with a SUBSTITUTE check child. The child is what
# reports the process group, so replacing it is how a test produces a
# child that reports the wrong group, or reports none, without
# touching the probe itself.
run_probe_with_child() {
  rp_out="$1"
  rp_child="$2"
  shift 2
  env STRATUM_REPO="$REPO_ROOT" CHILD_SCRIPT="$rp_child" "$@" \
    bash "$PROBE" "$HARNESS" > "$rp_out" 2> "$rp_out.err"
  return $?
}

check() {
  # check <name> <condition-result> <detail>
  if [ "$2" -eq 0 ]; then
    PASS=$((PASS + 1))
    printf '  [PASS] %s\n' "$1"
  else
    FAIL=$((FAIL + 1))
    printf '  [FAIL] %s\n' "$1"
    printf '         %s\n' "$3"
  fi
}

# check_grep <name> <pattern> <file> <detail>
#
# Asserts that the file contains the pattern.
#
# The grep status has to be captured HERE, not by the caller. `check`
# ends in a printf, so the `$?` after a `check` call is that call's
# status - always 0 - and never the grep's. An assertion written as
#
#   grep -q PATTERN FILE
#   check 'name' "$?"
#
# therefore asserts on the PREVIOUS check's status and can never fail:
# the suite would still report [PASS] for a probe that had stopped
# printing its verdict entirely. This helper runs the grep and asserts
# on what it actually returned.
check_grep() {
  if grep -q -- "$2" "$3" 2>/dev/null; then
    check "$1" 0 "$4"
  else
    check "$1" 1 "$4"
  fi
}

# check_no_grep <name> <pattern> <file> <detail>
#
# Asserts that the file does NOT contain the pattern.
check_no_grep() {
  if grep -q -- "$2" "$3" 2>/dev/null; then
    check "$1" 1 "$4"
  else
    check "$1" 0 "$4"
  fi
}
