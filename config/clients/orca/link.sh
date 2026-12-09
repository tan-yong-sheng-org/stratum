#!/usr/bin/env bash
# link.sh - link a deployed host into the Orca app on THIS machine.
#
# Run on the CONTROL PLANE by the kit. It reads the pairing offer the
# remote half minted (PAIRING_URL<TAB>ENDPOINT on stdin) and registers it
# with the operator's local Orca.
#
# Steps:
#   1. read the pairing offer from stdin
#   2. check the orca-ide CLI is installed
#   3. work out what to replace, BEFORE spending the pairing code
#   4. register the pairing code with `orca-ide environment add`
#   5. record what was linked, so unlink.sh can find it later
#
# Why the order matters
# ---------------------
# An Orca pairing code is single use. `orca-ide environment add` spends the
# code even when the add is REFUSED, and the refusal it gives for a server
# that is already paired ("This server is already paired as X") is the one
# this script is most likely to hit, because re-linking a host is normal.
# So this script never calls `add` speculatively, and never removes
# anything before it knows the add can succeed:
#
#   - the label is checked against the environment list first, so a label
#     that belongs to a DIFFERENT host is refused before anything is
#     changed
#   - the previous entry for this machine is only removed once the new
#     offer is in hand
#
# Which entry belongs to this machine? Not the offer: the offer carries a
# fresh device id every time the host prints one, so it cannot be matched
# against a saved environment. The link record does: link.sh wrote the
# environment id for this machine when it linked it, and that id names
# exactly the entry this run is replacing.
#
# The record lives at $STRATUM_CLIENT_RECORD_DIR/<machine>.json and holds
# the environment id, the name it was registered under, and the endpoint.
set -uo pipefail

# The kit passes: access, label, ssh_config, machine_name.
# Orca has no access level (a pairing either works or it does not) and no
# ssh config, so the first and third arguments are ignored. The label is
# the name the environment is registered under.
ACCESS="${1:-}"
LABEL="${2:-}"
SSH_CONFIG="${3:-}"
MACHINE="${4:-}"

export PATH="$HOME/.local/bin:$PATH"

# --- 1. read the pairing offer ---------------------------------------------
#
# The remote half prints diagnostics plus one tab-separated line: the
# pairing URL, a tab, the endpoint. Scan for the line that has a tab, the
# way the t3 client does, so a diagnostic is never mistaken for the offer.
LINE=""
while IFS= read -r l; do
  case "$l" in
    *"$(printf '\t')"*) LINE="$l" ;;
  esac
done
[ -n "$LINE" ] || LINE="$(cat)"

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

# --- 3. work out what to replace, before spending the code ------------------
#
# The record for this machine names the entry a previous link created.
# Without a machine name there is no record, and the label is then the only
# handle we have on the entry.
STATE_DIR="${STRATUM_STATE_DIR:-$HOME/.config/stratum}"
LINKS_DIR="${STRATUM_CLIENT_RECORD_DIR:-$STATE_DIR/client-links/orca}"

RECORDED_ID=""
RECORDED_NAME=""
if [ -n "$MACHINE" ]; then
  case "$MACHINE" in
    */*|*\\*|.|..) MACHINE="" ;;
  esac
fi
if [ -n "$MACHINE" ] && [ -f "$LINKS_DIR/$MACHINE.json" ]; then
  RECORDED_ID="$(python3 -c '
import json, sys
try:
    d = json.load(open(sys.argv[1]))
except Exception:
    print(""); raise SystemExit
print(d.get("environment_id") or "")
' "$LINKS_DIR/$MACHINE.json" 2>/dev/null)"
  RECORDED_NAME="$(python3 -c '
import json, sys
try:
    d = json.load(open(sys.argv[1]))
except Exception:
    print(""); raise SystemExit
print(d.get("name") or "")
' "$LINKS_DIR/$MACHINE.json" 2>/dev/null)"
fi

LIST_JSON="$("$ORCA_BIN" environment list --json 2>/dev/null)"

# Decide, in one place, what the environment list says. Print:
#   <action> <existing-id> <existing-name>
# where action is one of:
#   add       - nothing to replace, register the offer as it is
#   replace   - remove <existing-id> first, then register the offer
#   conflict  - the label belongs to another host; refuse, change nothing
DECISION="$(PAIR_URL="$PAIR_URL" ENDPOINT="$ENDPOINT" LABEL="$LABEL" RECORDED_ID="$RECORDED_ID" \
            RECORDED_NAME="$RECORDED_NAME" LIST_JSON="$LIST_JSON" python3 - <<'PY'
import json, os

label = os.environ["LABEL"]
endpoint = (os.environ.get("ENDPOINT") or "").strip()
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

def endpoints_of(e):
    out = set()
    for ep in e.get("endpoints") or []:
        if isinstance(ep, dict) and ep.get("endpoint"):
            out.add(ep["endpoint"])
    return out

# The entry this run replaces: the one the record points at.
mine = by_id.get(recorded_id) if recorded_id else None
if mine is None and not recorded_id and recorded_name:
    # No id recorded, but we know the name we used last time.
    mine = by_name.get(recorded_name)
if mine is None and endpoint:
    # No record for this machine, but the offer names the runtime endpoint.
    # A saved entry with the same endpoint is the same host, paired under
    # some other name (a rename outside stratum, or a link whose record
    # was lost). Orca allows one pairing per host, so that entry is what
    # this run has to replace.
    for e in envs:
        if endpoint in endpoints_of(e):
            mine = e
            break

holder = by_name.get(label)

if mine is not None:
    # The label is ours if it is the entry we are replacing, or if nothing
    # holds it. If another host holds it, the two would collide in Orca.
    if holder is not None and holder.get("id") != mine.get("id"):
        print("conflict\t%s\t%s" % (holder.get("id") or "", holder.get("name") or ""))
    else:
        print("replace\t%s\t%s" % (mine.get("id") or "", mine.get("name") or ""))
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

if [ "$ACTION" = "replace" ]; then
  SELECTOR="${EXISTING_ID:-$EXISTING_NAME}"
  if [ -n "$EXISTING_NAME" ] && [ "$EXISTING_NAME" != "$LABEL" ]; then
    echo "    [note] this host was paired as '$EXISTING_NAME'; moving it to '$LABEL'"
  fi
  "$ORCA_BIN" environment rm --environment "$SELECTOR" --json >/dev/null 2>&1
fi

ADD_OUT="$("$ORCA_BIN" environment add --name "$LABEL" --pairing-code "$PAIR_URL" --json 2>/dev/null)"
ADD_RC=$?

if [ "$ADD_RC" -ne 0 ]; then
  ERR="$(err_msg "$ADD_OUT")"
  echo "LINK_FAIL: could not register the Orca environment as '$LABEL': ${ERR:-orca-ide environment add failed}" >&2
  if [ "$ACTION" = "replace" ]; then
    echo "    [note] the previous pairing for this host was removed; re-run the link to retry" >&2
  fi
  exit 6
fi

ENV_ID="$(env_id "$ADD_OUT")"
if [ -z "$ENV_ID" ]; then
  echo "LINK_FAIL: the environment was registered but no id was returned" >&2
  exit 6
fi

echo "    [ok] registered Orca environment '$LABEL' ($ENV_ID)"

# --- 5. record the link ------------------------------------------------------
#
# Write-then-rename: a crash mid-write must not leave a truncated record
# behind.
if [ -n "$MACHINE" ]; then
  if mkdir -p "$LINKS_DIR" 2>/dev/null; then
    TMP="$(mktemp "$LINKS_DIR/.$MACHINE.XXXXXX" 2>/dev/null)"
    if [ -n "$TMP" ]; then
      if python3 - "$TMP" "$ENV_ID" "$LABEL" "$ENDPOINT" <<'PY'
import json, os, sys

path, env_id, label, endpoint = sys.argv[1:5]
doc = {
    "environment_id": env_id,
    "name": label,
    "endpoint": endpoint,
}
with open(path, "w") as fh:
    json.dump(doc, fh, indent=2)
    fh.write("\n")
os.chmod(path, 0o600)
PY
      then
        mv "$TMP" "$LINKS_DIR/$MACHINE.json"
        echo "    [ok] recorded Orca environment id for $MACHINE"
      else
        rm -f "$TMP"
        echo "    [warn] could not write the link record; unlink will match by name"
      fi
    fi
  else
    echo "    [warn] could not create $LINKS_DIR; no link record written, unlink will match by name"
  fi
else
  echo "    [warn] no machine name; no link record written, unlink will match by name"
fi

exit 0
