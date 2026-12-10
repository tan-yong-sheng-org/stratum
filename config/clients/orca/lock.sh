#!/usr/bin/env bash
# lock.sh - the Orca client's link lock.
#
# Sourced by link.sh and unlink.sh. It is not a script of its own: the
# kit runs the two entry scripts, and both need the same lock, so the
# lock lives in one file instead of being copied into both.
#
# What it provides:
#
#   lock_one <key> <flock|dir> <name shown in messages>
#
# takes the lock for one key. The two scripts call it in the same order
# - machine lock, then label lock - so two runs never deadlock against
# each other.
#
# The caller sets, before sourcing this file:
#
#   LINKS_DIR       the directory the lock files live in
#   LOCK_FAIL_PFX   the prefix of a failure message, e.g. LINK_FAIL
#                   or UNLINK_FAIL
#   LOCK_ACTION     what the lock is for, e.g. "another link" or
#                   "another link or unlink"
#
# The lock directories this file holds are released by the EXIT trap it
# sets, so a run that fails leaves none behind.


# One lock per key. The primitive is flock where it exists; elsewhere a
# lock directory stands in. The two namespaces are prefixed ("machine-"
# and "label-") so they are disjoint: a machine named "label-web" would
# otherwise take the lock the label "web" takes, and refuse itself.
#
# flock needs a file descriptor, and bash only has 0-9 (and `exec {var}>>`
# would need bash 4.1, which the bash 3.2 that macOS ships does not have),
# so at most one lock can be an flock. The machine lock takes it when it
# is available; the label lock always uses a lock directory, which needs
# no descriptor and can be held alongside.
LOCK_DIRS=()

lock_one() {  # $1 = key, $2 = "flock" or "dir", $3 = name shown in messages
  local key="$1" mode="$2" shown="${3:-$1}"
  if [ "$mode" = "flock" ] && command -v flock >/dev/null 2>&1; then
    local lf="$LINKS_DIR/.$key.flock"
    { exec 9>>"$lf"; } 2>/dev/null || {
      echo "$LOCK_FAIL_PFX: cannot open the link lock $lf" >&2
      exit 6
    }
    flock -n 9 || {
      echo "$LOCK_FAIL_PFX: $LOCK_ACTION for $shown is already running; wait for it to finish" >&2
      exit 6
    }
    return 0
  fi
  # Fallback: a lock directory. mkdir is atomic, so exactly one run
  # takes it. The owner pid is written inside, so a run that died
  # without cleaning up (SIGKILL, OOM kill, power loss) does not block
  # the machine forever.
  #
  # A stale lock is claimed by RENAMING it, not by deleting it: rename
  # is atomic, so of two contenders only one moves the directory, and a
  # successor's fresh lock is never removed. A lock with no pid is left
  # alone: the pid is written right after mkdir, so a missing pid means
  # either a run that is mid-acquire or an older lock, and neither is
  # proof that the owner is gone.
  #
  # The owner's user id is written next to the pid. A lock held by
  # ANOTHER user is never taken over: that lock belongs to somebody
  # else's run, and the process table cannot be asked about it (a
  # /proc mounted with hidepid hides another user's processes, so the
  # pid looks gone). Without the uid there is no way to tell that
  # apart from a dead process, and taking such a lock over is how one
  # machine ends up with two environments and a spent pairing code.
  local ld="$LINKS_DIR/.$key.lock"
  lock_acquire() {
    local pid moved moved_pid owner_uid
    if mkdir "$ld" 2>/dev/null; then
      echo $$ >"$ld/pid" 2>/dev/null
      echo "${UID:-$(id -u 2>/dev/null || echo 0)}" >"$ld/uid" 2>/dev/null
      return 0
    fi
    pid="$(cat "$ld/pid" 2>/dev/null)"
    if [ -z "$pid" ]; then
      # A lock with no pid is left alone: the pid is written right after
      # mkdir, so a missing pid means either a run that is mid-acquire or
      # an older lock, and neither is proof that the owner is gone. The
      # directory is named, because "wait for it to finish" would be a
      # lie here: there is no pid to wait for, so the run may never
      # finish. The operator has to look at the directory.
      echo "$LOCK_FAIL_PFX: the lock $ld has no pid, so its owner cannot be judged gone; it is left alone. Remove $ld if that run is gone." >&2
      exit 6
    fi
    # A lock held by another user is left alone. The owner wrote its
    # user id next to the pid, so this is decidable without the
    # process table - which is the point: a /proc mounted with hidepid
    # hides another user's processes, so asking ps about such a pid
    # answers "no such process" for a process that is very much
    # alive. A lock with no uid is an older lock, written before the
    # uid was recorded; it falls through to the process-table check
    # below, which is the conservative branch.
    owner_uid="$(cat "$ld/uid" 2>/dev/null)"
    if [ -n "$owner_uid" ] && [ "$owner_uid" != "${UID:-$(id -u 2>/dev/null || echo 0)}" ]; then
      echo "$LOCK_FAIL_PFX: the lock $ld is held by pid $pid of another user, so it is left alone; remove $ld if that run is gone" >&2
      exit 6
    fi
    # kill -0 fails with EPERM for a live process owned by another user,
    # so ask the process table. Without ps the owner cannot be judged
    # gone, so the lock is left alone and the operator is told which
    # directory to remove if the process really is gone - "wait for it
    # to finish" would be a lie, because it never will.
    # `ps -p` exits non-zero both for "no such process" and for "cannot
    # answer": BusyBox ps has no -p option, and a /proc mounted with
    # hidepid hides other users' processes. Asking about our own pid
    # separates the two, because this process is certainly alive - a
    # non-zero answer here would call a live process dead. So the owner
    # cannot be judged gone, and the lock is left alone.
    #
    # The hidepid remainder is the case of a lock with no uid: an older
    # lock, written before the uid was recorded. A foreign pid hidden
    # from this ps looks gone, and its lock is treated as stale. The
    # uid is what makes that remainder reachable at all - a lock with a
    # uid of another user was already refused above.
    if ! command -v ps >/dev/null 2>&1 || ! ps -p $$ >/dev/null 2>&1; then
      echo "$LOCK_FAIL_PFX: the lock $ld is held by pid $pid and the process table cannot be read, so the owner cannot be judged gone; remove $ld if that process is gone" >&2
      exit 6
    fi
    ps -p "$pid" >/dev/null 2>&1 && return 1
    # Two runs can judge the same dead pid stale at once. Rename is
    # atomic, so only one moves the directory, but the loser can resume
    # after the winner has put a FRESH lock back, and a plain mv would
    # then move that fresh lock away. Re-read the pid inside the moved
    # directory: if it is not the dead pid we judged, the lock is
    # someone else's fresh one and goes straight back.
    moved="$ld.stale.$$"
    mv "$ld" "$moved" 2>/dev/null || return 1
    moved_pid="$(cat "$moved/pid" 2>/dev/null)"
    if [ "$moved_pid" != "$pid" ]; then
      mv "$moved" "$ld" 2>/dev/null || true
      return 1
    fi
    rm -rf "$moved" 2>/dev/null
    mkdir "$ld" 2>/dev/null || return 1
    echo $$ >"$ld/pid" 2>/dev/null
    echo "${UID:-$(id -u 2>/dev/null || echo 0)}" >"$ld/uid" 2>/dev/null
    return 0
  }
  lock_acquire || {
    echo "$LOCK_FAIL_PFX: $LOCK_ACTION for $shown is already running; wait for it to finish" >&2
    exit 6
  }
  LOCK_DIRS+=("$ld")
  # The trap is set as soon as the first lock directory is held, so a
  # later failure (the second lock) does not leave it behind.
  trap 'for d in "${LOCK_DIRS[@]}"; do rm -rf "$d" 2>/dev/null; done' EXIT
  return 0
}
