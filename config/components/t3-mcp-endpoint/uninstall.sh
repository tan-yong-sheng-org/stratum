#!/usr/bin/env bash
# uninstall.sh - remove the MCP entries this component registered, and only
# those. endpoint.py owns the state file that says which entries those are.
set -uo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")" || exit 1

if ! command -v python3 >/dev/null 2>&1; then
  echo "t3-mcp-endpoint: python3 is required" >&2
  exit 1
fi

# The t3 CLI is deliberately not required here: removing an entry this
# component wrote must work after the environment it pointed at is gone.

exec python3 endpoint.py uninstall
