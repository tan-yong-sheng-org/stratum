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

    api GET "/me"
    [ "$API_CODE" = "200" ] || { rm -f "$USAGE_BODY"; api_fail "get me"; }
    ME_BODY="$API_BODY_FILE"

    python3 - "$USAGE_BODY" "$ME_BODY" <<'PY'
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
    rc=$?

    rm -f "$USAGE_BODY" "$ME_BODY"
    return $rc
}
