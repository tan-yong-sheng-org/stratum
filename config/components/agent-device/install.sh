#!/usr/bin/env bash
# install.sh - bare-metal install of the agent-device CLI.
#
# The upstream artifact is an npm package (agent-device) that ships a CLI
# and an MCP server. npm comes with node, so checking node also checks
# npm.
#
# Contract: $1 = version; STRATUM_COMPONENT_* env; $STRATUM_SECRETS_DIR
# staged secrets. Idempotent.

set -euo pipefail

version="${1:-latest}"

fail() { echo "    [FAIL] $*" >&2; exit 1; }

command -v node >/dev/null 2>&1 || fail "node is not on PATH (agent-device needs node 22.12 or newer)"
command -v npm >/dev/null 2>&1 || fail "npm is not on PATH (a node runtime must be installed first)"

# agent-device declares "engines": { "node": ">=22.12" }. npm refuses the
# install on an older node, but its error names npm rather than the CLI,
# so say what is actually wrong here.
node_version="$(node -v)"
if ! node -e 'const [maj, min] = process.versions.node.split(".").map(Number); process.exit(maj > 22 || (maj === 22 && min >= 12) ? 0 : 1)'; then
  fail "node $node_version is too old; agent-device needs 22.12 or newer"
fi

have=""
if command -v agent-device >/dev/null 2>&1; then
  have="$(agent-device --version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1 || true)"
fi

if [ -n "$have" ] && [ "$have" = "$version" ]; then
  echo "    [OK] agent-device already installed: $have"
else
  echo "    [..] installing agent-device@$version"
  npm install -g "agent-device@${version}"
  # npm can report success while the binary lands where the shell does not
  # look, so ask the CLI itself rather than trust the exit. And a
  # different agent-device already on PATH can answer that command while
  # the pinned version never arrived, so compare the version the CLI
  # reports with the version that was asked for.
  installed="$(agent-device --version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1 || true)"
  if [ -z "$installed" ]; then
    fail "agent-device was installed but the command is not on PATH"
  fi
  if [ "$version" != "latest" ] && [ "$installed" != "$version" ]; then
    fail "agent-device on PATH reports $installed, wanted $version"
  fi
  echo "    [OK] agent-device $installed on PATH"
fi

# The device tools belong to the platform, not to the agent: adb on
# Android, xcrun on Apple. Without one of them the CLI is installed but
# cannot reach a device, so say so without failing the install.
if command -v adb >/dev/null 2>&1 || command -v xcrun >/dev/null 2>&1; then
  echo "    [OK] a device tool (adb or xcrun) is on PATH"
else
  echo "    [WARN] neither adb nor xcrun is on PATH; agent-device cannot reach a device yet" >&2
fi
