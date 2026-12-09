#!/usr/bin/env bash
# unlink.sh - unlink a deployed host from the Orca app on THIS machine.
#
# Run on the CONTROL PLANE by the kit.
#
# Usage: unlink.sh <machine-name>
#
# The kit passes the machine name. link.sh records the environment it
# registered in <state>/client-links/orca/<machine>.json; this script
# reads that first, because `environment rm` needs a selector and the name
# alone is ambiguous when the environment was registered under a custom
# label. Without a record the machine name is used, which is the name
# link.sh registers by default.
#
# Exit 0 when the environment is gone, including when it was never
# linked.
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
if [ -z "$SELECTOR" ] && [ -z "$NAME" ]; then
  NAME="$MACHINE"
fi

if ! command -v orca-ide >/dev/null 2>&1; then
  echo "    [OK] orca-ide is not installed; nothing to unlink"
  exit 0
fi

# Remove the environment. The selector is the id when the record has one,
# and the name otherwise: `environment rm --environment` accepts either.
if [ -n "$SELECTOR" ]; then
  TARGET="$SELECTOR"
  DESC="environment $SELECTOR"
else
  TARGET="$NAME"
  DESC="environment $NAME"
fi

if [ -z "$TARGET" ]; then
  echo "    [OK] nothing to unlink"
else
  RM_OUT="$(orca-ide environment rm --environment "$TARGET" --json 2>&1)"
  RM_CODE=$?
  if [ "$RM_CODE" -eq 0 ]; then
    echo "    [OK] orca $DESC unlinked"
  else
    # It may already be gone. Check before failing: an unlink that finds
    # nothing to remove has succeeded.
    if orca-ide environment list --json 2>/dev/null | grep -qF "\"name\":\"$NAME\"" \
      || orca-ide environment list --json 2>/dev/null | grep -qF "\"id\":\"$SELECTOR\""; then
      REASON="$(printf '%s' "$RM_OUT" | grep -o '"message":"[^"]*"' | head -1 | cut -d'"' -f4)"
      echo "    [FAIL] could not remove the orca $DESC${REASON:+: $REASON}" >&2
      exit 1
    else
      echo "    [OK] orca $DESC is not linked"
    fi
  fi
fi

# Drop the record so a later unlink does not act on a stale id.
if [ -f "$RECORDED" ]; then
  rm -f "$RECORDED"
  echo "    [note] removed the link record for $MACHINE"
fi

exit 0
