#!/usr/bin/env bash
# Install the packages declared by this component.
#
# kind = "package": the kit ships no files here. It asks the agent to
# install the source the manifest declares, so the agent owns the clone, the
# dependency install (the repo's postinstall) and the settings record.
#
# Contract:
#   STRATUM_COMPONENT_SOURCE        = the package spec
#   STRATUM_COMPONENT_AGENT_COMMAND = the agent's own install command, with
#                                     {source} already substituted
#   STRATUM_COMPONENT_AGENT_CLI     = the agent's executable name
#
# The command comes from the target agent's contract, so this script does
# not know which agent it is acting for. It is idempotent: an agent that
# already has the source treats a reinstall as a no-op.
set -euo pipefail

source="${STRATUM_COMPONENT_SOURCE:?STRATUM_COMPONENT_SOURCE is not set}"
command="${STRATUM_COMPONENT_AGENT_COMMAND:?STRATUM_COMPONENT_AGENT_COMMAND is not set}"
agent_cli="${STRATUM_COMPONENT_AGENT_CLI:-}"

export PATH="$HOME/.local/bin:$HOME/.bun/bin:$PATH"

if [ -n "$agent_cli" ] && ! command -v "$agent_cli" >/dev/null 2>&1; then
  echo "    [FAIL] $agent_cli is not installed; the package component needs its agent first." >&2
  exit 1
fi

# The command is assembled by the kit from the agent's own contract, not
# from anything on this machine, so running it is as safe as the fleet
# config the operator already approved by applying it.
if eval "$command"; then
  echo "    [OK] package installed: $source"
else
  echo "    [FAIL] install of $source failed" >&2
  exit 1
fi
