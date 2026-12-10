# verbs/access.sh - the public URL of a published port, for
# origins/sandscale/origin.sh. Sourced by origin.sh; not executable on
# its own.

# verb_url NAME PORT - print the public URL of one published port,
# publishing it first when the sandbox does not have it yet.
#
# The vendor never publishes a port to the internet: a published port
# is reached through an authenticated tunnel, and the URL that reaches
# it is a preview link. A preview link is team-scoped by default, so
# only someone signed in to the same organization can open it, and it
# expires with the tunnel.
#
# The kit uses this URL as the public endpoint of the machine it links
# a client to. A preview link is therefore team-scoped unless the
# operator asks for public reachability with SANDSCALE_PREVIEW_PUBLIC=1.
# Public is a deliberate choice: anyone with the link can reach the
# sandbox, with no account and no sign-in.
verb_url() {
  need_py
  local name="${1:?usage: url <name> <port>}"
  local port="${2:?usage: url <name> <port>}"
  local id
  id="$(sandbox_id "$name")" || exit $?
  # The port has to be published before it can be previewed.
  if ! port_is_published "$id" "$port"; then
    api POST "/sandbox/instances/$id/ports" -H 'Content-Type: application/json' \
      --data "$(python3 -c 'import json,sys; print(json.dumps({"port": int(sys.argv[1])}))' "$port")" \
      || api_fail "expose port $port in sandbox $name"
    case "$API_CODE" in
      200|201|202) rm -f "$API_BODY_FILE" ;;
      *) api_fail "expose port $port in sandbox $name" ;;
    esac
  fi
  # A preview link is created for the port. It is team-scoped by
  # default; public reachability is an explicit opt-in.
  local visibility
  visibility="$(preview_visibility "$id" "$port")"
  local body
  body="$(python3 -c 'import json,sys; print(json.dumps({"visibility": sys.argv[1]}))' "$visibility")"
  api POST "/sandbox/instances/$id/ports/$port/preview-links" -H 'Content-Type: application/json' --data "$body"
  if [ "$API_CODE" = "201" ] || [ "$API_CODE" = "200" ]; then
    api_body | python3 -c '
import json, sys
d = json.load(sys.stdin)
u = d.get("url") or ""
if not u:
    sys.exit("the API created a preview link but sent no url")
print(u)
'
    exit 0
  fi
  rm -f "$API_BODY_FILE"
  fail "cannot open a preview link for port $port of sandbox $name"
}

# port_is_published ID PORT - exit 0 when the sandbox already publishes
# that port.
port_is_published() {
  need_py
  local id="$1" port="$2" found
  api GET "/sandbox/instances/$id/ports"
  [ "$API_CODE" = "200" ] || api_fail "list the ports of sandbox $id"
  found="$(python3 - "$API_BODY_FILE" "$port" <<'PY'
import json, sys
try:
    d = json.load(open(sys.argv[1]))
except Exception:
    sys.exit(0)
ports = d.get("ports")
if not isinstance(ports, list):
    sys.exit(0)
want = str(sys.argv[2])
for p in ports:
    if str(p.get("port")) == want:
        print("yes")
        break
PY
)"
  rm -f "$API_BODY_FILE"
  [ -n "$found" ]
}

# preview_visibility ID PORT - print the visibility a preview link may
# use on this account.
#
# Team is the default. The vendor refuses a visibility the plan does
# not offer, and it answers with the list it allows. Public is used
# only when the operator sets SANDSCALE_PREVIEW_PUBLIC=1 AND the vendor
# offers it: a preview link is the only way to reach a published port
# without the sandbox API, so making it public is a deliberate,
# visible choice rather than a default the kit inherits.
preview_visibility() {
  need_py
  local id="$1" port="$2" out
  out="team"
  api GET "/sandbox/instances/$id/preview-links"
  if [ "$API_CODE" = "200" ]; then
    out="$(python3 - "$API_BODY_FILE" "${SANDSCALE_PREVIEW_PUBLIC:-}" <<'PY'
import json, sys
try:
    d = json.load(open(sys.argv[1]))
except Exception:
    sys.exit(0)
vis = d.get("visibilities")
if not isinstance(vis, list):
    sys.exit(0)
want_public = sys.argv[2] == "1"
for v in ("public", "team"):
    if v == "public" and not want_public:
        continue
    if v in vis:
        print(v)
        break
PY
)"
    rm -f "$API_BODY_FILE"
  fi
  [ -n "$out" ] || out="team"
  printf '%s' "$out"
}
