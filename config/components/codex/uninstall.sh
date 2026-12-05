#!/usr/bin/env bash
# Remove the codex CLI and its state.
#
# The binary lives in ~/.local/bin, which the kit does not own, so this
# removes only the file it installed. ~/.codex is the agent's own state and
# is left alone unless STRATUM_PURGE is set - an uninstall should not take
# the operator's configuration with it.
set -euo pipefail

bin="$HOME/.local/bin/codex"
if [ -x "$bin" ]; then
  rm -f "$bin"
  echo "    [OK] removed ${bin}"
else
  echo "    [OK] codex is not installed"
fi

if [ "${STRATUM_PURGE:-}" = "true" ]; then
  rm -rf "$HOME/.codex"
  echo "    [OK] removed ~/.codex"
fi
