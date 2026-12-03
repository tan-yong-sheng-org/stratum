#!/usr/bin/env bash
# services/t3/uninstall.sh - stop and remove the T3 Code server.
#
# Contract: $1 = version; STRATUM_COMPONENT_* env; $STRATUM_SECRETS_DIR staged
# secrets. Idempotent.

set -euo pipefail

fail() { echo "    [FAIL] $*" >&2; exit 1; }

# Only remove what this kit installed.
if [ ! -f "$HOME/.rb-installed-t3" ]; then
  echo "    [skip] t3 was not installed by this kit; leaving it alone"
else
  export PATH="$HOME/.local/bin:$PATH"
  systemctl --user disable --now t3code >/dev/null 2>&1 || true
  rm -f "$HOME/.config/systemd/user/t3code.service"
  systemctl --user daemon-reload >/dev/null 2>&1 || true
  # The launcher (~/.local/bin/t3) is a wrapper into the runtime under
  # ~/.t3. Leaving it behind makes the next apply believe t3 is
  # installed, and every run of it exits 127.
  rm -f "$HOME/.local/bin/t3"
  rm -rf "$HOME/.t3"
  rm -f "$HOME/.rb-installed-t3"
  echo "    [OK] t3 removed"
fi

# Lingering is only turned off if this deploy turned it on.
if [ -f "$HOME/.rb-enabled-linger" ]; then
  sudo loginctl disable-linger "$USER" >/dev/null 2>&1 || true
  rm -f "$HOME/.rb-enabled-linger"
  echo "    [OK] lingering disabled"
fi
