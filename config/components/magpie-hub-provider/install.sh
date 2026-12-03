#!/usr/bin/env bash
# Register the hub gateway as a Magpie provider on the target.
#
# kind = "configure": this script installs nothing, it registers a
# provider inside magpie's own configuration.
#
# Contract (the kit stages and runs this on the target machine):
#   STRATUM_COMPONENT_GATEWAY_URL   where the hub gateway listens
#   STRATUM_COMPONENT_PROVIDER_ID   provider id to register under
#   $STRATUM_SECRETS_DIR/<file>      staged secret files, mode 0600:
#                                    hub-provider/gateway-key
#
# The gateway key arrives in a staged file rather than in this script's
# arguments. It is still handed to `magpie` as an argument, so it is
# briefly visible in the target's process table.
#
# A port of the baseline provider.sh, with the argument list replaced by
# the component contract. The rules it enforces are unchanged.
set -euo pipefail
export PATH="$HOME/.local/bin:$HOME/.magpie/bin:$PATH"

GATEWAY_URL="${STRATUM_COMPONENT_GATEWAY_URL:-}"
PROVIDER_ID="${STRATUM_COMPONENT_PROVIDER_ID:-hub}"
secrets_dir="${STRATUM_SECRETS_DIR:-}"

fail() { echo "    [FAIL] $*" >&2; exit 1; }

[ -n "$GATEWAY_URL" ] || fail "gateway url is required"

# Validate before touching the existing registration: a missing key must
# not strip a working provider on its way to a failure exit.
GATEWAY_KEY="$(cat "$secrets_dir/hub-provider/gateway-key" 2>/dev/null || true)"
if [ -z "${GATEWAY_KEY//[[:space:]]/}" ]; then
  fail "hub-provider/gateway-key is missing or empty under $secrets_dir"
fi
unset GATEWAY_KEY
# Update in place when hub already exists. `provider rm` + `add` leaves the
# target with no working provider when the add fails (daemon down, rejected
# URL), and `rm` would also wipe operator customizations such as models and
# fallback that `set` preserves.
if magpie provider "$PROVIDER_ID" >/dev/null 2>&1; then
  if ! magpie provider set "$PROVIDER_ID" url="$GATEWAY_URL" key="$GATEWAY_KEY"; then
    unset GATEWAY_KEY
    echo "    [!] could not update the $PROVIDER_ID provider; the previous registration is kept" >&2
    exit 1
  fi
elif ! magpie provider add remote-magpie "$GATEWAY_KEY" url="$GATEWAY_URL" id="$PROVIDER_ID"; then
  unset GATEWAY_KEY
  echo "    [!] could not register the $PROVIDER_ID provider" >&2
  exit 1
fi
unset GATEWAY_KEY

# The test talks to the gateway over the tailnet, so a timeout usually
# means the tailnet, not the provider. The error says only "context
# deadline exceeded", which sent the reader looking at the gateway. The
# tailnet is checked, and its state is reported next to the failure, so
# the cause is visible where it shows up.
#
# The check is read-only: it asks the local daemon whether the control
# plane has this node, and whether the gateway answers at all.
ts_online="unknown"
if command -v tailscale >/dev/null 2>&1; then
  ts_json="$(tailscale status --json 2>/dev/null || true)"
  if [ -n "$ts_json" ]; then
    if command -v jq >/dev/null 2>&1; then
      if printf '%s' "$ts_json" | jq -e '.Self.Online == true and ((.Health // []) | length == 0)' >/dev/null 2>&1; then
        ts_online="online"
      else
        ts_online="offline"
      fi
    elif command -v python3 >/dev/null 2>&1; then
      # jq is not on every host. The same question, asked with python3.
      if printf '%s' "$ts_json" | python3 -c 'import json,sys
try:
  d=json.load(sys.stdin); sys.exit(0 if (d.get("Self") or {}).get("Online") is True and not (d.get("Health") or []) else 1)
except Exception: sys.exit(1)' 2>/dev/null; then
        ts_online="online"
      else
        ts_online="offline"
      fi
    else
      ts_online="unknown"
    fi
  fi
fi

# The provider test is a health check, not part of the registration. A
# gateway key that is HELD (limited to group/* models, a budget, or a
# model list) cannot serve the plain model ids magpie probes by default,
# and the probe's 403 comes back as "no answer", which would fail the
# install even though the provider is registered and its models list
# fine. So: ask the gateway which models this key may use, test one of
# those, and report a failed test as a warning rather than a fatal error.
test_model=""
# The key was unset above so it would not sit in the environment; read it
# again from the staged secret for this one request.
test_key="$(cat "$secrets_dir/hub-provider/gateway-key" 2>/dev/null || true)"
models_json="$(curl -fsS --max-time 20 -H "Authorization: Bearer $test_key" \
  "$GATEWAY_URL/v1/models" 2>/dev/null || true)"
unset test_key
if [ -n "$models_json" ]; then
  test_model="$(printf '%s' "$models_json" | sed -n 's/.*"id"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -1)"
fi

if [ -n "$test_model" ]; then
  if magpie provider test "$PROVIDER_ID" "$test_model"; then
    echo "    [OK] the $PROVIDER_ID provider answers (tested model $test_model)"
  else
    echo "    [warn] the $PROVIDER_ID provider is registered, but the test of $test_model failed" >&2
    if [ "$ts_online" = "offline" ]; then
      echo "           Tailscale on this host reports its control connection as offline: the node may be dropped, or the connection may be wedged (a tailscaled restart has fixed the latter)." >&2
      echo "           If the provider test timed out, fix Tailscale first, then re-run the deploy." >&2
    else
      echo "           Tailscale on this host reports: $ts_online." >&2
      echo "           Check that the gateway is reachable over the tailnet." >&2
    fi
  fi
else
  echo "    [OK] the $PROVIDER_ID provider is registered (no model list to test with)"
fi
