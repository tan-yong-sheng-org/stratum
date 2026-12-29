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

# The browser platform. agent-device drives a browser through a managed
# agent-browser backend that it installs itself, so the one CLI that
# reaches a device also drives a browser. Upstream asks for three steps
# in order: add the plugin, set the backend up, check it. The plugin
# takes the running CLI's version, so it is pinned to the same version
# as the CLI above.
#
# Web automation needs node 24 or newer; the device platform needs
# 22.12. On an older node the browser platform is skipped and the
# device platform still works.
if ! node -e 'const [maj] = process.versions.node.split(".").map(Number); process.exit(maj >= 24 ? 0 : 1)'; then
  echo "    [WARN] node $node_version is older than 24; the browser platform needs node 24 or newer and is skipped" >&2
else
  cli_version="$(agent-device --version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1 || true)"
  [ -n "$cli_version" ] || fail "agent-device does not report a version, so the web plugin cannot be pinned"
  plugin_version="$(agent-device plugins list 2>/dev/null | grep -oE '@agent-device/web@[0-9]+\.[0-9]+\.[0-9]+' | head -1 || true)"
  if [ -n "$cli_version" ] && [ "$plugin_version" = "@agent-device/web@${cli_version}" ]; then
    echo "    [OK] the agent-device web plugin is installed: $cli_version"
  else
    echo "    [..] installing the agent-device web plugin"
    # The plugin comes from the same download host as the backend, and an
    # origin whose egress does not carry it must still get the device
    # platform: a failure here is a warning and not a failed install
    # (ADR-024).
    if agent-device plugins add "@agent-device/web@${cli_version}" >/dev/null 2>&1; then
      echo "    [OK] the agent-device web plugin is installed: $cli_version"
    else
      echo "    [WARN] the agent-device web plugin could not be installed; the browser platform is skipped and the device platform still works" >&2
    fi
  fi

  # A daemon that was running before the plugin landed keeps the old
  # plugin set and refuses every web command with
  # "daemon-plugin-set-stale", so stop it. The next command starts a
  # fresh daemon that registers the plugin.
  if agent-device daemon status >/dev/null 2>&1; then
    agent-device daemon stop >/dev/null 2>&1 || true
  fi

  # The setup fetches the backend and a browser. That download host is
  # not reachable from every origin, and the device bridge is what this
  # component promises first, so a failure here is a warning and not a
  # failed install (ADR-024).
  if agent-device web setup >/dev/null 2>&1; then
    echo "    [OK] the browser backend is set up"
  else
    echo "    [WARN] the browser backend could not be set up; agent-device --platform web will not work until it is" >&2
  fi
  if agent-device web doctor >/dev/null 2>&1; then
    echo "    [OK] the browser backend check passed"
  else
    echo "    [WARN] the browser backend check did not pass; run 'agent-device web doctor' to see why" >&2
  fi
fi
