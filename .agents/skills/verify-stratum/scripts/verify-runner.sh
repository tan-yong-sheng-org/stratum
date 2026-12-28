#!/usr/bin/env bash
# verify-runner.sh - regression tests for the RUNNER that drives the other
# feature scripts.
#
# Usage: scripts/verify-runner.sh
#
# run-all.sh and verify-probe-lib.sh are the machinery the other
# feature scripts sit on. A defect in them is invisible in the tally of
# the features they drive: the features still pass, because the
# machinery quietly under-reports. These cases drive the machinery
# directly.
#
# Three defects of that shape, all found by automated review:
#
#   1. The skip tail was trusted on its own. A feature that printed
#      "0 failed, 3 skipped" with no [SKIP] record and no reason was
#      reported as a pass, so a feature claiming coverage it never had
#      - or hiding a case that did not run - looked clean.
#   2. The [SKIP] lines were dropped from the output, so the tally
#      said "4 skipped" without showing which checks and why.
#   3. A case that set PATH to an empty directory hid the `timeout` the
#      runner had just resolved, and the run exited 127 with
#      "env: 'timeout': No such file or directory" instead of running
#      the probe at all.
#
# Each case below drives the real machinery with a fake feature or a
# hostile PATH. Nothing here mocks the runner.

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
. "$SCRIPT_DIR/verify-probe-lib.sh"

RUN_ALL="$SCRIPT_DIR/run-all.sh"
PROBE_LIB="$SCRIPT_DIR/verify-probe-lib.sh"

# A scratch directory for the fake features, plus the WORK directory the
# sourced lib made. Both are removed on the way out, so a run leaves
# nothing behind.
RW="$(mktemp -d "${TMPDIR:-/tmp}/stratum-verify-runner.XXXXXX")" || {
  printf 'verify-runner: cannot create a scratch directory\n' >&2
  exit 1
}
[ -n "$RW" ] && [ -d "$RW" ] || {
  printf 'verify-runner: mktemp returned no usable scratch directory\n' >&2
  exit 1
}
trap 'rm -rf -- "$RW" "$WORK"' EXIT

# fake_feature <name> <summary-line> [extra output lines...]
#
# Writes a feature script that prints the given output and exits 0. The
# summary line is what run-all.sh parses as the tally.
fake_feature() {
  ff_name="$1"
  ff_summary="$2"
  shift 2
  ff_path="$RW/verify-$ff_name.sh"
  {
    printf '%s\n' '#!/usr/bin/env bash'
    for ff_line in "$@"; do
      # A heredoc, so the line lands in the script verbatim. Nested
      # quoting through printf would have to escape every layer, and
      # one wrong escape would change what the fake prints - which is
      # the thing under test.
      cat <<FF_EOF
printf '%s\n' '$ff_line'
FF_EOF
    done
    cat <<FF_EOF
printf '%s\n' '$ff_summary'
FF_EOF
    printf '%s\n' 'exit 0'
  } > "$ff_path"
  chmod +x "$ff_path"
}

# run_runner <feature-name> <out-file>
#
# Runs a copy of run-all.sh with a single fake feature. The copy is
# used rather than the real one so the real feature list is untouched.
#
# The FEATURES block is replaced IN PLACE. run-all.sh reads the list
# before it runs anything, so a list appended at the end of the file
# would be empty when the loop runs.
run_runner() {
  rr_name="$1"
  rr_out="$2"
  cp "$RUN_ALL" "$RW/run-all.sh"
  awk -v name="$rr_name" '
    /^FEATURES=\($/ {
      print
      print "  " name
      skip = 1
      next
    }
    skip == 1 && /^\)$/ { skip = 0; print; next }
    skip == 1 { next }
    { print }
  ' "$RW/run-all.sh" > "$RW/run-all.new"
  mv "$RW/run-all.new" "$RW/run-all.sh"
  bash "$RW/run-all.sh" > "$rr_out" 2>&1
  return $?
}

# 1. A skip tally with no skip RECORDS is not a pass.
fake_feature norec 'fake: 0 passed, 0 failed, 3 skipped' '  [PASS] one'
run_runner norec "$RW/norec.out"
if grep -q 'skip records were printed, not 3' "$RW/norec.out"; then
  check 'a skip tally with no skip records is rejected' 0 ''
else
  check 'a skip tally with no skip records is rejected' 1 \
    "the runner said: $(grep -E 'norec' "$RW/norec.out" | tail -1)"
fi

# The control that must disagree: the same tally WITH matching records
# and reasons is accepted.
fake_feature good 'fake: 0 passed, 0 failed, 2 skipped' \
  '  [SKIP] a' '         the reason for a' \
  '  [SKIP] b' '         the reason for b'
run_runner good "$RW/good.out"
if grep -q '^ok    good' "$RW/good.out"; then
  check 'a skip tally backed by records with reasons is accepted' 0 ''
else
  check 'a skip tally backed by records with reasons is accepted' 1 \
    "the runner said: $(grep -E 'good' "$RW/good.out" | tail -1)"
fi

# 2. A skip RECORD without a reason is not a pass either. The summary
# line is not indented, so it must not pass for a reason.
fake_feature noreason 'fake: 0 passed, 0 failed, 2 skipped' \
  '  [SKIP] a' '  [SKIP] b'
run_runner noreason "$RW/noreason.out"
if grep -q 'skips carry no reason' "$RW/noreason.out"; then
  check 'a skip record without a reason is rejected' 0 ''
else
  check 'a skip record without a reason is rejected' 1 \
    "the runner said: $(grep -E 'noreason' "$RW/noreason.out" | tail -1)"
fi

# 3. The skip lines and their reasons survive into the output. The
# count alone does not say which check did not run.
fake_feature shown 'fake: 0 passed, 0 failed, 1 skipped' \
  '  [SKIP] the skipped check' '         because the machine cannot'
run_runner shown "$RW/shown.out"
if grep -q '\[SKIP\] the skipped check' "$RW/shown.out" &&
   grep -q 'because the machine cannot' "$RW/shown.out"; then
  check 'the skip lines and their reasons reach the output' 0 ''
else
  check 'the skip lines and their reasons reach the output' 1 \
    "the output was: $(cat "$RW/shown.out")"
fi

# 4. A PATH assignment in the case's environment must not hide the
# timeout the runner resolved.
#
# The runner's OWN tooling - the timeout and the shell that runs the
# probe - is resolved to absolute paths, so a case cannot starve the
# runner by emptying PATH. The case's PATH still reaches the probe,
# which is the point of the case.
EMPTY_PATH="$RW/empty-path"
mkdir -p "$EMPTY_PATH"

# A probe that hangs WITHOUT needing anything from PATH, so the only
# thing that can end it is the bound.
mkdir -p "$RW/probe-root"
printf '%s\n' '#!/usr/bin/env bash' 'while :; do :; done' > "$RW/probe-root/probe.sh"
printf '%s\n' '#!/usr/bin/env bash' 'exit 0' > "$RW/probe-root/child.sh"
chmod +x "$RW/probe-root/probe.sh" "$RW/probe-root/child.sh"

cat > "$RW/drive.sh" <<'DRIVE'
#!/usr/bin/env bash
# Drives run_probe_with_child with a PATH the case controls.
#
# With no third argument the PATH assignment is OMITTED. Passing
# "PATH=" would empty the PATH for the control too, and the control
# would then be testing the hostile case rather than the ordinary one.
set -u
LIB="$1"; ROOT="$2"; HOPATH="$3"
SCRIPT_DIR="$ROOT"
PROBE_OVERRIDE="$ROOT/probe.sh"
PROBE_CASE_BOUND=3
export SCRIPT_DIR PROBE_OVERRIDE PROBE_CASE_BOUND
. "$LIB"
# The lib leaves its WORK directory behind on purpose; this subshell is
# done with it, so drop it here.
trap '[ -n "${WORK:-}" ] && rm -rf -- "$WORK"' EXIT
if [ -n "$HOPATH" ]; then
  run_probe_with_child "$ROOT/out" "$ROOT/child.sh" "PATH=$HOPATH"
else
  run_probe_with_child "$ROOT/out" "$ROOT/child.sh"
fi
echo "status=$?"
DRIVE
chmod +x "$RW/drive.sh"

# The control: with no PATH assignment the probe is bounded and the
# status is 124.
rp_status="$(bash "$RW/drive.sh" "$PROBE_LIB" "$RW/probe-root" '' | tail -1 | sed 's/status=//')"
if [ "$rp_status" = 124 ]; then
  check 'a hanging probe is bounded (control)' 0 ''
else
  check 'a hanging probe is bounded (control)' 1 "the status was $rp_status, not 124"
fi

# The case: an empty PATH must not stop the runner from running the
# probe at all.
rp_status="$(bash "$RW/drive.sh" "$PROBE_LIB" "$RW/probe-root" "$EMPTY_PATH" | tail -1 | sed 's/status=//')"
if [ "$rp_status" = 124 ]; then
  check 'an empty PATH does not hide the runner timeout' 0 ''
else
  check 'an empty PATH does not hide the runner timeout' 1 \
    "the status was $rp_status, not 124; the runner could not start the probe"
fi

# 5. A feature whose script is missing is a FAIL in BOTH tables.
#
# The results table and the verdicts table list the same features. A
# verdict with no result row is a feature the reader cannot find, and
# the tally says the run failed without saying which feature did.
run_runner ghost "$RW/ghost.out"
if grep -q '^FAIL  ghost' "$RW/ghost.out" &&
   grep -q '^FAIL ghost$' "$RW/ghost.out"; then
  check 'a missing feature script fails in both tables' 0 ''
else
  check 'a missing feature script fails in both tables' 1 \
    "the runner said: $(grep -E 'ghost' "$RW/ghost.out" | tr '\n' ' ')"
fi

printf '\n=== runner regression: %d passed, %d failed\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ] || exit 1
exit 0
