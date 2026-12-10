# verbs/lifecycle.sh - verb implementations for origins/sandscale/origin.sh.
# Sourced by origin.sh; not executable on its own.

# verb_list - print the machines this account holds as a JSON array of
# objects with a name.
#
# The kit's create guard reads this output to decide whether the origin
# already holds a machine the config does not name, so the array holds
# every sandbox of the account and each entry carries a name. The guard
# refuses an entry with no name rather than skipping it, so a sandbox
# the API did not name is given a name here: its id.
#
# A terminated sandbox is left out. It holds no disk and cannot be
# acted on, and on Sandscale every sandbox ends by its own time to
# live, so a terminated one is a normal leftover rather than a machine
# the guard should protect. Counting them would make the account look
# permanently full and refuse every create.
verb_list() {
  need_py
  local all
  all="$(mktemp)"
  if ! fetch_all_sandboxes "$all"; then
    rm -f "$all"
    fail "cannot list the sandboxes of this account"
  fi
  python3 - "$all" <<'PY'
import json, sys
with open(sys.argv[1]) as f: items = json.load(f)
out = []
for s in items:
    if s.get("status") == "terminated":
        continue
    name = s.get("name") or s.get("display_name") or s.get("id") or ""
    out.append({
        "name": name,
        "id": s.get("id", ""),
        "status": s.get("status", ""),
    })
print(json.dumps(out))
PY
  rm -f "$all"
}

# verb_lifecycle VERB [args...] - the verbs that create, move and
# destroy a sandbox.
verb_lifecycle() {
  local verb="$1"; shift
  case "$verb" in
    exists)  verb_exists "$@" ;;
    create)  verb_create "$@" ;;
    start)   verb_start "$@" ;;
    stop)    verb_stop "$@" ;;
    delete)  verb_delete "$@" ;;
    info)    verb_info "$@" ;;
    snapshot) verb_snapshot "$@" ;;
  esac
}

verb_exists() {
  need_py
  local name="${1:?usage: exists <name>}"
  local all found
  all="$(mktemp)"
  if ! fetch_all_sandboxes "$all"; then
    # The list failed: the account's machines are unknown, and unknown
    # is not absent. Exit 2 so the kit does not read this as "no
    # machine" and create a second one.
    rm -f "$all"
    exit 2
  fi
  found="$(python3 - "$all" "$name" <<'PY'
import json, sys
with open(sys.argv[1]) as f: items = json.load(f)
name = sys.argv[2]
for s in items:
    if s.get("status") == "terminated":
        continue
    if s.get("name") == name or s.get("display_name") == name:
        print("yes")
        break
PY
)"
  rm -f "$all"
  [ -n "$found" ] || exit 1
  exit 0
}

verb_create() {
  need_py
  local name="${1:?usage: create <name> [opts]}"; shift
  # The merged instance and machine origin settings arrive as
  # STRATUM_ORIGIN_<KEY>; a flag on the command line wins over them.
  local template="${STRATUM_ORIGIN_TEMPLATE:-}"
  local ttl="${STRATUM_ORIGIN_TTL_SECONDS:-}"
  local network="${STRATUM_ORIGIN_NETWORK:-}"
  local disk="${STRATUM_ORIGIN_DISK_MB:-}"
  local vcpus="${STRATUM_ORIGIN_VCPUS:-}"
  local mem="${STRATUM_ORIGIN_MEM_MIB:-}"
  local snapshot="${STRATUM_ORIGIN_SNAPSHOT:-}"
  local autosuspend=""
  local meta=()
  while [ $# -gt 0 ]; do
    case "$1" in
      --template)     template="${2:?}"; shift 2 ;;
      --ttl-seconds)  ttl="${2:?}"; shift 2 ;;
      --network)      network="${2:?}"; shift 2 ;;
      --disk-mb)      disk="${2:?}"; shift 2 ;;
      --vcpus)        vcpus="${2:?}"; shift 2 ;;
      --mem-mib)      mem="${2:?}"; shift 2 ;;
      --snapshot)     snapshot="${2:?}"; shift 2 ;;
      --auto-suspend) autosuspend="${2:?}"; shift 2 ;;
      --meta)         meta+=("${2:?}"); shift 2 ;;
      *) fail "unknown create option: $1" ;;
    esac
  done
  # --auto-suspend is the kit's idle timeout. The vendor has no idle
  # timer: ttl_seconds is a maximum lifetime, and passing one for the
  # other would end the sandbox while it is still in use. The vendor's
  # idle equivalent is the pause/resume pair, which the kit reaches
  # through the stop verb, so the request is refused rather than
  # quietly mapped onto something else.
  [ -z "$autosuspend" ] || fail "--auto-suspend has no Sandscale equivalent: ttl_seconds is a maximum lifetime, not an idle timer. Use the ttl_seconds setting instead, and stop to pause."
  local body
  body="$(python3 - "$name" "$template" "$ttl" "$network" "$disk" "$vcpus" "$mem" "$snapshot" ${meta[@]+"${meta[@]}"} <<'PY'
import json, sys
name, template, ttl, network, disk, vcpus, mem, snapshot = sys.argv[1:9]
meta_args = sys.argv[9:]
d = {"name": name}
if snapshot:
    # A sandbox created from a snapshot takes its disk and image
    # from the snapshot, not from a template. The vendor accepts
    # snapshot_id on the create body; template_id is not needed, and
    # sending both would be ambiguous about which one wins.
    d["snapshot_id"] = snapshot
elif template:
    d["template_id"] = template
if ttl:
    try: d["ttl_seconds"] = int(ttl)
    except ValueError: sys.exit("ttl_seconds must be a number")
if network: d["network"] = network
if disk:
    try: d["disk_mb"] = int(disk)
    except ValueError: sys.exit("disk_mb must be a number")
if vcpus:
    try: d["cpu_count"] = int(vcpus)
    except ValueError: sys.exit("vcpus must be a number")
if mem:
    try: d["mem_mb"] = int(mem)
    except ValueError: sys.exit("mem_mb must be a number")
meta = {}
for kv in meta_args:
    k, sep, v = kv.partition("=")
    if sep: meta[k] = v
if meta: d["metadata"] = meta
print(json.dumps(d))
PY
)" || fail "cannot build the create request"
  api POST "/sandbox/instances" -H 'Content-Type: application/json' --data "$body"
  # The vendor answers 200 with the created sandbox, not 201. Both are
  # accepted so a vendor that starts returning 201 does not break the
  # create path.
  case "$API_CODE" in
    200|201) ;;
    *) api_fail "create sandbox" ;;
  esac
  # The id is what the kit records as the machine id.
  api_body | python3 -c '
import json, sys
d = json.load(sys.stdin)
i = d.get("id") or ""
if not i:
    sys.exit("the API created a sandbox but sent no id")
print(i)
' || fail "the API created a sandbox but sent no id"
}

# verb_start - resume a paused sandbox.
#
# A sandbox has no start: it is created running and ends when its time
# to live runs out. The nearest thing to starting one is resuming a
# paused sandbox, so start resumes. A sandbox that is already running
# is left alone: resuming a running sandbox is refused by the API, and
# the kit asks for a start when it wants the machine up.
verb_start() {
  need_py
  local name="${1:?usage: start <name>}"
  local id status
  id="$(sandbox_id "$name")" || exit $?
  status="$(sandbox_status "$id")" || exit $?
  case "$status" in
    running)
      # Already running. Nothing to do, and nothing to say: the kit
      # only wants the machine up.
      exit 0
      ;;
    paused)
      api POST "/sandbox/instances/$id/resume"
      case "$API_CODE" in
        200|201|202|204) rm -f "$API_BODY_FILE"; exit 0 ;;
        *) api_fail "resume sandbox $name" ;;
      esac
      ;;
    terminated)
      echo "    [FAIL] sandbox '$name' has ended; its disk is gone" >&2
      exit 2
      ;;
    *)
      echo "    [FAIL] sandbox '$name' is $status and cannot be resumed" >&2
      exit 2
      ;;
  esac
}

# verb_stop - pause a running sandbox.
#
# A sandbox has no stop either: the only way to end one is to delete
# it, which erases its disk. Pausing keeps the sandbox and everything
# on it, so that is what stop does. A paused sandbox is left alone.
verb_stop() {
  need_py
  local name="${1:?usage: stop <name>}"
  local id status
  id="$(sandbox_id "$name")" || exit $?
  status="$(sandbox_status "$id")" || exit $?
  case "$status" in
    paused)
      exit 0
      ;;
    running)
      api POST "/sandbox/instances/$id/pause"
      case "$API_CODE" in
        200|201|202|204) rm -f "$API_BODY_FILE"; exit 0 ;;
        *) api_fail "pause sandbox $name" ;;
      esac
      ;;
    terminated)
      echo "    [FAIL] sandbox '$name' has already ended" >&2
      exit 2
      ;;
    *)
      echo "    [FAIL] sandbox '$name' is $status and cannot be paused" >&2
      exit 2
      ;;
  esac
}

# verb_delete - stop the sandbox and erase its disk.
#
# DELETE /sandbox/instances/{id} does both: the sandbox ends and its
# disk goes with it. This is not reversible, and it is not a stop - the
# stop verb pauses.
verb_delete() {
  need_py
  local name="${1:?usage: delete <name>}"
  local id
  id="$(sandbox_id "$name")" || exit $?
  api DELETE "/sandbox/instances/$id"
  case "$API_CODE" in
    200|202|204) rm -f "$API_BODY_FILE"; exit 0 ;;
    404) rm -f "$API_BODY_FILE"; exit 0 ;;
    *) api_fail "delete sandbox $name" ;;
  esac
}

# verb_info - print the state, address and resources of a sandbox.
verb_info() {
  need_py
  local name="${1:?usage: info <name> [--json]}"
  local id
  id="$(sandbox_id "$name")" || exit $?
  api GET "/sandbox/instances/$id"
  [ "$API_CODE" = "200" ] || api_fail "get sandbox $name"
  python3 - "$API_BODY_FILE" <<'PY'
import json, sys
with open(sys.argv[1]) as f: s = json.load(f)
print(json.dumps({
    "name": s.get("name") or s.get("display_name") or "",
    "id": s.get("id", ""),
    "status": s.get("status", ""),
    "address": s.get("host") or s.get("host_name") or "",
    "cpu_count": s.get("cpu_count"),
    "mem_mb": s.get("mem_mb"),
    "disk_mb": s.get("disk_mb"),
    "ttl_seconds": s.get("ttl_seconds"),
    "template": s.get("template") or s.get("template_id") or "",
    "region": s.get("region", ""),
    "network": s.get("network", ""),
    "runtime": (s.get("runtime") or {}).get("label", ""),
}))
PY
  rm -f "$API_BODY_FILE"
}

# verb_snapshot - save, list and restore a sandbox's /workspace.
#
# The vendor's snapshots are of the workspace of one sandbox, and a
# restore starts a new sandbox from a snapshot. So "restore" creates a
# machine rather than replacing one, and the new id is printed.
verb_snapshot() {
  need_py
  local sub="${1:?usage: snapshot save|restore|list}"; shift
  case "$sub" in
    save)
      local name="${1:?usage: snapshot save <name> [snap-name]}"; shift
      local id body
      id="$(sandbox_id "$name")" || exit $?
      if [ $# -gt 0 ]; then
        body="$(python3 -c 'import json,sys; print(json.dumps({"label": sys.argv[1]}))' "$1")"
      else
        body="{}"
      fi
      api POST "/sandbox/instances/$id/snapshot" -H 'Content-Type: application/json' --data "$body"
      [ "$API_CODE" = "201" ] || api_fail "snapshot sandbox $name"
      api_body | python3 -c '
import json, sys
d = json.load(sys.stdin)
print(d.get("id") or "")
'
      ;;
    list)
      local name="${1:?usage: snapshot list <name>}"
      local id
      id="$(sandbox_id "$name")" || exit $?
      api GET "/sandbox/instances/$id/snapshots"
      [ "$API_CODE" = "200" ] || api_fail "list snapshots of sandbox $name"
      api_body
      ;;
    restore)
      local snap="${1:?usage: snapshot restore <snapshot-id> <name>}"
      local name="${2:?usage: snapshot restore <snapshot-id> <name>}"
      local body
      body="$(python3 -c 'import json,sys; print(json.dumps({"snapshot_id": sys.argv[1], "name": sys.argv[2]}))' "$snap" "$name")"
      api POST "/sandbox/instances" -H 'Content-Type: application/json' --data "$body"
      [ "$API_CODE" = "201" ] || api_fail "restore snapshot $snap"
      api_body | python3 -c '
import json, sys
d = json.load(sys.stdin)
i = d.get("id") or ""
if not i:
    sys.exit("the API restored a snapshot but sent no id")
print(i)
'
      ;;
    *)
      fail "unknown snapshot verb '$sub'"
      ;;
  esac
}

# sandbox_status ID - print the status of a sandbox.
sandbox_status() {
  need_py
  local id="$1"
  api GET "/sandbox/instances/$id"
  [ "$API_CODE" = "200" ] || api_fail "get sandbox $id"
  local s
  s="$(json_field "$API_BODY_FILE" status)"
  rm -f "$API_BODY_FILE"
  [ -n "$s" ] || { echo "    [FAIL] sandbox $id has no status" >&2; return 2; }
  printf '%s' "$s"
}
