#!/usr/bin/env bash
# lib.sh - shared helpers for the stratum verification harness.
#
# Sourced by the feature scripts. Every helper that runs a command records
# the command, its stdout, its stderr and its exit code as evidence, so a
# reader can check a claim without re-running anything.
#
# Environment contract (set by harness.sh, may be overridden by the reader):
#   STRATUM_REPO      repo root under test
#   RUN_DIR           scratch dir for this run (fixtures, binary)
#   EVIDENCE_DIR      where proof artifacts are written (survives cleanup)
#   STRATUM_BIN       the built binary
#   FIXTURE           the fixture config directory
#   FIXTURE_HOME      the fake HOME the CLI runs against
#   MARKER_DIR        where the marker component's side effect lands
#   RUN_ID            a unique id for this run

set -euo pipefail

: "${STRATUM_REPO:?STRATUM_REPO must be set}"
: "${RUN_DIR:?RUN_DIR must be set}"
: "${EVIDENCE_DIR:?EVIDENCE_DIR must be set}"
: "${STRATUM_BIN:?STRATUM_BIN must be set}"
: "${FIXTURE:?FIXTURE must be set}"
: "${FIXTURE_HOME:?FIXTURE_HOME must be set}"
: "${MARKER_DIR:?MARKER_DIR must be set}"
: "${RUN_ID:?RUN_ID must be set}"

PASS=0
FAIL=0
BLOCKED=0

log() { printf '%s\n' "$*"; }

# ok <feature-id> <step> <detail>
ok() {
  PASS=$((PASS + 1))
  printf '  [PASS] %s %s - %s\n' "$1" "$2" "$3"
}

# bad <feature-id> <step> <detail>
# Records the failure and returns 0. An assertion helper must never abort
# the feature script under `set -e`: a failed assertion is a finding to
# report, not a reason to stop testing the rest.
bad() {
  FAIL=$((FAIL + 1))
  printf '  [FAIL] %s %s - %s\n' "$1" "$2" "$3"
  return 0
}

# blocked <feature-id> <step> <detail>
# Records a check that could not run here.
#
# It is neither a pass nor a failure: the case did not run, and the detail
# says why. A blocked case is never counted as a passed case, so a feature
# that reports one is reported as BLOCKED and never as PASS.
blocked() {
  BLOCKED=$((BLOCKED + 1))
  printf '  [BLOCKED] %s %s - %s\n' "$1" "$2" "$3"
  return 0
}

# step_dir <feature-id> - the evidence directory for one feature.
step_dir() { printf '%s/%s' "$EVIDENCE_DIR" "$1"; }

# run <feature-id> <step> -- <cmd...>
# Runs the command, captures stdout/stderr/exit code into the evidence dir,
# echoes stdout, and returns the command's exit code.
run() {
  local feature="$1" step="$2"; shift 2
  [ "${1:-}" = "--" ] && shift
  local dir; dir="$(step_dir "$feature")"
  mkdir -p "$dir"
  local out="$dir/$step.stdout" err="$dir/$step.stderr"
  {
    printf 'cmd: %s\n' "$*"
    printf 'cwd: %s\n' "$PWD"
  } > "$dir/$step.cmd"
  set +e
  "$@" > "$out" 2> "$err"
  local code=$?
  set -e
  printf 'exit: %s\n' "$code" > "$dir/$step.exit"
  cat "$out"
  return $code
}

# expect_exit <feature-id> <step> <want> -- <cmd...>
expect_exit() {
  local feature="$1" step="$2" want="$3"; shift 3
  [ "${1:-}" = "--" ] && shift
  local code=0
  run "$feature" "$step" -- "$@" || code=$?
  if [ "$code" = "$want" ]; then
    ok "$feature" "$step" "exit code $code (expected $want)"
  else
    bad "$feature" "$step" "exit code $code, expected $want"
  fi
  return 0
}

# expect_stdout <feature-id> <step> <pattern> - the last run's stdout must match.
expect_stdout() {
  local feature="$1" step="$2" pattern="$3"
  local dir; dir="$(step_dir "$feature")"
  if [ ! -f "$dir/$step.stdout" ]; then
    bad "$feature" "$step" "$step.stdout was never written"
  elif grep -Eq -- "$pattern" "$dir/$step.stdout"; then
    ok "$feature" "$step" "stdout matches /$pattern/"
  else
    bad "$feature" "$step" "stdout does not match /$pattern/"
  fi
  return 0
}

# expect_no_stdout <feature-id> <step> <pattern> - the last run's stdout must
# NOT match. Used for the control half of a pair: an assertion that
# something is reported needs a matching assertion that the opposite is
# not reported in a case where it should not be.
expect_no_stdout() {
  local feature="$1" step="$2" pattern="$3"
  local dir; dir="$(step_dir "$feature")"
  local status=0
  if [ ! -f "$dir/$step.stdout" ]; then
    bad "$feature" "$step" "$step.stdout was never written"
    return 0
  fi
  # Only status 1 means "no match". A malformed pattern or an unreadable
  # file exits 2, and counting that as a successful non-match would let a
  # typo in an assertion make the suite pass.
  grep -Eq -- "$pattern" "$dir/$step.stdout" || status=$?
  case "$status" in
    0) bad "$feature" "$step" "stdout matches /$pattern/, and it should not" ;;
    1) ok "$feature" "$step" "stdout does not match /$pattern/" ;;
    *) bad "$feature" "$step" "grep failed (status $status) while checking stdout" ;;
  esac
  return 0
}

# expect_no_stderr <feature-id> <step> <pattern> - the last run's stderr must
# NOT match. The mirror of expect_no_stdout: only status 1 counts as a
# non-match, so a malformed pattern fails instead of passing.
expect_no_stderr() {
  local feature="$1" step="$2" pattern="$3"
  local dir; dir="$(step_dir "$feature")"
  local status=0
  if [ ! -f "$dir/$step.stderr" ]; then
    bad "$feature" "$step" "$step.stderr was never written"
    return 0
  fi
  grep -Eq -- "$pattern" "$dir/$step.stderr" || status=$?
  case "$status" in
    0) bad "$feature" "$step" "stderr matches /$pattern/, and it should not" ;;
    1) ok "$feature" "$step" "stderr does not match /$pattern/" ;;
    *) bad "$feature" "$step" "grep failed (status $status) while checking stderr" ;;
  esac
  return 0
}

# expect_stderr <feature-id> <step> <pattern>
expect_stderr() {
  local feature="$1" step="$2" pattern="$3"
  local dir; dir="$(step_dir "$feature")"
  if [ ! -f "$dir/$step.stderr" ]; then
    bad "$feature" "$step" "$step.stderr was never written"
  elif grep -Eq -- "$pattern" "$dir/$step.stderr"; then
    ok "$feature" "$step" "stderr matches /$pattern/"
  else
    bad "$feature" "$step" "stderr does not match /$pattern/"
  fi
  return 0
}

# expect_file <feature-id> <step> <path> <pattern>
expect_file() {
  local feature="$1" step="$2" path="$3" pattern="$4"
  if [ -f "$path" ] && grep -Eq -- "$pattern" "$path"; then
    ok "$feature" "$step" "$path contains /$pattern/"
  else
    bad "$feature" "$step" "$path missing or does not contain /$pattern/"
  fi
  return 0
}

# expect_no_file <feature-id> <step> <path>
expect_no_file() {
  local feature="$1" step="$2" path="$3"
  if [ ! -e "$path" ]; then
    ok "$feature" "$step" "$path is gone"
  else
    bad "$feature" "$step" "$path still exists"
  fi
  return 0
}

# summary <feature-id> - prints the feature's pass/fail tally.
summary() {
  if [ "$BLOCKED" -gt 0 ]; then
    # The blocked count is in the tally only when there is one, so a
    # feature with nothing blocked prints exactly the tally it always
    # printed, and every reader of that line keeps working.
    printf '%s: %s passed, %s failed, %s blocked\n' "$1" "$PASS" "$FAIL" "$BLOCKED"
  else
    printf '%s: %s passed, %s failed\n' "$1" "$PASS" "$FAIL"
  fi
  [ "$FAIL" -eq 0 ]
}
