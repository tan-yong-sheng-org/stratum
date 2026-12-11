#!/usr/bin/env bash
# components/agent-context/uninstall.sh - remove the portable agent context.
#
# Contract: STRATUM_COMPONENT_* env; STRATUM_COMPONENT_AGENT_PATHS carries
# each targeted agent's directory-shaped portable paths as JSON. Removes
# only what the control plane wrote: the AGENTS.md managed block and the
# skills whose content hash still matches the receipt. Foreign content is
# left alone.

set -euo pipefail

if ! command -v python3 >/dev/null 2>&1; then
  echo "agent-context: python3 is required" >&2
  exit 1
fi

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec python3 "$here/agent_context.py" uninstall "$@"
