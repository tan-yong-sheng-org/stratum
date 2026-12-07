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

if ! command -v python3 >/dev/null 2>&1; then
  echo "UNLINK_FAIL: python3 is not on PATH; it is needed to read the environment list" >&2
  echo "  Finish manually: t3 environment unlink <id>" >&2
  exit 6
fi

if [ -z "$WANT" ]; then
  echo "UNLINK_FAIL: no machine name given" >&2
  exit 6
fi

STATE_DIR="${STRATUM_STATE_DIR:-$HOME/.config/stratum}"
RECORDED="$STATE_DIR/client-links/t3/$WANT.json"

# fetch_list prints the environment list as JSON. It returns non-zero when
# the CLI fails or the output is not a JSON array of environments, so
# callers can tell "no environments" from "could not look". The two are
# not the same: a running T3 Code server owns ~/.t3/userdata and refuses
# every CLI call, and treating that as an empty list once deleted a live
# link's record.
#
# The CLI prints notices of its own on stdout (an upgrade reminder, for
# example), so the whole stream is not JSON. The list is the JSON array
# inside it: python scans for the first complete array whose entries all
# look like environments and prints it back normalized. An unrelated
# array inside a notice is never mistaken for the fleet, and anything
# that is not such an array is a failure, not an empty list.
fetch_list() {
  local out
  if ! out="$("$T3_BIN" environment list --json 2>/dev/null)"; then
    return 1
  fi
  printf '%s' "$out" | python3 -c '
import json, sys
raw = sys.stdin.read()
def valid(d):
    return isinstance(d, list) and all(
        isinstance(e, dict) and "environmentId" in e for e in d
    )
try:
    cand = json.loads(raw)
    d = cand if valid(cand) else None
except Exception:
    d = None
if d is None:
    # The CLI may print notices before or after the array. Scan for the
    # first complete array that looks like an environment list.
    dec = json.JSONDecoder()
    for i, ch in enumerate(raw):
        if ch != "[":
            continue
        try:
            cand, _ = dec.raw_decode(raw, i)
        except Exception:
            continue
        if valid(cand):
            d = cand
            break
if d is None:
    sys.exit(1)
json.dump(d, sys.stdout)
' 2>/dev/null || return 1
  return 0
}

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

# The list is fetched once and shared by the recorded-id path and the
# fallback path. A failed fetch is UNKNOWN, not empty: the link may still
# exist, so the record must survive and the unlink must fail rather than
# report NOT_LINKED and delete it.
LIST_JSON=""
if LIST_JSON="$(fetch_list)"; then
  :
else
  echo "UNLINK_FAIL: 't3 environment list' failed or returned unreadable output;" >&2
  echo "  the link state is unknown, so any link record is left in place." >&2
  echo "  If a T3 Code server is running it owns ~/.t3/userdata and refuses" >&2
  echo "  every CLI call - stop it and retry, or finish manually: t3 environment unlink <id>" >&2
  exit 7
fi

ENV_ID=""
USED_RECORD=0

# --- 1. prefer the recorded environment id -----------------------------------
if [ -f "$RECORDED" ]; then
  RECORDED_ID="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1])).get("environment_id",""))' "$RECORDED" 2>/dev/null)"
  if [ -n "$RECORDED_ID" ]; then
    ENV_ID="$(find_id "$LIST_JSON" "$RECORDED_ID" recorded)"
    if [ -n "$ENV_ID" ]; then
      USED_RECORD=1
    else
      echo "    [note] recorded environment id $RECORDED_ID is no longer linked; falling back to matching"
    fi
  else
    echo "    [note] record file $RECORDED has no environment_id; falling back to matching"
  fi
fi

# --- 2. fall back to matching the machine name -------------------------------
if [ -z "$ENV_ID" ]; then
  ENV_ID="$(find_id "$LIST_JSON" "" fallback)"
fi

if [ -z "$ENV_ID" ]; then
  echo "NOT_LINKED: nothing matching '$WANT'"
  # The link is gone but a stale record may remain; clear it so it does not
  # mislead a later unlink. The hash sidecars go with it: they describe the
  # same link and would otherwise outlive it.
  rm -f "$RECORDED" "$STATE_DIR/client-links/t3/$WANT.hash" "$STATE_DIR/client-links/t3/$WANT.prehash"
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
  if [ "$RECORDED_ID_NOW" = "$ENV_ID" ]; then
    # We just unlinked exactly what the record names; no re-check needed.
    rm -f "$RECORDED" "$STATE_DIR/client-links/t3/$WANT.hash" "$STATE_DIR/client-links/t3/$WANT.prehash"
  elif [ -n "$RECORDED_ID_NOW" ]; then
    # The record names a different environment. Keep it only while that
    # environment is still linked; a failed re-check is unknown, so the
    # record survives rather than being deleted on a guess.
    AFTER_JSON=""
    if AFTER_JSON="$(fetch_list)"; then
      STILL="$(printf '%s' "$AFTER_JSON" | RECORDED_ID="$RECORDED_ID_NOW" python3 -c '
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
        rm -f "$RECORDED" "$STATE_DIR/client-links/t3/$WANT.hash" "$STATE_DIR/client-links/t3/$WANT.prehash"
      fi
    else
      echo "    [note] could not re-check the environment list; leaving the record in place" >&2
    fi
  fi
fi
