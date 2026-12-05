#!/usr/bin/env bash
# unlink.sh - drop the local T3 link for a host, on THIS machine.
#
# Run on the CONTROL PLANE by the kit. This is the control half of unlinking;
# the target half (turning off the Tailscale Serve mapping) lives in
# remote-unlink.sh and runs on the host.
#
# Usage: unlink.sh <machine-name>
#
# The local link is identified by its environment id. link.sh records the id
# in <state>/client-links/t3/<machine>.json after a successful link; this
# script reads it first. When the file is absent (a link made before the
# recording existed, or a hand-made link) it falls back to matching the
# machine name against `t3 environment list --json` labels and URLs.
#
# Exit 0 when the link is gone, including when it was never there.
set -uo pipefail

WANT="${1:-}"

export PATH="$HOME/.local/bin:$PATH"

T3_BIN="$(command -v t3 2>/dev/null || true)"
if [ -z "$T3_BIN" ] && [ -x "$HOME/.local/bin/t3" ]; then
  T3_BIN="$HOME/.local/bin/t3"
fi
if [ -z "$T3_BIN" ]; then
  echo "UNLINK_FAIL: no usable local 't3' CLI (looked on PATH and in ~/.local/bin)" >&2
  echo "  Finish manually: t3 environment unlink <id>" >&2
  exit 6
fi

if [ -z "$WANT" ]; then
  echo "UNLINK_FAIL: no machine name given" >&2
  exit 6
fi

STATE_DIR="${STRATUM_STATE_DIR:-$HOME/.config/stratum}"
RECORDED="$STATE_DIR/client-links/t3/$WANT.json"

# list_json is fetched once and shared by the recorded-id path and the
# fallback path.
list_json() { "$T3_BIN" environment list --json 2>/dev/null; }

# find_id <json> <mode>: print the environment id for this machine.
#   mode=recorded  match the exact environmentId from the record file
#   mode=fallback  match label containing WANT, or a URL containing WANT
find_id() {
  printf '%s' "$1" | WANT="$WANT" RECORDED_ID="$2" MODE="$3" python3 -c '
import json, os, sys
try:
    envs = json.load(sys.stdin)
except Exception:
    sys.exit(0)
want = os.environ["WANT"]
if os.environ["MODE"] == "recorded":
    rid = os.environ["RECORDED_ID"]
    for e in envs:
        if isinstance(e, dict) and e.get("environmentId") == rid:
            print(rid)
            break
else:
    for e in envs:
        if not isinstance(e, dict):
            continue
        label = e.get("label") or ""
        urls = e.get("urls") or []
        if want in label or any(want in u for u in urls):
            print(e.get("environmentId"))
            break
' 2>/dev/null
}

ENV_ID=""
USED_RECORD=0

# --- 1. prefer the recorded environment id -----------------------------------
if [ -f "$RECORDED" ]; then
  RECORDED_ID="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1])).get("environment_id",""))' "$RECORDED" 2>/dev/null)"
  if [ -n "$RECORDED_ID" ]; then
    ENV_ID="$(find_id "$(list_json)" "$RECORDED_ID" recorded)"
    if [ -n "$ENV_ID" ]; then
      USED_RECORD=1
    else
      echo "    [note] recorded environment id $RECORDED_ID is no longer linked; falling back to matching"
    fi
  fi
fi

# --- 2. fall back to matching the machine name -------------------------------
if [ -z "$ENV_ID" ]; then
  ENV_ID="$(find_id "$(list_json)" "" fallback)"
fi

if [ -z "$ENV_ID" ]; then
  echo "NOT_LINKED: nothing matching '$WANT'"
  # The link is gone but a stale record may remain; clear it so it does not
  # mislead a later unlink.
  rm -f "$RECORDED"
  exit 0
fi

# --- 3. unlink ---------------------------------------------------------------
if ! OUT="$("$T3_BIN" environment unlink "$ENV_ID" 2>&1)"; then
  echo "UNLINK_FAIL: 't3 environment unlink $ENV_ID' failed:" >&2
  printf '%s\n' "$OUT" | sed 's/^/  /' >&2
  echo "  Check: t3 environment list" >&2
  exit 7
fi

printf '%s\n' "$OUT"
echo "UNLINKED: $ENV_ID"

# Drop the record when the environment it names is no longer linked. A
# record for a DIFFERENT id that is still linked (a re-link that happened
# after the record was written) must survive: it describes a live link.
if [ -f "$RECORDED" ]; then
  RECORDED_ID_NOW="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1])).get("environment_id",""))' "$RECORDED" 2>/dev/null)"
  if [ -n "$RECORDED_ID_NOW" ]; then
    STILL="$(printf '%s' "$(list_json)" | RECORDED_ID="$RECORDED_ID_NOW" python3 -c '
import json, os, sys
try:
    envs = json.load(sys.stdin)
except Exception:
    sys.exit(0)
rid = os.environ["RECORDED_ID"]
for e in envs:
    if isinstance(e, dict) and e.get("environmentId") == rid:
        print("yes")
        break
' 2>/dev/null)"
    if [ "$STILL" != "yes" ]; then
      rm -f "$RECORDED"
    fi
  fi
fi
