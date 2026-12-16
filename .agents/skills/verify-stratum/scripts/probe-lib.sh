#!/usr/bin/env bash
# probe-lib.sh - the process-group machinery the shell-leak probe uses.
#
# Usage: . probe-lib.sh   (sourced, never executed)
#
# The probe runs two check children. Each one has to be killable as a
# GROUP, because a harness whose EXIT trap hangs can leave a grandchild
# running after the direct child dies: killing only the direct child
# would leave that grandchild alive. Output is written to a FILE, not
# to a pipe, so a live grandchild cannot block the probe on the output
# stream - the reason for the group kill is REAPING an orphan, not
# unblocking a read.
#
# This file holds the three pieces that make that safe:
#
#   launch_child        start a child in its own process group
#   confirm_child_group prove the child really ran in that group
#   kill_child_group    kill the group, without ever killing the probe
#
# The rule the whole file serves: the probe may only report a result it
# can prove. A group it cannot confirm is INCONCLUSIVE, never clean.

# The `ps` DEPENDENCY, declared and checked.
#
# The probe reads the process-group id of the probe itself and of each
# child. On this platform that is read with `ps -o pgid= -p PID`, and
# there is no portable way to ask the kernel for a process's group
# without it. Without `ps` on the PATH the lookup returns nothing: the
# probe's own group id is empty, so NO group is ever killed, and every
# child's group report is empty too, so EVERY run becomes a process-
# group anomaly and exits 2. A missing `ps` therefore does not fail
# loudly - it turns every clean harness into an anomaly, which reads
# like a broken harness rather than a broken environment.
#
# So the dependency is checked UP FRONT, once, and its absence is
# reported as the setup failure it is. A probe that cannot check its
# own premise must not report a verdict at all.
if ! command -v ps >/dev/null 2>&1; then
  printf 'probe: this probe needs `ps` to read a process-group id, and there is no `ps` on the PATH\n' >&2
  printf 'probe: this probe needs `ps` to read a process-group id, and there is no `ps` on the PATH\n'
  exit 2
fi

# The probe's own process-group id. A process group is never killed
# when its id equals this one - see kill_child_group below.
own_pgid="$(ps -o pgid= -p "$$" 2>/dev/null | tr -d '[:space:]')"

# Launch a check child in its OWN process group and hold its pid.
#
# JOB CONTROL DOES THIS, and it is the only mechanism that does it
# without a second process. With monitor mode ON at the moment the
# background job is started, bash puts the job in a new process group
# whose id is the job's own pid. So the pid captured in `$!` IS the
# group id - known before the child runs an instruction, with no read
# to race.
#
# The earlier version used `setsid` and assumed it never forks. That
# assumption is not guaranteed: an implementation that runs
# `setsid --fork` - or a wrapper script that does - makes `$!` the pid
# of the WRAPPER, not of the session leader it started. The probe then
# watched and killed the wrong process, saw the child "die" before it
# had done any work, and reported a clean harness as a leak. Monitor
# mode has no second process to lose track of: the job leader is the
# pid the probe holds.
#
# Monitor mode is turned back off immediately after the launch. The
# child's group already exists and stays; the probe's own shell goes
# back to not tracking jobs, so the probe's output, exit status and
# terminal foreground group are unaffected.
#
# Stdin is /dev/null: a background job in its own process group would
# otherwise be stopped by SIGTTIN the moment it read the terminal.
launch_child() {
  launch_out="$1"
  shift
  set -m
  # stdout and stderr go to SEPARATE files. The stdout file is the
  # verdict-signal stream: the probe parses it for phrases like
  # "ERREXIT ON". A harness DIAGNOSTIC that happens to contain such a
  # phrase would then be read as a leak that did not happen. The
  # diagnostic stream is forwarded to the operator's stderr instead,
  # where it belongs, and never parsed.
  #
  # The stderr file is derived from the stdout path, so the callers
  # keep their single-argument shape.
  "$@" > "$launch_out" 2> "$launch_out.err" < /dev/null &
  launched_pid=$!
  set +m
}

# Whether a child failed to prove it ran in the group the probe holds.
# It is verdict-bearing: see the final decision in the probe.
pgid_anomaly=0

# Confirm that a child really ran in the process group the probe holds.
#
# The probe kills a GROUP, so the group id has to be the child's own
# group. The child reports the group id it is ACTUALLY in, read from
# the kernel; the probe compares that with the pid it launched. A match
# means the group the probe would kill is the child's group. Anything
# else - no file, an empty file, a non-numeric value, a different id -
# means the probe cannot prove that, so the run is INCONCLUSIVE rather
# than clean.
#
# This runs on EVERY child, not only after a bound kill. The earlier
# version only looked at the report from inside kill_child_group, which
# runs only when a bound expires, so a fast clean run never
# cross-checked the group id at all: a child that reported the wrong
# group, or reported none, was accepted as clean.
#
# A check that could not verify its own premise must not report
# success, so the anomaly is printed on BOTH streams and forces exit 2.
confirm_child_group() {
  confirm_label="$1"
  confirm_pid="$2"
  confirm_file="$3"

  if [ ! -s "$confirm_file" ]; then
    printf 'ANOMALY: the %s child did not report its process group, so the probe cannot prove which group it would kill\n' "$confirm_label"
    printf 'ANOMALY: the %s child did not report its process group, so the probe cannot prove which group it would kill\n' "$confirm_label" >&2
    pgid_anomaly=1
    return 0
  fi

  confirm_group="$(tr -d '[:space:]' < "$confirm_file" 2>/dev/null || true)"
  case "$confirm_group" in
    ''|*[!0-9]*)
      printf 'ANOMALY: the %s child reported [%s] as its process group, which is not a process-group id\n' "$confirm_label" "$confirm_group"
      printf 'ANOMALY: the %s child reported [%s] as its process group, which is not a process-group id\n' "$confirm_label" "$confirm_group" >&2
      pgid_anomaly=1
      return 0
      ;;
  esac

  if [ "$confirm_group" != "$confirm_pid" ]; then
    printf 'ANOMALY: the %s child reported group %s but its pid is %s, so the probe cannot prove it watched the group it would kill\n' "$confirm_label" "$confirm_group" "$confirm_pid"
    printf 'ANOMALY: the %s child reported group %s but its pid is %s, so the probe cannot prove it watched the group it would kill\n' "$confirm_label" "$confirm_group" "$confirm_pid" >&2
    pgid_anomaly=1
  fi
  return 0
}

# Kill a child and everything it spawned.
#
# THE GROUP ID IS THE CHILD'S OWN PID. launch_child starts the child
# with monitor mode on, so the job leader bash created IS the pid the
# probe holds, and a job leader is also its process-group leader. The
# group id is therefore known BEFORE the child runs a single
# instruction, with no read to race.
#
# The earlier version asked `ps` for the child's group id right after
# forking. That is a race: the child may not have been put in its group
# yet, in which case its group id is still the probe's OWN group, and
# killing that group kills the probe itself, with no verdict and no
# work directory left behind.
#
# The child also writes the group id it is actually in to a file. That
# file is CONFIRMATION, not the source of truth: it is written by the
# child after it starts, so it may not exist yet when the bound
# expires. It is cross-checked for EVERY child by confirm_child_group,
# not only here, so a fast run cannot skip it. If it exists and
# disagrees with the pid, that is an anomaly worth reporting rather
# than a reason to silently downgrade the kill.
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
  if [ "$target_group" = "$own_pgid" ]; then
    # The group is the probe's OWN group. Killing it would kill the
    # probe: no verdict, no evidence, nothing left behind.
    kill -KILL "$target_pid" 2>/dev/null || true
    return 0
  fi
  if ! kill -0 -"$target_group" 2>/dev/null; then
    # No such group. Kill the child directly.
    kill -KILL "$target_pid" 2>/dev/null || true
    return 0
  fi
  kill -KILL -"$target_group" 2>/dev/null || true
  return 0
}
