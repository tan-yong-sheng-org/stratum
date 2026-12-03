#!/usr/bin/env bash
# services/t3/update.sh - upgrade the t3 CLI and its background service.
#
# Contract: $1 = version from service.toml ("latest" ok); STRATUM_COMPONENT_*
# env. The kit runs this ONLY when the probe passes, so t3 is present.
# `t3 update` is idempotent: a no-op when already current.

set -euo pipefail

# shellcheck disable=SC2034  # part of the install contract.
version="${1:-latest}"

export PATH="$HOME/.local/bin:$HOME/.bun/bin:$PATH"

if ! command -v t3 >/dev/null 2>&1; then
  echo "    [FAIL] t3 is not on PATH; run apply first" >&2
  exit 1
fi

echo "    [..] t3: $(t3 --version 2>/dev/null | head -1 || echo present)"
if t3 update; then
  echo "    [OK] t3 updated: $(t3 --version 2>/dev/null | head -1 || echo present)"
else
  echo "    [FAIL] t3 update failed" >&2
  exit 1
fi
