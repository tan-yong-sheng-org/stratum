#!/usr/bin/env bash
# link.sh - link a deployed host into the Orca app on THIS machine.
#
# Run on the CONTROL PLANE by the kit. It reads the pairing offer the
# remote half minted (PAIRING_URL<TAB>ENDPOINT on stdin) and registers it
# with the operator's local Orca.
#
# Steps:
#   1. read the pairing offer from stdin
#   2. check the orca-ide CLI and the saved environment list
#   3. decide, BEFORE spending the pairing code, what to do
#   4. register a new pairing offer
#   5. record what was linked, so unlink.sh can find it later
#
# Why the order matters
# ---------------------
# An Orca pairing code is single use. `orca-ide environment add` spends
# the code even when the add is REFUSED, and the refusal it gives for a
# server that is already paired is the one this script is most likely to
# hit, because re-linking a host is normal. So this script never calls
# `add` speculatively, and never removes anything before it knows the add
# can succeed: a label that belongs to a DIFFERENT host is refused before
# anything is changed, and an entry that is already this machine's own
# pairing is left alone (the operator is asked to unlink it first).
#
# Which entry belongs to this machine? Not the offer: the offer carries a
# fresh device id every time, so it cannot be matched against a saved
# environment. The link record does: link.sh wrote the environment id for
# this machine when it linked it, and that id names the entry this run is
# about.
#
# The record lives at $STRATUM_CLIENT_RECORD_DIR/<machine>.json and holds
# the environment id, the name it was registered under, the endpoint, and
# the machine name it was written for.
set -uo pipefail

# The kit passes: access, label, ssh_config, machine_name.
# Orca has no access level (a pairing either works or it does not) and no
# ssh config, so the first and third arguments are ignored. The label is
# the name the environment is registered under.
ACCESS="${1:-}"
LABEL="${2:-}"
SSH_CONFIG="${3:-}"
MACHINE="${4:-}"

if [ -n "$MACHINE" ]; then
  case "$MACHINE" in
    */*|*\\*|.|..)
      echo "LINK_FAIL: machine name '$MACHINE' is not a plain name" >&2
      exit 6
      ;;
  esac
fi

export PATH="$HOME/.local/bin:$PATH"

# --- 1. read the pairing offer ---------------------------------------------
#
# The remote half prints diagnostics plus one tab-separated line: the
# pairing URL, a tab, the endpoint. Scan for the line that has a tab, the
# way the t3 client does, so a diagnostic is never mistaken for the offer.
LINE=""
INPUT=""
while IFS= read -r l || [ -n "$l" ]; do
  case "$l" in
    *"$(printf '\t')"*) LINE="$l"; break ;;
  esac
  INPUT="$INPUT$l
"
done
[ -n "$LINE" ] || LINE="$INPUT"

if [ -z "$LINE" ]; then
  echo "LINK_FAIL: the remote half produced no pairing line" >&2
  exit 6
fi

IFS="$(printf '\t')" read -r PAIR_URL ENDPOINT <<EOF
$LINE
EOF

if [ -z "$PAIR_URL" ]; then
  echo "LINK_FAIL: could not read the pairing URL" >&2
  exit 6
fi

case "$PAIR_URL" in
  orca://pair\?code=*)
    # The code is everything after "code=". It is what the CLI quotes
    # when it rejects a code, so it is what has to be kept out of any
    # message. It is never printed.
    PAIR_CODE="${PAIR_URL#orca://pair?code=}"
    if [ -z "$PAIR_CODE" ]; then
      echo "LINK_FAIL: the pairing URL carries no pairing code" >&2
      exit 6
    fi
    ;;
  *)
    echo "LINK_FAIL: the pairing URL is not an Orca pairing code" >&2
    exit 6
    ;;
esac

# The name the environment is registered under. An empty label means
# "name it after the machine", and a machine with no name cannot be
# registered: Orca needs a name, and an unnamed environment would be
# impossible to unlink later.
if [ -z "$LABEL" ]; then
  LABEL="$MACHINE"
fi
if [ -z "$LABEL" ]; then
  echo "LINK_FAIL: no name to register the environment under" >&2
  exit 6
fi

# --- 2. find the local CLI ---------------------------------------------------
ORCA_BIN="$(command -v orca-ide 2>/dev/null || true)"
if [ -z "$ORCA_BIN" ] && [ -x "$HOME/.local/bin/orca-ide" ]; then
  ORCA_BIN="$HOME/.local/bin/orca-ide"
fi
if [ -z "$ORCA_BIN" ]; then
  echo "LINK_FAIL: no usable local 'orca-ide' CLI (looked on PATH and in ~/.local/bin)" >&2
  exit 6
fi
if ! command -v python3 >/dev/null 2>&1; then
  echo "LINK_FAIL: python3 is required to read the Orca environment list; the pairing code was not used" >&2
  exit 6
fi

# --- 3. work out what to do, before spending the code ------------------------
#
# The record for this machine names the entry a previous link created.
# Without a record, only an exact label match is safe to identify;
# endpoints can be shared or reassigned, so they do not prove a saved
# entry is this machine.
STATE_DIR="${STRATUM_STATE_DIR:-$HOME/.config/stratum}"
LINKS_DIR="${STRATUM_CLIENT_RECORD_DIR:-$STATE_DIR/client-links/orca}"

# Serialize the check, the add and the record write per machine. Two
# concurrent runs for the same machine would otherwise both pass the
# environment-list check, both register an environment, and the later
# record write would hide the earlier one from unlink.sh.
#
# `flock` is the primitive when it is available: it is atomic, and the
# kit's own create gate uses the same call. Where it is missing (a stock
# macOS has no flock binary) a lock directory stands in.
LOCK_KEY="$MACHINE"
# The key becomes a file or directory name under the record directory, so
# it must be a plain name. Without a machine name the label lock below is
# the only lock, so no key to check.
if [ -n "$LOCK_KEY" ]; then
  case "$LOCK_KEY" in
    */*|*\\*|.|..)
      echo "LINK_FAIL: cannot use '$LOCK_KEY' as a link lock name" >&2
      exit 6
      ;;
  esac
fi
if ! mkdir -p "$LINKS_DIR" 2>/dev/null; then
  echo "LINK_FAIL: cannot create the link record directory $LINKS_DIR" >&2
  exit 6
fi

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
      echo "LINK_FAIL: cannot open the link lock $lf" >&2
      exit 6
    }
    flock -n 9 || {
      echo "LINK_FAIL: another link for $shown is already running; wait for it to finish" >&2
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
      echo "LINK_FAIL: the lock $ld has no pid, so its owner cannot be judged gone; it is left alone. Remove $ld if that run is gone." >&2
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
      echo "LINK_FAIL: the lock $ld is held by pid $pid of another user, so it is left alone; remove $ld if that run is gone" >&2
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
      echo "LINK_FAIL: the lock $ld is held by pid $pid and the process table cannot be read, so the owner cannot be judged gone; remove $ld if that process is gone" >&2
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
    echo "LINK_FAIL: another link for $shown is already running; wait for it to finish" >&2
    exit 6
  }
  LOCK_DIRS+=("$ld")
  # The trap is set as soon as the first lock directory is held, so a
  # later failure (the second lock) does not leave it behind.
  trap 'for d in "${LOCK_DIRS[@]}"; do rm -rf "$d" 2>/dev/null; done' EXIT
  return 0
}

# The machine lock. A link without a machine name has no record to
# guard, so the label lock below is what serializes it. An unlink of
# that label takes the same label lock only when the operator passes
# the label as the machine name; there is no record to race over
# otherwise.
if [ -n "$LOCK_KEY" ]; then
  lock_one "machine-$LOCK_KEY" flock "the machine '$MACHINE'"
fi

# A second lock, keyed by the label. The machine lock does not cover the
# case where two machines carry the same label: they take different locks,
# both see the label free, and both call `environment add`. The second one
# is refused by Orca only after its pairing code has been spent.
#
# The label lock lives under "label-<label>", its own namespace, so it
# can never collide with a machine lock (a machine named "label-web"
# would otherwise take the lock the label "web" takes).
#
# The order is always machine then label, so two runs never deadlock.
case "$LABEL" in
  */*|*\\*|.|..|"")
    # A label that is not a plain name cannot be a lock name, but it must
    # not stop the link either. The lock key is hashed instead, so the
    # lock is still exclusive per label. unlink.sh hashes the same way.
    LABEL_KEY="label-$(printf '%s' "$LABEL" | cksum | cut -d' ' -f1)"
    ;;
  *)
    LABEL_KEY="label-$LABEL"
    ;;
esac
lock_one "$LABEL_KEY" dir "the label '$LABEL'"

RECORDED_ID=""
RECORDED_NAME=""
if [ -n "$MACHINE" ] && [ -f "$LINKS_DIR/$MACHINE.json" ]; then
  # The record path is keyed by the machine name, but on a case
  # insensitive filesystem "Web-01" and "web-01" share one file. The
  # record therefore also carries the machine name it was written for,
  # and a record written for a different machine is not trusted.
  RECORDED_ID="$(python3 -c '
import json, sys
try:
    d = json.load(open(sys.argv[1]))
except Exception:
    print(""); raise SystemExit
machine = d.get("machine")
if machine and machine != sys.argv[2]:
    print(""); raise SystemExit
print(d.get("environment_id") or "")
' "$LINKS_DIR/$MACHINE.json" "$MACHINE" 2>/dev/null)"
  RECORDED_NAME="$(python3 -c '
import json, sys
try:
    d = json.load(open(sys.argv[1]))
except Exception:
    print(""); raise SystemExit
machine = d.get("machine")
if machine and machine != sys.argv[2]:
    print(""); raise SystemExit
print(d.get("name") or "")
' "$LINKS_DIR/$MACHINE.json" "$MACHINE" 2>/dev/null)"
fi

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
  echo "LINK_FAIL: could not read the local Orca environment list; the pairing code was not used" >&2
  exit 6
fi

# The list is passed to python as a FILE, not on stdin and not through the
# environment. A heredoc would replace stdin, so the python would read the
# script instead of the list; and an environment variable has a size limit
# that a long environment list could exceed. A file has neither problem.
LIST_FILE="$LINKS_DIR/.list.$$"
LIST_OK=0
if printf '%s' "$LIST_JSON" > "$LIST_FILE" 2>/dev/null; then
  LIST_OK=1
  trap 'rm -f "$LIST_FILE" 2>/dev/null; for d in "${LOCK_DIRS[@]}"; do rm -rf "$d" 2>/dev/null; done' EXIT
fi

# Decide, in one place, what the environment list says. Print:
#   <action> <existing-id> <existing-name>
# where action is one of:
#   add       - no matching saved environment; register the offer
#   already   - this host is already linked; keep it and ask for an explicit unlink
#   conflict  - the requested label belongs to another host; change nothing
DECISION=""
if [ "$LIST_OK" -eq 1 ]; then
  DECISION="$(LABEL="$LABEL" RECORDED_ID="$RECORDED_ID" \
              RECORDED_NAME="$RECORDED_NAME" python3 -c '
import json, os, sys

label = os.environ["LABEL"]
recorded_id = os.environ["RECORDED_ID"]
recorded_name = os.environ["RECORDED_NAME"]

try:
    doc = json.load(open(sys.argv[1]))
except Exception:
    doc = {}
envs = [e for e in ((doc.get("result") or {}).get("environments") or []) if isinstance(e, dict)]

by_id = {}
by_name = {}
for e in envs:
    if e.get("id"):
        by_id[e["id"]] = e
    if e.get("name"):
        by_name.setdefault(e["name"], e)

# The entry this run is about: the one the record points at.
mine = by_id.get(recorded_id) if recorded_id else None
if mine is None and not recorded_id and recorded_name:
    # No id recorded, but we know the name we used last time.
    mine = by_name.get(recorded_name)

holder = by_name.get(label)

if mine is not None:
    # The label is ours if it is the entry we are about, or if nothing
    # holds it. If another host holds it, the two would collide in Orca.
    if holder is not None and holder.get("id") != mine.get("id"):
        print("conflict\t%s\t%s" % (holder.get("id") or "", holder.get("name") or ""))
    else:
        print("already\t%s\t%s" % (mine.get("id") or "", mine.get("name") or ""))
elif holder is not None:
    # The label is taken. It could be an entry for this same host that
    # was registered outside stratum (or whose record was lost), or an
    # entry for a different host. Refuse either way: replacing it
    # silently would point the wrong host at this pairing. The two
    # cases have different remedies, so the message tells them apart.
    print("conflict-self\t%s\t%s" % (holder.get("id") or "", holder.get("name") or ""))
else:
    print("add\t\t")
' "$LIST_FILE"
)"
fi
rm -f "$LIST_FILE" 2>/dev/null

IFS="$(printf '\t')" read -r ACTION EXISTING_ID EXISTING_NAME <<EOF
$DECISION
EOF

# Set when the host is already linked: the environment is kept and only
# the record is written. The add is skipped, so the pairing code is not
# spent.
RECORD_ONLY=0

case "$ACTION" in
  conflict)
    echo "LINK_FAIL: the name '$LABEL' is already used by another Orca server (environment '${EXISTING_NAME:-unnamed}', id '${EXISTING_ID:-unknown}'); choose another label" >&2
    exit 6
    ;;
  conflict-self)
    if [ -n "$RECORDED_ID$RECORDED_NAME" ]; then
      # Say which environment is gone and which holds the name.
      echo "LINK_FAIL: this host was linked to Orca environment '${RECORDED_ID:-$RECORDED_NAME}', which is gone, and the name '$LABEL' is now used by environment '${EXISTING_NAME:-unnamed}' (id '${EXISTING_ID:-unknown}')." >&2
      echo "    That other environment was left alone. Remove it in Orca if it is this host's, or choose another label." >&2
    else
      echo "LINK_FAIL: the name '$LABEL' is already used by Orca environment '${EXISTING_NAME:-unnamed}' (id '${EXISTING_ID:-unknown}'), and this host has no link record for it." >&2
      echo "    If that environment is this host's, remove it in Orca and retry; otherwise choose another label." >&2
    fi
    exit 6
    ;;
  already)
    # This host is already linked in Orca. That is a SUCCESS, not a
    # failure: the link the operator asked for exists, and the pairing
    # code was not spent - the environment already points at this host.
    #
    # It has to be a success because the link is re-run whenever the
    # client's link script changes: the kit folds the script into the
    # link hash, so an edited link.sh invalidates the link and runs this
    # script again. Refusing here would make every such edit fail the
    # apply of every already-linked host, over a link that is in fact
    # fine.
    #
    # The environment is kept as it is. Re-registering it would spend a
    # second pairing code on a host that is already paired, which the
    # CLI refuses anyway - and the refusal costs the code.
    ENV_ID="$EXISTING_ID"
    ENV_ID_FROM_ENVELOPE=0
    RECORD_ONLY=1
    if [ -z "$ENV_ID" ]; then
      # The environment was found by name, and it carries no id. The
      # link is fine - it points at this host - but a record without an
      # id cannot be selected for removal, so unlink.sh would have to
      # match by name. That is a weaker guarantee: the name is unique
      # in Orca today, but it is the operator's to reuse. Say so
      # rather than writing a record that pretends to be precise.
      echo "    [note] the linked Orca environment carries no id; the record will name it, and unlink will match it by name" >&2
    fi
    ;;
  add) ;;
  *)
    # An empty or unknown decision means the environment list could not be
    # interpreted. Adding anyway could spend the single-use code against a
    # host that is already linked, so this fails closed.
    echo "LINK_FAIL: could not decide whether '$LABEL' is already linked; the pairing code was not used" >&2
    exit 6
    ;;
esac

# --- 4. register -------------------------------------------------------------
#
# Orca's CLI takes the pairing code only as a flag; there is no environment
# variable or stdin form. The code is therefore visible in the process list
# for the moment the command runs. That is accepted: the command runs on
# the operator's own machine, and the code is never echoed into the output.
#
# The add itself is skipped when the host is already linked: the
# environment exists and points at this host, so registering it again
# would spend a second pairing code on a host the CLI refuses anyway.
env_id() {  # $1 = JSON envelope
  printf '%s' "$1" | python3 -c '
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print(""); raise SystemExit
print((((d.get("result") or {}).get("environment") or {}).get("id")) or "")
' 2>/dev/null
}

env_ok() {  # $1 = JSON envelope -> yes | no | unknown
  printf '%s' "$1" | python3 -c '
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print("unknown"); raise SystemExit
ok = d.get("ok")
if ok is True:
    print("yes")
elif ok is False:
    print("no")
else:
    print("unknown")
' 2>/dev/null
}

env_ids() {  # $1 = JSON envelope -> space-separated environment ids
  printf '%s' "$1" | python3 -c '
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print(""); raise SystemExit
print(" ".join(str(e.get("id")) for e in ((d.get("result") or {}).get("environments") or [])
             if isinstance(e, dict) and e.get("id")))
' 2>/dev/null
}

err_msg() {  # $1 = JSON envelope
  printf '%s' "$1" | python3 -c '
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print(""); raise SystemExit
print(((d.get("error") or {}).get("message")) or "")
' 2>/dev/null
}

if [ "$RECORD_ONLY" -eq 1 ]; then
  # Already linked: the environment exists and points at this host, so
  # the add is skipped entirely. Calling it would spend a second
  # pairing code on a host the CLI refuses anyway, and the refusal
  # costs the code.
  echo "    [ok] this host is already linked in Orca as '$LABEL' ($ENV_ID); the pairing code was not used"
else

ADD_OUT="$("$ORCA_BIN" 9>&- environment add --name "$LABEL" --pairing-code "$PAIR_URL" --json 2>/dev/null)"
ADD_RC=$?
ADD_OK="$(env_ok "$ADD_OUT")"

if [ "$ADD_RC" -ne 0 ] || [ "$ADD_OK" != "yes" ]; then
  ERR="$(err_msg "$ADD_OUT")"
  # A CLI error can quote the rejected credential, either as the whole
  # URL or as the bare code. Neither may reach the operator's logs (the
  # kit captures this script's stderr and puts it in the apply log), so
  # both are replaced before the message is printed. The replacement is
  # done in the shell, not in a child process, so the code does not
  # land on a second command line either.
  ERR="${ERR//"$PAIR_URL"/[redacted]}"
  ERR="${ERR//"$PAIR_CODE"/[redacted]}"
  EXTRA=""
  if [ "$ADD_OK" = "yes" ]; then
    # The envelope says the add succeeded but the CLI exited non-zero. The
    # environment exists and its id is in the envelope, so it can be removed
    # safely, exactly as the record-write path does below.
    ENV_ID="$(env_id "$ADD_OUT")"
    if [ -n "$ENV_ID" ]; then
      if "$ORCA_BIN" 9>&- environment rm --environment "$ENV_ID" --json >/dev/null 2>&1; then
        echo "    [warn] the add reported success but exited $ADD_RC; removed the Orca environment $ENV_ID it registered" >&2
      else
        echo "    [warn] the add reported success but exited $ADD_RC; remove the Orca environment $ENV_ID by hand" >&2
      fi
    else
      EXTRA="; the add reported success but carried no environment id, so an Orca environment named '$LABEL' may exist that no record points at"
    fi
  elif [ "$ADD_OK" != "no" ]; then
    # ok:false is an explicit refusal, so Orca registered nothing. Any other
    # outcome is unknown: the CLI may have registered the environment and
    # then failed to report it. Re-list and name a suspect, so an environment
    # no record points at is visible instead of silent. It is not removed
    # here: an id found by a name lookup cannot be proven to be this run's,
    # and removing another writer's environment would break a link the
    # operator did not ask to break.
    SUSPECT="$("$ORCA_BIN" 9>&- environment list --json 2>/dev/null | python3 -c '
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print(""); raise SystemExit
label = sys.argv[1]
before = set(sys.argv[2].split())
for e in (d.get("result") or {}).get("environments") or []:
    if isinstance(e, dict) and e.get("name") == label:
        eid = e.get("id") or ""
        if eid and eid not in before:
            print(eid); break
' "$LABEL" "$(env_ids "$LIST_JSON")" 2>/dev/null)"
    if [ -n "$SUSPECT" ]; then
      EXTRA="; Orca may hold environment $SUSPECT named '$LABEL' that no Stratum record points at - check Orca and remove it if it is unwanted"
    fi
  fi
  echo "LINK_FAIL: could not register the Orca environment as '$LABEL': ${ERR:-orca-ide environment add failed}${EXTRA}" >&2
  exit 6
fi

ENV_ID="$(env_id "$ADD_OUT")"
ENV_ID_FROM_ENVELOPE=1
if [ -z "$ENV_ID" ]; then
  ENV_ID_FROM_ENVELOPE=0
  # The add succeeded but the envelope carried no id. The environment
  # exists in Orca, so it has to be found there: an entry that was not
  # registered would leave an Orca entry that no later unlink can target.
  ENV_ID="$("$ORCA_BIN" 9>&- environment list --json 2>/dev/null | python3 -c '
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print(""); raise SystemExit
name = sys.argv[1]
found = [e["id"] for e in (d.get("result") or {}).get("environments") or []
         if isinstance(e, dict) and e.get("name") == name and e.get("id")]
# Only an unambiguous name is accepted: with several environments
# carrying the name, one of them may belong to another writer, and a
# later unlink matches by id, so it would remove that one instead.
if len(found) == 1:
    print(found[0])
else:
    print("")
' "$LABEL" 2>/dev/null)"
fi
if [ -z "$ENV_ID" ]; then
  # Neither the envelope nor the list names it. The environment cannot
  # be identified, so it cannot be removed safely: a name-keyed remove
  # could delete an entry another writer (the Orca app, another link)
  # created in the meantime. Report it and leave it to the operator.
  echo "LINK_FAIL: the environment was registered as '$LABEL' but could not be identified" >&2
  echo "    [warn] remove the Orca environment '$LABEL' by hand" >&2
  exit 6
fi

echo "    [ok] registered Orca environment '$LABEL' ($ENV_ID)"

fi

# --- 5. record the link ------------------------------------------------------
#
# Write-then-rename: a crash mid-write must not leave a truncated record
# behind. If the record cannot be committed, remove the new environment so
# a successful link never becomes an untracked Orca entry.
if [ -n "$MACHINE" ]; then
  RECORD_OK=0
  if mkdir -p "$LINKS_DIR" 2>/dev/null; then
    # The temp file is created and written by python itself, on a file
    # descriptor it holds open. It is never reopened by name, so nothing
    # can be swapped in between the create and the write.
    TMP="$(LINKS_DIR="$LINKS_DIR" python3 - "$ENV_ID" "$LABEL" "$ENDPOINT" "$MACHINE" <<'PY'
import json, os, sys, tempfile

env_id, label, endpoint, machine = sys.argv[1:5]
doc = {
    "environment_id": env_id,
    "name": label,
    "endpoint": endpoint,
    "machine": machine,
}
fd, path = tempfile.mkstemp(dir=os.environ["LINKS_DIR"], prefix=".%s." % machine)
try:
    with os.fdopen(fd, "w") as fh:
        json.dump(doc, fh, indent=2)
        fh.write("\n")
    os.chmod(path, 0o600)
except Exception:
    os.unlink(path)
    raise SystemExit(1)
print(path)
PY
)"
    if [ -n "$TMP" ]; then
      if mv "$TMP" "$LINKS_DIR/$MACHINE.json"; then
        RECORD_OK=1
        echo "    [ok] recorded Orca environment id for $MACHINE"
      else
        rm -f "$TMP"
      fi
    fi
  fi
  if [ "$RECORD_OK" -ne 1 ]; then
    # Only an environment this run's own add reported can be removed
    # safely. An id found by name lookup could belong to an entry
    # another writer created, and removing that would break a link the
    # operator did not ask to break.
    if [ "$ENV_ID_FROM_ENVELOPE" -eq 1 ]; then
      # The message says what happened, not what is about to happen: the
      # removal runs below, and it may fail.
      if "$ORCA_BIN" 9>&- environment rm --environment "$ENV_ID" --json >/dev/null 2>&1; then
        echo "LINK_FAIL: the environment was registered, but its link record could not be saved; the new environment was removed" >&2
      else
        echo "LINK_FAIL: the environment was registered, but its link record could not be saved; the new environment was left in place" >&2
        echo "    [warn] remove the Orca environment $ENV_ID by hand" >&2
      fi
    elif [ "$RECORD_ONLY" -eq 1 ]; then
      # The host was already linked. The environment was NOT registered
      # by this run, so it is not this run's to remove: removing it
      # would break a link the operator did not ask to break. The
      # environment stays; only the record is missing.
      echo "LINK_FAIL: this host is linked in Orca as '$LABEL', but its link record could not be saved; the existing environment was left in place" >&2
      echo "    [warn] unlink will match the environment by name; save the record by hand if you can" >&2
    else
      echo "LINK_FAIL: the environment was registered, but its link record could not be saved; it was left in place" >&2
      echo "    [warn] remove the Orca environment '$LABEL' by hand" >&2
    fi
    exit 6
  fi
else
  echo "    [warn] no machine name; no link record written, unlink will match by name"
fi

exit 0
