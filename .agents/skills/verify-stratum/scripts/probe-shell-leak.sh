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
# Exit code 0 when the harness leaks nothing, 1 when it leaks. To see
# the leak on an old harness, pass one:
#
#   git show <old-sha>:.agents/skills/verify-stratum/scripts/harness.sh \
#     > /tmp/old-harness.sh
#   STRATUM_REPO=$PWD .agents/skills/verify-stratum/scripts/probe-shell-leak.sh \
#     /tmp/old-harness.sh
#
# Environment:
#   STRATUM_REPO   repo root (default: two levels above this script)

set -uo pipefail
# Job control off: a background job then stays in the probe's own
# process group instead of getting one of its own, so `setsid` is never
# asked to fork. That keeps the pid the probe holds a real session
# leader, and its pid its own process-group id.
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

# The probe's own process-group id. A process group is never killed
# when its id equals this one - see kill_child_group below.
own_pgid="$(ps -o pgid= -p "$$" 2>/dev/null | tr -d '[:space:]')"

# Kill a child and everything it spawned.
#
# THE GROUP ID IS THE CHILD'S OWN PID. Job control is off (see `set +m`
# above), so the backgrounded `setsid` is not already a process-group
# leader, so `setsid` never forks: it execs in place. The pid the
# shell captured in `$!` IS therefore the pid of the session leader
# `setsid` created, and a session leader is also its own
# process-group leader. So the group id is known BEFORE the child runs
# a single instruction, with no read to race.
#
# The earlier version asked `ps` for the child's group id right after
# forking. That is a race: the child may not have reached setsid() yet,
# in which case its group id is still the probe's OWN group, and
# killing that group kills the probe itself, with no verdict and no
# work directory left behind.
#
# The child also writes its own group id to a file. That file is
# CONFIRMATION, not the source of truth: it is written by the child
# after it starts, so it may not exist yet when the bound expires. If
# it exists and disagrees with the pid, that is an anomaly worth
# reporting rather than a reason to silently downgrade the kill.
#
# A group is only killed when all of these hold: the id is a plain
# positive number, it is not the probe's own group, and a group with
# that id really exists. If any check fails, only the direct child is
# killed. That is weaker - a grandchild could survive - but it can
# never take the probe down with it.
#
# The id `0` is rejected explicitly. `kill -KILL -0` signals the
# CALLER'S OWN process group, which is the probe itself - the exact
# failure this function exists to prevent - so `0` must never reach a
# group kill. It would otherwise pass an emptiness test, differ from
# the probe's own group id, and pass an existence test, because
# `kill -0 -0` succeeds.
kill_child_group() {
  target_pid="$1"
  target_pgid_file="$2"
  target_group="$target_pid"

  # Confirmation only. A disagreement is an anomaly, not a reason to
  # change which group gets killed: the pid is the authority here.
  if [ -r "$target_pgid_file" ]; then
    reported_group="$(cat "$target_pgid_file" 2>/dev/null | tr -d '[:space:]')"
    if [ -n "$reported_group" ] && [ "$reported_group" != "$target_pid" ]; then
      printf 'ANOMALY: the child reported group %s but its pid is %s; killing the group named by the pid\n' \
        "$reported_group" "$target_pid" >&2
    fi
  fi

  # With no known own group id there is nothing to compare against, so
  # no group is killed at all - only the direct child.
  if [ -z "$own_pgid" ]; then
    kill -KILL "$target_pid" 2>/dev/null || true
    return 0
  fi

  # The group id must be a plain positive number. `0` means "the
  # caller's own group" to kill(2), and anything non-numeric is not a
  # group id at all.
  case "$target_group" in
    ''|*[!0-9]*)
      kill -KILL "$target_pid" 2>/dev/null || true
      return 0
      ;;
  esac
  if [ "$target_group" -le 0 ]; then
    kill -KILL "$target_pid" 2>/dev/null || true
    return 0
  fi

  if [ "$target_group" != "$own_pgid" ] \
     && kill -0 -"$target_group" 2>/dev/null; then
    kill -KILL -"$target_group" 2>/dev/null || true
    return 0
  fi
  kill -KILL "$target_pid" 2>/dev/null || true
}

cat > "$work/child.sh" <<'CHILD'
set +u +e
before_home="$HOME"
before_user_home="${STRATUM_USER_HOME:-}"
before_pipefail="$(set -o | awk '$1=="pipefail"{print $2}')"

# The harness may TERMINATE the sourcing shell (an `exit N` in the
# harness), in which case the source line below never returns and the
# "source status" line is never printed. The child records that it did
# not get past the source, so the parent can tell an exit-abort from a
# harness that ran to the end.
# The probe kills this child's whole process group when the source
# bound expires, so it needs the group's id. The child reports it from
# in here: `setsid` put this shell in its own session, so this shell's
# pid IS its process-group id. Reporting it from in here means the
# probe never has to guess it, and there is no race - a read taken by
# the probe right after starting the child can catch it before setsid
# has run, when the group id is still the probe's OWN group.
printf '%s\n' "$$" > "$4"

marker="$2"
rm -f "$marker"
trap ': > "$marker"' EXIT
printf 'SOURCE NOT FINISHED\n' > "$3"

# shellcheck source=/dev/null
. "$1" >/dev/null 2>&1
source_status=$?
rm -f "$3"
printf 'source status: %s\n' "$source_status"
if [ "$source_status" -ne 0 ]; then
  # The harness aborted while being sourced. Stop here on purpose: it
  # never reached the steps that would change the options or HOME, so
  # printing HOME UNCHANGED and REACHED END would describe a shell that
  # looks clean when the operator actually got no working harness.
  echo 'SOURCE ABORTED'
  exit "$source_status"
fi
after_trap="$(trap -p EXIT)"
if [ -z "$after_trap" ]; then
  # The harness removed the caller's EXIT trap outright.
  echo 'EXIT TRAP REMOVED'
fi
printf 'flags=[%s]\n' "$-"
case "$-" in
  *e*) echo 'ERREXIT ON' ;;
  *) echo 'ERREXIT OFF' ;;
esac
case "$-" in
  *u*) echo 'NOUNSET ON' ;;
  *) echo 'NOUNSET OFF' ;;
esac
after_pipefail="$(set -o | awk '$1=="pipefail"{print $2}')"
if [ "$after_pipefail" = "$before_pipefail" ]; then
  echo 'PIPEFAIL UNCHANGED'
else
  printf 'PIPEFAIL CHANGED: %s -> %s\n' "$before_pipefail" "$after_pipefail"
fi
if [ "$HOME" = "$before_home" ]; then
  echo 'HOME UNCHANGED'
else
  printf 'HOME REDIRECTED: %s\n' "$HOME"
fi
if [ -z "${STRATUM_USER_HOME:-}" ]; then
  # No user plugin home at all. The harness is supposed to point this at
  # the fixture: `plugin eject` writes there and `plugin reset` deletes
  # from there, and with it unset they fall back to the operator's real
  # ~/.stratum/plugins. An unset value is therefore NOT clean.
  echo 'USER PLUGIN HOME NOT SET'
elif [ -n "$before_user_home" ] && [ "${STRATUM_USER_HOME:-}" = "$before_user_home" ]; then
  # The caller already had a user plugin home and the harness left it
  # alone. That is only clean if it is inside the fixture.
  case "$before_user_home" in
    "${RUN_DIR:-}"/*)
      if [ -n "${RUN_DIR:-}" ]; then
        echo 'USER PLUGIN HOME UNCHANGED'
      else
        echo 'USER PLUGIN HOME IS OUTSIDE THE FIXTURE'
      fi
      ;;
    *) echo 'USER PLUGIN HOME IS OUTSIDE THE FIXTURE' ;;
  esac
else
  # Deliberately not "HOME REDIRECTED: ..." - the probe matches that
  # phrase to mean the caller's HOME was repointed, and a substring
  # match here would report a leak that did not happen.
  printf 'USER PLUGIN HOME NOW: %s\n' "${STRATUM_USER_HOME:-}"
  # The harness is allowed to point the user plugin home at the fixture -
  # that is what keeps `plugin eject` and `plugin reset` away from the
  # operator's real plugins. It is not allowed to point it anywhere
  # else, though: that would still write into a real home.
  case "${STRATUM_USER_HOME:-}" in
    "${RUN_DIR:-}"/*)
      # RUN_DIR must be set: an empty value would make this pattern
      # "/*", which matches every path and would pass anything.
      if [ -n "${RUN_DIR:-}" ]; then
        echo 'USER PLUGIN HOME IS IN THE FIXTURE'
      else
        echo 'USER PLUGIN HOME IS OUTSIDE THE FIXTURE'
      fi
      ;;
    *) echo 'USER PLUGIN HOME IS OUTSIDE THE FIXTURE' ;;
  esac
fi
false
echo 'REACHED END'
CHILD

# Both children run in their OWN PROCESS GROUP. A harness whose EXIT
# trap hangs would otherwise hang the PROBE: the grandchild `sleep`
# keeps the output pipe open, so reading the child's output blocks
# forever and the probe reports nothing at all. Killing the whole group
# takes the grandchild with it.
#
# Without `setsid` the probe cannot run these checks safely, and a
# check that cannot run must say so rather than pass. This guard comes
# before any child is started.
if ! command -v setsid >/dev/null 2>&1; then
  printf 'INCONCLUSIVE: no `setsid` to run the probe children in their own process group\n'
  printf 'INCONCLUSIVE: no `setsid` to run the probe children in their own process group\n' >&2
  exit 2
fi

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
setsid bash "$work/child.sh" "$harness" "$work/marker" "$work/finished" "$work/child-pgid" > "$work/out" 2>&1 &
child_pid=$!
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
# markers below rather than by the status alone, so a generous bound
# does not hide a real hang.
RESOURCE_BOUND="${RESOURCE_BOUND:-60}"
# The bound for the single-source child. It is separate because that
# child sources the harness once, so it needs less time, and because a
# harness whose EXIT trap hangs would otherwise hang the probe itself.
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
setsid bash -c "
printf '%s\n' \"\$\$\" > \"\$5\"
trap ': > \"\$2\"' EXIT
. \"\$1\" >/dev/null 2>&1
: > \"\$3\"
. \"\$1\" >/dev/null 2>&1
: > \"\$4\"
" _ "$harness" "$work/marker2" "$work/sourced1" "$work/sourced2" "$work/resourced-pgid" > "$work/resourced.out" 2>&1 &
resourced_pid=$!
resourced_status=0
(
  waited=0
  while kill -0 "$resourced_pid" 2>/dev/null; do
    if [ "$waited" -ge "$RESOURCE_BOUND" ]; then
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
elif [ "$resourced_status" -eq 0 ]; then
  # The child ran to completion on its own and its EXIT trap ran and
  # returned. Nothing to interpret.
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

# The child's own EXIT trap creates the marker when it runs. If the
# harness replaced that trap, the marker is absent.
if [ -e "$work/marker" ]; then
  trap_verdict='EXIT TRAP PRESERVED'
else
  trap_verdict='EXIT TRAP REPLACED'
fi
case "$child_out" in
  *'EXIT TRAP REMOVED'*) trap_verdict='EXIT TRAP REMOVED' ;;
esac
case "$child_out" in
  *'SOURCE ABORTED'*)
    # The harness never finished, so the trap check did not happen in
    # any meaningful sense. Reporting a verdict here would put a
    # clean-looking signal next to an aborted run - the same mistake
    # the probe already stopped making for HOME and REACHED END.
    trap_verdict='EXIT TRAP NOT CHECKED (the harness aborted)'
    ;;
esac

# The harness TERMINATED the sourcing shell, so the source line never
# returned and no source status was printed. That is an abort too, and
# it has to be labelled like one.
if [ -e "$work/finished" ]; then
  case "$trap_verdict" in
    'EXIT TRAP PRESERVED')
      # The child's own trap really did run, so this verdict is true -
      # but a run that aborted is not a clean run, and the trap check
      # did not happen. Say so.
      trap_verdict='EXIT TRAP NOT CHECKED (the harness aborted)'
      ;;
  esac
fi

# The child was killed at the source bound, so it never reached the
# trap check at all. The marker is absent because the child was killed,
# NOT because the harness replaced the trap - those two look identical
# from the marker alone. Reporting the trap as replaced here would turn
# a slow but correct harness into a reported leak, which is exactly
# what this check must never do.
if [ "$source_bound_hit" -eq 1 ]; then
  trap_verdict='EXIT TRAP NOT CHECKED (the harness was killed at the source bound)'
fi

printf '%s\n' "$trap_verdict"

# Did the SOURCE check itself finish? A child the watchdog killed at the
# source bound produced no usable signal for the conclusions that are
# based on ABSENCE: its trap marker is missing because it was killed,
# not because the harness replaced the trap; it left the "SOURCE NOT
# FINISHED" file behind because it was killed, not because the harness
# terminated the shell; and it never reached "REACHED END" for the same
# reason. Those conclusions are therefore unreadable when the bound
# fired, and they are skipped.
#
# But a conclusion based on POSITIVE evidence stays admissible. If the
# child printed "ERREXIT ON" or "HOME REDIRECTED:", it really did
# observe that, and the fact that it was killed afterwards does not
# un-observe it. Discarding that would report a real leak as
# INCONCLUSIVE - the same way an inconclusive check must never hide a
# definite one.
source_inconclusive=0
if [ "$source_bound_hit" -eq 1 ]; then
  source_inconclusive=1
fi

leaked=0

# --- Positive evidence: admissible whether or not the bound fired ---
#
# The child prints these only after the source line returned, so
# seeing one means it was genuinely observed.
case "$child_out" in
  *'SOURCE ABORTED'*)
    printf 'LEAK: the harness aborted while being sourced (see source status)\n'
    leaked=1
    ;;
esac

child_out="$child_out
$trap_verdict"

case "$child_out" in
  *'ERREXIT ON'*)
    printf 'LEAK: the harness turned on errexit in the caller shell\n'
    leaked=1
    ;;
esac

case "$child_out" in
  *'NOUNSET ON'*)
    printf 'LEAK: the harness turned on nounset in the caller shell\n'
    leaked=1
    ;;
esac

case "$child_out" in
  *'PIPEFAIL CHANGED:'*)
    printf 'LEAK: the harness changed pipefail in the caller shell\n'
    leaked=1
    ;;
esac

case "$child_out" in
  *'EXIT TRAP REPLACED'*|*'EXIT TRAP REMOVED'*)
    printf 'LEAK: the harness replaced the caller EXIT trap\n'
    leaked=1
    ;;
esac

case "$child_out" in
  *'USER PLUGIN HOME IS OUTSIDE THE FIXTURE'*|*'USER PLUGIN HOME NOT SET'*)
    printf 'LEAK: the harness left the user plugin home pointing at a real home\n'
    leaked=1
    ;;
esac

case "$child_out" in
  *'HOME REDIRECTED:'*)
    printf 'LEAK: the harness repointed HOME at the fixture\n'
    leaked=1
    ;;
esac

# --- Absence-based conclusions: only when the source check finished ---
if [ "$source_inconclusive" -eq 0 ]; then
  # The harness terminated the sourcing shell: the source line never
  # returned, so the caller shell was killed by the harness.
  if [ -e "$work/finished" ]; then
    printf 'LEAK: the harness terminated the shell while being sourced (exit %s)\n' "$child_status"
    leaked=1
  fi

  case "$child_out" in
    *'REACHED END'*) ;;
    *)
      if [ -e "$work/finished" ]; then
        # The source itself never returned; that abort is already
        # reported above with its exit status. Reporting it a second
        # time as a failure AFTER sourcing would misdescribe what
        # happened.
        :
      else
        printf 'LEAK: the shell was aborted by a failing command after sourcing\n'
        leaked=1
      fi
      ;;
  esac
fi

if [ "$source_inconclusive" -eq 1 ]; then
  printf 'INCONCLUSIVE: the source check exceeded its %s s bound and was killed, so it proves nothing about leaks\n' "$SOURCE_BOUND"
  printf 'INCONCLUSIVE: the source check exceeded its %s s bound and was killed, so it proves nothing about leaks\n' "$SOURCE_BOUND" >&2
fi

if [ "$resourced_leak" -eq 1 ]; then
  leaked=1
fi

# An inconclusive re-source check is not a clean result and it is not a
# leak either. It means the probe could not observe the thing it set
# out to observe. Reporting it as OK would be a false clean - the same
# failure mode as the missing-`setsid` case - so it exits 2 and says
# why.
#
# But a definite leak found by the OTHER checks outranks it. A harness
# that clobbers the caller's trap is a leak whether or not the
# re-source check managed to finish; reporting "inconclusive" there
# would let a real defect hide behind a check that did not run. So the
# leak verdict wins, and the inconclusive line still prints so the
# reason is on the record.
if [ "$leaked" -eq 1 ]; then
  if [ "$resourced_inconclusive" -eq 1 ]; then
    printf '\nINCONCLUSIVE: the re-source check could not complete, so it proves nothing about recursion\n'
    printf 'INCONCLUSIVE: the re-source check could not complete, so it proves nothing about recursion\n' >&2
  fi
  printf '\nLEAK DETECTED: sourcing the harness changed the caller shell\n'
  exit 1
fi

if [ "$resourced_inconclusive" -eq 1 ]; then
  printf '\nINCONCLUSIVE: the re-source check could not complete, so it proves nothing about recursion\n'
  printf 'INCONCLUSIVE: the re-source check could not complete, so it proves nothing about recursion\n' >&2
  exit 2
fi

# The source check was killed at its bound and the re-source check
# completed. The re-source check is a separate child with its own
# bound and its own markers, so its verdict stands on its own - but the
# single-source check proved nothing, so the probe cannot call the
# whole run clean either. That is an inconclusive result, not a pass.
if [ "$source_inconclusive" -eq 1 ]; then
  printf '\nINCONCLUSIVE: the source check was killed at its bound, so it proves nothing about leaks\n'
  printf 'INCONCLUSIVE: the source check was killed at its bound, so it proves nothing about leaks\n' >&2
  exit 2
fi

if [ "$leaked" -eq 0 ]; then
  printf '\nOK: sourcing the harness changed nothing in the caller shell\n'
  exit 0
fi
printf '\nLEAK DETECTED: sourcing the harness changed the caller shell\n'
exit 1
