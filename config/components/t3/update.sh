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
  exit 0
fi

# A stale or revoked GitHub token makes t3's release lookup fail with 401,
# even though the releases are public and need no token at all - an invalid
# token is worse than none. Retry once without it so the update still works.
if [ -n "${GH_TOKEN:-}${GITHUB_TOKEN:-}" ]; then
  echo "    [..] retrying without GH_TOKEN (the stored token was rejected)"
  if env -u GH_TOKEN -u GITHUB_TOKEN t3 update; then
    echo "    [OK] t3 updated: $(t3 --version 2>/dev/null | head -1 || echo present)"
    exit 0
  fi
fi

echo "    [FAIL] t3 update failed" >&2
exit 1
