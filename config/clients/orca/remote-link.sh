#!/usr/bin/env bash
# remote-link.sh - mint an Orca pairing offer on THIS host.
#
# Run on the TARGET by the kit, through the transport. This is the target
# half of linking; the control half (registering the offer with the local
# Orca) lives in link.sh and runs on the operator's machine.
#
# The Orca runtime must already be running on this host. Installing and
# starting it is the Orca server component's job, not the client plugin's:
# the runtime is shared infrastructure that other paired clients may be
# using. On a host where Orca was installed by hand, start the runtime
# first, for example:
#
#   orca-ide serve --json                      # one-off, foreground
#   orca-ide serve service install             # once: the background service
#
# The bind address is the operator's choice: `serve` listens on the
# interface the paired client has to reach. The plugin does not start the
# runtime, so it never opens a listening socket of its own.
#
# What it does here:
#   1. checks the orca-ide CLI is installed
#   2. asks the running runtime for a pairing offer with `orca-ide pair`
#
# `pair` is used rather than reading the offer off `serve`: it asks the
# runtime that is already running (desktop app, `orca-ide serve`, or its
# service) and restarts nothing. `orca-ide pair` also needs the runtime
# metadata that a running runtime writes; with no runtime it fails with
# runtime_unavailable, which is reported as INACTIVE.
#
# Output, for the caller to parse:
#   SERVE_STATE: ACTIVE | INACTIVE | NO_ORCA
#   <pairing-url><TAB><endpoint>
#
# Exit 0 when an offer was minted; non-zero when it was not, with the
# reason on stderr as PAIR_FAIL: <reason>.
#
# Usage: remote-link.sh [ttl] [label] [public_url]
set -uo pipefail

# ttl and label are accepted for the kit's contract and ignored. An Orca
# pairing offer does not expire, and the environment is named on the
# control plane at `environment add` time, not here.
TTL="${1:-}"
LABEL="${2:-}"
PUBLIC_URL="${3:-}"

export PATH="$HOME/.local/bin:$PATH"

if ! command -v orca-ide >/dev/null 2>&1; then
  echo "SERVE_STATE: NO_ORCA"
  echo "PAIR_FAIL: orca-ide is not installed on this host" >&2
  exit 3
fi

# --- mint the offer ----------------------------------------------------------
#
# --address is the host the CLIENT should dial. The kit resolves the
# machine's public URL and passes it as the third argument; only the host
# part is used, because `pair` appends the port itself.
ADDRESS=""
if [ -n "$PUBLIC_URL" ]; then
  # Strip the scheme first. A bracketed IPv6 literal then keeps its
  # colons: the bracket rule consumes the port too, so the plain host
  # rule (which cuts at the first colon) must not run on it.
  NO_SCHEME="$(printf '%s' "$PUBLIC_URL" | sed -E 's#^[a-zA-Z][a-zA-Z0-9+.-]*://##')"
  case "$NO_SCHEME" in
    \[*\]*)
      ADDRESS="$(printf '%s' "$NO_SCHEME" | sed -E 's#^\[([^]]*)\].*$#\1#')"
      ;;
    *)
      ADDRESS="$(printf '%s' "$NO_SCHEME" | sed -E 's#[:/].*$##')"
      ;;
  esac
fi

# The offer is read with python3, so a host without python3 cannot
# report what the runtime said. Say that plainly: without the check the
# runtime IS offering a code and the script claims there is none, which
# sends the operator looking in the wrong place.
if ! command -v python3 >/dev/null 2>&1; then
  echo "SERVE_STATE: UNKNOWN"
  echo "PAIR_FAIL: python3 is required to read the Orca pairing offer on this host" >&2
  exit 4
fi

if [ -n "$ADDRESS" ]; then
  PAIR_JSON="$(orca-ide pair --address "$ADDRESS" --json 2>/dev/null)"
else
  PAIR_JSON="$(orca-ide pair --json 2>/dev/null)"
fi
PAIR_RC=$?
# Orca prints its envelope as JSON on stdout, with ok:false and an error
# object on failure, so the reason is read from the JSON rather than from
# the exit code alone.
#
# Each field is read by key path, never by a python expression passed in
# as an argument: an interpolated expression is code, and a future edit
# could turn it into an injection point. The paths are literals here.
json_field() {  # $1 = envelope, $2 = dotted key path, e.g. error.code
  printf '%s' "$1" | KEY_PATH="$2" python3 -c '
import json, os, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print(""); raise SystemExit
cur = d
for part in os.environ["KEY_PATH"].split("."):
    if not isinstance(cur, dict):
        print(""); raise SystemExit
    cur = cur.get(part)
    if cur is None:
        print(""); raise SystemExit
if isinstance(cur, bool):
    print("yes" if cur else "no")
elif isinstance(cur, (str, int, float)):
    print(cur)
else:
    print("")
' 2>/dev/null
}

if [ "$PAIR_RC" -ne 0 ]; then
  CODE="$(json_field "$PAIR_JSON" "error.code")"
  MSG="$(json_field "$PAIR_JSON" "error.message")"
  if [ "$CODE" = "runtime_unavailable" ]; then
    echo "SERVE_STATE: INACTIVE"
    echo "PAIR_FAIL: the Orca runtime is not running on this host; start it with 'orca-ide serve' or install its service" >&2
    exit 3
  fi
  echo "SERVE_STATE: ACTIVE"
  echo "PAIR_FAIL: ${MSG:-orca-ide pair failed (rc=$PAIR_RC)}" >&2
  exit 4
fi

AVAILABLE="$(json_field "$PAIR_JSON" "result.available")"
PAIR_URL="$(json_field "$PAIR_JSON" "result.pairingUrl")"
ENDPOINT="$(json_field "$PAIR_JSON" "result.endpoint")"

if [ "$AVAILABLE" != "yes" ] || [ -z "$PAIR_URL" ]; then
  REASON="$(json_field "$PAIR_JSON" "result.reason")"
  echo "SERVE_STATE: ACTIVE"
  echo "PAIR_FAIL: ${REASON:-the Orca runtime offered no pairing code}" >&2
  exit 4
fi

echo "SERVE_STATE: ACTIVE"
printf '%s\t%s\n' "$PAIR_URL" "$ENDPOINT"
exit 0
