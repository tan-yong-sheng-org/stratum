#!/usr/bin/env bash
# remote-link.sh - prepare the hc server on THIS host.
#
# Run on the TARGET by the kit, through the origin's transport. This is the
# target half of linking; the control half (hc machine add) lives in
# link.sh and runs on the operator's machine.
#
# Herdr links over SSH, not a minted token, so this script does not print
# a pairing line. It ensures hc is installed and its server is running,
# then prints a single line the control half can check:
#
#   HC_READY: <version>
#
# Exit 0 when hc is ready; non-zero with HC_FAIL: <reason> on stderr.
#
# Usage: remote-link.sh [label] [session] [temp]
set -uo pipefail

LABEL="${1:-stratum}"
SESSION="${2:-}"
TEMP="${3:-false}"

export PATH="$HOME/.local/bin:$PATH"

if ! command -v hc >/dev/null 2>&1; then
  echo "HC_FAIL: hc is not installed on this host" >&2
  exit 3
fi

# Start the server if it is not already running. `hc server start` is
# idempotent: it returns immediately when the server is up.
if ! hc server status >/dev/null 2>&1; then
  hc server start >/dev/null 2>&1 || {
    echo "HC_FAIL: hc server did not start" >&2
    exit 4
  }
fi

version="$(hc --version 2>/dev/null | head -1 || echo unknown)"
echo "HC_READY: $version"
exit 0
