#!/usr/bin/env bash
# services/magpie/update.sh - upgrade the magpie CLI to the latest release.
#
# Contract: $1 = version from service.toml ("latest" ok, ignored here -
# `magpie update` checks for updates itself); STRATUM_COMPONENT_* env;
# $STRATUM_SECRETS_DIR staged secrets. The kit runs this ONLY when the
# component's probe already passes, so magpie is present. Idempotent:
# `magpie update` is a no-op when already current.

set -euo pipefail

# shellcheck disable=SC2034  # part of the install contract: the kit
# passes the upstream version as $1. update.sh ignores it because
# `magpie update` resolves "latest" itself.
version="${1:-latest}"

export PATH="$HOME/.local/bin:$HOME/.magpie/bin:$PATH"

if ! command -v magpie >/dev/null 2>&1; then
  echo "    [FAIL] magpie is not on PATH; run apply first" >&2
  exit 1
fi

echo "    [..] magpie: $(magpie --version 2>/dev/null | head -1 || echo present)"
if magpie update; then
  echo "    [OK] magpie updated: $(magpie --version 2>/dev/null | head -1 || echo present)"
else
  echo "    [FAIL] magpie update failed" >&2
  exit 1
fi
