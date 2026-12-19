#!/usr/bin/env bash
# services/agent-browser/uninstall.sh - bare-metal removal.
# Same contract as install.sh. Idempotent.
#
# The MCP entry goes first: the entry is a pointer at the command, and
# removing the command first would leave the entry pointing at nothing.

set -euo pipefail

if command -v python3 >/dev/null 2>&1; then
  cd "$(dirname "${BASH_SOURCE[0]}")"
  python3 mcp_register.py uninstall || echo "    [WARN] agent-browser: could not remove the MCP entry" >&2
fi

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
