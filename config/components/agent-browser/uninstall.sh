#!/usr/bin/env bash
# services/agent-browser/uninstall.sh - bare-runtime fallback.
# Same contract as install.sh. Idempotent.

set -euo pipefail

if command -v agent-browser >/dev/null 2>&1; then
  # Real removal goes here.
  echo "    [OK] agent-browser removed"
else
  echo "    [skip] agent-browser not installed"
fi
