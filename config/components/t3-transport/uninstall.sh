#!/usr/bin/env bash
# uninstall.sh - remove the t3-transport reverse proxy.
set -euo pipefail

PROXY_DIR="$HOME/.local/share/stratum/t3-transport"
UNIT_DIR="$HOME/.config/systemd/user"

if command -v systemctl >/dev/null 2>&1 && systemctl --user show-environment >/dev/null 2>&1; then
  systemctl --user disable --now t3-transport.service >/dev/null 2>&1 || true
  rm -f "$UNIT_DIR/t3-transport.service"
  systemctl --user daemon-reload >/dev/null 2>&1 || true
else
  pkill -f "hostproxy.py" 2>/dev/null || true
fi

rm -rf "$PROXY_DIR"

printf '[ok] t3-transport uninstalled\n'
