#!/usr/bin/env bash
# Uninstall Orca headless server.
#
# Removes the systemd user service (if installed) and the orca-ide binary.
set -euo pipefail

if command -v orca-ide >/dev/null 2>&1; then
  echo "    [..] stopping Orca service"
  orca-ide serve service stop 2>/dev/null || true
  orca-ide serve service uninstall 2>/dev/null || true
fi

if [ -f "$HOME/.local/bin/orca-ide" ]; then
  rm -f "$HOME/.local/bin/orca-ide"
  echo "    [OK] removed ~/.local/bin/orca-ide"
else
  echo "    [SKIP] orca-ide not found in ~/.local/bin"
fi
