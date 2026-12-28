#!/usr/bin/env bash
# origins/instabox/origin.sh - adapter from the kit's canonical
# origin verbs to the instabox REST API (https://api.instabox.sh/v1).
#
# Contract (the kit guarantees):
#   $1 = verb, remaining args are verb-specific
#   STRATUM_ORIGIN_<KEY> env  instance settings from [origins.<name>]
#   INSTABOX_API_KEY       credential, from auth.json or the environment
#   stdout = result, stderr = diagnostics, exit 0 = ok
#
# Lifecycle verbs (exists/list/create/start/stop/delete/info/exec/push/pull)
# talk to the documented REST API directly - no vendor CLI, no version-
# fragile output parsing (the CLI's error JSON has shipped both
# "not_found" and "not found" across versions). ssh-config, snapshot and
# secrets still wrap the `instabox` CLI (STRATUM_ORIGIN_CLI) because their
# API shapes are not yet mapped here.
#
# Verified against the instabox OpenAPI spec (api.instabox.sh/v1/openapi.json)
# and live calls on 2026-12-02.
#
# Exit codes: 0 ok, 1 "no" (exists only) or "rejected" (auth-check),
# 2 error/unknown.

set -euo pipefail

API_BASE="${STRATUM_ORIGIN_API_URL:-https://api.instabox.sh/v1}"
CLI="${STRATUM_ORIGIN_CLI:-instabox}"

fail() { echo "    [FAIL] $*" >&2; exit 2; }
need_cli() { command -v "$CLI" >/dev/null 2>&1 || fail "$CLI is not on PATH (see origin.toml)"; }
need_py() { command -v python3 >/dev/null 2>&1 || fail "python3 is required to parse the instabox API"; }

# api_run METHOD PATH BODY_FILE [curl args...]
# Runs an authenticated request, writes the body to BODY_FILE and sets
# API_CODE (HTTP status) and API_RC (curl's exit code).
#
# The Authorization header travels on curl's standard input, never in
# the command line: a credential in argv is readable by every other
# process on the machine and shows up in process listings. It is not
# written to a file either, so nothing is left behind when the kit
# stops the script on a timeout.
#
# stdin carries the header, so a request body must be a file (--data
# @file), never piped in.
api_run() {
  local method="$1" path="$2" body="$3"; shift 3
  case "${INSTABOX_API_KEY:-}" in
    *[$'\n\r']*) fail "INSTABOX_API_KEY must be a single line" ;;
  esac
  need_curl_header_stdin
  local rc=0
  API_CODE="$(curl -sS -o "$body" -w '%{http_code}' -X "$method" \
    -H @- "$@" "$API_BASE$path" \
    < <(printf 'Authorization: Bearer %s\n' "${INSTABOX_API_KEY:-}"))" || rc=$?
  API_RC="$rc"
  [ "$rc" -eq 0 ]
}

# need_curl_header_stdin checks that curl can read headers from stdin
# (-H @-), which needs curl 7.55.0 (2017). An older curl would take
# "@-" for a literal header name and answer unauthenticated, so the
# check has to come before the request, not after it.
need_curl_header_stdin() {
  local v
  v="$(curl --version 2>/dev/null | head -1 | awk '{print $2}')"
  [ -n "$v" ] || fail "curl --version did not answer; cannot send the API key safely"
  # Compare the version numerically: `sort -V` is a GNU extension and is
  # missing on macOS and BSD, where this adapter also runs.
  awk -v v="$v" 'BEGIN {
    split(v, a, ".");
    major = a[1] + 0;
    minor = (a[2] == "") ? 0 : a[2] + 0;
    if (major > 7 || (major == 7 && minor >= 55)) exit 0;
    exit 1;
  }' || fail "curl $v is too old; 7.55.0 or newer is needed to send the API key without putting it on the command line"
}

# api METHOD PATH [curl args...]
# Sets API_CODE (HTTP status) and API_BODY_FILE (temp file with the body).
api() {
  [ -n "${INSTABOX_API_KEY:-}" ] || fail "INSTABOX_API_KEY is not set (auth.json origins.<instance>.api_key)"
  local method="$1" path="$2"; shift 2
  API_BODY_FILE="$(mktemp)"
  api_run "$method" "$path" "$API_BODY_FILE" "$@" || {
    rm -f "$API_BODY_FILE"
    fail "curl failed (exit $API_RC) calling $method $path"
  }
}

# api_body prints the response body and cleans up the temp file.
api_body() { cat "$API_BODY_FILE"; rm -f "$API_BODY_FILE"; }

# api_fail reports an HTTP error and exits 2.
#
# A COOLDOWN is not an error: it is the provider saying "not until T", with
# a retryable marker, a retryAfterSeconds count, and a wake-at timestamp.
# It gets its own exit code so the kit can tell "come back later" from
# "this request is wrong", and it prints one machine-readable line the kit
# parses, so the operator sees the wake time instead of a raw JSON blob.
COOLDOWN_EXIT=3

# cooldown_fields prints "CODE<TAB>RETRY_SECONDS<TAB>WAKE_AT" for a
# cooldown body, empty when the body is not a cooldown or carries
# neither a retry count nor a wake time. Printing nothing matters: a
# marker with no wake time would be rejected by the kit after the body
# was already deleted, leaving a cooldown nobody recognised.
cooldown_fields() {
  python3 - "$1" <<'PY'
import json, re, sys
try:
    with open(sys.argv[1]) as f:
        d = json.load(f)
except Exception:
    sys.exit(0)
err = d.get("error") if isinstance(d, dict) else None
if not isinstance(err, dict):
    sys.exit(0)
code = err.get("code")
if not isinstance(code, str) or code not in (
    "machine_cooldown", "abuse_lockstep", "lockstep_guard"
):
    sys.exit(0)
secs = err.get("retryAfterSeconds")
if not isinstance(secs, int) or secs <= 0:
    secs = 0
wake = ""
for key in ("wakeAt", "retryAt", "wake_at", "retry_at", "wakeAgainAt"):
    v = err.get(key)
    if isinstance(v, str) and v:
        wake = v
        break
if not wake:
    # The API also states the wake time in prose ("wake again at
    # 2026-12-08T21:08:06Z"), so read it out of the message.
    msg = err.get("message")
    if isinstance(msg, str):
        m = re.search(r"(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z)", msg)
        if m:
            wake = m.group(1)
if secs == 0 and not wake:
    sys.exit(0)
print("%s\t%d\t%s" % (code, secs, wake))
PY
}

# api_fail reports an HTTP error and exits 2, or exits 3 for a cooldown.
api_fail() {
  if [ "$API_CODE" = "409" ]; then
    fields="$(cooldown_fields "$API_BODY_FILE")"
    if [ -n "$fields" ]; then
      code="$(printf '%s\n' "$fields" | cut -f1)"
      rest="$(printf '%s\n' "$fields" | cut -f2-)"
      echo "    [COOLDOWN] instabox API $1 -> HTTP $API_CODE" >&2
      # The body stays: the create path reads the provider's own error
      # text for the wake time, and the operator sees what the API said.
      sed 's/^/    /' "$API_BODY_FILE" >&2 2>/dev/null || true
      # A real tab, not the two characters \t: the kit reads the line
      # as fields separated by tabs. The marker names the scope: an
      # idle sandbox is one machine sleeping, an abuse lock is the
      # account, and the kit records them differently.
      case "$code" in
        machine_cooldown) marker="STRATUM_COOLDOWN" ;;
        *) marker="STRATUM_INSTANCE_COOLDOWN" ;;
      esac
      # The leading newline guarantees the marker starts its own line
      # even when the body file has no trailing newline.
      printf '\n%s %s\n' "$marker" "$rest" >&2
      rm -f "$API_BODY_FILE"
      exit "$COOLDOWN_EXIT"
    fi
  fi
  echo "    [FAIL] instabox API $1 -> HTTP $API_CODE" >&2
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

# machine_id NAME - resolve a machine name to its UUID. GET and exec
# accept names, but the mutation endpoints (stop/start/delete/files)
# reject names with 404, so those verbs resolve first.
machine_id() {
  api GET "/machines/$1"
  [ "$API_CODE" = "200" ] || api_fail "resolve machine $1"
  local id
  id="$(json_field "$API_BODY_FILE" id)"
  rm -f "$API_BODY_FILE"
  [ -n "$id" ] || fail "machine $1 has no id"
  printf '%s\n' "$id"
}

# wait_operation polls GET /v1/operations/<id> until succeeded/failed.
wait_operation() {
  local op="$1" state waited=0
  local limit="${STRATUM_ORIGIN_OP_TIMEOUT:-600}"
  while [ "$waited" -lt "$limit" ]; do
    api GET "/operations/$op"
    [ "$API_CODE" = "200" ] || api_fail "poll operation $op"
    state="$(json_field "$API_BODY_FILE" state)"
    case "$state" in
      succeeded) rm -f "$API_BODY_FILE"; return 0 ;;
      failed)
        echo "    [FAIL] instabox operation $op failed:" >&2
        python3 - "$API_BODY_FILE" >&2 <<'PY'
import json, sys
with open(sys.argv[1]) as f: d = json.load(f)
print("   ", d.get("error") or d.get("phase") or "unknown error")
PY
        rm -f "$API_BODY_FILE"
        exit 2
        ;;
    esac
    rm -f "$API_BODY_FILE"
    sleep 2
    waited=$((waited + 2))
  done
  fail "instabox operation $op did not finish within ${limit}s"
}

# The verb implementations live in verbs/ so each concern can be read
# on its own. They are sourced, not executed: they share the helpers
# and environment above and see the same positional args via "$@".
verb="${1:-}"; shift || true
[ -n "$verb" ] || fail "usage: origin.sh <verb> [args...] (see origins/instabox/origin.toml)"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
. "$SCRIPT_DIR/verbs/lifecycle.sh"
. "$SCRIPT_DIR/verbs/list.sh"
. "$SCRIPT_DIR/verbs/remote.sh"
. "$SCRIPT_DIR/verbs/cli.sh"
. "$SCRIPT_DIR/verbs/usage.sh"
. "$SCRIPT_DIR/verbs/desktop.sh"
. "$SCRIPT_DIR/verbs/auth.sh"

case "$verb" in

  exists)            verb_exists "$@" ;;
  list)              verb_list "$@" ;;
  create)            verb_create "$@" ;;
  start|stop)        verb_start_stop "$@" ;;
  delete)            verb_delete "$@" ;;
  info)              verb_info "$@" ;;
  exec)              verb_exec "$@" ;;
  push)              verb_push "$@" ;;
  pull)              verb_pull "$@" ;;
  url)               verb_url "$@" ;;
  usage)             verb_usage "$@" ;;
  desktop)           verb_desktop "$@" ;;
  auth-check)        verb_auth_check "$@" ;;
  ssh-config|snapshot|secrets) verb_ssh_config_snapshot_secrets "$@" ;;
  *)
    fail "unknown verb '$verb' (see origins/instabox/origin.toml)"
    ;;
esac
