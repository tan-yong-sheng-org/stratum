#!/usr/bin/env bash
# Install the Pi packages declared by this component.
#
# kind = "package": the kit ships no files here. It runs the agent's own
# installer with the source the manifest declares, so Pi owns the clone, the
# dependency install (the repo's postinstall) and the settings record.
#
# Contract: STRATUM_COMPONENT_SOURCE = the package spec, passed verbatim to
# `pi install`. Idempotent: Pi records the package in its settings, and
# reinstalling a source it already has is a no-op.
set -euo pipefail

source="${STRATUM_COMPONENT_SOURCE:?STRATUM_COMPONENT_SOURCE is not set}"

export PATH="$HOME/.local/bin:$HOME/.bun/bin:$PATH"

if ! command -v pi >/dev/null 2>&1; then
  echo "    [FAIL] pi is not installed; the package component needs its agent first." >&2
  exit 1
fi

# --no-approve: the package comes from the fleet config, which the operator
# already approved by applying it. Project-local trust files must not be able
# to widen what a fleet install runs.
if pi install --no-approve "$source"; then
  echo "    [OK] pi package installed: $source"
else
  echo "    [FAIL] pi install $source failed" >&2
  exit 1
fi
