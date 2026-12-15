#!/usr/bin/env bash
# run-all.sh - run every feature script and print the totals.
#
# Usage: scripts/run-all.sh
#
# Exit code 0 when every feature passed, 1 when any feature failed.

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

FEATURES=(
  config
  plan-apply
  status-doctor
  plugins-kit
  origin-verbs
  probe
  probe-portability
  build-cache
)

overall=0
declare -a results=()

for f in "${FEATURES[@]}"; do
  script="$SCRIPT_DIR/verify-$f.sh"
  if [ ! -x "$script" ]; then
    printf 'MISSING %s (%s is not executable)\n' "$f" "$script"
    overall=1
    continue
  fi
  printf '\n=== feature: %s\n' "$f"
  out="$("$script" 2>&1)"
  code=$?
  printf '%s\n' "$out" | grep -E '^\s+\[(PASS|FAIL)\]' || true
  line="$(printf '%s\n' "$out" | grep -E 'passed, [0-9]+ failed' | tail -1)"
  if [ -z "$line" ]; then
    # The feature exited before printing its tally. The captured output is
    # the only record of why, so it is printed rather than dropped - an
    # empty tally row would lose the cause.
    printf '%s\n' "$out" | grep -v -E '^\s+\[PASS\]' || true
    line="no tally: $f exited $code before its summary"
  else
    printf '%s\n' "$line"
  fi
  # A feature counts as ok only when its tally says 0 failed AND the
  # script itself exited 0. A script that prints "0 failed" and then
  # fails on the way out is not a pass. The optional skip tail is
  # accepted so a feature that reports "cannot run here" still parses:
  # its skips are printed above with their reasons.
  if [ "$code" -eq 0 ] && printf '%s' "$line" | grep -qE ' 0 failed(, [0-9]+ skipped)?$'; then
    results+=("ok    $f  $line")
  else
    overall=1
    results+=("FAIL  $f  $line")
  fi
done

printf '\n=== totals\n'
for line in "${results[@]}"; do
  printf '%s\n' "$line"
done

if [ "$overall" -eq 0 ]; then
  printf '\nall features passed\n'
else
  printf '\nsome features failed\n'
fi
exit "$overall"
