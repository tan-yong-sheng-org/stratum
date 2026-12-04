#!/usr/bin/env bash
# components/pi/update.sh - upgrade the pi CLI itself (the binary, not its
# packages). Package upgrades are pi-packages' job, not this component's.
#
# Contract: $1 = version from service.toml ("latest" ok); STRATUM_COMPONENT_*
# env. The kit runs this ONLY when the probe passes, so pi is present.
# `pi update --self` is idempotent: a no-op when already current.
#
# The scope trap: `pi update --extensions` (plural) updates EVERY package in
# ~/.pi/agent/settings.json, including ones the operator installed by hand.
# This component owns only the binary, so it uses --self and nothing else.

set -euo pipefail

# shellcheck disable=SC2034  # part of the install contract.
version="${1:-latest}"

export PATH="$HOME/.local/bin:$HOME/.bun/bin:$PATH"

if ! command -v pi >/dev/null 2>&1; then
  echo "    [FAIL] pi is not on PATH; run apply first" >&2
  exit 1
fi

echo "    [..] pi: $(pi --version 2>/dev/null | head -1 || echo present)"
if pi update --self; then
  echo "    [OK] pi updated: $(pi --version 2>/dev/null | head -1 || echo present)"
else
  echo "    [FAIL] pi update --self failed" >&2
  exit 1
fi
