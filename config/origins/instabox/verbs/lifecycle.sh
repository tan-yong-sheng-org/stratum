# verbs/lifecycle.sh - verb implementations for origins/instabox/origin.sh.
# Sourced by origin.sh; not executable on its own.

verb_exists() {
    need_py
    name="${1:?usage: exists <name>}"
    api GET "/machines/$name"
    case "$API_CODE" in
      200) api_body; exit 0 ;;
      404) rm -f "$API_BODY_FILE"; exit 1 ;;
      *) api_fail "get machine $name" ;;
    esac
}

verb_create() {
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
}

verb_start_stop() {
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
}

verb_delete() {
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
}

verb_info() {
    need_py
    name="${1:?usage: info <name>}"; shift || true
    api GET "/machines/$name"
    [ "$API_CODE" = "200" ] || api_fail "get machine $name"
    api_body
}
