#!/usr/bin/env bash
# remote-link.sh - mint an Orca pairing offer on THIS host.
#
# Run on the TARGET by the kit, through the transport. This is the target
# half of linking; the control half (registering the offer with
# `orca-ide environment add`) lives in link.sh and runs on the operator's
# machine.
#
# What it does here:
#   1. checks the orca-ide CLI is installed
#   2. starts this host's Orca runtime and asks it for a pairing offer,
#      addressed so the operator's Orca can reach this host
#   3. prints the pairing URL on stdout
#
# The offer comes from `orca-ide serve --json`, which prints one line of
# JSON with a `pairing.url` field. The runtime is asked for an offer and
# then stopped again, so linking a host does not leave a server running on
# it: the pair only lives as long as the offer does.
#
# `orca-ide pair` is deliberately NOT used. It asks the local desktop app
# for an offer and refuses on a headless host ("Could not read Orca
# runtime metadata"), so it cannot work on a machine that has no desktop
# app - which is exactly the machine stratum deploys to. Verified against
# orca-ide 1.4.277.
#
# Output, for the caller to parse:
#   PAIRING_URL<TAB>ENDPOINT
#
# Exit 0 when an offer was minted; non-zero when it was not, with the
# reason on stderr as PAIR_FAIL: <reason>:
#   3 - no orca-ide on this host
#   4 - the runtime would not start
#   5 - the runtime started but offered no pairing code
#
# Usage: remote-link.sh [ttl] [label] [public_url]
set -uo pipefail

TTL="${1:-15m}"
LABEL="${2:-stratum}"
# public_url (optional) is the address the operator's Orca should dial to
# reach this machine, resolved by the kit on the control plane (a client
# `public_url` override, or the origin's `url` verb for a published port).
# When it is empty the runtime picks this machine's default LAN address,
# which is often not the address the operator can reach.
PUBLIC_URL="${3:-}"

export PATH="$HOME/.local/bin:$PATH"

if ! command -v orca-ide >/dev/null 2>&1; then
  echo "PAIR_FAIL: orca-ide is not installed on this host" >&2
  exit 3
fi

# Orca wants a bare host or IP for the address it advertises, but the
# origin's url verb prints a URL. Keep only the host part.
ADDRESS=""
if [ -n "$PUBLIC_URL" ]; then
  ADDRESS="$(printf '%s' "$PUBLIC_URL" | sed -e 's,^[a-zA-Z][a-zA-Z0-9+.-]*://,' -e 's,[/?#].*$,,' -e 's,:[0-9]*$,,')"
fi

# The runtime needs a port and a bind address. The port is not published
# to the operator: the pairing offer carries the address the operator's
# Orca dials, and the runtime is reachable over that address only.
PORT="${ORCA_PAIRING_PORT:-7412}"
BIND="${ORCA_PAIRING_BIND:-0.0.0.0}"

if [ -n "$ADDRESS" ]; then
  ADDR_ARG=(--pairing-address "$ADDRESS")
else
  ADDR_ARG=()
fi

# --- mint the offer ---------------------------------------------------------
#
# `serve --json` prints its ready line on stdout and its logs on stderr,
# so only stdout is parsed here.
#
# The runtime is stopped again once the offer is read: a pairing offer is
# a credential, and leaving the server up would keep it alive for longer
# than the link needs it.
SERVE_OUT="$(mktemp)"
SERVE_ERR="$(mktemp)"
SERVE_PID=""
cleanup() {
  if [ -n "$SERVE_PID" ]; then
    kill "$SERVE_PID" 2>/dev/null
  fi
  rm -f "$SERVE_OUT" "$SERVE_ERR"
}
trap cleanup EXIT

orca-ide serve --port "$PORT" --bind "$BIND" "${ADDR_ARG[@]}" --json \
  >"$SERVE_OUT" 2>"$SERVE_ERR" &
SERVE_PID=$!

# The runtime takes a moment to come up. Give it a bounded wait rather
# than an unbounded one: a host that cannot start a runtime must fail with
# a reason, not hang the fleet apply.
WAITED=0
while [ "$WAITED" -lt 30 ]; do
  if grep -q '"type":"orca_server_ready"' "$SERVE_OUT" 2>/dev/null; then
    break
  fi
  if ! kill -0 "$SERVE_PID" 2>/dev/null; then
    break
  fi
  sleep 1
  WAITED=$((WAITED + 1))
done

if ! grep -q '"type":"orca_server_ready"' "$SERVE_OUT" 2>/dev/null; then
  # The runtime's own error is the reason. The JSON envelope carries a
  # message; the plain logs carry the detail.
  REASON="$(grep -o '"message":"[^"]*"' "$SERVE_OUT" 2>/dev/null | head -1 | cut -d'"' -f4)"
  if [ -z "$REASON" ]; then
    REASON="$(grep -o '"message":"[^"]*"' "$SERVE_ERR" 2>/dev/null | head -1 | cut -d'"' -f4)"
  fi
  if [ -z "$REASON" ]; then
    REASON="$(tail -3 "$SERVE_ERR" 2>/dev/null | tr '\n' ' ' | sed 's/  */ /g' | sed 's/^ //;s/ $//')"
  fi
  echo "PAIR_FAIL: the Orca runtime on this host did not start${REASON:+: $REASON}" >&2
  exit 4
fi

# --- read the offer ---------------------------------------------------------
#
# The pairing URL is JSON inside JSON (the web client URL carries a
# base64 payload), so a plain grep for the URL is not enough: the URL
# itself contains escaped characters. python3 parses the envelope and
# prints the two fields the control half needs, separated by a tab.
PAIR_LINE="$(python3 - "$SERVE_OUT" <<'PY'
import json, sys

path = sys.argv[1]
try:
    with open(path) as fh:
        for line in fh:
            line = line.strip()
            if not line.startswith("{"):
                continue
            try:
                doc = json.loads(line)
            except ValueError:
                continue
            if doc.get("type") != "orca_server_ready":
                continue
            pairing = doc.get("pairing") or {}
            url = pairing.get("url") or ""
            endpoint = pairing.get("endpoint") or doc.get("advertisedEndpoint") or ""
            if url:
                print(url + "\t" + endpoint)
                break
except OSError:
    pass
PY
)"

if [ -z "$PAIR_LINE" ]; then
  echo "PAIR_FAIL: the Orca runtime started but offered no pairing code" >&2
  exit 5
fi

printf '%s\n' "$PAIR_LINE"
exit 0
