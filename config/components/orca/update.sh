#!/usr/bin/env bash
# Update Orca headless server.
#
# Contract: $1 = version ("latest" or a pinned version). The kit passes the
# manifest's install_version here.
#
# Re-downloads the AppImage and replaces the existing binary.
set -euo pipefail

version="${1:-latest}"

if [ "$version" = "latest" ]; then
  url="https://github.com/stablyai/orca/releases/latest/download/orca-linux.AppImage"
else
  url="https://github.com/stablyai/orca/releases/download/v${version}/orca-linux.AppImage"
fi

echo "    [..] downloading Orca AppImage from $url"
tmpfile=$(mktemp /tmp/orca-ide-XXXXXX.AppImage)
trap 'rm -f "$tmpfile"' EXIT

curl -fsSL "$url" -o "$tmpfile"
chmod +x "$tmpfile"
mv "$tmpfile" "$HOME/.local/bin/orca-ide"
trap - EXIT

echo "    [OK] orca-ide updated"

# Restart the service if it is running.
if systemctl --user is-active orca-ide.service >/dev/null 2>&1; then
  echo "    [..] restarting Orca service"
  systemctl --user restart orca-ide.service
  echo "    [OK] Orca service restarted"
fi
