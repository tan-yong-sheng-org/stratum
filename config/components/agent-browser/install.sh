#!/usr/bin/env bash
# services/agent-browser/install.sh - bare-metal install.
#
# npm global package + `agent-browser install` fetches the Chrome
# binaries into ~/.agent-browser.
#
# The browser is a stdio MCP server, so an agent can only reach it if the
# agent is told to start it: the registration below runs whenever this
# script runs (when the config or install code changed), even when the
# package is already installed, because a newly installed agent needs the
# entry too.
#
# Contract: $1 = version; STRATUM_COMPONENT_* env; $STRATUM_SECRETS_DIR staged
# secrets. Idempotent.

set -euo pipefail

version="${1:-latest}"

fail() { echo "    [FAIL] $*" >&2; exit 1; }

# is_version: true when the argument is a dot-separated run of digits.
is_version() {
  local part
  local -a parts
  IFS='.' read -r -a parts <<<"$1" || true
  [ "${#parts[@]}" -ge 1 ] || return 1
  for part in "${parts[@]}"; do
    case "$part" in
      "" | *[!0-9]*) return 1 ;;
    esac
  done
  return 0
}

# version_lt: true when version $1 is lower than version $2, comparing up to
# three parts as decimals. The 10# prefix keeps a part like 08 decimal.
version_lt() {
  local -a a b
  local i x y
  IFS='.' read -r -a a <<<"$1" || true
  IFS='.' read -r -a b <<<"$2" || true
  for i in 0 1 2; do
    x=$((10#${a[$i]:-0}))
    y=$((10#${b[$i]:-0}))
    if [ "$x" -lt "$y" ]; then return 0; fi
    if [ "$x" -gt "$y" ]; then return 1; fi
  done
  return 1
}

# browser_on_path: print the path of a browser agent-browser can already
# drive, or nothing. agent-browser detects a Chrome, Chromium, Brave,
# Playwright or Puppeteer install that is on the machine, so the download
# below is only needed when the machine has none.
browser_on_path() {
  local candidate path
  for candidate in chromium chromium-browser google-chrome google-chrome-stable google-chrome-unstable brave-browser; do
    if path="$(command -v "$candidate" 2>/dev/null)"; then
      printf '%s\n' "$path"
      return 0
    fi
  done
  return 1
}

command -v npm >/dev/null 2>&1 || fail "npm is not on PATH (a node runtime must be installed first)"

# Upstream declares a node engine range for the package. npm only prints
# EBADENGINE noise when the running node is too old, which says nothing
# about whether the browser works, so check the range here and warn. The
# round trip was measured working on node 22.23.3, so warn, do not fail.
node_range=""
node_have=""
if command -v node >/dev/null 2>&1; then
  node_have="$(node -v 2>/dev/null || true)"
  node_have="${node_have#v}"
  if command -v timeout >/dev/null 2>&1; then
    node_range="$(timeout 15 npm view "agent-browser@${version}" engines.node 2>/dev/null || true)"
  else
    node_range="$(npm view "agent-browser@${version}" engines.node 2>/dev/null || true)"
  fi
fi
node_floor="${node_range%% *}"
node_floor="${node_floor#>=}"
node_floor="${node_floor#^}"
if [ -n "$node_floor" ] && is_version "$node_have" && is_version "$node_floor" && version_lt "$node_have" "$node_floor"; then
  echo "    [WARN] agent-browser: node $node_have is below the package's node requirement ($node_range); npm installs it anyway" >&2
fi

command -v agent-browser >/dev/null 2>&1 && have="$(agent-browser --version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1 || true)" || have=""
if [ -n "$have" ] && [ "$have" = "$version" ]; then
  echo "    [OK] agent-browser already installed: $have"
else
  # Real install: global npm package, then the browser binaries.
  echo "    [..] installing agent-browser@$version"
  npm install -g "agent-browser@${version}"
  # The browser binaries come from a host an origin's egress often does not
  # allow, while the machine may already carry a browser agent-browser can
  # drive. So download only when there is none, and a refused download must
  # not fail the install when there is one.
  if browser_path="$(browser_on_path)"; then
    echo "    [OK] agent-browser will drive the browser already on this machine: $browser_path"
  else
    agent-browser install
  fi
  agent-browser --version
fi

# Tell the agents on this machine about the browser's MCP server. The
# registration is per agent CLI, so it uses the agent's own CLI and is a
# no-op when the entry is already there.
if ! command -v python3 >/dev/null 2>&1; then
  echo "    [WARN] agent-browser: python3 is missing; skipping MCP registration" >&2
  exit 0
fi
# The directory is worked out with bash alone, not `dirname`: the kit
# runs a component script with a deliberately small PATH, and a
# `dirname` that is not on it would fail the install for a reason that
# has nothing to do with the browser.
AB_DIR="${BASH_SOURCE[0]%/*}"
case "$AB_DIR" in
  "$0"|"") AB_DIR="." ;;
esac
cd "$AB_DIR" || exit 1
exec python3 mcp_register.py install
