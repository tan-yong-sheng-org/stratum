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

# Resolve the selector: the recorded id first, then the recorded name,
# then the machine name.
SELECTOR=""
NAME=""
if [ -f "$RECORDED" ] && command -v python3 >/dev/null 2>&1; then
  SELECTOR="$(python3 -c 'import json,sys
try:
    r = json.load(open(sys.argv[1]))
    print(r.get("environment_id","") if isinstance(r, dict) else "")
except Exception:
    print("")' "$RECORDED" 2>/dev/null)"
  NAME="$(python3 -c 'import json,sys
try:
    r = json.load(open(sys.argv[1]))
    print(r.get("name","") if isinstance(r, dict) else "")
except Exception:
    print("")' "$RECORDED" 2>/dev/null)"
fi
if [ -z "$NAME" ]; then
  NAME="$MACHINE"
fi
if [ -z "$SELECTOR" ]; then
  SELECTOR="$NAME"
fi

# Find the environment in the list, by id first and then by name, so a
# record that names a label rather than the machine still resolves.
LIST_JSON="$("$ORCA_BIN" environment list --json 2>/dev/null)"
TARGET="$(printf '%s' "$LIST_JSON" | SELECTOR="$SELECTOR" NAME="$NAME" python3 -c '
import json, os, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print(""); raise SystemExit
envs = (d.get("result") or {}).get("environments") or []
sel = os.environ.get("SELECTOR") or ""
name = os.environ.get("NAME") or ""

def eid(e):
    return e.get("id") or ""

for e in envs:
    if isinstance(e, dict) and sel and eid(e) == sel:
        print(eid(e)); raise SystemExit
for e in envs:
    if isinstance(e, dict) and name and e.get("name") == name:
        print(eid(e) or name); raise SystemExit
print("")
' 2>/dev/null)"

if [ -z "$TARGET" ]; then
  echo "    [OK] no Orca environment for $MACHINE"
else
  RM_OUT="$("$ORCA_BIN" environment rm --environment "$TARGET" --json 2>&1)"
  RM_RC=$?
  if [ "$RM_RC" -eq 0 ]; then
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
    case "$ERR" in
      *"Unknown environment"*)
        echo "    [OK] orca environment $TARGET is not linked" ;;
      *)
        echo "    [FAIL] could not remove the orca environment $TARGET: ${ERR:-environment rm failed}" >&2
        exit 1 ;;
    esac
  fi
fi

# Drop the record so a later unlink does not act on a stale id.
if [ -f "$RECORDED" ]; then
  rm -f "$RECORDED"
  echo "    [note] removed the link record for $MACHINE"
fi

exit 0
