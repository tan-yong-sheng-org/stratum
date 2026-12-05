#!/usr/bin/env bash
# remote-unlink.sh - stop the hc server on THIS host.
#
# Run on the TARGET by the kit. This is the target half of unlinking; the
# control half (hc machine rm) lives in unlink.sh.
#
# Herdr links over SSH, so unlinking is primarily a control-plane
# operation. This script stops the hc server if it is running, which is
# the target-side cleanup.
set -uo pipefail

export PATH="$HOME/.local/bin:$PATH"

if ! command -v hc >/dev/null 2>&1; then
  echo "    [OK] hc is not installed; nothing to stop"
  exit 0
fi

if hc server status >/dev/null 2>&1; then
  hc server stop >/dev/null 2>&1 && echo "    [OK] hc server stopped" || echo "    [OK] hc server stop requested"
else
  echo "    [OK] hc server is not running"
fi
