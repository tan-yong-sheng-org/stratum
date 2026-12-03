#!/usr/bin/env bash
# services/magpie/uninstall.sh - remove what install.sh added.
#
# Same contract as install.sh ($1 = version, STRATUM_COMPONENT_* env,
# $STRATUM_SECRETS_DIR). Idempotent: absent pieces are skipped, nothing is
# fatal.
#
# Without STRATUM_PURGE the magpie CLI and its config stay: the daemon and
# the hub provider are what this component owns, and a magpie the user
# installed for other reasons must survive the teardown.
#
# With STRATUM_PURGE=true the CLI, its config and its data go too - but
# only when the kit installed magpie itself. The marker
# ~/.rb-installed-magpie is written by install.sh on a fresh install and
# is the only proof of ownership; a magpie that was already on the box
# has no marker and is left exactly as it was.

set -euo pipefail

purge="${STRATUM_PURGE:-false}"

if command -v magpie >/dev/null 2>&1; then
  magpie daemon uninstall 2>/dev/null || true
  magpie provider rm hub    2>/dev/null || true
  echo "    [OK] magpie daemon + hub provider removed"
else
  echo "    [skip] magpie CLI not installed"
fi

# Lingering is only turned off if this deploy turned it on.
if [ -f "$HOME/.rb-enabled-linger-magpie" ]; then
  sudo loginctl disable-linger "$USER" >/dev/null 2>&1 || true
  rm -f "$HOME/.rb-enabled-linger-magpie"
  echo "    [OK] lingering disabled"
fi

# --- purge ---------------------------------------------------------------
# The kit owns the magpie CLI and its state only when it installed them.
if [ "$purge" = "true" ] && [ -f "$HOME/.rb-installed-magpie" ]; then
  # Stop anything still running before removing the binary and its state.
  magpie daemon uninstall 2>/dev/null || true
  pkill -f 'magpie (serve|web|daemon)' 2>/dev/null || true

  rm -f "$HOME/.local/bin/magpie" "$HOME/.magpie/bin/magpie"
  rm -rf "$HOME/.config/magpie" "$HOME/.local/share/magpie"
  rm -f "$HOME/.rb-installed-magpie"
  echo "    [OK] magpie CLI + config purged"
elif [ "$purge" = "true" ]; then
  echo "    [skip] magpie was not installed by this kit; config left alone"
fi
