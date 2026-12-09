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
# server that is already paired ("This server is already paired as X") is
# the one this script is most likely to hit, because re-linking a host is
# normal. So this script never calls `add` speculatively, and never
# removes anything before it knows the add can succeed:
#
#   - the label is checked against the environment list first, so a label
#     that belongs to a DIFFERENT host is refused before anything is
#     changed
#   - an entry that is already this machine's own pairing is left alone:
#     the operator is asked to unlink it first, because replacing it
#     would mean removing a working link before the new code is known to
#     be good
#
# Which entry belongs to this machine? Not the offer: the offer carries a
# fresh device id every time the host prints one, so it cannot be matched
# against a saved environment. The link record does: link.sh wrote the
# environment id for this machine when it linked it, and that id names
# exactly the entry this run is about.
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
while IFS= read -r l; do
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
  orca://pair?code=*) ;;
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
# macOS has no flock binary) a lock directory stands in, and that path
# is documented below with the race it cannot close.
LOCK_KEY="${MACHINE:-$LABEL}"
# The lock key becomes a file or directory name under the record
# directory, so it must be a plain name: a label is operator config and
# is not validated anywhere else, and a separator or a dot segment would
# put the lock outside it.
case "$LOCK_KEY" in
  */*|*\\*|.|..|"")
    echo "LINK_FAIL: cannot use '$LOCK_KEY' as a link lock name" >&2
    exit 6
    ;;
esac
if ! mkdir -p "$LINKS_DIR" 2>/dev/null; then
  echo "LINK_FAIL: cannot create the link record directory $LINKS_DIR" >&2
  exit 6
fi

busy() {
  echo "LINK_FAIL: another link for '$LOCK_KEY' is already running; wait for it to finish" >&2
  exit 6
}

if command -v flock >/dev/null 2>&1; then
  LOCK_FILE="$LINKS_DIR/.$LOCK_KEY.flock"
  exec 9>>"$LOCK_FILE" 2>/dev/null || {
    echo "LINK_FAIL: cannot open the link lock $LOCK_FILE" >&2
    exit 6
  }
  flock -n 9 || busy
  # The kernel drops the lock when the process exits, so no trap is
  # needed here.
else
  # Fallback: a lock directory. mkdir is atomic, so exactly one run
  # takes it. The owner pid is written inside, so a run that died
  # without cleaning up (SIGKILL, OOM kill, power loss) does not block
  # the machine forever.
  #
  # A stale lock is claimed by RENAMING it, not by deleting it: rename
  # is atomic, so of two contenders only one moves the directory, and a
  # successor's fresh lock is never removed. A lock with no pid is left
  # alone: the pid is written immediately after mkdir, so a missing pid
  # means either a run that is mid-acquire or a lock from an older
  # version, and neither is proof that the owner is gone.
  LOCK_DIR="$LINKS_DIR/.$LOCK_KEY.lock"
  lock_acquire() {
    local pid moved
    if mkdir "$LOCK_DIR" 2>/dev/null; then
      echo $$ >"$LOCK_DIR/pid" 2>/dev/null
      return 0
    fi
    pid="$(cat "$LOCK_DIR/pid" 2>/dev/null)"
    [ -n "$pid" ] || return 1
    kill -0 "$pid" 2>/dev/null && return 1
    moved="$LOCK_DIR.stale.$$"
    mv "$LOCK_DIR" "$moved" 2>/dev/null || return 1
    rm -rf "$moved" 2>/dev/null
    mkdir "$LOCK_DIR" 2>/dev/null || return 1
    echo $$ >"$LOCK_DIR/pid" 2>/dev/null
    return 0
  }
  lock_acquire || busy
  trap 'rm -rf "$LOCK_DIR" 2>/dev/null' EXIT
fi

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

LIST_JSON="$("$ORCA_BIN" environment list --json 2>/dev/null)"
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

# Decide, in one place, what the environment list says. Print:
#   <action> <existing-id> <existing-name>
# where action is one of:
#   add       - no matching saved environment; register the offer
#   already   - this host is already linked; keep it and ask for an explicit unlink
#   conflict  - the requested label belongs to another host; change nothing
DECISION="$(LABEL="$LABEL" RECORDED_ID="$RECORDED_ID" \
            RECORDED_NAME="$RECORDED_NAME" LIST_JSON="$LIST_JSON" python3 - <<'PY'
import json, os

label = os.environ["LABEL"]
recorded_id = os.environ["RECORDED_ID"]
recorded_name = os.environ["RECORDED_NAME"]

try:
    doc = json.loads(os.environ["LIST_JSON"])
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
    # No record for this machine, but the label is taken. It could be an
    # entry for this same host that was registered outside stratum, or an
    # entry for a different host. Refuse either way: replacing it silently
    # would point the wrong host at this pairing.
    print("conflict\t%s\t%s" % (holder.get("id") or "", holder.get("name") or ""))
else:
    print("add\t\t")
PY
)"

IFS="$(printf '\t')" read -r ACTION EXISTING_ID EXISTING_NAME <<EOF
$DECISION
EOF

case "$ACTION" in
  conflict)
    echo "LINK_FAIL: the name '$LABEL' is already used by another Orca server; choose another label" >&2
    exit 6
    ;;
  already)
    echo "LINK_FAIL: this host is already linked in Orca. Its environment was kept, and the pairing code was not used." >&2
    echo "    Remove the existing environment in Orca, then retry the Stratum link." >&2
    exit 6
    ;;
esac

# --- 4. register -------------------------------------------------------------
#
# Orca's CLI takes the pairing code only as a flag; there is no environment
# variable or stdin form. The code is therefore visible in the process list
# for the moment the command runs. That is accepted: the command runs on
# the operator's own machine, and the code is never echoed into the output.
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

env_ok() {  # $1 = JSON envelope
  printf '%s' "$1" | python3 -c '
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print("no"); raise SystemExit
print("yes" if d.get("ok") is True else "no")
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

ADD_OUT="$("$ORCA_BIN" environment add --name "$LABEL" --pairing-code "$PAIR_URL" --json 2>/dev/null)"
ADD_RC=$?

if [ "$ADD_RC" -ne 0 ] || [ "$(env_ok "$ADD_OUT")" != "yes" ]; then
  ERR="$(err_msg "$ADD_OUT")"
  # A CLI error can quote the rejected argument, and the argument here is
  # the pairing code. Never print it.
  ERR="$(printf '%s' "$ERR" | python3 -c '
import sys
print(sys.stdin.read().replace(sys.argv[1], "[redacted]"))
' "$PAIR_URL" 2>/dev/null)"
  echo "LINK_FAIL: could not register the Orca environment as '$LABEL': ${ERR:-orca-ide environment add failed}" >&2
  exit 6
fi

ENV_ID="$(env_id "$ADD_OUT")"
if [ -z "$ENV_ID" ]; then
  # The add succeeded but the envelope carried no id. The environment
  # exists in Orca, so it has to be found there: an entry that was not
  # registered would leave an Orca entry that no later unlink can target.
  ENV_ID="$("$ORCA_BIN" environment list --json 2>/dev/null | python3 -c '
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print(""); raise SystemExit
name = sys.argv[1]
for e in (d.get("result") or {}).get("environments") or []:
    if isinstance(e, dict) and e.get("name") == name and e.get("id"):
        print(e["id"]); raise SystemExit
print("")
' "$LABEL" 2>/dev/null)"
fi
if [ -z "$ENV_ID" ]; then
  # Neither the envelope nor the list names it. The name was free before
  # the add, so anything now holding it is the entry this run created.
  echo "LINK_FAIL: the environment was registered but could not be identified" >&2
  if "$ORCA_BIN" environment rm --environment "$LABEL" --json >/dev/null 2>&1; then
    echo "    [ok] removed the environment that could not be recorded" >&2
  else
    echo "    [warn] remove the Orca environment '$LABEL' by hand" >&2
  fi
  exit 6
fi

echo "    [ok] registered Orca environment '$LABEL' ($ENV_ID)"

# --- 5. record the link ------------------------------------------------------
#
# Write-then-rename: a crash mid-write must not leave a truncated record
# behind. If the record cannot be committed, remove the new environment so
# a successful link never becomes an untracked Orca entry.
if [ -n "$MACHINE" ]; then
  RECORD_OK=0
  if mkdir -p "$LINKS_DIR" 2>/dev/null; then
    TMP="$(mktemp "$LINKS_DIR/.$MACHINE.XXXXXX" 2>/dev/null)"
    if [ -n "$TMP" ]; then
      if python3 - "$TMP" "$ENV_ID" "$LABEL" "$ENDPOINT" "$MACHINE" <<'PY'
import json, os, sys

path, env_id, label, endpoint, machine = sys.argv[1:6]
doc = {
    "environment_id": env_id,
    "name": label,
    "endpoint": endpoint,
    "machine": machine,
}
with open(path, "w") as fh:
    json.dump(doc, fh, indent=2)
    fh.write("\n")
os.chmod(path, 0o600)
PY
      then
        if mv "$TMP" "$LINKS_DIR/$MACHINE.json"; then
          RECORD_OK=1
          echo "    [ok] recorded Orca environment id for $MACHINE"
        else
          rm -f "$TMP"
        fi
      else
        rm -f "$TMP"
      fi
    fi
  fi
  if [ "$RECORD_OK" -ne 1 ]; then
    echo "LINK_FAIL: the environment was registered, but its link record could not be saved; removing the new environment" >&2
    if ! "$ORCA_BIN" environment rm --environment "$ENV_ID" --json >/dev/null 2>&1; then
      echo "    [warn] could not remove the Orca environment $ENV_ID; remove it by hand" >&2
    fi
    exit 6
  fi
else
  echo "    [warn] no machine name; no link record written, unlink will match by name"
fi

exit 0
