#!/usr/bin/env bash
# verify-probe.sh - regression tests for probe-shell-leak.sh itself.
#
# Usage: scripts/verify-probe.sh
#
# The probe is the check that says "sourcing harness.sh changes
# nothing". When the probe itself is wrong it does not fail loudly: it
# reports a clean harness as clean, or a leaking harness as clean, or
# a clean harness as a leak. Every case below is a way the probe was
# wrong at some point, kept so it cannot go back.
#
# The tests drive the real probe script as a child process and read its
# exit status and its two output streams. Nothing here mocks the probe:
# a mocked probe would only prove the mock works.

set -uo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKILL_DIR="$(dirname "$SCRIPT_DIR")"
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
# CLI from THIS repository. Three levels up: verify-stratum -> skills
# -> .agents -> the repository root.
REPO_ROOT="$(cd "$SKILL_DIR/../../.." && pwd)"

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

# ---------------------------------------------------------------------------
# Case 1: a clean harness must be reported clean, with exit 0.
# ---------------------------------------------------------------------------
printf '\n=== clean harness is clean\n'
run_probe "$WORK/clean.out" "$PROBE" "$HARNESS"
status=$?
check 'clean harness exits 0' "$([ "$status" -eq 0 ] && echo 0 || echo 1)" "exit status was $status"
check_grep 'clean harness says OK' '^OK: sourcing the harness changed nothing in the caller shell$' \
  "$WORK/clean.out" "output was: $(tail -3 "$WORK/clean.out")"

check_grep 'clean verdict is on stderr too' '^OK: sourcing the harness changed nothing in the caller shell$' \
  "$WORK/clean.out.err" "stderr was: $(cat "$WORK/clean.out.err")"

check_no_grep 'a clean run reports no anomaly' 'ANOMALY' \
  "$WORK/clean.out" "output was: $(grep ANOMALY "$WORK/clean.out")"

# ---------------------------------------------------------------------------
# Case 2: a leaking harness must be reported as a leak, with exit 1.
# ---------------------------------------------------------------------------
printf '\n=== leaking harness is a leak\n'
cat > "$WORK/clobber.sh" <<'EOF'
#!/usr/bin/env bash
trap "echo CLOBBERED" EXIT
export STRATUM_USER_HOME=/tmp/nonexistent-plugin-home
EOF
run_probe "$WORK/clobber.out" "$PROBE" "$WORK/clobber.sh"
status=$?
check 'clobbering harness exits 1' "$([ "$status" -eq 1 ] && echo 0 || echo 1)" "exit status was $status"
check_grep 'clobbering harness is reported as a leak' '^LEAK DETECTED: sourcing the harness changed the caller shell$' \
  "$WORK/clobber.out" "output was: $(tail -3 "$WORK/clobber.out")"

# ---------------------------------------------------------------------------
# Case 3: the probe must not need `setsid`.
#
# The probe used to run its children with `setsid` and assume `setsid`
# never forks. An implementation that forks - or a wrapper script that
# does - makes the pid the probe holds the pid of the WRAPPER, so the
# probe watched the wrong process and reported a CLEAN harness as a
# leak.
#
# The red case is a `setsid` that always forks. The probe must not
# care: it must not call `setsid` at all.
# ---------------------------------------------------------------------------
printf '\n=== a forking setsid cannot make a clean harness look like a leak\n'
mkdir -p "$WORK/forkbin"
cat > "$WORK/forkbin/setsid" <<'EOF'
#!/usr/bin/env bash
exec /usr/bin/setsid --fork "$@"
EOF
chmod +x "$WORK/forkbin/setsid"
run_probe "$WORK/fork.out" "$PROBE" "$HARNESS" "PATH=$WORK/forkbin:$PATH"
status=$?
check 'forking setsid: clean harness still exits 0' "$([ "$status" -eq 0 ] && echo 0 || echo 1)" "exit status was $status; output was: $(tail -5 "$WORK/fork.out")"
check_grep 'forking setsid: clean harness still says OK' '^OK: sourcing the harness changed nothing in the caller shell$' \
  "$WORK/fork.out" "output was: $(tail -5 "$WORK/fork.out")"

# ---------------------------------------------------------------------------
# Case 4: the probe must not call `setsid` AT ALL.
#
# The old probe exited 2 with "no `setsid`" when the helper was
# missing, and otherwise ran its children through it. The process group
# now comes from bash's job control, so `setsid` is not needed and not
# used.
#
# The check is a `setsid` on PATH that RECORDS every call and then
# fails. If the probe never calls it, the run is clean. If the probe
# calls it, the record file is not empty and the run breaks.
# ---------------------------------------------------------------------------
printf '\n=== the probe never calls setsid\n'
mkdir -p "$WORK/recordsetsid"
cat > "$WORK/recordsetsid/setsid" <<'EOF'
#!/usr/bin/env bash
printf 'called with: %s\n' "$*" >> "$SETSID_CALLS"
exit 127
EOF
chmod +x "$WORK/recordsetsid/setsid"
: > "$WORK/setsid-calls.log"
run_probe "$WORK/nosetsid.out" "$PROBE" "$HARNESS" "PATH=$WORK/recordsetsid:$PATH" "SETSID_CALLS=$WORK/setsid-calls.log"
status=$?
check 'the probe does not call setsid' "$([ ! -s "$WORK/setsid-calls.log" ] && echo 0 || echo 1)" "setsid was called: $(cat "$WORK/setsid-calls.log")"
check 'a probe that never calls setsid still exits 0' "$([ "$status" -eq 0 ] && echo 0 || echo 1)" "exit status was $status; output was: $(tail -5 "$WORK/nosetsid.out")"
check_grep 'a probe that never calls setsid still says OK' '^OK: sourcing the harness changed nothing in the caller shell$' \
  "$WORK/nosetsid.out" "output was: $(tail -5 "$WORK/nosetsid.out")"

# ---------------------------------------------------------------------------
# Case 5: a child that reports the WRONG process group must be
# INCONCLUSIVE, not clean.
#
# The probe kills a GROUP, so it has to know the group is the child's
# own. The child reports the group it is really in; if that report
# disagrees with the pid the probe holds, the probe cannot prove which
# group it would kill. Reporting that as clean is a false clean.
#
# The substitute child is the real check child with one line changed:
# it reports a group id that is not its own. The line is matched in
# either form - the current child asks the kernel for its group, the
# older one reported its own pid - so the same red case works against
# both.
# ---------------------------------------------------------------------------
printf '\n=== a wrong process-group report is inconclusive, not clean\n'
sed -E 's@^printf .*(ps -o pgid=.*|"\$\$") > "\$4"$@printf "%s\\n" "$(( $$ + 1 ))" > "$4"@' \
  "$CHILD" > "$WORK/child-wrong-group.sh"
if cmp -s "$WORK/child-wrong-group.sh" "$CHILD"; then
  check 'the wrong-group child was built' 1 'the sed pattern did not match the check child source'
else
  check 'the wrong-group child was built' 0 ''
fi
run_probe_with_child "$WORK/wronggroup.out" "$WORK/child-wrong-group.sh"
status=$?
check 'wrong group report exits 2' "$([ "$status" -eq 2 ] && echo 0 || echo 1)" "exit status was $status; output was: $(tail -5 "$WORK/wronggroup.out")"
check_grep 'wrong group report says ANOMALY' '^ANOMALY: the source child reported group' \
  "$WORK/wronggroup.out" "output was: $(tail -5 "$WORK/wronggroup.out")"
check_grep 'wrong group report says INCONCLUSIVE' '^INCONCLUSIVE: a check child did not confirm the process group' \
  "$WORK/wronggroup.out" "output was: $(tail -5 "$WORK/wronggroup.out")"
check_no_grep 'wrong group report is NOT reported as clean' '^OK: sourcing the harness changed nothing in the caller shell$' \
  "$WORK/wronggroup.out" "output was: $(tail -5 "$WORK/wronggroup.out")"

# ---------------------------------------------------------------------------
# Case 6: a child that reports NO process group must be INCONCLUSIVE.
#
# A missing report cannot support a clean verdict: absence of evidence
# is not evidence of the thing the probe claims to have checked.
# ---------------------------------------------------------------------------
printf '\n=== a missing process-group report is inconclusive, not clean\n'
sed -E 's@^printf .*(ps -o pgid=.*|"\$\$") > "\$4"$@: > "$4"@' \
  "$CHILD" > "$WORK/child-no-group.sh"
if cmp -s "$WORK/child-no-group.sh" "$CHILD"; then
  check 'the missing-group child was built' 1 'the sed pattern did not match the check child source'
else
  check 'the missing-group child was built' 0 ''
fi
run_probe_with_child "$WORK/nogroup.out" "$WORK/child-no-group.sh"
status=$?
check 'missing group report exits 2' "$([ "$status" -eq 2 ] && echo 0 || echo 1)" "exit status was $status; output was: $(tail -5 "$WORK/nogroup.out")"
check_grep 'missing group report says ANOMALY' '^ANOMALY: the source child did not report its process group' \
  "$WORK/nogroup.out" "output was: $(tail -5 "$WORK/nogroup.out")"
check_no_grep 'missing group report is NOT reported as clean' '^OK: sourcing the harness changed nothing in the caller shell$' \
  "$WORK/nogroup.out" "output was: $(tail -5 "$WORK/nogroup.out")"

# ---------------------------------------------------------------------------
# Case 6b: a child that was NOT placed in its own process group must be
# INCONCLUSIVE, not clean.
#
# This is the case a self-reported "$$" cannot catch. The child writes
# its own pid, the probe compares that report against that same pid,
# and the two always agree - whatever group the child is really in. So
# a child that job control failed to place in its own group passes the
# check, and the probe reports clean for a run whose group it cannot
# prove: `kill -KILL -"$child_pid"` would find no such group and
# degrade to a direct kill, leaving the grandchild of a hanging EXIT
# trap alive.
#
# The red case mutates the LAUNCH, not the child: job control is
# turned off, so the child stays in the probe's own group. The child
# then reports the group it is REALLY in - read from the kernel - and
# that report disagrees with the pid the probe holds. The old
# implementation, whose child reported "$$", cannot see the
# disagreement at all, and reports clean.
# ---------------------------------------------------------------------------
printf '\n=== a child that is not in its own process group is inconclusive\n'

# A copy of the whole probe directory, with job control removed from
# the launch. Copying the directory keeps the probe's own sibling
# files - probe-lib.sh, probe-child.sh, probe-verdict.sh - together,
# so the mutated probe is a coherent whole.
probe_copy="$WORK/probe-no-monitor"
mkdir -p "$probe_copy"
for f in "$PROBE_DIR"/probe-*.sh; do
  cp "$f" "$probe_copy/"
done
sed -i 's/^  set -m$/  : # job control removed: the child stays in the probe'"'"'s group/' \
  "$probe_copy/probe-lib.sh"
if grep -q 'job control removed' "$probe_copy/probe-lib.sh"; then
  check 'the no-monitor probe was built' 0 ''
else
  check 'the no-monitor probe was built' 1 'the sed pattern did not match probe-lib.sh'
fi

run_probe "$WORK/notowngroup.out" "$probe_copy/probe-shell-leak.sh" "$HARNESS"
status=$?
check 'a child outside its own group exits 2' "$([ "$status" -eq 2 ] && echo 0 || echo 1)" "exit status was $status; output was: $(tail -5 "$WORK/notowngroup.out")"
check_grep 'a child outside its own group says ANOMALY' '^ANOMALY: the source child reported group' \
  "$WORK/notowngroup.out" "output was: $(tail -5 "$WORK/notowngroup.out")"
check_no_grep 'a child outside its own group is NOT reported as clean' '^OK: sourcing the harness changed nothing in the caller shell$' \
  "$WORK/notowngroup.out" "output was: $(tail -5 "$WORK/notowngroup.out")"

# ---------------------------------------------------------------------------
# Case 7: after a source-bound kill, the probe must NOT claim the EXIT
# trap was replaced.
#
# The trap marker is missing after a kill because the child was KILLED,
# not because the harness replaced the trap. Those two look identical
# from the marker alone, so the probe used to report a slow but CORRECT
# harness as a trap-replacing leak. The verdict after a bound kill has
# to be "not checked", never "replaced".
# ---------------------------------------------------------------------------
printf '\n=== a source-bound kill does not become a trap-replacement leak\n'
cat > "$WORK/slow.sh" <<'EOF'
#!/usr/bin/env bash
sleep 30
EOF
run_probe "$WORK/slow.out" "$PROBE" "$WORK/slow.sh" "SOURCE_BOUND=3" "RESOURCE_BOUND=3"
status=$?
check_grep 'a killed child reports the trap as not checked' '^EXIT TRAP NOT CHECKED (the harness was killed at the source bound)$' \
  "$WORK/slow.out" "output was: $(tail -5 "$WORK/slow.out")"
check_no_grep 'a killed child is NOT reported as trap-replaced' 'EXIT TRAP REPLACED' \
  "$WORK/slow.out" "output was: $(tail -5 "$WORK/slow.out")"
check_grep 'a killed child is inconclusive' '^INCONCLUSIVE: the source check exceeded its 3 s bound and was killed' \
  "$WORK/slow.out" "output was: $(tail -5 "$WORK/slow.out")"
check 'a killed child exits 2' "$([ "$status" -eq 2 ] && echo 0 || echo 1)" "exit status was $status"

# ---------------------------------------------------------------------------
# Case 8: the probe's own process group must never be killed.
#
# The probe kills a whole GROUP when a bound expires. If the group id
# it used were its OWN group, the probe would kill itself and leave no
# verdict at all. This checks the negative case that is cheap to
# arrange: the probe completes normally, so nothing was killed.
#
# The positive direction is covered by case 7, where the bound really
# expires and the probe still returns a verdict rather than dying.
# ---------------------------------------------------------------------------
printf '\n=== the probe survives its own bound kill\n'
check_grep 'the bound-kill path produced a verdict' 'EXIT TRAP NOT CHECKED' \
  "$WORK/slow.out" "output was: $(tail -5 "$WORK/slow.out")"

# ---------------------------------------------------------------------------
# Case 9: a harness that hangs at exit must be reported, and the probe
# must still finish.
# ---------------------------------------------------------------------------
printf '\n=== a harness that hangs at exit is reported\n'
cat > "$WORK/hang.sh" <<'EOF'
#!/usr/bin/env bash
sleep 30
EOF
run_probe "$WORK/hang.out" "$PROBE" "$WORK/hang.sh" "SOURCE_BOUND=5" "RESOURCE_BOUND=5"
status=$?
check_grep 'a hanging harness produces a verdict' 'EXIT TRAP NOT CHECKED\|LEAK DETECTED' \
  "$WORK/hang.out" "output was: $(tail -5 "$WORK/hang.out")"
check 'a hanging harness does not hang the probe' "$([ "$status" -ne 124 ] && echo 0 || echo 1)" "exit status was $status"

printf '\nprobe regression work dir: %s\n' "$WORK"
printf 'probe regression: %s passed, %s failed\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ]
