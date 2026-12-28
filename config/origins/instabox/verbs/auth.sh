# verbs/auth.sh - verb implementations for origins/instabox/origin.sh.
# Sourced by origin.sh; not executable on its own.

# verb_auth_check <instance> - is this instance's API key still accepted?
#
# GET /me is the cheapest authenticated endpoint the API exposes: it
# answers for the account the key belongs to, and it answers 401 when the
# key is expired, revoked or malformed. The key itself never appears in
# the request beyond the Authorization header, and never in curl's command
# line: origin.sh hands the header over through a private config file.
#
# Exit codes follow the origin contract: 0 accepted, 1 rejected (the
# credential is the problem), 2 could not tell (the API was unreachable,
# or answered something this script cannot read).
verb_auth_check() {
    # A usage error must exit 2, not 1: for this verb exit 1 means the
    # credential was rejected, and a missing argument is no such thing.
    if [ "$#" -lt 1 ]; then
        echo "    [FAIL] usage: auth-check <instance>" >&2
        exit 2
    fi
    instance="$1"
    need_py
    api GET "/me"
    case "$API_CODE" in
        200)
            # An account answers with its own fields at the top level.
            # Matching anywhere in the body would let an error envelope
            # with a nested "id" pass for a valid account, so the body is
            # parsed and only top-level keys count.
            if python3 - "$API_BODY_FILE" <<'PY'
import json, sys

try:
    with open(sys.argv[1]) as f:
        body = json.load(f)
except Exception:
    sys.exit(2)
if not isinstance(body, dict):
    sys.exit(2)
if "error" in body:
    sys.exit(2)
if not any(k in body for k in ("id", "email", "plans")):
    sys.exit(2)
sys.exit(0)
PY
            then
                echo "$instance: credential accepted"
                rm -f "$API_BODY_FILE"
                exit 0
            fi
            echo "    [FAIL] $instance: /me answered 200 without an account; the key could not be verified" >&2
            rm -f "$API_BODY_FILE"
            exit 2
            ;;
        401|403)
            echo "    [FAIL] $instance: the API key was rejected (HTTP $API_CODE) - it may be expired, revoked, or short of a scope" >&2
            rm -f "$API_BODY_FILE"
            exit 1
            ;;
        *)
            echo "    [FAIL] $instance: could not verify the API key (HTTP $API_CODE)" >&2
            rm -f "$API_BODY_FILE"
            exit 2
            ;;
    esac
}
