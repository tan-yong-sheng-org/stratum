#!/usr/bin/env bash
# uninstall.sh - remove the agent-device CLI and its state.
#
# The state directory is $HOME/.agent-device: the CLI's own settings
# (config.json), its device claims, its caches and its logs. The cloud
# API key is read from the environment, not from there, so no credential
# is lost with it.
#
# Contract: STRATUM_COMPONENT_* env. Idempotent.

set -euo pipefail

if ! command -v npm >/dev/null 2>&1; then
  echo "    [skip] npm is not on PATH; agent-device left as is"
  exit 0
fi

removed="no"
if npm ls -g agent-device >/dev/null 2>&1; then
  echo "    [..] removing the global agent-device package"
  npm uninstall -g agent-device
  removed="yes"
fi

# The state directory is the CLI's own, so it goes with it.
rm -rf "$HOME/.agent-device"

if [ "$removed" = "yes" ]; then
  echo "    [OK] agent-device removed"
else
  echo "    [skip] agent-device not installed"
fi
