#!/usr/bin/env bash
# services/agent-browser/uninstall.sh - bare-metal removal.
# Same contract as install.sh. Idempotent.

set -euo pipefail

removed=0
if command -v npm >/dev/null 2>&1 && npm ls -g agent-browser >/dev/null 2>&1; then
  npm uninstall -g agent-browser
  removed=1
fi
# Browser binaries and per-user config live outside npm's reach.
rm -rf "$HOME/.agent-browser" "$HOME/.config/agent-browser"
if [ "$removed" -eq 1 ]; then
  echo "    [OK] agent-browser removed"
else
  echo "    [skip] agent-browser not installed"
fi
