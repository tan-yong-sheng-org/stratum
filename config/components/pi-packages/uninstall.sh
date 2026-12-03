#!/usr/bin/env bash
# Remove the Pi packages declared by this component.
#
# kind = "package": the kit asks the agent to remove the source, so Pi drops
# the settings entry and the package's own files. The kit does not delete the
# clone by hand - that would leave Pi's settings pointing at nothing.
#
# Contract: STRATUM_COMPONENT_SOURCE = the package spec, passed verbatim to
# `pi remove`. Idempotent: removing a source Pi does not have is a no-op.
set -euo pipefail

source="${STRATUM_COMPONENT_SOURCE:?STRATUM_COMPONENT_SOURCE is not set}"

export PATH="$HOME/.local/bin:$HOME/.bun/bin:$PATH"

if ! command -v pi >/dev/null 2>&1; then
  echo "    [OK] pi is not installed; nothing to remove"
  exit 0
fi

if pi remove --no-approve "$source"; then
  echo "    [OK] pi package removed: $source"
else
  echo "    [FAIL] pi remove $source failed" >&2
  exit 1
fi
