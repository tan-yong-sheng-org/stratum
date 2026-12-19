# verbs/auth.sh - verb implementations for origins/instabox/origin.sh.
# Sourced by origin.sh; not executable on its own.

# verb_auth_check <instance> - is this instance's API key still accepted?
#
# GET /me is the cheapest authenticated endpoint the API exposes: it
# answers for the account the key belongs to, and it answers 401 when the
# key is expired, revoked or malformed. The key itself never appears in
# the request beyond the Authorization header.
#
# Exit codes follow the origin contract: 0 accepted, 1 rejected (the
# credential is the problem), 2 could not tell (the API was unreachable,
# or answered something this script cannot read).
verb_auth_check() {
    instance="${1:-instance}"
    api GET "/me"
    case "$API_CODE" in
        200)
            if grep -q '"id"\|"plans"\|"email"' "$API_BODY_FILE" 2>/dev/null; then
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
