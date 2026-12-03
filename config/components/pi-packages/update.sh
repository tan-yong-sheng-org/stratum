#!/usr/bin/env bash
# components/pi-packages/update.sh - upgrade the Pi packages this component
# declares, via Pi's own package updater.
#
# Contract: STRATUM_COMPONENT_SOURCE is the package spec the kit passes
# (e.g. "git:https://github.com/tan-yong-sheng/pi-extensions"). The kit runs
# this ONLY when the probe passes, so pi is present. Idempotent: `pi update
# --extension <source>` is a no-op when already current.
#
# The scope trap: `pi update --extensions` (plural) updates EVERY package in
# ~/.pi/agent/settings.json, including ones the operator installed by hand.
# This component owns only the packages it declares, so it uses the scoped
# --extension verb and nothing else. The source comes from the kit, so the
# script never guesses which package to update.

set -euo pipefail

# shellcheck disable=SC2034  # part of the install contract: the kit passes
# the upstream version as $1. package components have no upstream version -
# the agent resolves the source - so this script ignores it.
version="${1:-latest}"

source_spec="${STRATUM_COMPONENT_SOURCE:?kit must pass STRATUM_COMPONENT_SOURCE}"

export PATH="$HOME/.local/bin:$HOME/.bun/bin:$PATH"

if ! command -v pi >/dev/null 2>&1; then
  echo "    [FAIL] pi is not on PATH; run apply first" >&2
  exit 1
fi

echo "    [..] pi-packages: updating $source_spec"
if pi update --extension "$source_spec"; then
  echo "    [OK] pi-packages updated: $source_spec"
else
  echo "    [FAIL] pi update --extension failed for $source_spec" >&2
  exit 1
fi
