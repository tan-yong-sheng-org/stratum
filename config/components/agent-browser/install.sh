#!/usr/bin/env bash
# services/agent-browser/install.sh - bare-metal install.
#
# npm global package + `agent-browser install` fetches the Chrome
# binaries into ~/.agent-browser. Container runtimes never call this -
# they pull and run the [container] recipe themselves.
#
# Contract: $1 = version; STRATUM_COMPONENT_* env; $STRATUM_SECRETS_DIR staged
# secrets. Idempotent.

set -euo pipefail

version="${1:-latest}"

fail() { echo "    [FAIL] $*" >&2; exit 1; }

command -v npm >/dev/null 2>&1 || fail "npm is not on PATH (a node runtime must be installed first)"
command -v agent-browser >/dev/null 2>&1 && have="$(agent-browser --version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1 || true)" || have=""
if [ -n "$have" ] && [ "$have" = "$version" ]; then
  echo "    [OK] agent-browser already installed: $have"
  exit 0
fi

# Real install: global npm package, then the browser binaries.
echo "    [..] installing agent-browser@$version"
npm install -g "agent-browser@${version}"
agent-browser install
agent-browser --version
