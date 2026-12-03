#!/usr/bin/env bash
# services/pi/uninstall.sh - remove the pi coding agent CLI.
#
# Contract: $1 = version; STRATUM_COMPONENT_* env; $STRATUM_SECRETS_DIR staged
# secrets. Idempotent.
#
# Without STRATUM_PURGE the CLI goes and ~/.pi stays: the config, sessions
# and extensions are the user's, and a pi the kit installed may still have
# been configured by hand since.
#
# With STRATUM_PURGE=true ~/.pi goes too - but only when the kit installed
# pi itself (the marker ~/.rb-installed-pi is the proof). A pi that was
# already on the box has no marker and is left entirely alone.

set -euo pipefail

purge="${STRATUM_PURGE:-false}"

fail() { echo "    [FAIL] $*" >&2; exit 1; }

# Only remove what this kit installed. A pi that was already on the box
# has no marker and stays.
if [ ! -f "$HOME/.rb-installed-pi" ]; then
  echo "    [skip] pi was not installed by this kit; leaving it alone"
  exit 0
fi

pkg_mgr="$(cat "$HOME/.rb-installed-pi")"
export PATH="$HOME/.local/bin:$HOME/.bun/bin:$PATH"

case "$pkg_mgr" in
  bun)
    export PATH="$HOME/.bun/bin:$PATH"
    bun remove -g @earendil-works/pi-coding-agent || true
    ;;
  pnpm) pnpm remove -g @earendil-works/pi-coding-agent || true ;;
  npm) npm uninstall -g @earendil-works/pi-coding-agent || true ;;
esac

rm -f "$HOME/.rb-installed-pi"
echo "    [OK] pi removed"

# --- purge ---------------------------------------------------------------
# The whole ~/.pi tree: agent config, sessions, extensions, auth. Only
# reached when the kit installed pi, so nothing the user set up by hand
# on a pre-existing pi is touched.
if [ "$purge" = "true" ]; then
  rm -rf "$HOME/.pi"
  echo "    [OK] ~/.pi purged"
fi
