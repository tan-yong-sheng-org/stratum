#!/usr/bin/env bash
# run-all.sh - run every feature script and print the totals.
#
# Usage: scripts/run-all.sh [--features "a b c"] [--strict]
#
# Every feature gets one verdict:
#
#   PASS     every check in the feature ran and passed.
#   FAIL     a check ran and failed.
#   BLOCKED  a check could not run here, and said why. A blocked check is
#             never counted as a passed check, so a feature that holds one
#             is never reported as PASS.
#
# Exit code 0 when no feature failed, 1 when any feature failed. With
# --strict a BLOCKED feature fails the run too: that is the mode for the
# checks that are meant to run everywhere.
#
# --features "a b c" runs only the named features. CI uses it to run the
# checks that need no credentials and no live account.

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

strict=0
want=""
while [ $# -gt 0 ]; do
  case "$1" in
    --features)
      shift
      if [ $# -eq 0 ]; then
        printf 'run-all: --features needs a list of feature names\n' >&2
        exit 2
      fi
      want="$1"
      shift
      ;;
    --features=*)
      want="${1#--features=}"
      shift
      ;;
    --strict)
      strict=1
      shift
      ;;
    -h|--help)
      printf 'usage: scripts/run-all.sh [--features "a b c"] [--strict]\n'
      exit 0
      ;;
    *)
      printf 'run-all: unknown argument: %s\n' "$1" >&2
      exit 2
      ;;
  esac
done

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

# The features to run. With no filter, that is every feature above. The
# filter is resolved before anything runs, so an unknown name is an
# error here rather than a silent omission later.
selected=("${FEATURES[@]}")
if [ -n "$want" ]; then
  want="${want//,/ }"
  selected=()
  for w in $want; do
    found=0
    for f in "${FEATURES[@]}"; do
      if [ "$f" = "$w" ]; then
        selected+=("$f")
        found=1
        break
      fi
    done
    if [ "$found" -eq 0 ]; then
      printf 'run-all: unknown feature: %s\n' "$w" >&2
      exit 2
    fi
  done
fi

overall=0
failed_features=0
blocked_features=0
declare -a results=()
declare -a verdicts=()

for f in "${selected[@]}"; do
  script="$SCRIPT_DIR/verify-$f.sh"
  if [ ! -x "$script" ]; then
    printf 'MISSING %s (%s is not executable)\n' "$f" "$script"
    overall=1
    failed_features=$((failed_features + 1))
    # The results table and the verdicts table list the same features, so
    # a feature whose script is missing is in both. A verdict with no
    # result row is a feature the reader cannot find.
    line="missing: $script is not executable"
    results+=("FAIL  $f  $line")
    verdicts+=("FAIL $f")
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
  # A blocked check is shown with its reason too, for the same reason:
  # "did not run" without a cause is not evidence.
  printf '%s\n' "$out" | grep -E '^\s+\[BLOCKED\]' || true
  line="$(printf '%s\n' "$out" | grep -E 'passed, [0-9]+ failed' | tail -1)"
  if [ -z "$line" ]; then
    # The feature exited before printing its tally. The captured output is
    # the only record of why, so it is printed rather than dropped - an
    # empty tally row would lose the cause.
    printf '%s\n' "$out" | grep -v -E '^\s+\[PASS\]' || true
    line="no tally: $f exited $code before its summary"
    tally="$line"
  else
    printf '%s\n' "$line"
    tally="$line"
  fi
  # The blocked count is read off the tally and taken off again, so the
  # rules below read exactly the tally they always read. The count is a
  # separate number on purpose: a check that did not run is not a pass,
  # so it must not hide inside the passed count.
  blocked_count="$(printf '%s' "$tally" | sed -nE 's/.*, ([0-9]+) blocked$/\1/p')"
  if [ -z "$blocked_count" ]; then
    blocked_count=0
  else
    tally="$(printf '%s' "$tally" | sed -E 's/, [0-9]+ blocked$//')"
  fi
  # A feature counts as ok only when its tally says 0 failed AND the
  # script itself exited 0. A script that prints "0 failed" and then
  # fails on the way out is not a pass. The optional skip tail is
  # accepted so a feature that reports "cannot run here" still parses:
  # its skips are printed above with their reasons.
  #
  # A skip TALLY has to be
  # backed by skip RECORDS. The count alone is a
  # claim: a feature that printed "0 failed, 3 skipped" with no [SKIP]
  # line and no reason would otherwise report success while claiming
  # coverage it never had, or while hiding a case that did not run.
  # The count and the records have to agree, and every record has to
  # carry a reason on the line after it.
  skip_count=0
  skip_records=0
  skip_reasons=0
  if printf '%s' "$tally" | grep -qE ' 0 failed, [0-9]+ skipped$'; then
    skip_count="$(printf '%s' "$tally" | sed -E 's/.* 0 failed, ([0-9]+) skipped$/\1/')"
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
      note=" (but $skip_records skip records were printed, not $skip_count)"
      line="$line$note"
      tally="$tally$note"
    elif [ "$skip_count" -gt 0 ] && [ "$skip_reasons" -lt "$skip_records" ]; then
      note=" (but $skip_reasons of $skip_records skips carry no reason)"
      line="$line$note"
      tally="$tally$note"
    fi
  fi
  if [ "$code" -eq 0 ] && printf '%s' "$tally" | grep -qE ' 0 failed(, [0-9]+ skipped)?$'; then
    verdict=PASS
  else
    verdict=FAIL
  fi
  # A blocked check is never a pass. The case did not run, so the
  # feature that holds it is reported as BLOCKED, never as PASS.
  if [ "$verdict" = PASS ] && [ "$blocked_count" -gt 0 ]; then
    verdict=BLOCKED
  fi
  case "$verdict" in
    PASS)    results+=("ok    $f  $line") ;;
    FAIL)    results+=("FAIL  $f  $line") ;;
    BLOCKED) results+=("BLOCKED  $f  $line") ;;
  esac
  verdicts+=("$verdict $f")
  if [ "$verdict" = FAIL ]; then
    overall=1
    failed_features=$((failed_features + 1))
  elif [ "$verdict" = BLOCKED ]; then
    blocked_features=$((blocked_features + 1))
    # --strict is for the checks that are meant to run everywhere: there,
    # a case that could not run is a hole in the check, so it fails.
    if [ "$strict" -eq 1 ]; then
      overall=1
    fi
  fi
done

printf '\n=== totals\n'
for line in "${results[@]}"; do
  printf '%s\n' "$line"
done

printf '\n=== verdicts\n'
for v in "${verdicts[@]}"; do
  printf '%s\n' "$v"
done

# The feature map is reported after the feature verdicts and does not
# change the exit code: a FAIL row in the map is a finding about
# stratum, not a broken check, so it is shown but never fails the run.
# The map script exits non-zero only when the harness itself could not
# run, and that is the one case that does fail the run.
#
# A filtered run asked for named features only. The map is a different
# axis and is not one of the names, so it is not run: a caller that asked
# for one feature does not get the whole fleet driven behind it.
printf '\n=== feature map\n'
map_script="$SCRIPT_DIR/verify-feature-map.sh"
if [ -n "$want" ]; then
  printf 'feature map: skipped, this run asked for named features only\n'
elif [ -x "$map_script" ]; then
  "$map_script" || overall=1
else
  printf 'feature map: MISSING (%s is not executable)\n' "$map_script"
  overall=1
fi

if [ "$failed_features" -gt 0 ]; then
  printf '\nsome features failed\n'
elif [ "$blocked_features" -gt 0 ]; then
  if [ "$strict" -eq 1 ]; then
    printf '\nno feature failed, but %d feature(s) were blocked and --strict counts a blocked feature as a failure\n' "$blocked_features"
  else
    printf '\nno feature failed; %d feature(s) were blocked, and a blocked feature is not a pass\n' "$blocked_features"
  fi
else
  printf '\nall features passed\n'
fi
exit "$overall"
