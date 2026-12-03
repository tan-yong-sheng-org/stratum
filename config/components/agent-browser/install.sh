#!/usr/bin/env bash
# services/agent-browser/install.sh - bare-runtime fallback.
#
# Only used when a machine sets runtime = "bare" (or the service's
# runtime is "bare"). Container runtimes never call this - they pull
# and run the [container] recipe themselves.
#
# Contract: $1 = version; STRATUM_COMPONENT_* env; $STRATUM_SECRETS_DIR staged
# secrets. Idempotent.

set -euo pipefail

version="${1:-latest}"

fail() { echo "    [FAIL] $*" >&2; exit 1; }

if command -v agent-browser >/dev/null 2>&1; then
  echo "    [OK] agent-browser already installed: $(agent-browser --version 2>/dev/null | head -1)"
  exit 0
fi

# Real install goes here - e.g. npm/brew/curl per the tool's docs.
echo "    [..] installing agent-browser@$version"
fail "no bare-metal installer defined yet - use runtime = \"podman\" or \"docker\""
