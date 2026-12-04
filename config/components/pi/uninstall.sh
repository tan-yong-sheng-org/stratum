#!/usr/bin/env bash
# components/pi/uninstall.sh - remove the pi coding agent CLI.
#
# Contract: $1 = version; STRATUM_COMPONENT_* env; $STRATUM_SECRETS_DIR staged
# secrets. Idempotent.
#
# Two install layouts are handled:
#
#   managed  the upstream installer (https://pi.dev/install.sh), marker
#            value "managed" in ~/.rb-installed-pi. Layout:
#              ~/.pi/agent/install/          releases + marker + versions
#              ~/.pi/agent/bin/pi            launcher script
#              <PATH dir>/pi                  symlink to the launcher
#            Removal mirrors the upstream installer's own uninstall:
#            drop the PATH symlink, the launcher, and the install tree.
#
#   bun|pnpm|npm  legacy kit installs via a package manager, recorded in
#            ~/.rb-installed-pi. Removed with the same manager.
#
# Without STRATUM_PURGE the CLI goes and ~/.pi stays: the config, sessions
# and extensions are the user's, and a pi the kit installed may still have
# been configured by hand since. ~/.pi/agent/install is part of the
# program, not the config, so it goes either way.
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
  managed)
    # The managed installer's marker names the PATH entrypoint (the
    # symlink it created). Parse it with sed - the file is flat JSON
    # written by the installer itself.
    marker="$HOME/.pi/agent/install/managed-install.json"
    entrypoint=""
    if [ -f "$marker" ]; then
      entrypoint="$(sed -n 's/.*"path": *"\([^"]*\)".*/\1/p' "$marker" | head -1)"
    fi

    # Remove the PATH symlink(s). Only the entrypoint named by the
    # installer's own marker and the default ~/.local/bin/pi are
    # touched: `command -v pi` could resolve to a DIFFERENT install
    # (e.g. a legacy bun pi), and only symlinks are removed so a real
    # file at that path is never ours to delete.
    for link in "$entrypoint" "$HOME/.local/bin/pi"; do
      [ -n "$link" ] || continue
      [ -L "$link" ] && rm -f "$link"
    done

    # The launcher script inside the agent dir is ours to remove.
    rm -f "$HOME/.pi/agent/bin/pi"

    # The whole managed tree: releases, staging, marker, current-version.
    rm -rf "$HOME/.pi/agent/install"

    hash -r 2>/dev/null || true
    if command -v pi >/dev/null 2>&1; then
      echo "    [WARN] pi is still on PATH at $(command -v pi); leaving it" >&2
    fi
    ;;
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
