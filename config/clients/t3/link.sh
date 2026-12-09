#!/usr/bin/env bash
# link.sh - link a deployed host into the T3 Code app on THIS machine.
#
# Run on the CONTROL PLANE by the kit. This is the control half of linking;
# the target half (minting the pairing token) lives in remote-link.sh and
# runs on the host.
#
# The kit runs remote-link.sh on the target and pipes its output here:
#
#   remote-link.sh | link.sh [access] [label]
#
# The remote half prints one tab-separated line: URL<TAB>TOKEN<TAB>EXPIRES.
#
# Linking needs the Labs gate "Linked environments" enabled, because a default
# install has it off and the CLI has no other way to turn it on. The gate
# lives in ~/.t3/userdata/settings.json.
#
# Exit 0 when the environment is linked.
set -uo pipefail

ACCESS="${1:-full-access}"
LABEL="${2:-stratum}"

export PATH="$HOME/.local/bin:$PATH"

# --- 1. read the token the target minted -------------------------------------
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

IFS="$(printf '\t')" read -r PAIR_URL TOKEN EXPIRES <<EOF
$LINE
EOF

if [ -z "$TOKEN" ] || [ -z "$PAIR_URL" ]; then
  echo "LINK_FAIL: could not read the pairing URL and token" >&2
  exit 6
fi

# --- 2. find the local CLI ---------------------------------------------------
T3_BIN="$(command -v t3 2>/dev/null || true)"
if [ -z "$T3_BIN" ] && [ -x "$HOME/.local/bin/t3" ]; then
  T3_BIN="$HOME/.local/bin/t3"
fi
if [ -z "$T3_BIN" ]; then
  echo "LINK_FAIL: no usable local 't3' CLI (looked on PATH and in ~/.local/bin)" >&2
  exit 6
fi

# --- 3. enable the Labs gate -------------------------------------------------
#
# Write-then-rename: a crash mid-dump must not leave a truncated
# settings.json behind. The original mode is copied across before the rename.
SETTINGS_DIR="$HOME/.t3/userdata"
SETTINGS="$SETTINGS_DIR/settings.json"
if [ -d "$SETTINGS_DIR" ] || mkdir -p "$SETTINGS_DIR" 2>/dev/null; then
  python3 - "$SETTINGS" <<'PY'
import json, os, sys, tempfile

path = sys.argv[1]
try:
    with open(path) as fh:
        settings = json.load(fh)
    if not isinstance(settings, dict):
        settings = {}
except (OSError, ValueError):
    settings = {}

was_off = not settings.get("linkedEnvironmentsEnabled")
settings["linkedEnvironmentsEnabled"] = True

try:
    mode = os.stat(path).st_mode & 0o777
except OSError:
    mode = 0o600

fd, tmp = tempfile.mkstemp(dir=os.path.dirname(path), prefix=".settings-", suffix=".tmp")
try:
    with os.fdopen(fd, "w") as fh:
        json.dump(settings, fh, indent=2)
        fh.write("\n")
    try:
        os.chmod(tmp, mode)
    except OSError:
        pass
    os.replace(tmp, path)
    if was_off:
        print('    [note] Labs "Linked environments" was off; turned it on so the link can register.')
except BaseException:
    try:
        os.unlink(tmp)
    except OSError:
        pass
    raise
PY
else
  echo "    [note] no ~/.t3/userdata yet; skipping the Labs gate"
fi

# --- 4. drop a stale link at another address ---------------------------------
#
# T3 refuses to move a link: `t3 environment link` answers "already linked
# at another address" when the environment is linked to a different URL.
# Verified in the upstream sources (apps/server/src/peer/PeerLinks.ts): the
# rejection is the guard that keeps a link from being repointed by a
# stranger, so it fires whenever the new address differs from the recorded
# one.
#
# A machine that moved (a new Tailscale name, a published port) therefore
# cannot be re-linked without dropping the old link first, which used to
# be a manual fleet step. The link is dropped here, before the token is
# spent: the pairing token is single-use and is only consumed by the
# successful `environment link` below, so unlinking first cannot waste it.
#
# Only the RECORDED link is dropped, and only when its address differs
# from the one being linked. A link that is already at this address is
# left alone, and a link made outside stratum stays invisible here - that
# is the documented blind spot.

MACHINE="${4:-}"
# The record path is built from the machine name, so the name must be a
# plain name: a separator or a ".." component would read outside the
# links dir. The kit validates config names, but this script is also
# runnable standalone. A name that is not plain is not a record this
# script may touch, so no stale link is dropped for it.
case "$MACHINE" in
  */*|*\\*|.|..)
    echo "    [warn] machine name '$MACHINE' is not a plain name; no stale link is dropped"
    MACHINE=""
    ;;
esac
STATE_DIR="${STRATUM_STATE_DIR:-$HOME/.config/stratum}"
LINKS_DIR="${STRATUM_CLIENT_RECORD_DIR:-$STATE_DIR/client-links/t3}"
RECORDED="$LINKS_DIR/$MACHINE.json"

drop_stale_link() {
  [ -n "$MACHINE" ] || return 0
  [ -f "$RECORDED" ] || return 0
  command -v python3 >/dev/null 2>&1 || return 0

  # The recorded URL is the address the old link answers on. A record
  # without a usable URL names no address, so nothing is dropped: the
  # link stays where it is and the link below decides.
  SAVED_URL="$(python3 -c 'import json,sys
try:
    r = json.load(open(sys.argv[1]))
    u = r.get("url") if isinstance(r, dict) else None
    print(u if isinstance(u, str) else "")
except Exception:
    print("")' "$RECORDED" 2>/dev/null)"
  [ -n "$SAVED_URL" ] || return 0

  # The link is dropped when its address differs (a machine that moved)
  # or when the record says it has expired. The CLI leaves a link that is
  # already at the address alone ("already linked ... left as it is"), so
  # an expired link at the same address cannot be re-minted without
  # dropping it first: without this, a fleet left idle past the window
  # would stay dead no matter how often apply ran.
  SAVED_EXPIRY="$(python3 -c 'import json,sys
try:
    r = json.load(open(sys.argv[1]))
    x = r.get("expires_at") if isinstance(r, dict) else None
    print(x if isinstance(x, str) else "")
except Exception:
    print("")' "$RECORDED" 2>/dev/null)"
  EXPIRED=""
  if [ -n "$SAVED_EXPIRY" ]; then
    EXPIRED="$(SAVED_EXPIRY="$SAVED_EXPIRY" python3 -c 'import datetime,os,sys
try:
    x = datetime.datetime.fromisoformat(os.environ["SAVED_EXPIRY"].replace("Z", "+00:00"))
    print("1" if datetime.datetime.now(datetime.timezone.utc) >= x else "0")
except Exception:
    print("")' 2>/dev/null)"
  fi
  if [ "$SAVED_URL" = "$PAIR_URL" ]; then
    if [ "$EXPIRED" != "1" ]; then
      # The same address and not expired: this is the link we are about
      # to (re)confirm, not a stale one. Leaving it in place keeps the
      # environment id the record names, so the link below can keep it.
      return 0
    fi
    # The record says expired, but it is a snapshot: use slides the
    # expiry forward while the record keeps the value from link time.
    # Dropping on the snapshot alone would end the sessions of a link
    # that is still live, once every window. Ask the CLI for the live
    # expiry instead; a link it still considers valid is left alone,
    # and the record is rewritten below with the fresh value.
    LIVE="$(LIST_JSON="$("$T3_BIN" environment list --json 2>/dev/null || true)" SAVED_URL="$SAVED_URL" SAVED_ID="$(python3 -c 'import json,sys
try:
    r = json.load(open(sys.argv[1]))
    i = r.get("environment_id") if isinstance(r, dict) else None
    print(i if isinstance(i, str) else "")
except Exception:
    print("")' "$RECORDED" 2>/dev/null)" python3 -c 'import datetime,json,os,sys
try:
    items = json.loads(os.environ.get("LIST_JSON") or "null")
except Exception:
    sys.exit(0)
if not isinstance(items, list):
    sys.exit(0)
want = os.environ.get("SAVED_ID") or ""
url = os.environ.get("SAVED_URL") or ""
def matches(e):
    # Identify the entry by id when the record has one, and by the
    # address otherwise. A blank id must not match the first entry in
    # the list: that could be a different environment.
    if want:
        return e.get("environmentId") == want
    return bool(url) and url in (e.get("urls") or [])
for e in items:
    if not isinstance(e, dict) or not matches(e):
        continue
    x = e.get("expiresAt") or ""
    if not x:
        continue
    try:
        d = datetime.datetime.fromisoformat(x.replace("Z", "+00:00"))
    except Exception:
        continue
    print("live" if datetime.datetime.now(datetime.timezone.utc) < d else "dead")
    break' 2>/dev/null)"
    # Only a list that was read and still carries the entry expired is
    # proof the link is dead. An entry the list no longer has needs no
    # drop (the link below creates it fresh), and a list that could not
    # be read is not proof of expiry: dropping on it would end the
    # sessions of a link that may be live.
    if [ "$LIVE" != "dead" ]; then
      [ "$LIVE" = "live" ] && echo "    [note] the recorded link is still live; leaving it in place"
      return 0
    fi
  fi

  STALE_ID="$(python3 -c 'import json,sys
try:
    r = json.load(open(sys.argv[1]))
    i = r.get("environment_id") if isinstance(r, dict) else None
    print(i if isinstance(i, str) else "")
except Exception:
    print("")' "$RECORDED" 2>/dev/null)"
  [ -n "$STALE_ID" ] || return 0

  if OUT="$("$T3_BIN" environment unlink "$STALE_ID" 2>&1)"; then
    if [ "$SAVED_URL" = "$PAIR_URL" ]; then
      echo "    [note] dropped the expired link $STALE_ID; re-linking at $PAIR_URL"
    else
      echo "    [note] dropped the stale link $STALE_ID at $SAVED_URL; re-linking at $PAIR_URL"
    fi
    # The record and its hash sidecar described the link that was just
    # dropped. Leaving them would make the next apply believe the
    # machine is still linked: the kit skips a link whose record and
    # hash match the config, so a failed re-link below would leave
    # stratum reporting a link that no longer exists. The record is
    # rewritten when the new link succeeds.
    rm -f "$RECORDED" "$LINKS_DIR/$MACHINE.hash"
  else
    echo "LINK_FAIL: could not drop the stale link $STALE_ID at $SAVED_URL:" >&2
    printf '%s\n' "$OUT" | sed 's/^/  /' >&2
    echo "  Unlink it by hand, then link again: t3 environment unlink $STALE_ID" >&2
    exit 7
  fi
}

drop_stale_link

# --- 5. link -----------------------------------------------------------------
# The token is single-use and printed by neither side. It is still scrubbed
# from the error path below, because the CLI echoes its arguments on failure.
if ! OUT="$("$T3_BIN" environment link "$PAIR_URL" --pairing-code "$TOKEN" --access "$ACCESS" 2>&1)"; then
  echo "LINK_FAIL: 't3 environment link' failed:" >&2
  printf '%s\n' "$OUT" | sed -E "s|$TOKEN|<redacted>|g" | sed 's/^/  /' >&2
  exit 7
fi

printf '%s\n' "$OUT"
echo "LINKED: $LABEL -> $PAIR_URL"

# --- 6. record the environment id --------------------------------------------
#
# `t3 environment unlink` takes an environment id, not a URL. The id is only
# knowable after the link registers, so it is looked up here and written to
# the fleet state dir, keyed by machine name (the kit passes it as $4).
# unlink.sh reads this file first and only falls back to matching the URL
# or label when it is absent.
#
# A lookup failure is not a link failure: the environment IS linked, and
# unlink can still find it by URL. The note says so rather than failing.
# The machine name was validated above, before the record path was built.
if [ -n "$MACHINE" ]; then
  # The record directory is given by stratum when it runs this script: a
  # source-qualified client ("user/t3", "fleet/t3") keeps its records
  # apart from a same-named client from another source, and only
  # stratum knows which one this is. The default is the unqualified
  # client's directory, so a script run by hand still works.
  LINKS_DIR="${STRATUM_CLIENT_RECORD_DIR:-$STATE_DIR/client-links/t3}"
  # The lookup is best effort: a failure to read the list is not a
  # failure to link. python3 is checked first, because a missing
  # interpreter looks exactly like an unreadable list.
  # RECORD is set on every path: the script runs under set -u, and the
  # case below reads it even when there was no interpreter to fill it.
  RECORD=""
  if ! command -v python3 >/dev/null 2>&1; then
    echo "    [note] python3 is missing; no environment id recorded, unlink will match by URL"
  else
    LIST_JSON="$("$T3_BIN" environment list --json 2>/dev/null || true)"
    RECORD="$(printf '%s' "$LIST_JSON" | PAIR_URL="$PAIR_URL" LABEL="$LABEL" MACHINE="$MACHINE" python3 -c '
import json, os, sys
raw = sys.stdin.read()
def looks_like_a_list(d):
    # The shape that says "this is the fleet": a list of objects. An
    # id-less entry is still a real environment, so an id is not
    # required here - whether the matching entry carries one is a
    # separate question, answered below.
    if not isinstance(d, list):
        return False
    if not all(isinstance(e, dict) for e in d):
        return False
    # An empty list is a valid "no environments" answer, so it is
    # accepted here. The scan below requires a non-empty list, so an
    # empty list is only used by the fast path (the whole output was
    # JSON).
    if not d:
        return True
    # A list of objects is not enough: a diagnostic payload (a help
    # array, an error detail list) is objects too. An environment entry
    # carries at least one of these fields, so require that of at least
    # one entry.
    return any(
        "environmentId" in e or "environment_id" in e or "urls" in e or "label" in e
        for e in d
    )
envs = None
try:
    cand = json.loads(raw)
except Exception:
    cand = None
if looks_like_a_list(cand):
    envs = cand
else:
    # The CLI prints notices of its own on stdout (an upgrade reminder,
    # for example), so the whole stream is not JSON. Scan for the first
    # complete array that looks like an environment list.
    dec = json.JSONDecoder()
    for i, ch in enumerate(raw):
        if ch != "[":
            continue
        try:
            cand, _ = dec.raw_decode(raw, i)
        except Exception:
            continue
        if looks_like_a_list(cand) and cand:
            envs = cand
            break
if envs is None:
    # The list was not read. That is not the same as "the environment
    # has no id": the caller must not delete a record it knows nothing
    # about.
    print("__PARSE_ERROR__")
    sys.exit(0)
url, label, machine = os.environ["PAIR_URL"], os.environ["LABEL"], os.environ["MACHINE"]
def matches(e):
    urls = e.get("urls") or []
    name = e.get("label") or ""
    return url in urls or name == label
def loose(e):
    name = e.get("label") or ""
    return bool(machine) and machine in name
entries = [e for e in envs if isinstance(e, dict)]
# The exact match wins. The loose one (the machine name inside the
# label) is only a fallback: a substring match can hit an unrelated
# environment listed first.
ordered = [e for e in entries if matches(e)] or [e for e in entries if loose(e)]
idless = None
for e in ordered:
    env_id = e.get("environmentId")
    if not isinstance(env_id, str) or not env_id:
        # An entry without an id cannot be unlinked by id, but the
        # link IS live: it is in the list. The record keeps the URL and
        # the label of that entry, which is what unlink.sh falls back
        # to - a custom label or URL that does not contain the machine
        # name is otherwise impossible to locate. Keep scanning: a
        # later entry may carry the id.
        if idless is None:
            idless = e
        continue
    print(json.dumps({
        "environment_id": env_id,
        "url": url,
        "label": e.get("label") or "",
        "linked_at": e.get("linkedAt"),
        "expires_at": e.get("expiresAt") or "",
    }))
    break
else:
    if idless is not None:
        # The list was read and the matching entry carries no id. The
        # record is written without an environment_id but keeps the
        # identifying data, so unlink.sh can still find the link.
        print("__NO_ID__ " + json.dumps({
            "environment_id": "",
            "url": url,
            "label": idless.get("label") or "",
            "linked_at": idless.get("linkedAt"),
            "expires_at": idless.get("expiresAt") or "",
        }))
    else:
        # The list was read but no entry matched this link at all:
        # the environment is not there, which is not an id-less match
        # either.
        print("__NO_MATCH__")
' 2>/dev/null)"
    case "$RECORD" in
      __PARSE_ERROR__)
        # The list could not be read. The link itself succeeded, so
        # the existing record is left alone: it still names the
        # environment this link replaced, and deleting it would force
        # every later apply to re-link.
        echo "    [note] could not read the environment list; the existing record is kept, unlink will match by URL"
        ;;
      __NO_ID__*)
        # The list was read and the matching entry carries no id. The
        # link IS live, and the record keeps the URL and label of that
        # entry, which is what unlink.sh falls back to: a custom label
        # or URL that does not contain the machine name is otherwise
        # impossible to locate. A record from a previous link named a
        # different environment, so it is replaced.
        NOID_RECORD="${RECORD#__NO_ID__ }"
        rm -f "$LINKS_DIR/$MACHINE.json.tmp" 2>/dev/null
        if mkdir -p "$LINKS_DIR" 2>/dev/null && printf '%s\n' "$NOID_RECORD" > "$LINKS_DIR/$MACHINE.json.tmp" 2>/dev/null; then
          mv "$LINKS_DIR/$MACHINE.json.tmp" "$LINKS_DIR/$MACHINE.json" 2>/dev/null \
            && echo "    [note] recorded the linked environment for $MACHINE without an id; unlink will match by URL or label"
        fi
        ;;
      __NO_MATCH__)
        # The list was read and no entry matched this link. A record
        # from a previous link names that link's environment, which
        # this run just replaced: leaving it lets the next apply skip
        # on it.
        rm -f "$LINKS_DIR/$MACHINE.json" "$LINKS_DIR/$MACHINE.hash" "$LINKS_DIR/$MACHINE.prehash" 2>/dev/null
        echo "    [note] could not look up the environment id; no record written, unlink will match by URL"
        ;;
      "")
        echo "    [note] could not look up the environment id; the existing record is kept, unlink will match by URL"
        ;;
      *)
        if mkdir -p "$LINKS_DIR" 2>/dev/null && printf '%s\n' "$RECORD" > "$LINKS_DIR/$MACHINE.json.tmp" 2>/dev/null; then
          mv "$LINKS_DIR/$MACHINE.json.tmp" "$LINKS_DIR/$MACHINE.json" 2>/dev/null \
            && echo "    [note] recorded environment id for $MACHINE in $LINKS_DIR/$MACHINE.json"
        fi
        ;;
    esac
  fi
fi
