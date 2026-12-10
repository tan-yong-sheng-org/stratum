#!/usr/bin/env bash
# unlink.sh - unlink a deployed host from the Orca app on THIS machine.
#
# Run on the CONTROL PLANE by the kit.
#
# Usage: unlink.sh <machine-name>
#
# The kit passes the machine name. link.sh records the environment it
# registered in $STRATUM_CLIENT_RECORD_DIR/<machine>.json; this script
# reads that first, because `environment rm` needs a selector and the name
# alone is ambiguous when the environment was registered under a custom
# label. Without a record the machine name is used, which is the name
# link.sh registers by default.
#
# Exit 0 when the environment is gone, including when it was never linked.
set -uo pipefail

MACHINE="${1:-}"

export PATH="$HOME/.local/bin:$PATH"

if [ -z "$MACHINE" ]; then
  echo "UNLINK_FAIL: no machine name given" >&2
  exit 6
fi
case "$MACHINE" in
  */*|*\\*|.|..)
    echo "UNLINK_FAIL: machine name '$MACHINE' is not a plain name" >&2
    exit 6
    ;;
esac

STATE_DIR="${STRATUM_STATE_DIR:-$HOME/.config/stratum}"
LINKS_DIR="${STRATUM_CLIENT_RECORD_DIR:-$STATE_DIR/client-links/orca}"
RECORDED="$LINKS_DIR/$MACHINE.json"

ORCA_BIN="$(command -v orca-ide 2>/dev/null || true)"
if [ -z "$ORCA_BIN" ] && [ -x "$HOME/.local/bin/orca-ide" ]; then
  ORCA_BIN="$HOME/.local/bin/orca-ide"
fi

if [ -z "$ORCA_BIN" ]; then
  echo "    [OK] orca-ide is not installed; nothing to unlink"
  exit 0
fi
if ! command -v python3 >/dev/null 2>&1; then
  echo "UNLINK_FAIL: python3 is required to read the Orca environment list; the link record was kept" >&2
  exit 6
fi

# Serialize with link.sh. An unlink that runs while a link is in flight
# could remove the record a link is about to write, or remove an
# environment a link just registered. The lock key is the machine name,
# the same key link.sh uses, so the two scripts exclude each other per
# machine. The primitive and the fallback mirror link.sh.
LOCK_KEY="$MACHINE"
if ! mkdir -p "$LINKS_DIR" 2>/dev/null; then
  echo "UNLINK_FAIL: cannot create the link record directory $LINKS_DIR" >&2
  exit 6
fi

# One lock per key, as in link.sh. The machine lock takes the flock when
# there is one; the label lock always uses a lock directory, because
# flock needs a file descriptor and bash only has 0-9.
LOCK_DIRS=()

lock_one() {  # $1 = key, $2 = "flock" or "dir", $3 = name shown in messages
  local key="$1" mode="$2" shown="${3:-$1}"
  if [ "$mode" = "flock" ] && command -v flock >/dev/null 2>&1; then
    local lf="$LINKS_DIR/.$key.flock"
    { exec 9>>"$lf"; } 2>/dev/null || {
      echo "UNLINK_FAIL: cannot open the link lock $lf" >&2
      exit 6
    }
    flock -n 9 || {
      echo "UNLINK_FAIL: another link or unlink for $shown is already running; wait for it to finish" >&2
      exit 6
    }
    return 0
  fi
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
      echo "UNLINK_FAIL: the lock $ld has no pid, so its owner cannot be judged gone; it is left alone. Remove $ld if that run is gone." >&2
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
      echo "UNLINK_FAIL: the lock $ld is held by pid $pid of another user, so it is left alone; remove $ld if that run is gone" >&2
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
      echo "UNLINK_FAIL: the lock $ld is held by pid $pid and the process table cannot be read, so the owner cannot be judged gone; remove $ld if that process is gone" >&2
      exit 6
    fi
    ps -p "$pid" >/dev/null 2>&1 && return 1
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
    echo "UNLINK_FAIL: another link or unlink for $shown is already running; wait for it to finish" >&2
    exit 6
  }
  LOCK_DIRS+=("$ld")
  # The trap is set as soon as the first lock directory is held, so a
  # later failure (the second lock) does not leave it behind.
  trap 'for d in "${LOCK_DIRS[@]}"; do rm -rf "$d" 2>/dev/null; done' EXIT
  return 0
}

lock_one "machine-$LOCK_KEY" flock "the machine '$MACHINE'"

# Read the record: its environment id is what selects the environment
# to remove, and its name is the label the record was written under.
NAME=""
RECORDED_ID=""
HAVE_RECORD=0
# A JSON null must read as empty, not as the text "None": get(k, "")
# returns the null itself. An id of "None" is not in the list, so the
# record would be reported as gone and its name kept, when in fact the
# record names no environment at all.
if [ -f "$RECORDED" ]; then
  if ! RECORDED_ID="$(python3 -c 'import json,sys
try:
    r = json.load(open(sys.argv[1]))
except Exception:
    raise SystemExit(1)
if not isinstance(r, dict):
    raise SystemExit(1)
machine = r.get("machine")
if machine and machine != sys.argv[2]:
    raise SystemExit(1)
print(r.get("environment_id") or "")' "$RECORDED" "$MACHINE" 2>/dev/null)"; then
    echo "UNLINK_FAIL: could not read the link record; it was kept at $RECORDED" >&2
    exit 6
  fi
  if ! NAME="$(python3 -c 'import json,sys
try:
    r = json.load(open(sys.argv[1]))
except Exception:
    raise SystemExit(1)
if not isinstance(r, dict):
    raise SystemExit(1)
machine = r.get("machine")
if machine and machine != sys.argv[2]:
    raise SystemExit(1)
print(r.get("name") or "")' "$RECORDED" "$MACHINE" 2>/dev/null)"; then
    echo "UNLINK_FAIL: could not read the link record; it was kept at $RECORDED" >&2
    exit 6
  fi
  HAVE_RECORD=1
fi
if [ -z "$NAME" ]; then
  NAME="$MACHINE"
fi
# Only a recorded id selects by id, and the name never goes in SELECTOR:
# it is compared against environment ids there, so a name that happened
# to equal one would win the id match and skip the uniqueness rule.
SELECTOR="${RECORDED_ID:-}"

# Take the label lock as well, now that the record has told us the label
# the environment was registered under. link.sh takes the machine lock
# and then the label lock, in that order, so doing the same here keeps
# the two scripts from deadlocking against each other. The namespace is
# the same one link.sh uses.
#
# A name that is not a plain name cannot be used as a lock name, but it
# must not stop the unlink: the environment is still there, and refusing
# here leaves it forever. The lock key is hashed instead, so the lock is
# still exclusive per label. link.sh hashes the same way.
case "$NAME" in
  */*|*\\*|.|..|"")
    LABEL_KEY="label-$(printf '%s' "$NAME" | cksum | cut -d' ' -f1)"
    ;;
  *)
    LABEL_KEY="label-$NAME"
    ;;
esac
lock_one "$LABEL_KEY" dir "the label '$NAME'"

# Find the environment in the list: by the recorded id, or by name when
# there is no record at all. A record that exists never selects by name.
LIST_JSON="$("$ORCA_BIN" 9>&- environment list --json 2>/dev/null)"
LIST_RC=$?
if [ "$LIST_RC" -ne 0 ] || ! printf '%s' "$LIST_JSON" | python3 -c '
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    raise SystemExit(1)
if d.get("ok") is not True or not isinstance((d.get("result") or {}).get("environments"), list):
    raise SystemExit(1)
' 2>/dev/null; then
  echo "UNLINK_FAIL: could not read the local Orca environment list; the link record was kept" >&2
  exit 6
fi

RESOLVED="$(printf '%s' "$LIST_JSON" | SELECTOR="$SELECTOR" NAME="$NAME" RECORDED_ID="$RECORDED_ID" HAVE_RECORD="$HAVE_RECORD" python3 -c '
import json, os, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print("error\t"); raise SystemExit
envs = (d.get("result") or {}).get("environments") or []
sel = os.environ.get("SELECTOR") or ""
name = os.environ.get("NAME") or ""
have_record = os.environ.get("HAVE_RECORD") == "1"
recorded_id = os.environ.get("RECORDED_ID") or ""

def eid(e):
    return e.get("id") or ""

def say(status, target=""):
    print("%s\t%s" % (status, target)); raise SystemExit

for e in envs:
    if isinstance(e, dict) and sel and eid(e) == sel:
        say("found", eid(e))

# The recorded id was not in the list. A record that names an id means
# THIS host linked a specific environment; that environment is gone, and
# the host has to be linked again. Any environment that now carries the
# name belongs to whoever registered it last - another host, the Orca
# app, or the operator by hand. Removing it would unlink a host that
# never asked to be unlinked, so the name is not used as a fallback
# here. The record is kept, and the operator is told what happened.
if recorded_id:
    said = [e for e in envs if isinstance(e, dict) and name and e.get("name") == name]
    say("gone", str(len(said)))

# A record that exists but names no environment is not proof of
# ownership: an environment carrying the name now may have been
# registered by another writer after this host lost its own, and
# removing it would unlink a host that never asked. link.sh always
# writes an id, so this is a legacy or hand-edited record; it is left
# alone and the operator is told which one it is.
if have_record:
    say("unidentified")

# No record at all, so the name is all there is. It still has to be
# unambiguous, because with several environments carrying the name one
# of them may belong to another writer.
by_name = [e for e in envs if isinstance(e, dict) and name and e.get("name") == name]
if len(by_name) > 1:
    say("ambiguous", str(len(by_name)))
elif len(by_name) == 1:
    # The environment must be removable BY ID. `environment rm --environment`
    # accepts a name too, and the CLI resolves a name against its own list,
    # where the name may not be unique. Passing the name would then remove
    # whichever environment the CLI picked, which is not provably the one
    # this host registered. An environment with no id cannot be targeted
    # safely.
    fid = eid(by_name[0])
    if fid:
        say("found", fid)
    else:
        say("noid")
else:
    say("absent")
' 2>/dev/null)"
RESOLVE_STATUS="${RESOLVED%%	*}"
RESOLVE_DETAIL="${RESOLVED#*	}"
TARGET=""
case "$RESOLVE_STATUS" in
  found) TARGET="$RESOLVE_DETAIL" ;;
  gone)
    # The record names an environment that is not in the list any more.
    echo "    [OK] the Orca environment $SELECTOR that this host was linked to is already gone"
    # The count is what the resolver measured, so the sentence uses it:
    # "another environment" would send the operator looking for one when
    # several carry the name.
    if [ "${RESOLVE_DETAIL:-0}" -eq 1 ] 2>/dev/null; then
      echo "    [warn] the name '$NAME' is now used by another environment, which was left alone"
    elif [ "${RESOLVE_DETAIL:-0}" -gt 1 ] 2>/dev/null; then
      echo "    [warn] the name '$NAME' is now used by $RESOLVE_DETAIL environments, which were left alone"
    fi
    ;;
  ambiguous)
    echo "UNLINK_FAIL: there is no link record for $MACHINE and $RESOLVE_DETAIL Orca environments carry the name '$NAME', so nothing says which one is this host's" >&2
    echo "    Remove the one this host owns in Orca by hand, then link the host again." >&2
    exit 6
    ;;
  absent)
    echo "    [OK] no Orca environment for $MACHINE"
    ;;
  unidentified)
    echo "UNLINK_FAIL: the link record for $MACHINE names no Orca environment id, so this host cannot prove which environment is its own; nothing was removed" >&2
    echo "    Remove the Orca environment '$NAME' by hand if it is this host's, then delete $RECORDED." >&2
    exit 6
    ;;
  noid)
    # The one environment carrying the name reports no id, so it cannot be
    # named to `environment rm` without handing over a name the CLI would
    # resolve on its own. There is no record to delete, so the operator is
    # not told to delete one.
    echo "UNLINK_FAIL: the Orca environment '$NAME' reports no id, so this host cannot prove it is its own; nothing was removed" >&2
    echo "    Remove it by hand if it is this host's." >&2
    exit 6
    ;;
  *)
    echo "UNLINK_FAIL: could not work out which Orca environment is this host's; nothing was removed" >&2
    exit 6
    ;;
esac
if [ -n "$TARGET" ]; then
  RM_OUT="$("$ORCA_BIN" 9>&- environment rm --environment "$TARGET" --json 2>&1)"
  RM_RC=$?
  RM_OK="$(printf '%s' "$RM_OUT" | python3 -c '
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print("no"); raise SystemExit
print("yes" if d.get("ok") is True else "no")
' 2>/dev/null)"
  if [ "$RM_RC" -eq 0 ] && [ "$RM_OK" = "yes" ]; then
    echo "    [OK] orca environment $TARGET unlinked"
  else
    ERR="$(printf '%s' "$RM_OUT" | python3 -c '
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print(""); raise SystemExit
print(((d.get("error") or {}).get("message")) or "")
' 2>/dev/null)"
    # The CLI answers `Unknown environment: <selector>` when the selector
    # names nothing. Match the whole sentence, not the phrase: an error
    # that merely mentions an unknown environment would otherwise be read
    # as "already gone", and the record below would be dropped for an
    # environment that is still there.
    case "$ERR" in
      "Unknown environment: $TARGET")
        echo "    [OK] orca environment $TARGET is not linked" ;;
      *)
        echo "    [FAIL] could not remove the orca environment $TARGET: ${ERR:-environment rm failed}" >&2
        exit 1 ;;
    esac
  fi
fi

# Drop the record so a later unlink does not act on a stale id. It is
# dropped only when the environment this host was linked to is gone: if
# another environment still carries the name, the record is what says
# which one was ours, and throwing it away would let a later unlink
# remove that other environment.
if [ -f "$RECORDED" ]; then
  if [ -n "$RECORDED_ID" ] && [ -z "$TARGET" ]; then
    echo "    [note] kept the link record for $MACHINE; it still names environment $SELECTOR"
  else
    rm -f "$RECORDED"
    echo "    [note] removed the link record for $MACHINE"
  fi
fi

exit 0
