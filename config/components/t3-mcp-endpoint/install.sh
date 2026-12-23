#!/usr/bin/env bash
# install.sh - register this machine's linked T3 environments as MCP servers
# for every agent that declares the `mcp` capability.
#
# The logic lives in endpoint.py so install and uninstall converge the same
# state the same way. Everything the script needs arrives in the environment:
# STRATUM_COMPONENT_* for the component's settings and STRATUM_COMPONENT_AGENT_MCP
# for the agents' command templates.
set -uo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")" || exit 1

if ! command -v python3 >/dev/null 2>&1; then
  echo "t3-mcp-endpoint: python3 is required" >&2
  exit 1
fi

if ! command -v t3 >/dev/null 2>&1; then
  echo "t3-mcp-endpoint: the t3 CLI is required; install the T3 app or the t3 component first" >&2
  exit 1
fi

exec python3 endpoint.py install
