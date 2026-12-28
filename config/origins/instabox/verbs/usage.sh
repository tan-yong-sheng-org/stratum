# verbs/usage.sh - verb implementations for origins/instabox/origin.sh.
# Sourced by origin.sh; not executable on its own.

verb_usage() {
    need_py
    # GET /v1/usage returns the account's current machine/snapshot counts
    # and its limits. GET /v1/me returns the plan's maxRunning (how many
    # paid sandboxes may run at once), which /v1/usage does not carry.
    # The kit's preflight reads only maxMachines from the normalized
    # shape, but the status display shows the rest.
    api GET "/usage"
    [ "$API_CODE" = "200" ] || api_fail "get usage"
    USAGE_BODY="$API_BODY_FILE"

    NORMALIZED_BODY="$(mktemp)"
    NORMALIZED_ERR="$(mktemp)"
    ME_BODY="$(mktemp)"

    # /me only fills limits.maxRunning for the status display. It must
    # not decide the exit status: a non-200 there would make the whole
    # verb fail, and checkQuota would then disable the create preflight
    # for every create in the environment. Ask for it, and carry on with
    # maxRunning 0 when it does not answer.
    #
    # api_fail exits the script, so /me gets its own call here: a
    # failure has to leave the verb usable. api_run keeps the credential
    # out of curl's command line, same as api().
    ME_CODE="000"
    if api_run GET "/me" "$ME_BODY" 2>/dev/null; then
        ME_CODE="$API_CODE"
    fi
    if [ "$ME_CODE" != "200" ]; then
        echo '{}' > "$ME_BODY"
    fi

    # A body that is not JSON is an unknown answer, not a "no". Exit 2
    # is the origin contract's "error/unknown"; exit 1 means "no" and
    # is reserved for the exists verb.
    if ! python3 - "$USAGE_BODY" "$ME_BODY" >"$NORMALIZED_BODY" 2>"$NORMALIZED_ERR" <<'PY'
import json, sys

with open(sys.argv[1]) as f:
    usage = json.load(f)
with open(sys.argv[2]) as f:
    me = json.load(f)

limits = usage.get("limits") or {}

# The plan's maxRunning comes from /v1/me plans[]; the first plan offer
# is the server's default. /v1/usage limits.maxMachines is the create
# gate the preflight checks.
max_running = 0
plans = me.get("plans") or []
if plans:
    max_running = plans[0].get("maxRunning", 0)

out = {
    "machines": usage.get("machines", 0),
    "snapshots": usage.get("snapshots", 0),
    "storedBytes": usage.get("storedBytes", 0),
    "allocatedDiskGiB": usage.get("allocatedDiskGiB", 0),
    "limits": {
        "maxMachines": limits.get("maxMachines", 0),
        "maxSnapshots": limits.get("maxSnapshots", 0),
        "maxStoredGiB": limits.get("maxStoredGiB", 0),
        "maxRunning": max_running,
    },
}
print(json.dumps(out))
PY
    then
        # The parser's traceback says what was wrong with the body, but a
        # raw traceback is not a diagnostic. The reason goes in the
        # message; the traceback is dropped.
        rm -f "$USAGE_BODY" "$ME_BODY" "$NORMALIZED_BODY" "$NORMALIZED_ERR"
        fail "usage response is not valid JSON"
    fi

    cat "$NORMALIZED_BODY"
    rm -f "$USAGE_BODY" "$ME_BODY" "$NORMALIZED_BODY" "$NORMALIZED_ERR"
}
