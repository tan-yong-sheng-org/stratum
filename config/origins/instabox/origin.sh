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
# Exit codes: 0 ok, 1 "no" (exists only), 2 error/unknown.

set -euo pipefail

API_BASE="${STRATUM_ORIGIN_API_URL:-https://api.instabox.sh/v1}"
CLI="${STRATUM_ORIGIN_CLI:-instabox}"

fail() { echo "    [FAIL] $*" >&2; exit 2; }
need_cli() { command -v "$CLI" >/dev/null 2>&1 || fail "$CLI is not on PATH (see origin.toml)"; }
need_py() { command -v python3 >/dev/null 2>&1 || fail "python3 is required to parse the instabox API"; }

# api METHOD PATH [curl args...]
# Sets API_CODE (HTTP status) and API_BODY_FILE (temp file with the body).
api() {
  [ -n "${INSTABOX_API_KEY:-}" ] || fail "INSTABOX_API_KEY is not set (auth.json origins.<instance>.api_key)"
  local method="$1" path="$2"; shift 2
  API_BODY_FILE="$(mktemp)"
  local rc=0
  API_CODE="$(curl -sS -o "$API_BODY_FILE" -w '%{http_code}' -X "$method" \
    -H "Authorization: Bearer $INSTABOX_API_KEY" "$@" "$API_BASE$path")" || rc=$?
  [ "$rc" -eq 0 ] || { rm -f "$API_BODY_FILE"; fail "curl failed (exit $rc) calling $method $path"; }
}

# api_body prints the response body and cleans up the temp file.
api_body() { cat "$API_BODY_FILE"; rm -f "$API_BODY_FILE"; }

# api_fail reports an HTTP error and exits 2.
api_fail() {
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

verb="${1:-}"; shift || true
[ -n "$verb" ] || fail "usage: origin.sh <verb> [args...] (see origins/instabox/origin.toml)"

case "$verb" in

  exists)
    need_py
    name="${1:?usage: exists <name>}"
    api GET "/machines/$name"
    case "$API_CODE" in
      200) api_body; exit 0 ;;
      404) rm -f "$API_BODY_FILE"; exit 1 ;;
      *) api_fail "get machine $name" ;;
    esac
    ;;

  list)
    need_py
    # Every page, so the guard sees the whole fleet. The create guard
    # trusts this output to decide whether the account already holds a
    # machine, so a machine on a later page must not be invisible.
    #
    # The API's pagination contract was verified live on 2026-12-07:
    # {"machines": [...], "nextCursor": null|string}. nextCursor is the
    # only continuation signal the API sends; a null or empty cursor is
    # the end of the fleet.
    ALL="$(mktemp)"
    SEEN="$(mktemp)"
    LIST_PATH="/machines"
    # EXIT, not RETURN: a top-level script's RETURN trap never fires, so
    # the temp files would leak on every list call.
    trap 'rm -f "$ALL" "$SEEN" "$ALL.cursor" "${API_BODY_FILE:-}" 2>/dev/null || true' EXIT
    pages=0
    while :; do
      pages=$((pages + 1))
      # A repeated cursor is the real non-termination signal: a server
      # that ignores the cursor parameter and echoes the same one must
      # fail fast, not after a page cap. The cap is only a safety net
      # for a fleet that legitimately needs many pages; the guard's
      # wall-clock timeout is the practical bound.
      [ "$pages" -le 500 ] || { echo "    [FAIL] list machines: pagination did not terminate after 500 pages" >&2; exit 2; }
      api GET "$LIST_PATH"
      [ "$API_CODE" = "200" ] || api_fail "list machines"
      # Parse the page into the accumulated array and the next cursor.
      # Anything unexpected is an error, never an empty fleet - "[]"
      # would let the guard create a second machine.
      rc=0
      python3 - "$API_BODY_FILE" "$ALL" "$pages" <<'PY' || rc=$?
import json, sys
try:
    with open(sys.argv[1]) as f:
        # object_pairs_hook rejects duplicate keys: json.load keeps the
        # last one, so a page could hide machines or end pagination
        # early behind an ambiguous envelope.
        def _no_dupes(pairs):
            out = {}
            for k, v in pairs:
                if k in out:
                    raise ValueError("duplicate key %r" % k)
                out[k] = v
            return out
        d = json.load(f, object_pairs_hook=_no_dupes)
except Exception as e:
    sys.stderr.write("list: response is not JSON (%s); refusing to report an empty fleet\n" % e)
    sys.exit(2)
if not isinstance(d, dict) or not isinstance(d.get("machines"), list):
    sys.stderr.write("list: response has no machines array; refusing to report an empty fleet\n")
    sys.exit(2)
try:
    with open(sys.argv[2]) as f: acc_raw = f.read()
except FileNotFoundError:
    if len(sys.argv) > 3 and sys.argv[3] != "1":
        # Page 1 is the only iteration where a missing accumulator is
        # legitimate (mktemp creates it empty; an external cleanup could
        # remove it). On later pages the file held earlier machines, and
        # starting over would report a truncated fleet.
        sys.stderr.write("list: accumulated page state vanished after earlier pages; refusing to report a partial fleet\n")
        sys.exit(2)
    acc_raw = ""
except Exception as e:
    # The accumulator exists but is unreadable: starting over from
    # empty would hide the machines earlier pages collected, and the
    # guard would trust a truncated fleet.
    sys.stderr.write("list: cannot read the accumulated page state (%s); refusing to report a partial fleet\n" % e)
    sys.exit(2)
if acc_raw.strip() == "":
    # mktemp created the file but no page has been appended yet. On a
    # later page an empty accumulator means the earlier machines were
    # lost (external cleanup, a failed write), and continuing would
    # report a truncated fleet.
    if len(sys.argv) > 3 and sys.argv[3] != "1":
        sys.stderr.write("list: accumulated page state is empty after earlier pages; refusing to report a partial fleet\n")
        sys.exit(2)
    all_machines = []
else:
    try:
        all_machines = json.loads(acc_raw)
    except Exception as e:
        sys.stderr.write("list: accumulated page state is not valid JSON (%s); refusing to report a partial fleet\n" % e)
        sys.exit(2)
    if not isinstance(all_machines, list):
        sys.stderr.write("list: accumulated page state is not a list; refusing to report a partial fleet\n")
        sys.exit(2)
all_machines.extend(d["machines"])
with open(sys.argv[2], "w") as f: json.dump(all_machines, f)
# Pagination contract, verified live on 2026-12-07: every page carries
# nextCursor as null|string, and nextCursor is authoritative. Only an
# ABSENT field falls back to the legacy next_cursor spelling; a present
# null or empty string is the end of the fleet and must not fall
# through. A page with machines but no pagination field at all is
# malformed - treating it as the end would truncate the inventory and
# hide an unlisted machine - so it is an error, like every other
# malformed page. Any non-string, non-null value is an error too.
_MISSING = object()
raw = d.get("nextCursor", _MISSING)
if raw is _MISSING:
    raw = d.get("next_cursor", _MISSING)
if raw is _MISSING:
    sys.stderr.write("list: response has no nextCursor field; refusing to guess the pagination\n")
    sys.exit(2)
if raw is None or raw == "":
    cursor = ""
elif isinstance(raw, str):
    cursor = raw
else:
    sys.stderr.write("list: nextCursor is %s, not a string; refusing to guess the pagination\n" % type(raw).__name__)
    sys.exit(2)
# A NUL byte cannot round-trip through `read -d ''` (it is the
# delimiter), so it would read back as an empty cursor and end
# pagination early. Reject it here, where the value is still exact.
if "\x00" in cursor:
    sys.stderr.write("list: nextCursor contains a NUL byte; refusing to guess the pagination\n")
    sys.exit(2)
with open(sys.argv[2] + ".cursor", "w") as f: f.write(cursor)
PY
      rm -f "$API_BODY_FILE"
      [ "$rc" -eq 0 ] || exit 2
      # Read the cursor without stripping bytes: command substitution
      # drops trailing newlines, which would turn a newline-bearing
      # cursor into the empty string and end pagination early. A cursor
      # file that is missing or unreadable is not end-of-fleet: Python
      # writes it on every successful page, so its absence means
      # external interference, and guessing would truncate the fleet.
      if [ ! -r "$ALL.cursor" ]; then
        echo "    [FAIL] list machines: the cursor file is missing or unreadable; refusing to report a partial fleet" >&2
        exit 2
      fi
      # A non-empty cursor file that reads back empty is a read failure
      # (e.g. the path was replaced by a directory, which -r accepts),
      # not end-of-fleet: Python writes a real cursor on every
      # non-final page.
      CURSOR_NONEMPTY=0
      [ -s "$ALL.cursor" ] && CURSOR_NONEMPTY=1
      CURSOR=""
      IFS= read -r -d '' CURSOR < "$ALL.cursor" || true
      rm -f "$ALL.cursor"
      if [ "$CURSOR_NONEMPTY" = 1 ] && [ -z "$CURSOR" ]; then
        echo "    [FAIL] list machines: the cursor file could not be read; refusing to report a partial fleet" >&2
        exit 2
      fi
      [ -n "$CURSOR" ] || break
      # URL-encode once and remember it: the encoded form has no
      # newlines, so a line-based seen-set is exact even for cursors
      # that carry them. A repeat means the API is not advancing.
      ENC_CURSOR="$(python3 -c 'import sys, urllib.parse; print(urllib.parse.quote(sys.argv[1]))' "$CURSOR")"
      # -- before the pattern: a cursor beginning with '-' (the
      # base64url alphabet includes it) would otherwise be parsed as
      # grep options and the seen-set check silently skipped.
      if grep -qxF -- "$ENC_CURSOR" "$SEEN"; then
        echo "    [FAIL] list machines: the cursor repeated; the API is not advancing pagination" >&2
        exit 2
      fi
      printf '%s\n' "$ENC_CURSOR" >> "$SEEN"
      LIST_PATH="/machines?cursor=$ENC_CURSOR"
    done
    cat "$ALL"
    ;;

  create)
    need_py
    name="${1:?usage: create <name> [opts]}"; shift
    # --template wins; otherwise the merged instance/machine origin
    # settings arrive as STRATUM_ORIGIN_TEMPLATE; empty = vendor default.
    template="${STRATUM_ORIGIN_TEMPLATE:-}"; snapshot=""; vcpus=""; mem_mib=""; autosuspend=""
    meta=()
    while [ $# -gt 0 ]; do
      case "$1" in
        --template)     template="${2:?}"; shift 2 ;;
        --snapshot)     snapshot="${2:?}"; shift 2 ;;
        --vcpus)        vcpus="${2:?}"; shift 2 ;;
        --mem-mib)      mem_mib="${2:?}"; shift 2 ;;
        --auto-suspend) autosuspend="${2:?}"; shift 2 ;;
        --meta)         meta+=("${2:?}"); shift 2 ;;
        *) fail "unknown create option: $1" ;;
      esac
    done
    body="$(python3 - "$name" "$template" "$snapshot" "$vcpus" "$mem_mib" "$autosuspend" ${meta[@]+"${meta[@]}"} <<'PY'
import json, sys
name, template, snapshot, vcpus, mem_mib, autosuspend = sys.argv[1:7]
meta_args = sys.argv[7:]
d = {"name": name}
if template: d["templateId"] = template
if snapshot: d["snapshotId"] = snapshot
if vcpus: d["vcpus"] = int(vcpus)
if mem_mib: d["memMiB"] = int(mem_mib)
if autosuspend: d["autoSuspendAfterSeconds"] = int(autosuspend)
meta = {}
for kv in meta_args:
    k, sep, v = kv.partition("=")
    if sep: meta[k] = v
if meta: d["metadata"] = meta
print(json.dumps(d))
PY
)"
    idem="$(cat /proc/sys/kernel/random/uuid 2>/dev/null || uuidgen 2>/dev/null || echo "stratum-$(date +%s)-$$")"
    api POST "/machines" -H 'Content-Type: application/json' \
      -H "Idempotency-Key: $idem" --data "$body"
    case "$API_CODE" in
      200|202) ;;
      *) api_fail "create machine $name" ;;
    esac
    op="$(json_field "$API_BODY_FILE" id)"
    rm -f "$API_BODY_FILE"
    [ -n "$op" ] || fail "create returned no operation id"
    wait_operation "$op" || exit 2
    api GET "/machines/$name"
    [ "$API_CODE" = "200" ] || api_fail "get machine $name after create"
    api_body
    ;;

  start|stop)
    need_py
    name="${1:?usage: $verb <name>}"
    # Mutations require the machine UUID; names 404 (GET/exec accept names).
    mid="$(machine_id "$name")"
    idem="$(cat /proc/sys/kernel/random/uuid 2>/dev/null || uuidgen 2>/dev/null || echo "stratum-$(date +%s)-$$")"
    api POST "/machines/$mid/$verb" -H 'Content-Type: application/json' \
      -H "Idempotency-Key: $idem" --data '{}'
    case "$API_CODE" in
      200|202|204)
        op="$(json_field "$API_BODY_FILE" id)"; rm -f "$API_BODY_FILE"
        [ -n "$op" ] && wait_operation "$op"
        exit 0
        ;;
      404) rm -f "$API_BODY_FILE"; fail "no machine named $name" ;;
      *) api_fail "$verb machine $name" ;;
    esac
    ;;

  delete)
    need_py
    name="${1:?usage: delete <name>}"
    # Mutations require the machine UUID; names 404. An absent machine is
    # success (idempotent uninstall).
    api GET "/machines/$name"
    case "$API_CODE" in
      404) rm -f "$API_BODY_FILE"; exit 0 ;;
      200) mid="$(json_field "$API_BODY_FILE" id)"; rm -f "$API_BODY_FILE" ;;
      *) api_fail "resolve machine $name" ;;
    esac
    [ -n "$mid" ] || fail "machine $name has no id"
    idem="$(cat /proc/sys/kernel/random/uuid 2>/dev/null || uuidgen 2>/dev/null || echo "stratum-$(date +%s)-$$")"
    api DELETE "/machines/$mid" \
      -H "X-Confirm-Delete: $mid" \
      -H "Idempotency-Key: $idem"
    case "$API_CODE" in
      200|202|204)
        op="$(json_field "$API_BODY_FILE" id)"; rm -f "$API_BODY_FILE"
        [ -n "$op" ] && wait_operation "$op"
        exit 0
        ;;
      404) rm -f "$API_BODY_FILE"; exit 0 ;;  # already gone: idempotent uninstall
      *) api_fail "delete machine $name" ;;
    esac
    ;;

  info)
    need_py
    name="${1:?usage: info <name>}"; shift || true
    api GET "/machines/$name"
    [ "$API_CODE" = "200" ] || api_fail "get machine $name"
    api_body
    ;;

  exec)
    need_py
    name="${1:?usage: exec <name> -- <cmd...>}"; shift
    [ "${1:-}" = "--" ] && shift
    [ $# -gt 0 ] || fail "exec needs a command after --"
    # Join argv into one shell string for the API's `cmd` field.
    cmd=""
    for a in "$@"; do cmd="$cmd$(printf ' %q' "$a")"; done
    cmd="${cmd# }"
    # Forward the STRATUM_* contract vars via the API's envs object.
    envs_json="$( { env | grep '^STRATUM_' || true; } | python3 -c '
import sys, json
d = {}
for line in sys.stdin:
    line = line.rstrip("\n")
    if "=" not in line: continue
    k, v = line.split("=", 1)
    d[k] = v
print(json.dumps(d))
')"
    timeout="${STRATUM_ORIGIN_EXEC_TIMEOUT:-600}"
    body="$(python3 - "$cmd" "$envs_json" "$timeout" <<'PY'
import json, sys
cmd, envs, timeout = sys.argv[1], json.loads(sys.argv[2]), int(sys.argv[3])
d = {"cmd": cmd, "timeoutSeconds": timeout}
if envs: d["envs"] = envs
print(json.dumps(d))
PY
)"
    api POST "/machines/$name/exec" -H 'Content-Type: application/json' --data "$body"
    [ "$API_CODE" = "200" ] || api_fail "exec on $name"
    rc=0
    python3 - "$API_BODY_FILE" <<'PY' || rc=$?
import json, sys
with open(sys.argv[1]) as f: d = json.load(f)
out = d.get("stdout") or ""
err = d.get("stderr") or ""
if out: sys.stdout.write(out)
if err: sys.stderr.write(err)
if d.get("timedOut"): sys.stderr.write("\n[instabox] exec timed out\n")
code = d.get("exitCode")
sys.exit(code if isinstance(code, int) and 0 <= code <= 255 else 1)
PY
    rm -f "$API_BODY_FILE"
    exit "$rc"
    ;;

  push)
    need_py
    name="$1"; local_path="$2"; remote_path="${3:?usage: push <name> <local> <remote>}"
    [ -f "$local_path" ] || fail "no local file: $local_path"
    mid="$(machine_id "$name")"
    enc="$(python3 -c 'import urllib.parse,sys; print(urllib.parse.quote(sys.argv[1], safe=""))' "$remote_path")"
    api PUT "/machines/$mid/files?path=$enc" \
      -H 'Content-Type: application/octet-stream' --data-binary "@$local_path"
    case "$API_CODE" in
      200|201) rm -f "$API_BODY_FILE"; exit 0 ;;
      *) api_fail "push $local_path to $name" ;;
    esac
    ;;

  pull)
    need_py
    name="$1"; remote_path="$2"; local_path="${3:?usage: pull <name> <remote> <local>}"
    mid="$(machine_id "$name")"
    enc="$(python3 -c 'import urllib.parse,sys; print(urllib.parse.quote(sys.argv[1], safe=""))' "$remote_path")"
    api GET "/machines/$mid/files/content?path=$enc"
    [ "$API_CODE" = "200" ] || api_fail "pull $remote_path from $name"
    mkdir -p "$(dirname "$local_path")"
    cat "$API_BODY_FILE" > "$local_path"
    rm -f "$API_BODY_FILE"
    ;;

  url)
    # Print the public URL of one published port, publishing it first when
    # the sandbox does not carry it yet. Publishing is idempotent
    # server-side (re-publishing keeps the URL), so a client plugin can
    # call this on every link. Access stays `public`: the service behind
    # the port (t3 serve) enforces its own auth.
    need_py
    name="${1:?usage: url <name> <port>}"; port="${2:?usage: url <name> <port>}"
    case "$port" in ''|*[!0-9]*) fail "port must be numeric" ;; esac
    mid="$(machine_id "$name")"
    port_url() { # $1 = API_BODY_FILE, $2 = port -> url on stdout
      python3 - "$1" "$2" <<'PY'
import json, sys
with open(sys.argv[1]) as f: d = json.load(f)
want = int(sys.argv[2])
ports = d.get("ports") if isinstance(d, dict) else d
if ports is None and isinstance(d, dict): ports = [d]
for p in ports or []:
    if isinstance(p, dict) and p.get("port") == want and p.get("url"):
        print(p["url"]); break
PY
    }
    api GET "/machines/$mid/ports"
    [ "$API_CODE" = "200" ] || api_fail "list ports on $name"
    found="$(port_url "$API_BODY_FILE" "$port")"
    rm -f "$API_BODY_FILE"
    if [ -z "$found" ]; then
      api POST "/machines/$mid/ports" -H 'Content-Type: application/json' \
        --data "$(python3 -c 'import json,sys; print(json.dumps({"port": int(sys.argv[1]), "name": "stratum"}))' "$port")"
      case "$API_CODE" in
        200|201)
          found="$(port_url "$API_BODY_FILE" "$port")"
          rm -f "$API_BODY_FILE"
          ;;
        *) api_fail "publish port $port on $name" ;;
      esac
    fi
    [ -n "$found" ] || fail "port $port on $name has no public URL (public ports disabled?)"
    printf '%s\n' "$found"
    ;;

  ssh-config|snapshot|secrets)
    need_cli
    # These verbs still wrap the vendor CLI; the API equivalents
    # (ssh-tokens, snapshots, secrets) are not yet mapped.
    case "$verb" in
      ssh-config)
        name="${1:?usage: ssh-config <name>}"
        "$CLI" ssh-config "$name"
        ;;
      snapshot)
        sub="${1:?usage: snapshot save|restore|list}"; shift
        case "$sub" in
          save)    name="${1:?usage: snapshot save <name> [snap-name]}"; shift
                   "$CLI" snapshot save "$name" "$@" ;;
          restore) name="${1:?usage: snapshot restore <name> <snap>}"; snap="${2:?}"
                   "$CLI" restore "$name" --snapshot "$snap" ;;
          list)    "$CLI" snapshot ls --json ;;
          *) fail "unknown snapshot verb '$sub'" ;;
        esac
        ;;
      secrets)
        sub="${1:?usage: secrets select <name> --secrets ...}"; shift
        [ "$sub" = "select" ] || fail "only 'secrets select' is supported"
        name="${1:?usage: secrets select <name> --secrets ...}"; shift
        "$CLI" secrets select "$name" "$@"
        ;;
    esac
    ;;

  *)
    fail "unknown verb '$verb' (see origins/instabox/origin.toml)"
    ;;
esac
