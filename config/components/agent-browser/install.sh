#!/usr/bin/env bash
# services/agent-browser/install.sh - bare-metal install.
#
# npm global package + `agent-browser install` fetches the Chrome
# binaries into ~/.agent-browser. Container runtimes never call this -
# they pull and run the [container] recipe themselves.
#
# The browser is a stdio MCP server, so an agent can only reach it if the
# agent is told to start it: the registration below runs whenever this
# script runs (when the config or install code changed), even when the
# package is already installed, because a newly installed agent needs the
# entry too.
#
# Contract: $1 = version; STRATUM_COMPONENT_* env; $STRATUM_SECRETS_DIR staged
# secrets. Idempotent.

set -euo pipefail

version="${1:-latest}"

fail() { echo "    [FAIL] $*" >&2; exit 1; }

command -v npm >/dev/null 2>&1 || fail "npm is not on PATH (a node runtime must be installed first)"
command -v agent-browser >/dev/null 2>&1 && have="$(agent-browser --version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1 || true)" || have=""
if [ -n "$have" ] && [ "$have" = "$version" ]; then
  echo "    [OK] agent-browser already installed: $have"
else
  # Real install: global npm package, then the browser binaries.
  echo "    [..] installing agent-browser@$version"
  npm install -g "agent-browser@${version}"
  agent-browser install
  agent-browser --version
fi

# Tell the agents on this machine about the browser's MCP server. The
# registration is per agent CLI, so it uses the agent's own CLI and is a
# no-op when the entry is already there.
if ! command -v python3 >/dev/null 2>&1; then
  echo "    [WARN] agent-browser: python3 is missing; skipping MCP registration" >&2
  exit 0
fi
cd "$(dirname "${BASH_SOURCE[0]}")"
exec python3 mcp_register.py install
