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

# The name is interpolated into record paths below, so it must be a plain
# name: TOML permits quoted keys containing / and .., and this script is
# also runnable standalone.
case "$WANT" in
  */*|*\\*|..|../*|*/..|*/../*)
    echo "UNLINK_FAIL: machine name '$WANT' is not a plain name (no slashes, backslashes, or '..' as a name or path component)" >&2
    exit 6
    ;;
esac

STATE_DIR="${STRATUM_STATE_DIR:-$HOME/.config/stratum}"
# The record directory is given by stratum when it runs this script: a
# source-qualified client ("user/t3", "fleet/t3") keeps its records
# apart from a same-named client from another source, and only stratum
# knows which one this is. The default is the unqualified client's
# directory, so a script run by hand still works.
LINKS_DIR="${STRATUM_CLIENT_RECORD_DIR:-$STATE_DIR/client-links/t3}"
RECORDED="$LINKS_DIR/$WANT.json"

# fetch_list prints the environment list as JSON. It returns non-zero when
# the CLI fails or the output is not a JSON array of environments, so
# callers can tell "no environments" from "could not look". The two are
# not the same: a running T3 Code server owns ~/.t3/userdata and refuses
# every CLI call, and treating that as an empty list once deleted a live
# link's record.
#
# The CLI prints notices of its own on stdout (an upgrade reminder, for
# example), so the whole stream is not JSON. The list is the JSON array
# inside it: python scans for the first complete NON-EMPTY array whose
# entries all look like environments and prints it back normalized. An
# unrelated array inside a notice is never mistaken for the fleet - a
# stray [] included, which is why scan candidates must be non-empty -
# and anything that is not such an array is a failure, not an empty
# list. A whole-output [] is still accepted by the fast path above: that
# is the CLI saying the fleet is empty, not a notice.
fetch_list() {
  local out
  if ! out="$("$T3_BIN" environment list --json 2>/dev/null)"; then
    return 1
  fi
  printf '%s' "$out" | python3 -c '
import json, sys
raw = sys.stdin.read()
def valid(d, allow_empty):
    if not isinstance(d, list):
        return False
    if not d:
        return allow_empty
    # Match the link script shape check: IDs are optional, but at least one
    # object must carry an environment field so a diagnostic array of
    # dictionaries is not mistaken for the fleet.
    return all(isinstance(e, dict) for e in d) and any(
        "environmentId" in e or "environment_id" in e or "urls" in e
        for e in d
    )
try:
    cand = json.loads(raw)
    d = cand if valid(cand, True) else None
except Exception:
    d = None
if d is None:
    # The CLI may print notices before or after the array. Scan for the
    # first complete NON-EMPTY array that looks like an environment
    # list. An empty candidate is ambiguous - a notice could carry one -
    # so it never qualifies here; only the whole-output fast path above
    # accepts an empty fleet.
    dec = json.JSONDecoder()
    for i, ch in enumerate(raw):
        if ch != "[":
            continue
        try:
            cand, _ = dec.raw_decode(raw, i)
        except Exception:
            continue
        if valid(cand, False) and cand:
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
#
# The fallback also matches the URL and label saved in the record. A
# record written without an environment id still names the link, and a
# custom label or URL that does not contain the machine name is not
# found by the name match alone - so the link would be impossible to
# unlink.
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
    saved_url = os.environ.get("RECORD_URL", "")
    saved_label = os.environ.get("RECORD_LABEL", "")
    # Resolve an exact record match across the full list before the
    # machine-name substring fallback; list order must not let a
    # lookalike environment win.
    record_id = ""
    matched_idless_record = False
    for e in envs:
        if not isinstance(e, dict):
            continue
        label = e.get("label")
        if not isinstance(label, str):
            label = ""
        urls = e.get("urls")
        if not isinstance(urls, list):
            urls = []
        urls = [u for u in urls if isinstance(u, str)]
        by_record = (bool(saved_url) and (saved_url in urls or saved_url == label)
                     or bool(saved_label) and saved_label == label)
        if not by_record:
            continue
        eid = e.get("environmentId")
        if isinstance(eid, str) and eid:
            record_id = eid
            break
        matched_idless_record = True
    if record_id:
        print(record_id)
        print("1")
        sys.exit(0)
    if matched_idless_record:
        print("")
        print("1")
        print("NO_ID")
        sys.exit(0)

    matched_idless = False
    for e in envs:
        if not isinstance(e, dict):
            continue
        label = e.get("label")
        if not isinstance(label, str):
            label = ""
        urls = e.get("urls")
        if not isinstance(urls, list):
            urls = []
        urls = [u for u in urls if isinstance(u, str)]
        by_name = want in label or any(want in u for u in urls)
        if matched_idless:
            continue
        if by_name:
            eid = e.get("environmentId")
            if isinstance(eid, str) and eid:
                print(eid)
                # This is the name fallback; exact record matches were
                # already checked across the full list.
                print("0")
                break
            # An ID-less name match is ambiguous; do not choose a later
            # environment based on the same substring.
            matched_idless = True
            continue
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
IDLESS_MATCH=""

# --- 1. prefer the recorded environment id -----------------------------------
if [ -f "$RECORDED" ]; then
  # PARSE_ERROR distinguishes "no environment_id" from "the file is not
  # readable JSON": both fall back to matching, but the note says which.
  RECORDED_ID="$(python3 -c 'import json,sys
try:
    r = json.load(open(sys.argv[1]))
    eid = r.get("environment_id") if isinstance(r, dict) else None
    # A non-string id (null, a number) is not an id: print nothing, not
    # the Python rendering of None.
    print(eid if isinstance(eid, str) else "")
except Exception:
    print("PARSE_ERROR")' "$RECORDED" 2>/dev/null)"
  if [ "$RECORDED_ID" = "PARSE_ERROR" ]; then
    echo "    [note] record file $RECORDED is not readable JSON; falling back to matching"
    RECORDED_ID=""
  elif [ -z "$RECORDED_ID" ]; then
    echo "    [note] record file $RECORDED has no environment_id; falling back to matching"
  fi
  if [ -n "$RECORDED_ID" ]; then
    ENV_ID="$(find_id "$LIST_JSON" "$RECORDED_ID" recorded)"
    if [ -z "$ENV_ID" ]; then
      echo "    [note] recorded environment id $RECORDED_ID is no longer linked; falling back to matching"
    fi
  fi
fi

# --- 2. fall back to matching the machine name -------------------------------
if [ -z "$ENV_ID" ]; then
  # The record's URL and label identify the link exactly. They are
  # passed along because a custom label or URL does not contain the
  # machine name, and without them the link could not be located.
  RECORD_URL=""
  RECORD_LABEL=""
  if [ -f "$RECORDED" ]; then
    RECORD_URL="$(python3 -c 'import json,sys
try:
    r = json.load(open(sys.argv[1]))
    print(r.get("url") if isinstance(r, dict) and isinstance(r.get("url"), str) else "")
except Exception:
    print("")' "$RECORDED" 2>/dev/null)"
    RECORD_LABEL="$(python3 -c 'import json,sys
try:
    r = json.load(open(sys.argv[1]))
    print(r.get("label") if isinstance(r, dict) and isinstance(r.get("label"), str) else "")
except Exception:
    print("")' "$RECORDED" 2>/dev/null)"
  fi
  FALLBACK_OUT="$(RECORD_URL="$RECORD_URL" RECORD_LABEL="$RECORD_LABEL" find_id "$LIST_JSON" "" fallback)"
  ENV_ID="$(printf '%s\n' "$FALLBACK_OUT" | sed -n '1p')"
  # 1 when the record's saved URL or label found the entry, 0 when the
  # machine name did. Empty when nothing was found.
  RECORD_MATCH="$(printf '%s\n' "$FALLBACK_OUT" | sed -n '2p')"
  IDLESS_MATCH="$(printf '%s\n' "$FALLBACK_OUT" | sed -n '3p')"
fi

if [ -z "$ENV_ID" ] && [ "$IDLESS_MATCH" = "NO_ID" ]; then
  echo "UNLINK_FAIL: the matching environment has no ID; t3 environment unlink requires an ID" >&2
  echo "  The link record was kept at $RECORDED for manual recovery" >&2
  exit 7
fi

if [ -z "$ENV_ID" ]; then
  echo "NOT_LINKED: nothing matching '$WANT'"
  # The link is gone but a stale record may remain; clear it so it does
  # not mislead a later unlink. The hash sidecars go with it: they
  # describe the same link and would otherwise outlive it.
  #
  # A record is deleted only when it names an environment that is not
  # in the list: that environment is gone, so the record describes
  # nothing live. A record that is unreadable, or that names no
  # environment at all (link.sh can write a null environment_id next
  # to the label and URL of a live link), is unknown state and
  # survives - it may be the only recovery data for a link the name
  # match cannot see.
  if [ -f "$RECORDED" ]; then
    RECORDED_ID_KEEP="$(python3 -c 'import json,sys
try:
    r = json.load(open(sys.argv[1]))
    if not isinstance(r, dict):
        print("PARSE_ERROR")
    else:
        eid = r.get("environment_id")
        print(eid if isinstance(eid, str) else "")
except Exception:
    print("PARSE_ERROR")' "$RECORDED" 2>/dev/null)"
    if [ "$RECORDED_ID_KEEP" = "PARSE_ERROR" ]; then
      echo "    [note] record file $RECORDED is not a readable record object; leaving it in place" >&2
    elif [ -z "$RECORDED_ID_KEEP" ]; then
      echo "    [note] record file $RECORDED names no environment id; leaving it in place" >&2
    else
      STILL_KEEP="$(printf '%s' "$LIST_JSON" | RECORDED_ID="$RECORDED_ID_KEEP" python3 -c '
import json, os, sys
try:
    envs = json.load(sys.stdin)
except Exception:
    print("UNKNOWN")
    sys.exit(0)
rid = os.environ["RECORDED_ID"]
for e in envs:
    if isinstance(e, dict) and e.get("environmentId") == rid:
        print("yes")
        break
' 2>/dev/null)"
      case "$STILL_KEEP" in
        yes)
          echo "    [note] recorded environment $RECORDED_ID_KEEP is still linked; leaving the record in place" >&2
          ;;
        UNKNOWN)
          echo "    [note] could not read the environment list; leaving the record in place" >&2
          ;;
        *)
          rm -f "$RECORDED" "$LINKS_DIR/$WANT.hash" "$LINKS_DIR/$WANT.prehash"
          ;;
      esac
    fi
  fi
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
  # PARSE_ERROR distinguishes "no environment_id" from "the file is not
  # readable JSON": an unparseable record is unknown state, so it must
  # survive rather than be deleted on a guess.
  RECORDED_ID_NOW="$(python3 -c 'import json,sys
try:
    r = json.load(open(sys.argv[1]))
    eid = r.get("environment_id") if isinstance(r, dict) else None
    # A non-string id (null, a number) is not an id: print nothing, not
    # the Python rendering of None.
    print(eid if isinstance(eid, str) else "")
except Exception:
    print("PARSE_ERROR")' "$RECORDED" 2>/dev/null)"
  if [ "$RECORDED_ID_NOW" = "$ENV_ID" ]; then
    # We just unlinked exactly what the record names; no re-check needed.
    rm -f "$RECORDED" "$LINKS_DIR/$WANT.hash" "$LINKS_DIR/$WANT.prehash"
  elif [ "$RECORDED_ID_NOW" = "PARSE_ERROR" ]; then
    # The environment this record might name is gone, but the file is
    # not readable JSON, so it cannot be shown to name it. Left in
    # place it would keep reading as a live link and apply would skip
    # the re-link on a host whose environment no longer exists. Move it
    # aside (the data survives for debugging) and drop the sidecars, so
    # the next apply links again.
    # Each corrupt record gets its own backup: a later unlink must not
    # overwrite the recovery data an earlier one preserved.
    DEST="$RECORDED.corrupt"
    N=0
    while [ -e "$DEST" ] || [ -L "$DEST" ]; do
      N=$((N + 1))
      DEST="$RECORDED.corrupt.$N"
    done
    if mv -f "$RECORDED" "$DEST" 2>/dev/null; then
      rm -f "$LINKS_DIR/$WANT.hash" "$LINKS_DIR/$WANT.prehash"
      echo "    [note] record file $RECORDED was not readable JSON; moved to $DEST" >&2
    else
      echo "    [note] record file $RECORDED is not readable JSON and could not be moved aside; leaving it in place" >&2
    fi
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
        rm -f "$RECORDED" "$LINKS_DIR/$WANT.hash" "$LINKS_DIR/$WANT.prehash"
      fi
    else
      echo "    [note] could not re-check the environment list; leaving the record in place" >&2
    fi
  elif [ "$RECORD_MATCH" = "1" ]; then
    # The record names no environment id, but its saved URL or label is
    # what found the entry we just unlinked: the record describes
    # exactly that link, so it goes with it.
    rm -f "$RECORDED" "$LINKS_DIR/$WANT.hash" "$LINKS_DIR/$WANT.prehash"
  else
    # The record names no environment (a missing, null or unreadable
    # environment_id) and the match came from the machine name, which
    # may be a different environment than the one the record describes.
    # It may still carry the label and URL of a live link - link.sh
    # writes those even when the id lookup came back empty - and a
    # fallback name match can miss a custom label. A record that
    # describes nothing is still the only recovery data for a link we
    # cannot see, so it survives with its sidecars.
    echo "    [note] record file $RECORDED names no environment id; leaving it in place" >&2
  fi
fi

# A sidecar whose record never existed (or was just removed above)
# describes a link that is gone; sweep it. A record that survives this
# unlink names a different, still-live environment, and its sidecars
# describe that link - they stay.
if [ ! -f "$RECORDED" ]; then
  rm -f "$LINKS_DIR/$WANT.hash" "$LINKS_DIR/$WANT.prehash"
fi
