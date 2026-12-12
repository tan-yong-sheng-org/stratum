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

log() { printf '%s\n' "$*"; }

# ok <feature-id> <step> <detail>
ok() {
  PASS=$((PASS + 1))
  printf '  [PASS] %s %s - %s\n' "$1" "$2" "$3"
}

# bad <feature-id> <step> <detail>
bad() {
  FAIL=$((FAIL + 1))
  printf '  [FAIL] %s %s - %s\n' "$1" "$2" "$3"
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
    return 0
  fi
  bad "$feature" "$step" "exit code $code, expected $want"
  return 1
}

# expect_stdout <feature-id> <step> <pattern> - the last run's stdout must match.
expect_stdout() {
  local feature="$1" step="$2" pattern="$3"
  local dir; dir="$(step_dir "$feature")"
  if grep -Eq -- "$pattern" "$dir/$step.stdout"; then
    ok "$feature" "$step" "stdout matches /$pattern/"
    return 0
  fi
  bad "$feature" "$step" "stdout does not match /$pattern/"
  return 1
}

# expect_stderr <feature-id> <step> <pattern>
expect_stderr() {
  local feature="$1" step="$2" pattern="$3"
  local dir; dir="$(step_dir "$feature")"
  if grep -Eq -- "$pattern" "$dir/$step.stderr"; then
    ok "$feature" "$step" "stderr matches /$pattern/"
    return 0
  fi
  bad "$feature" "$step" "stderr does not match /$pattern/"
  return 1
}

# expect_file <feature-id> <step> <path> <pattern>
expect_file() {
  local feature="$1" step="$2" path="$3" pattern="$4"
  if [ -f "$path" ] && grep -Eq -- "$pattern" "$path"; then
    ok "$feature" "$step" "$path contains /$pattern/"
    return 0
  fi
  bad "$feature" "$step" "$path missing or does not contain /$pattern/"
  return 1
}

# expect_no_file <feature-id> <step> <path>
expect_no_file() {
  local feature="$1" step="$2" path="$3"
  if [ ! -e "$path" ]; then
    ok "$feature" "$step" "$path is gone"
    return 0
  fi
  bad "$feature" "$step" "$path still exists"
  return 1
}

# summary <feature-id> - prints the feature's pass/fail tally.
summary() {
  printf '%s: %s passed, %s failed\n' "$1" "$PASS" "$FAIL"
  [ "$FAIL" -eq 0 ]
}
