#!/usr/bin/env bash
# probe-shell-leak.sh - check that sourcing harness.sh does not change
# the operator's shell.
#
# Usage: scripts/probe-shell-leak.sh [path-to-harness.sh]
#
# A harness that is sourced by hand must not:
#   - turn on "exit on error" in the caller's shell, because the next
#     non-zero command (a grep with no match, say) would end an
#     interactive shell;
#   - repoint HOME at the fixture, because every later command would
#     read the fixture instead of the operator's dotfiles, and the EXIT
#     trap would delete what they wrote;
#   - throw away the caller's own EXIT trap;
#   - point the user plugin home anywhere but the fixture, because
#     `plugin eject` writes there and `plugin reset` deletes from
#     there. Pointing it at the fixture is expected and safe.
#
# The harness is sourced by a CHILD bash process, not by this script, so
# a leaked errexit kills the child instead of the probe and the probe's
# own shell options are never at risk. The child prints these signals:
#
#   source status: N     the exit status of the source itself. This is
#                        the signal that catches a harness which ABORTED
#                        while being sourced: such a harness never
#                        reached the steps that would change the
#                        options or HOME, so the shell looks untouched
#                        and every other signal reads clean.
#   flags=[...]        the shell option flags after sourcing
#   HOME UNCHANGED     or HOME REDIRECTED: <path>
#   USER PLUGIN HOME NOW: <path>
#                      the user plugin home after sourcing, plus
#                      whether it points inside the fixture
#   EXIT TRAP PRESERVED / EXIT TRAP REPLACED
#                      whether the caller's own EXIT trap still runs
#   REACHED END        printed only if the shell survived a failing
#                      command; with errexit leaked it never appears
#
# Read the source status, not the other signals, to decide whether the
# harness actually finished.
#
# The check covers every shell option a harness could leak, not just
# errexit: `set -u` makes an unset variable an error, and `set -o
# pipefail` changes the exit code of a pipeline. A harness that turns
# any of them on in the caller's shell is leaking.
#
# Exit code 0 when the harness leaks nothing, 1 when it leaks, and 2
# when the probe cannot tell: a check that could not run, or could not
# verify its own premise, is never reported as a pass. To see the leak
# on an old harness, pass one:
#
#   git show <old-sha>:.agents/skills/verify-stratum/scripts/harness.sh \
#     > /tmp/old-harness.sh
#   STRATUM_REPO=$PWD .agents/skills/verify-stratum/scripts/probe-shell-leak.sh \
#     /tmp/old-harness.sh
#
# Environment:
#   STRATUM_REPO   repo root (default: four levels above the scripts directory)

set -uo pipefail
# Job control is off by default and switched ON only around the launch
# of a check child - see launch_child. Leaving it on would make every
# later background job in the probe its own group and change how the
# probe's own shell tracks jobs.
set +m

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKILL_DIR="$(dirname "$SCRIPT_DIR")"
: "${STRATUM_REPO:=$(cd "$SKILL_DIR/../../.." && pwd)}"
export STRATUM_REPO

harness="${1:-$SCRIPT_DIR/harness.sh}"
if [ ! -r "$harness" ]; then
  printf 'cannot read harness: %s\n' "$harness" >&2
  exit 2
fi

printf 'harness: %s\n' "$harness"

work="$(mktemp -d "${TMPDIR:-/tmp}/stratum-verify-probe-XXXXXX")" || {
  printf 'cannot create a temporary directory under %s\n' "${TMPDIR:-/tmp}" >&2
  exit 2
}
[ -n "$work" ] && [ -d "$work" ] || {
  printf 'mktemp returned no usable directory (got [%s])\n' "$work" >&2
  exit 2
}
trap 'rm -rf -- "$work"' EXIT

# The process-group machinery lives in probe-lib.sh: launching a child
# in its own group, proving the child really ran in it, and killing
# that group without ever killing the probe. The check children
# themselves live in probe-child.sh and probe-resourced-child.sh.
. "$SCRIPT_DIR/probe-lib.sh"

# The scripts that run the checks. They are named here, not hard-coded
# at the launch site, so a test can substitute a child that misbehaves
# - one that reports the wrong process group, or none at all.
CHILD_SCRIPT="${CHILD_SCRIPT:-$SCRIPT_DIR/probe-child.sh}"
RESOURCED_CHILD_SCRIPT="${RESOURCED_CHILD_SCRIPT:-$SCRIPT_DIR/probe-resourced-child.sh}"

# Both children run in their OWN PROCESS GROUP. A harness whose EXIT
# trap hangs would otherwise hang the PROBE: the grandchild `sleep`
# keeps the output pipe open, so reading the child's output blocks
# forever and the probe reports nothing at all. Killing the whole group
# takes the grandchild with it. The group comes from bash's job control
# - see launch_child.

# The bound for the single-source child. It is separate because that
# child sources the harness once, so it needs less time, and because a
# harness whose EXIT trap hangs would otherwise hang the probe itself.
SOURCE_BOUND="${SOURCE_BOUND:-45}"

# A separate process, and NOT the left side of an || list: bash suppresses
# errexit inside a command substitution that is part of an || list, which
# would hide the very leak being probed for.
#
# The bound is generous because this child sources the harness once,
# and a cold `go build` can take real time.
launch_child "$work/out" bash "$CHILD_SCRIPT" "$harness" "$work/marker" "$work/finished" "$work/child-pgid"
child_pid="$launched_pid"
child_status=0
(
  waited=0
  while kill -0 "$child_pid" 2>/dev/null; do
    if [ "$waited" -ge "$SOURCE_BOUND" ]; then
      # Record that the bound expired BEFORE killing. The probe has to
      # be able to tell a child that was too slow from one that
      # terminated the shell.
      : > "$work/bound-hit"
      kill_child_group "$child_pid" "$work/child-pgid"
      break
    fi
    sleep 1
    waited=$((waited + 1))
  done
) &
watchdog_pid=$!
wait "$child_pid" 2>/dev/null || child_status=$?
kill "$watchdog_pid" 2>/dev/null || true
wait "$watchdog_pid" 2>/dev/null || true

child_out="$(cat "$work/out")"
printf '%s\n' "$child_out"
# The child's DIAGNOSTICS go to the operator's stderr, and are NOT part
# of the verdict stream. A harness whose setup failed prints a message
# that may contain a phrase the probe looks for; merged into the signal
# stream, that message would be read as a leak.
if [ -f "$work/out.err" ]; then
  cat "$work/out.err" >&2
fi
printf 'child exit status: %s\n' "$child_status"

# Did the source bound expire and the watchdog kill the child?
#
# This matters because the child's "SOURCE NOT FINISHED" file is left
# behind in BOTH cases: a harness that terminated the sourcing shell
# never gets to remove it, and a harness the watchdog killed never gets
# to remove it either. Without this marker the probe cannot tell a slow
# but CORRECT harness from one that killed the shell, and it reports
# the slow one as a leak.
#
# The watchdog records this BEFORE the kill, so the file is there by the
# time the child is dead and the wait below has returned.
source_bound_hit=0
if [ -e "$work/bound-hit" ]; then
  source_bound_hit=1
fi

# Confirm the group the source child actually ran in. A child that
# finished on its own must have left a report; if it did not, or the
# report disagrees with the pid the probe holds, the probe cannot prove
# which group it would have killed - so the run is INCONCLUSIVE, not
# clean.
#
# A child killed at the bound is skipped: it never completed, so it
# never owed a report, and that path already ends INCONCLUSIVE.
if [ "$source_bound_hit" -eq 0 ]; then
  confirm_child_group 'source' "$child_pid" "$work/child-pgid"
fi

# The harness is also sourced a SECOND time in the same shell, and the
# shell is then asked to exit. A harness whose EXIT trap captures its
# own chained body on re-source makes that exit recurse forever - the
# shell hangs or crashes. This is checked here, in its own process, so
# a recursion bug cannot take the probe down with it.
#
# The bound for the re-source child. Each source of the real harness
# runs a `go build`, so a cold cache or a loaded host makes two sources
# take real time. The bound has to be generous enough that a slow but
# correct harness is not killed, and the result is interpreted by the
# markers below rather than by the status alone.
RESOURCE_BOUND="${RESOURCE_BOUND:-60}"
resourced_leak=0
resourced_inconclusive=0

# The re-source child gets a marker written after EACH source returns.
# `marker2` is the child's own EXIT trap; `sourced1` and `sourced2` are
# written the moment each source completes. All three are needed,
# because the bound expiring means two opposite things and no single
# marker can tell them apart.
#
# The child is killed with SIGKILL when the bound expires, so the EXIT
# trap does NOT run for a killed child and `marker2` is absent. That
# makes `marker2` mean "the child reached its exit and the trap ran" -
# it does not distinguish a child that exited on its own from one that
# was killed after finishing. The `sourced` markers carry that.
#
#   sourced2 absent                  -> killed mid-work: no verdict.
#   sourced2 present, marker2 absent -> both sources finished and the
#                                      trap then hung or recursed. Leak.
#   sourced2 present, marker2 present -> both sources finished and the
#                                      trap ran cleanly. The child was
#                                      slow, not recursive. Not a leak.
#
# Without this table, an expired bound means two opposite things and the
# probe has to guess. A guess here is a false alarm.
#
# The child's output goes to a FILE, not into a command substitution. A
# command substitution reads until the pipe closes, and a hanging EXIT
# trap leaves a grandchild holding that pipe open, so the read would
# block for as long as the grandchild lives. Reading a file cannot
# block on an inherited descriptor.
#
# The child runs in its own process group, so the whole group can be
# killed when the bound expires - the grandchild included.
launch_child "$work/resourced.out" bash "$RESOURCED_CHILD_SCRIPT" \
  "$harness" "$work/marker2" "$work/sourced1" "$work/sourced2" "$work/resourced-pgid"
resourced_pid="$launched_pid"
resourced_status=0
(
  waited=0
  while kill -0 "$resourced_pid" 2>/dev/null; do
    if [ "$waited" -ge "$RESOURCE_BOUND" ]; then
      # Record that the bound expired BEFORE killing, so the probe can
      # tell a child that was killed from one that finished.
      : > "$work/resourced-bound-hit"
      kill_child_group "$resourced_pid" "$work/resourced-pgid"
      break
    fi
    sleep 1
    waited=$((waited + 1))
  done
) &
resourced_watchdog=$!
wait "$resourced_pid" 2>/dev/null || resourced_status=$?
kill "$resourced_watchdog" 2>/dev/null || true
wait "$resourced_watchdog" 2>/dev/null || true
resourced_out="$(cat "$work/resourced.out" 2>/dev/null || true)"
# The re-source child's diagnostics go to the operator's stderr, not
# into the verdict stream - same rule as the single-source child.
if [ -f "$work/resourced.out.err" ]; then
  cat "$work/resourced.out.err" >&2
fi
# The verdict is decided by the MARKERS, not by the exit status. The
# watchdog kills the group with SIGKILL, so the status of a bound that
# expired is 137, not 124 - and a genuine crash is also 137. The
# status alone cannot separate them, the markers can.
#
# The markers are consulted FIRST, on every branch, including the
# exit-0 one. A child that exited 0 with `marker2` absent has had its
# EXIT trap replaced - that is a leak, and a clean exit status does not
# make it clean. The status-0 branch used to skip the markers entirely,
# so a harness that replaced the trap on the second source was
# reported clean: the child replaced the trap, the child's own trap
# never ran, and the probe never looked.
if [ -e "$work/sourced2" ] && [ ! -e "$work/marker2" ]; then
  # Both sources finished and the child's own EXIT trap never ran. Two
  # different defects look like this, and the exit status tells them
  # apart:
  #
  #   the child exited non-zero -> the trap hung or recursed;
  #   the child exited zero       -> the trap was REPLACED, so the
  #                                 child's own trap never ran.
  #
  # Both are the same leak as far as the caller is concerned: the
  # caller's EXIT trap is gone.
  if [ "$resourced_status" -eq 0 ]; then
    printf 'LEAK: sourcing the harness twice leaves the shell without its EXIT trap\n'
  else
    printf 'LEAK: sourcing the harness twice makes the shell hang at exit\n'
  fi
  resourced_leak=1
elif [ "$resourced_status" -eq 0 ] && [ -e "$work/sourced2" ]; then
  # The child ran to completion on its own and its EXIT trap ran and
  # returned. Nothing to interpret.
  #
  # The `sourced2` marker is REQUIRED here, not just in the branch
  # above. Without it, a child that exited 0 BEFORE the second source
  # returned - so the second source never happened - would take this
  # branch and report no leak. The exit status alone does not show
  # that the second source ran.
  resourced_leak=0
elif [ "$resourced_status" -eq 0 ]; then
  # The child exited 0 but the second source never returned, so the
  # check did not observe what it set out to observe. That is not a
  # leak and not a pass.
  printf 'INCONCLUSIVE: the re-source check exited 0 without finishing the second source, so it proves nothing about recursion\n'
  printf 'INCONCLUSIVE: the re-source check exited 0 without finishing the second source, so it proves nothing about recursion\n' >&2
  resourced_inconclusive=1
  resourced_leak=0
elif [ -e "$work/sourced2" ] && [ -e "$work/marker2" ]; then
  # Both sources finished and the EXIT trap ran and returned. The
  # child was slow, not recursive. Not a leak, and not proof either.
  printf 'INCONCLUSIVE: the re-source check exceeded its %s s bound, but both sources finished and the EXIT trap ran cleanly; this proves nothing about recursion\n' "$RESOURCE_BOUND"
  printf 'INCONCLUSIVE: the re-source check exceeded its %s s bound, but both sources finished and the EXIT trap ran cleanly; this proves nothing about recursion\n' "$RESOURCE_BOUND" >&2
  resourced_inconclusive=1
  resourced_leak=0
else
  # The bound expired while the child was still working. If the first
  # source also had not finished, the child never got past a single
  # source, so the exit was never observed at all. If the first source
  # HAD finished, the child was in the second one. Either way the check
  # did not reach the exit it was trying to observe, so it proves
  # nothing. This must be reported as inconclusive, never as a leak: a
  # correct harness on a slow host is not a leaking harness.
  if [ -e "$work/sourced1" ]; then
    printf 'INCONCLUSIVE: the re-source check exceeded its %s s bound during the second source; this proves nothing about recursion\n' "$RESOURCE_BOUND"
    printf 'INCONCLUSIVE: the re-source check exceeded its %s s bound during the second source; this proves nothing about recursion\n' "$RESOURCE_BOUND" >&2
  else
    printf 'INCONCLUSIVE: the re-source check exceeded its %s s bound during the first source; this proves nothing about recursion\n' "$RESOURCE_BOUND"
    printf 'INCONCLUSIVE: the re-source check exceeded its %s s bound during the first source; this proves nothing about recursion\n' "$RESOURCE_BOUND" >&2
  fi
  resourced_inconclusive=1
  resourced_leak=0
fi

# Same confirmation for the re-source child: it must have run in the
# group the probe holds. A child killed at the resource bound never
# completed, so it is skipped; that path is already INCONCLUSIVE.
if [ "$resourced_status" -eq 0 ] && [ ! -e "$work/resourced-bound-hit" ]; then
  confirm_child_group 're-source' "$resourced_pid" "$work/resourced-pgid"
fi

# What the probe SAYS is decided in probe-verdict.sh, from what the
# children actually did. It ends the probe with an exit.
. "$SCRIPT_DIR/probe-verdict.sh"
