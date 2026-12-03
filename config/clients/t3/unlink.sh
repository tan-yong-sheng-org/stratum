#!/usr/bin/env bash
# unlink.sh - drop the local T3 link for a host, on THIS machine.
#
# Run on the CONTROL PLANE by the kit. This is the control half of unlinking;
# the target half (turning off the Tailscale Serve mapping) lives in
# remote-unlink.sh and runs on the host.
#
# Usage: unlink.sh <url-or-label>
#
# The local link is identified by its URL. `t3 environment list` is the
# authority on what is linked; the URL is matched against it.
#
# Exit 0 when the link is gone, including when it was never there.
set -uo pipefail

WANT="${1:-}"

export PATH="$HOME/.local/bin:$PATH"

T3_BIN="$(command -v t3 2>/dev/null || true)"
if [ -z "$T3_BIN" ] && [ -x "$HOME/.local/bin/t3" ]; then
  T3_BIN="$HOME/.local/bin/t3"
fi
if [ -z "$T3_BIN" ]; then
  echo "UNLINK_FAIL: no usable local 't3' CLI (looked on PATH and in ~/.local/bin)" >&2
  echo "  Finish manually: t3 environment unlink <id>" >&2
  exit 6
fi

if [ -z "$WANT" ]; then
  echo "UNLINK_FAIL: no environment URL or label given" >&2
  exit 6
fi

# --- 1. list the linked environments -----------------------------------------
LIST="$("$T3_BIN" environment list 2>&1)" || {
  echo "UNLINK_FAIL: 't3 environment list' failed:" >&2
  printf '%s\n' "$LIST" | sed 's/^/  /' >&2
  exit 6
}

# The id is the first column of the matching row.
ENV_ID="$(printf '%s\n' "$LIST" | awk -v want="$WANT" '
  index($0, want) > 0 { print $1; exit }
')"

if [ -z "$ENV_ID" ]; then
  echo "NOT_LINKED: nothing matching '$WANT'"
  exit 0
fi

# --- 2. unlink ---------------------------------------------------------------
if ! OUT="$("$T3_BIN" environment unlink "$ENV_ID" 2>&1)"; then
  echo "UNLINK_FAIL: 't3 environment unlink $ENV_ID' failed:" >&2
  printf '%s\n' "$OUT" | sed 's/^/  /' >&2
  echo "  Check: t3 environment list" >&2
  exit 7
fi

printf '%s\n' "$OUT"
echo "UNLINKED: $ENV_ID"
