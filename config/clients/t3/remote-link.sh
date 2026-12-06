#!/usr/bin/env bash
# remote-link.sh - mint a T3 pairing token on THIS host.
#
# Run on the TARGET by the kit, through the transport. This is the target
# half of linking; the control half (consuming the token with
# `t3 environment link`) lives in link.sh and runs on the operator's machine.
#
# What it does here:
#   1. checks `t3 serve` is running
#   2. checks Tailscale is up and its control connection is healthy - a node
#      whose control connection is wedged can hold a stale Serve mapping that
#      no longer resolves, so the token it mints would point nowhere
#   3. runs `t3 pair --tailscale` and parses Token / Pairing URL / Expires
#
# Output, for the caller to parse:
#   SERVE_STATE: ACTIVE | INACTIVE | NO_T3 | NO_TAILSCALE | LOGGED_OUT | DEGRADED
#   URL<TAB>TOKEN<TAB>EXPIRES
#
# Exit 0 when a token was minted; non-zero when it was not, with the reason
# on stderr as PAIR_FAIL: <reason>.
#
# Usage: remote-link.sh [ttl] [label] [public_url]
set -uo pipefail

TTL="${1:-15m}"
LABEL="${2:-stratum}"
# public_url (optional) is the machine's public endpoint, resolved by the
# kit on the control plane (a client `public_url` override, or the origin's
# `url` verb for a published port). When set, the tailscale flow is skipped
# and the token is minted headless - for hosts reached through a sandbox
# published port instead of a tailnet.
PUBLIC_URL="${3:-}"

export PATH="$HOME/.local/bin:$PATH"

if ! command -v t3 >/dev/null 2>&1; then
  echo "SERVE_STATE: NO_T3"
  echo "PAIR_FAIL: t3 is not installed on this host" >&2
  exit 3
fi

# --- 1. is the server up? ----------------------------------------------------
#
# The state is reported BEFORE the failure reason, so the caller can tell a
# dead server from a dead endpoint.
#
# Use `t3 service status`, NOT `t3 serve status`. The latter exits 78 on a
# HEALTHY running server: it tries to take the server-ownership lock and
# fails with ServerAlreadyRunningError. Verified on t3code 0.1.13:
#   t3 serve status   -> rc 78 (ServerAlreadyRunningError) on a healthy host
#   t3 status         -> rc 0
#   t3 service status -> rc 0
SERVE_OUT="$(t3 service status 2>&1)"
SERVE_RC=$?
if [ "$SERVE_RC" -ne 0 ]; then
  echo "SERVE_STATE: INACTIVE"
  echo "PAIR_FAIL: 't3 service' is not running on this host" >&2
  exit 3
fi
echo "SERVE_STATE: ACTIVE"

# --- 2a. headless mode: a public URL was supplied -----------------------------
#
# The kit resolved the endpoint on the control plane (published port or an
# explicit override), so tailscale is irrelevant here. Mint the pairing
# credential directly - no QR code, no Serve mapping - and hand the URL back
# on the contract line for link.sh.
if [ -n "$PUBLIC_URL" ]; then
  PAIR_JSON="$(timeout 90 t3 auth pairing create --json --ttl "$TTL" --label "$LABEL" 2>&1)"
  PAIR_RC=$?
  TOKEN="$(printf '%s\n' "$PAIR_JSON" | python3 -c '
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    sys.exit(0)
print(d.get("credential", ""))
' 2>/dev/null || true)"
  EXPIRES="$(printf '%s\n' "$PAIR_JSON" | python3 -c '
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    sys.exit(0)
print(d.get("expiresAt", ""))
' 2>/dev/null || true)"
  if [ "$PAIR_RC" -ne 0 ] || [ -z "$TOKEN" ]; then
    echo "PAIR_FAIL: t3 auth pairing create failed (rc=$PAIR_RC)" >&2
    printf '%s\n' "$PAIR_JSON" | sed -E 's|(pair#)[^[:space:]]+|\1<redacted>|g; s|([Tt]oken:?[[:space:]]+)[^[:space:]]+|\1<redacted>|g' | sed 's/^/  /' >&2
    exit 5
  fi
  printf '%s\t%s\t%s\n' "$PUBLIC_URL" "$TOKEN" "$EXPIRES"
  exit 0
fi

# --- 2. is tailscale healthy? ------------------------------------------------
if ! command -v tailscale >/dev/null 2>&1; then
  echo "SERVE_STATE: NO_TAILSCALE"
  echo "PAIR_FAIL: tailscale is not installed on this host" >&2
  exit 3
fi

TS_OUT="$(tailscale status --json 2>&1)"
TS_HEALTH="$(printf '%s\n' "$TS_OUT" | python3 -c '
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print("DEGRADED: tailscale status --json did not return valid JSON")
    sys.exit(0)
health = d.get("Health")
if d.get("BackendState") != "Running":
    print("LOGGED_OUT: tailscale is not logged in")
elif health in (None, "", [], "healthy"):
    print("HEALTHY")
else:
    # tailscale >= 1.8x reports Health as a list of warning strings;
    # older versions used the string "healthy". Anything else is degraded.
    detail = "; ".join(health) if isinstance(health, list) else str(health)
    print("DEGRADED: tailscale control connection is unhealthy" + (": " + detail if detail else ""))
')"

case "$TS_HEALTH" in
  HEALTHY)
    ;;
  LOGGED_OUT*)
    echo "SERVE_STATE: LOGGED_OUT"
    echo "PAIR_FAIL: $TS_HEALTH" >&2
    exit 4
    ;;
  *)
    echo "SERVE_STATE: DEGRADED"
    echo "PAIR_FAIL: $TS_HEALTH" >&2
    echo "           Restart tailscaled on this host (sudo systemctl restart tailscaled) and link again." >&2
    exit 4
    ;;
esac

# --- 3. mint the token -------------------------------------------------------
#
# --tailscale is not optional: it is what makes the endpoint reachable from
# the operator's machine and what puts a Tailscale HTTPS URL in the output.
# It creates the Serve mapping itself, so there is no need to check for one.
PAIR_OUT="$(timeout 90 t3 pair --tailscale --ttl "$TTL" --label "$LABEL" 2>&1 || true)"

TOKEN="$(printf '%s\n' "$PAIR_OUT" | awk -F': ' '/^[[:space:]]*Token:/ {print $2}' | tail -1 | tr -d '[:space:]')"
PAIR_URL="$(printf '%s\n' "$PAIR_OUT" | awk -F': ' '/^[[:space:]]*Pairing URL:/ {print $2}' | tail -1 | tr -d '[:space:]')"
EXPIRES="$(printf '%s\n' "$PAIR_OUT" | awk -F': ' '/^[[:space:]]*Expires:/ {print $2}' | tail -1 | tr -d '[:space:]')"

if [ -z "$TOKEN" ]; then
  echo "PAIR_FAIL: no token in t3 pair output" >&2
  # The pairing output can carry the one-time credential URL; redact the
  # fragment before it lands in a deploy log.
  printf '%s\n' "$PAIR_OUT" \
    | sed -E 's|(pair#)[^[:space:]]+|\1<redacted>|g; s|([Tt]oken:?[[:space:]]+)[^[:space:]]+|\1<redacted>|g' \
    | sed 's/^/  /' >&2
  exit 5
fi

printf '%s\t%s\t%s\n' "$PAIR_URL" "$TOKEN" "$EXPIRES"
