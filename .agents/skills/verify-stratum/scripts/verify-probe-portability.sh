#!/usr/bin/env bash
# verify-probe-portability.sh - regression tests for the PORTABILITY of the
# probe regression suite itself.
#
# Usage: scripts/verify-probe-portability.sh
#
# The suite in verify-probe.sh runs on the machine that runs it, which
# may be macOS rather than the Linux box it was written on. Three
# constructs in it are easy to get wrong in a way that only shows up on
# another platform:
#
#   1. `mktemp` can fail, and an unguarded assignment leaves the
#      scratch directory EMPTY, so every path built from it collapses
#      to the filesystem root.
#   2. `sed -i` is GNU-only. BSD sed takes the next argument as a
#      backup suffix, so `sed -i "s/..." file` leaves the file
#      UNMUTATED on macOS - and the case that depends on the mutation
#      then tests the wrong thing and passes for the wrong reason.
#   3. A Basic Regular Expression has no alternation. `A\|B` is an
#      undefined escape, and a strict grep matches NEITHER
#      alternative, so a correct probe is reported as producing no
#      verdict.
#
# Each case below drives the real suite with a shim that reproduces the
# other platform's behaviour. The shims are created here, not committed,
# so there is one source of truth for what the suite does: the suite
# itself.
#
# Nothing here mocks the suite. The suite runs, for real, with a hostile
# command in front of it.

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
. "$SCRIPT_DIR/verify-probe-lib.sh"

SUITE="$SCRIPT_DIR/verify-probe.sh"

# The real tools, resolved BEFORE any shim is put on PATH. The shims
# call these by absolute path, so a shim never recurses into itself.
REAL_GREP="$(command -v grep)"
REAL_SED="$(command -v sed)"

# run_suite_with_shim <shim-dir> <out-file>
#
# Runs the whole suite with <shim-dir> first on PATH.
run_suite_with_shim() {
  rs_shim="$1"
  rs_out="$2"
  env PATH="$rs_shim:$PATH" bash "$SUITE" > "$rs_out" 2> "$rs_out.err"
  return $?
}

# ---------------------------------------------------------------------------
# Case P1: a failed mktemp must stop the suite, not empty its scratch dir.
#
# The old suite assigned the scratch directory without a guard. When
# mktemp failed, WORK was empty and every path built from it collapsed
# to the filesystem root: /clean.out, /hang.out, /forkbin. The suite
# then reported a wall of failures, and wrote stray files at the root.
# ---------------------------------------------------------------------------
printf '\n=== a failed mktemp stops the suite instead of emptying its scratch dir\n'

mktemp_shim="$WORK/shim-mktemp"
mkdir -p "$mktemp_shim"
cat > "$mktemp_shim/mktemp" <<'SHIM'
#!/bin/sh
# A mktemp that fails the way one fails on a host with a broken TMPDIR.
echo "mktemp: failed to create temp dir" >&2
exit 1
SHIM
chmod +x "$mktemp_shim/mktemp"

# The stray files the empty scratch dir would have produced. They are
# detected by MODIFICATION TIME, not by existence: a file that already
# existed before the run and was NOT written during it is not the
# suite's doing, but a file that existed and WAS overwritten is. An
# existence check would exempt both.
stray_paths="/clean.out /hang.out /forkbin /probe.out /clean.out.err"
# The stamp is created just before the run, so anything modified after
# it was touched by the run.
stray_stamp="$WORK/stray-stamp"
: > "$stray_stamp"

run_suite_with_shim "$mktemp_shim" "$WORK/mktemp-fail.out"
status=$?
check 'a failed mktemp exits 1' "$([ "$status" -eq 1 ] && echo 0 || echo 1)" \
  "exit status was $status; output was: $(tail -3 "$WORK/mktemp-fail.out.err")"
check_grep 'a failed mktemp says the scratch directory could not be made' \
  'cannot create a scratch directory' "$WORK/mktemp-fail.out.err" \
  "stderr was: $(tail -3 "$WORK/mktemp-fail.out.err")"
check_no_grep 'a failed mktemp reports no passing cases' 'passed' \
  "$WORK/mktemp-fail.out" \
  "stdout was: $(tail -5 "$WORK/mktemp-fail.out")"

# No new file may appear at the filesystem root. This is the actual
# harm of the unguarded assignment, so it is checked directly.
#
# A file counts as written by this run when it is NEWER than the stamp.
# A file that already existed and was not touched does not count; a
# file that already existed and WAS overwritten does.
stray_new=""
for p in $stray_paths; do
  [ -e "$p" ] || continue
  if [ "$p" -nt "$stray_stamp" ]; then
    stray_new="$stray_new $p"
  fi
done
check 'a failed mktemp writes nothing at the filesystem root' \
  "$([ -z "$stray_new" ] && echo 0 || echo 1)" \
  "these appeared at the root: $stray_new"

# ---------------------------------------------------------------------------
# Case P2: a BSD sed must not break the suite.
#
# `sed -i` is GNU-only. BSD sed requires a suffix argument, so
# `sed -i "s/..." file` treats the script as the BACKUP FILENAME and
# never touches the file. The case that mutates the probe would then
# test an UNMUTATED probe and pass for the wrong reason.
# ---------------------------------------------------------------------------
printf '\n=== a BSD sed does not break the suite\n'

sed_shim="$WORK/shim-bsd-sed"
mkdir -p "$sed_shim"
cat > "$sed_shim/sed" <<SHIM
#!/bin/sh
# A sed that behaves like BSD sed: -i REQUIRES a suffix argument, so a
# bare -i is an error and the file is left alone.
#
# The check covers the CLUSTER form too: BSD sed treats "-Ei" as
# -E plus -i, so "-Ei" is just as GNU-only as "-i" alone.
for a in "\$@"; do
  case "\$a" in
    -[a-zA-Z]*i)
      echo "sed: -i requires an extension" >&2
      exit 1
      ;;
  esac
done
exec "$REAL_SED" "\$@"
SHIM
chmod +x "$sed_shim/sed"

run_suite_with_shim "$sed_shim" "$WORK/bsd-sed.out"
status=$?
check 'the suite passes under a BSD sed' "$([ "$status" -eq 0 ] && echo 0 || echo 1)" \
  "exit status was $status; output was: $(tail -5 "$WORK/bsd-sed.out")"
check_grep 'the suite reports no failures under a BSD sed' \
  'probe regression: [0-9]+ passed, 0 failed' "$WORK/bsd-sed.out" \
  "output was: $(tail -5 "$WORK/bsd-sed.out")"

# The suite must not use the GNU-only form at all. This is the direct
# statement of the rule, and it fails even if a future shim does not
# catch the misuse. Only COMMAND lines are considered: a comment that
# NAMES the GNU-only form is the rule being written down, not the rule
# being broken.
check_no_grep 'the suite does not use the GNU-only sed -i' \
  '^[^#]*sed +-[a-zA-Z]*i([^.]|$)' "$SUITE" \
  "found a GNU-only 'sed -i' in a command line of $SUITE"

# ---------------------------------------------------------------------------
# Case P3: a strict BRE grep must not break the suite.
#
# POSIX gives a Basic Regular Expression no alternation, so `\|` is an
# undefined escape. A strict grep matches NEITHER alternative, so a
# probe that behaved correctly was reported as producing no verdict.
# ---------------------------------------------------------------------------
printf '\n=== a strict BRE grep does not break the suite\n'

grep_shim="$WORK/shim-strict-bre"
mkdir -p "$grep_shim"
cat > "$grep_shim/grep" <<SHIM
#!/bin/sh
# A grep that treats \| as the undefined escape it is on a strict
# implementation: it matches NEITHER alternative.
case " \$* " in
  *" -E "*|*" -e "*)
    exec "$REAL_GREP" "\$@"
    ;;
esac
for a in "\$@"; do
  case "\$a" in
    *'\\|'*)
      # The pattern asks for alternation; a strict BRE cannot do it.
      exit 1
      ;;
  esac
done
exec "$REAL_GREP" "\$@"
SHIM
chmod +x "$grep_shim/grep"

run_suite_with_shim "$grep_shim" "$WORK/strict-bre.out"
status=$?
check 'the suite passes under a strict BRE grep' "$([ "$status" -eq 0 ] && echo 0 || echo 1)" \
  "exit status was $status; output was: $(tail -5 "$WORK/strict-bre.out")"
check_grep 'the suite reports no failures under a strict BRE grep' \
  'probe regression: [0-9]+ passed, 0 failed' "$WORK/strict-bre.out" \
  "output was: $(tail -5 "$WORK/strict-bre.out")"

# The pattern helpers must match with an EXTENDED expression.
check_grep 'the pattern helpers match with grep -E' \
  'grep -qE' "$SCRIPT_DIR/verify-probe-lib.sh" \
  "verify-probe-lib.sh does not match with grep -E"

# ...and NO helper may drop back to a BASIC expression.
#
# Checking that "grep -qE" appears somewhere in the file only proves
# that ONE helper uses it. A second helper could drop the -E and the
# check would still pass, and that helper's pattern would then be a
# POSIX BRE - which has no alternation at all, so a pattern with "|"
# matches neither branch. So the absence of a BARE `grep -q` is what
# is asserted: every grep in the lib carries the -E.
#
# The scan looks at the COMMANDS, not at the comments. A comment that
# shows the bare form - which is exactly what the documentation of
# these helpers does - is not a call, and matching it would make this
# check fail on the skill's own documentation.
cng_bare="$(grep -v '^[[:space:]]*#' "$SCRIPT_DIR/verify-probe-lib.sh" | grep -c 'grep -q\([^E]\|$\)' || true)"
if [ "$cng_bare" -eq 0 ]; then
  check 'no helper in the lib uses a bare grep -q' 0 ''
else
  check 'no helper in the lib uses a bare grep -q' 1 \
    "verify-probe-lib.sh has $cng_bare bare grep -q call(s)"
fi

printf '\n=== probe portability: %d passed, %d failed\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ] || exit 1
exit 0
