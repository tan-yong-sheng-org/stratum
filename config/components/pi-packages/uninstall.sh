#!/usr/bin/env bash
# Remove the packages declared by this component.
#
# kind = "package": the kit asks the agent to remove the source, so the agent
# drops the settings entry and the package's own files. The kit does not
# delete the clone by hand - that would leave the agent's settings pointing
# at nothing.
#
# Contract:
#   STRATUM_COMPONENT_SOURCE        = the package spec
#   STRATUM_COMPONENT_AGENT_COMMAND = the agent's own remove command, with
#                                     {source} already substituted
#   STRATUM_COMPONENT_AGENT_CLI     = the agent's executable name
#
# The command comes from the target agent's contract, so this script does
# not know which agent it is acting for. It is idempotent: removing a source
# the agent does not have is a no-op.
set -euo pipefail

source="${STRATUM_COMPONENT_SOURCE:?STRATUM_COMPONENT_SOURCE is not set}"
command="${STRATUM_COMPONENT_AGENT_COMMAND:?STRATUM_COMPONENT_AGENT_COMMAND is not set}"
agent_cli="${STRATUM_COMPONENT_AGENT_CLI:-}"

export PATH="$HOME/.local/bin:$HOME/.bun/bin:$PATH"

if [ -n "$agent_cli" ] && ! command -v "$agent_cli" >/dev/null 2>&1; then
  echo "    [OK] $agent_cli is not installed; nothing to remove"
  exit 0
fi

if eval "$command"; then
  echo "    [OK] package removed: $source"
else
  echo "    [FAIL] removal of $source failed" >&2
  exit 1
fi
