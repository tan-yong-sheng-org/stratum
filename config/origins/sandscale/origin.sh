#!/usr/bin/env bash
# origins/sandscale/origin.sh - adapter from the kit's canonical origin
# verbs to the Sandscale REST API (https://api.sandscale.dev/api/v1).
#
# Contract (the kit guarantees):
#   $1 = verb, remaining args are verb-specific
#   STRATUM_ORIGIN_<KEY> env  instance settings from [origins.<name>]
#   SANDSCALE_API_KEY         credential, from auth.json or the environment
#   stdout = result, stderr = diagnostics, exit 0 = ok
#
# Every verb talks to the documented REST API directly - no vendor CLI,
# no version-fragile output parsing. The vendor CLI is OAuth/PKCE and is
# not installed by the kit, and it would add nothing: the API covers
# every verb this plugin implements.
#
# Verified against the Sandscale API reference and live calls on
# 2026-12-10.
#
# Exit codes: 0 ok, 1 "no" (exists only), 2 error/unknown.

set -euo pipefail

API_BASE="${STRATUM_ORIGIN_API_URL:-https://api.sandscale.dev/api/v1}"

fail() { echo "    [FAIL] $*" >&2; exit 2; }
need_py() { command -v python3 >/dev/null 2>&1 || fail "python3 is required to parse the Sandscale API"; }
need_curl() { command -v curl >/dev/null 2>&1 || fail "curl is required to reach the Sandscale API"; }

# api METHOD PATH [curl args...]
# Sets API_CODE (HTTP status) and API_BODY_FILE (temp file with the body).
api() {
  [ -n "${SANDSCALE_API_KEY:-}" ] || fail "SANDSCALE_API_KEY is not set (auth.json origins.<instance>.api_key)"
  need_curl
  local method="$1" path="$2"; shift 2
  API_BODY_FILE="$(mktemp)"
  local rc=0
  API_CODE="$(curl -sS -o "$API_BODY_FILE" -w '%{http_code}' -X "$method" \
    -H "Authorization: Bearer $SANDSCALE_API_KEY" "$@" "$API_BASE$path")" || rc=$?
  [ "$rc" -eq 0 ] || { rm -f "$API_BODY_FILE"; fail "curl failed (exit $rc) calling $method $path"; }
}

# api_body prints the response body and cleans up the temp file.
api_body() { cat "$API_BODY_FILE"; rm -f "$API_BODY_FILE"; }

# api_fail reports a failed call with the body, and exits 2.
api_fail() {
  echo "    [FAIL] sandscale API $1 -> HTTP $API_CODE" >&2
  sed 's/^/    /' "$API_BODY_FILE" >&2 2>/dev/null || true
  rm -f "$API_BODY_FILE"
  exit 2
}

# json_field FILE KEY - print a top-level string/number field, empty if absent.
json_field() {
  python3 - "$1" "$2" <<'PY'
import json, sys
try:
    with open(sys.argv[1]) as f: d = json.load(f)
except Exception:
    sys.exit(0)
v = d.get(sys.argv[2])
if isinstance(v, (str, int, float)): print(v)
PY
}

# urlencode STRING - percent-encode a string for a query parameter.
urlencode() {
  python3 -c 'import urllib.parse,sys; print(urllib.parse.quote(sys.argv[1], safe=""))' "$1"
}

# fetch_all_sandboxes FILE - write every sandbox of the account to FILE
# as one JSON array.
#
# The create guard (ADR-011) trusts this output to decide whether the
# account already holds a machine, so every page is read: a machine on
# a later page must not be invisible, or the guard would create a
# second one.
#
# The API's pagination contract was verified live on 2026-12-10:
# {"data": [...], "has_more": true|false, "next_cursor": null|string}.
# next_cursor is the only continuation signal the API sends; a null or
# empty cursor is the end of the fleet.
#
# A cursor the API repeats is a server fault, not a page to read again:
# following it would loop over the same page forever and grow the
# temporary file without bound. Each cursor is therefore seen at most
# once, and the walk stops after a page cap that is far above any real
# fleet. Both failures end the walk rather than hang it, and say so on
# stderr, because a partial list is worse than none for the create
# guard (ADR-011).
_SANDSCALE_MAX_PAGES=200
fetch_all_sandboxes() {
  need_py
  local out="$1" cursor="" page more seen
  : > "$out"
  seen="$(mktemp)"
  local n=0
  while : ; do
    n=$((n + 1))
    if [ "$n" -gt "$_SANDSCALE_MAX_PAGES" ]; then
      rm -f "$seen"
      echo "sandscale: sandbox list exceeded $_SANDSCALE_MAX_PAGES pages; the API is not advancing its cursor" >&2
      rm -f "$out"
      return 1
    fi
    if [ -n "$cursor" ]; then
      if grep -qxF -- "$cursor" "$seen"; then
        rm -f "$seen"
        echo "sandscale: sandbox list repeated cursor '$cursor'; the API is not advancing its cursor" >&2
        rm -f "$out"
        return 1
      fi
      printf '%s\n' "$cursor" >> "$seen"
      api GET "/sandbox/instances?limit=100&cursor=$(urlencode "$cursor")"
    else
      api GET "/sandbox/instances?limit=100"
    fi
    [ "$API_CODE" = "200" ] || { rm -f "$seen"; api_fail "list sandboxes"; }
    page="$(python3 - "$API_BODY_FILE" <<'PY'
import json, sys
try:
    d = json.load(open(sys.argv[1]))
except Exception:
    sys.exit(1)
items = d.get("data")
if not isinstance(items, list):
    sys.exit(1)
print(json.dumps({"items": items,
                  "more": bool(d.get("has_more")),
                  "cursor": d.get("next_cursor") or ""}))
PY
)" || { rm -f "$seen" "$API_BODY_FILE"; fail "cannot read the sandbox list the API returned"; }
    rm -f "$API_BODY_FILE"
    python3 - "$out" "$page" <<'PY'
import json, sys
with open(sys.argv[1], "a") as f:
    f.write(json.dumps(json.loads(sys.argv[2])["items"]))
    f.write("\n")
PY
    more="$(printf '%s' "$page" | python3 -c 'import json,sys; print("1" if json.load(sys.stdin)["more"] else "")')"
    [ -n "$more" ] || break
    cursor="$(printf '%s' "$page" | python3 -c 'import json,sys; print(json.load(sys.stdin)["cursor"])')"
    [ -n "$cursor" ] || break
  done
  rm -f "$seen"
  python3 - "$out" <<'PY'
import json, sys
out = []
with open(sys.argv[1]) as f:
    for line in f:
        line = line.strip()
        if line:
            out.extend(json.loads(line))
with open(sys.argv[1], "w") as f:
    json.dump(out, f)
PY
}

# sandbox_id NAME - print the id of the sandbox with that name.
#
# The list endpoint answers with the whole fleet, and the name is the
# only handle the kit has, so every verb that takes a name resolves it
# through the list. A name the fleet does not hold is an error, not an
# empty id: an empty id would address the collection itself.
#
# Only a sandbox that is not terminated counts. A terminated sandbox
# still sits in the list, and acting on one would address a disk that
# is already gone.
sandbox_id() {
  need_py
  local name="$1" all found
  all="$(mktemp)"
  if ! fetch_all_sandboxes "$all"; then
    # The list failed, so the account's sandboxes are unknown. Unknown
    # is not absent: exit 2, so the kit does not read the failure as
    # "no machine" and act on a missing one.
    rm -f "$all"
    return 2
  fi
  found="$(python3 - "$all" "$name" <<'PY'
import json, sys
with open(sys.argv[1]) as f: items = json.load(f)
name = sys.argv[2]
for s in items:
    if s.get("status") == "terminated":
        continue
    if s.get("name") == name or s.get("display_name") == name:
        print(s.get("id", ""))
        break
PY
)"
  rm -f "$all"
  [ -n "$found" ] || { echo "    [FAIL] no sandbox named '$name' in this account" >&2; return 2; }
  printf '%s' "$found"
}

# The verb implementations live in verbs/<group>.sh.
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=/dev/null
. "$DIR/verbs/lifecycle.sh"
# shellcheck source=/dev/null
. "$DIR/verbs/remote.sh"
# shellcheck source=/dev/null
. "$DIR/verbs/transfer.sh"
# shellcheck source=/dev/null
. "$DIR/verbs/access.sh"
# shellcheck source=/dev/null
. "$DIR/verbs/transport.sh"

verb="${1:-}"
[ $# -gt 0 ] && shift
case "$verb" in
  exists|create|start|stop|delete|info|snapshot)
    verb_lifecycle "$verb" "$@"
    ;;
  exec)
    verb_exec "$@"
    ;;
  push|pull)
    verb_transfer "$verb" "$@"
    ;;
  ssh-config)
    verb_ssh_config "$@"
    ;;
  url)
    verb_url "$@"
    ;;
  list)
    verb_list "$@"
    ;;
  "")
    fail "usage: origin.sh <verb> [args...]"
    ;;
  *)
    fail "unknown verb '$verb'"
    ;;
esac
