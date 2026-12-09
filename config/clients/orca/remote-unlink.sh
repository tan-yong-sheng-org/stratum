#!/usr/bin/env bash
# remote-unlink.sh - tear down this host's Orca pairing surface.
#
# Run on the TARGET by the kit, through the transport. This is the target
# half of unlinking; the control half (dropping the paired runtime with
# `orca-ide environment rm`) lives in unlink.sh and runs on the operator's
# machine.
#
# What it does here:
#   1. stops any Orca runtime this host is serving on the pairing port
#
# The pairing offer minted by remote-link.sh is not a durable server: the
# runtime was stopped again as soon as the offer was read. There is
# therefore usually nothing to tear down here, and the script says so
# rather than failing.
#
# The step is best-effort: a host half-torn-down must not fail the whole
# uninstall, and a host where nothing was installed must succeed too.
#
# Usage: remote-unlink.sh
set -uo pipefail

export PATH="$HOME/.local/bin:$PATH"

# --- 1. stop an Orca runtime serving on this host ----------------------------
#
# The runtime is stopped by the port it was serving on: `serve` writes its
# own process, and a host may be serving for reasons of its own. Only a
# runtime on the pairing port is stopped, which is the one this link
# started.
PORT="${ORCA_PAIRING_PORT:-7412}"

if ! command -v orca-ide >/dev/null 2>&1; then
  echo "  orca-ide is not installed on this host"
  exit 0
fi

if pgrep -f "orca-ide serve.*--port $PORT" >/dev/null 2>&1; then
  pkill -f "orca-ide serve.*--port $PORT" 2>/dev/null || true
  echo "  stopped the Orca runtime serving on port $PORT"
else
  echo "  no Orca runtime serving on port $PORT on this host"
fi

exit 0
