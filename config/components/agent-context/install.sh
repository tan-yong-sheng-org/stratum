#!/usr/bin/env bash
# components/agent-context/install.sh - converge portable agent context.
#
# Contract: $1 = version; STRATUM_COMPONENT_* env; STRATUM_COMPONENT_AGENT_PATHS
# carries each targeted agent's directory-shaped portable paths as JSON.
# Idempotent: converging the same context twice is a no-op.
#
# The real work is in agent_context.py (python3 is already a fleet
# dependency, as t3-mcp-endpoint and magpie-agent-routing rely on).

set -euo pipefail

# shellcheck disable=SC2034  # part of the install contract: the kit
# passes the upstream version as $1. Scripts that do not pin it may
# ignore it.
version="${1:-latest}"

if ! command -v python3 >/dev/null 2>&1; then
  echo "agent-context: python3 is required" >&2
  exit 1
fi

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec python3 "$here/agent_context.py" install "$@"
