# verbs/transfer.sh - file transfer verbs for
# origins/sandscale/origin.sh. Sourced by origin.sh; not executable on
# its own.

# verb_transfer PUSH|PULL [args...]
#
# The vendor's file API takes one file per call: it writes a path with
# a body and reads a path into a body. There is no recursive copy, so
# the kit pushes file by file (see internal/apply/context.go) and the
# adapter does the same.
verb_transfer() {
  local kind="$1"; shift
  case "$kind" in
    push) verb_push "$@" ;;
    pull) verb_pull "$@" ;;
    *) fail "unknown transfer verb '$kind'" ;;
  esac
}

verb_push() {
  need_py
  local name="${1:?usage: push <name> <local> <remote>}"
  local local_path="${2:?usage: push <name> <local> <remote>}"
  local remote_path="${3:?usage: push <name> <local> <remote>}"
  [ -f "$local_path" ] || fail "no local file: $local_path"
  local id
  id="$(sandbox_id "$name")" || exit $?
  # The vendor writes the file at the path it is given and does not
  # create the directories above it. verb_exec exits, so the parent is
  # made by api_exec, which returns instead.
  local parent
  parent="$(dirname "$remote_path")"
  if [ "$parent" != "." ] && [ "$parent" != "/" ]; then
    api_exec "$id" mkdir -p "$parent" >/dev/null || fail "cannot create $parent in sandbox $name"
  fi
  # The content is base64, so it is encoded here and sent in the body.
  local body
  body="$(python3 - "$remote_path" "$local_path" <<'PY'
import base64, json, sys
with open(sys.argv[2], "rb") as f: raw = f.read()
print(json.dumps({"path": sys.argv[1],
                  "content": base64.b64encode(raw).decode()}))
PY
)" || fail "cannot read $local_path"
  api PUT "/sandbox/instances/$id/files" -H 'Content-Type: application/json' --data "$body"
  [ "$API_CODE" = "200" ] || api_fail "write $remote_path in sandbox $name"
  rm -f "$API_BODY_FILE"
  exit 0
}

verb_pull() {
  need_py
  local name="${1:?usage: pull <name> <remote> <local>}"
  local remote_path="${2:?usage: pull <name> <remote> <local>}"
  local local_path="${3:?usage: pull <name> <remote> <local>}"
  local id
  id="$(sandbox_id "$name")" || exit $?
  api GET "/sandbox/instances/$id/files?path=$(urlencode "$remote_path")"
  [ "$API_CODE" = "200" ] || api_fail "read $remote_path in sandbox $name"
  # The API answers with the content base64-encoded. A directory comes
  # back as a type of its own, and there is no recursive copy, so it is
  # refused rather than written out as an empty file.
  python3 - "$API_BODY_FILE" "$local_path" <<'PY' || exit 2
import base64, json, sys
try:
    with open(sys.argv[1]) as f: d = json.load(f)
except Exception as e:
    sys.stderr.write("the API sent a body that is not json: %s\n" % e)
    sys.exit(1)
if d.get("type") == "dir":
    sys.stderr.write("the vendor's file API copies one file at a time; %s is a directory\n" % d.get("path"))
    sys.exit(1)
content = d.get("content")
if not isinstance(content, str):
    sys.stderr.write("the API sent no content for %s\n" % d.get("path"))
    sys.exit(1)
try:
    raw = base64.b64decode(content)
except Exception as e:
    sys.stderr.write("the API sent content that is not base64: %s\n" % e)
    sys.exit(1)
with open(sys.argv[2], "wb") as f:
    f.write(raw)
PY
  rm -f "$API_BODY_FILE"
  exit 0
}
