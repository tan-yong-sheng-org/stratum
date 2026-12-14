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
  printf '%s\n' "$out" | grep -E '^\s+\[(PASS|FAIL)\]' || true
  line="$(printf '%s\n' "$out" | grep -E 'passed, [0-9]+ failed' | tail -1)"
  printf '%s\n' "$line"
  if printf '%s' "$line" | grep -qE ' 0 failed$'; then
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
