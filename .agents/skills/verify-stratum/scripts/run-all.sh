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
  exec
  ssh
  mcp
  origin-verbs
  probe
  probe-portability
  build-cache
  runner
  session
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
  # A skipped check is shown WITH ITS REASON, not reduced to a count.
  # The count alone does not say why the case did not run, and the
  # reason is the part a reader needs.
  printf '%s\n' "$out" | grep -A1 -E '^\s+\[SKIP\]' || true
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
  #
  # A skip TALLY has to be backed by skip RECORDS. The count alone is a
  # claim: a feature that printed "0 failed, 3 skipped" with no [SKIP]
  # line and no reason would otherwise report success while claiming
  # coverage it never had, or while hiding a case that did not run.
  # The count and the records have to agree, and every record has to
  # carry a reason on the line after it.
  skip_count=0
  skip_records=0
  skip_reasons=0
  if printf '%s' "$line" | grep -qE ' 0 failed, [0-9]+ skipped$'; then
    skip_count="$(printf '%s' "$line" | sed -E 's/.* 0 failed, ([0-9]+) skipped$/\1/')"
    # The records and their reasons are counted together, so a [SKIP]
    # line followed by a reason line is one record WITH a reason, and a
    # [SKIP] line followed by another [SKIP] line is a record with
    # none.
    #
    # A reason is an INDENTED line with content that is not another
    # check marker. The summary line is not indented, so it cannot pass
    # for a reason - otherwise a feature that skipped everything
    # without saying why would look like it had.
    skip_read="$(printf '%s\n' "$out" | awk '
      /^[[:space:]]*\[SKIP\]/ { pending = 1; records++; next }
      pending == 1 && /^[[:space:]]+[^[:space:]]/ && !/^[[:space:]]*\[(PASS|FAIL|SKIP)\]/ { reasons++; pending = 0 }
      END { printf "%d %d", records + 0, reasons + 0 }
    ')"
    skip_records="${skip_read%% *}"
    skip_reasons="${skip_read##* }"
    if [ "$skip_count" -ne "$skip_records" ]; then
      line="$line (but $skip_records skip records were printed, not $skip_count)"
    elif [ "$skip_count" -gt 0 ] && [ "$skip_reasons" -lt "$skip_records" ]; then
      line="$line (but $skip_reasons of $skip_records skips carry no reason)"
    fi
  fi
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
