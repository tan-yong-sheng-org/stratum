# verbs/desktop.sh - verb implementations for origins/instabox/origin.sh.
# Sourced by origin.sh; not executable on its own.
#
# The machine's screen. The provider keeps the picture and says who holds
# it: the agent, or a human. The hold lapses on the provider's own, so
# every answer here reports the controller the provider just gave; the
# kit never remembers a hold of its own.
#
#   desktop status <name>              who holds the screen, and its state
#   desktop ensure <name>              install and start the screen if it is down
#   desktop takeover <name>            the operator takes the screen
#   desktop handback <name>            the operator gives the screen back
#   desktop stream <name> <ttl> <view> a signed viewing link (view is 1 or 0)
#   desktop revoke <name>              drop the viewing link
#
# Every subcommand prints one JSON object on stdout.

# desk_flag FILE KEY - print 1 when the field is true, 0 otherwise.
desk_flag() {
    python3 - "$1" "$2" <<'PY'
import json, sys
with open(sys.argv[1]) as f:
    d = json.load(f)
print("1" if d.get(sys.argv[2]) else "0")
PY
}

# desk_fetch ID ACTION - ask the provider about the screen and write the
# normalized state to $DESKTOP_OUT.
#
# The provider's own field names are kept in the mapping: controller is
# the only field the kit acts on, and it is one of "agent" or "human".
# Anything else means the answer is unknown, not that the agent holds it.
desk_fetch() {
    api POST "/machines/$1/desktop" -H 'Content-Type: application/json' \
        -d "{\"action\":\"$2\"}"
    [ "$API_CODE" = "200" ] || api_fail "desktop $2"
    python3 - "$API_BODY_FILE" >"$DESKTOP_OUT" <<'PY'
import json, sys
with open(sys.argv[1]) as f:
    d = json.load(f)
controller = d.get("controller")
if controller not in ("agent", "human"):
    controller = ""
print(json.dumps({
    "installed": bool(d.get("installed")),
    "installing": bool(d.get("installing")),
    "running": bool(d.get("running")),
    "failed": bool(d.get("failed")),
    "controller": controller,
    "yours": bool(d.get("yours")),
    "agent_pausable": bool(d.get("agentPausable")),
}))
PY
    rm -f "$API_BODY_FILE"
}

# desk_ensure ID - bring the screen up, then report its state.
#
# The install and the start are the provider's own; this only asks for
# them and waits. The wait is bounded: a screen that never comes up is
# an error the operator should see, not a session that hangs.
desk_ensure() {
    local tries=0 installed running installing failed
    while [ "$tries" -lt 30 ]; do
        desk_fetch "$1" status
        installed="$(desk_flag "$DESKTOP_OUT" installed)"
        running="$(desk_flag "$DESKTOP_OUT" running)"
        installing="$(desk_flag "$DESKTOP_OUT" installing)"
        failed="$(desk_flag "$DESKTOP_OUT" failed)"
        if [ "$failed" = "1" ]; then
            rm -f "$DESKTOP_OUT"
            fail "the screen on this machine failed to start"
        fi
        if [ "$installed" = "1" ] && [ "$running" = "1" ] && [ "$installing" = "0" ]; then
            cat "$DESKTOP_OUT"
            rm -f "$DESKTOP_OUT"
            return 0
        fi
        if [ "$installing" = "0" ]; then
            if [ "$installed" = "0" ]; then
                desk_fetch "$1" install
            elif [ "$running" = "0" ]; then
                desk_fetch "$1" start
            fi
        fi
        tries=$((tries + 1))
        sleep 2
    done
    rm -f "$DESKTOP_OUT"
    fail "the screen on this machine did not come up in time"
}

# desk_stream ID TTL VIEW - mint a signed viewing link.
#
# The link is a capability: it carries a token the provider signed for
# this machine, it expires, and it never carries the account key.
#
# VIEW is 1 or 0, and the provider wants a JSON boolean, not a number:
# it rejects a number with "field viewOnly must be true or false".
#
# Only 1 and 0 are accepted. Anything else is refused, because the wrong
# answer here is not a failed request: it is a link that hands over the
# control of the screen when the caller asked for a view only.
desk_stream() {
    local view
    case "$3" in
      1|true) view=true ;;
      0|false) view=false ;;
      *) fail "the view flag must be 1 for a view only link, or 0 for an interactive one" ;;
    esac
    api POST "/machines/$1/desktop/stream" -H 'Content-Type: application/json' \
        -d "{\"ttlSeconds\":$2,\"viewOnly\":$view}"
    [ "$API_CODE" = "200" ] || api_fail "mint a viewing link"
    local out
    if ! out="$(python3 - "$API_BODY_FILE" <<'PY'
import json, sys
with open(sys.argv[1]) as f:
    d = json.load(f)
url = d.get("url") or ""
if not url.startswith("https://"):
    sys.exit(1)
print(json.dumps({"url": url, "expires_at": d.get("expiresAt") or ""}))
PY
    )"; then
        rm -f "$API_BODY_FILE"
        fail "the provider returned a viewing link that is not https"
    fi
    rm -f "$API_BODY_FILE"
    printf '%s\n' "$out"
}

# desk_revoke ID - drop the viewing link.
desk_revoke() {
    api DELETE "/machines/$1/desktop/stream"
    case "$API_CODE" in
      200|204) rm -f "$API_BODY_FILE"; echo '{"revoked":true}' ;;
      404) rm -f "$API_BODY_FILE"; echo '{"revoked":true}' ;;
      *) api_fail "drop the viewing link" ;;
    esac
}

verb_desktop() {
    need_py
    local sub name id
    sub="${1:?usage: desktop <status|ensure|takeover|handback|stream|revoke> <name> [args]}"
    shift
    name="${1:?usage: desktop <subcommand> <name> [args]}"
    shift
    id="$(machine_id "$name")"
    case "$sub" in
      # These four read the provider's answer through a file, so they get
      # one. The other two do not read it and do not make one: a file that
      # is made and never removed is a file left behind on the machine.
      status|ensure|takeover|handback)
        DESKTOP_OUT="$(mktemp)"
        case "$sub" in
          status)   desk_fetch "$id" status; cat "$DESKTOP_OUT"; rm -f "$DESKTOP_OUT" ;;
          ensure)   desk_ensure "$id" ;;
          takeover) desk_fetch "$id" takeover; cat "$DESKTOP_OUT"; rm -f "$DESKTOP_OUT" ;;
          handback) desk_fetch "$id" handback; cat "$DESKTOP_OUT"; rm -f "$DESKTOP_OUT" ;;
        esac
        ;;
      stream)   desk_stream "$id" "${1:?usage: desktop stream <name> <ttl> <view>}" "${2:?usage: desktop stream <name> <ttl> <view>}" ;;
      revoke)   desk_revoke "$id" ;;
      *) fail "unknown desktop subcommand '$sub'" ;;
    esac
}
