#!/usr/bin/env bash
# Install Orca headless server from the official AppImage release.
#
# Contract: $1 = version ("latest" or a pinned version). The kit passes the
# manifest's install_version here.
#
# The AppImage is downloaded from GitHub releases and placed in
# ~/.local/bin/orca-ide. The systemd user service is installed when
# STRATUM_COMPONENT_SERVICE is "true".
set -euo pipefail

version="${1:-latest}"
port="${STRATUM_COMPONENT_PORT:-6768}"
service="${STRATUM_COMPONENT_SERVICE:-true}"
pairing_address="${STRATUM_COMPONENT_PAIRING_ADDRESS:-}"

# Resolve the download URL.
if [ "$version" = "latest" ]; then
  url="https://github.com/stablyai/orca/releases/latest/download/orca-linux.AppImage"
else
  url="https://github.com/stablyai/orca/releases/download/v${version}/orca-linux.AppImage"
fi

echo "    [..] downloading Orca AppImage from $url"
mkdir -p "$HOME/.local/bin"
tmpfile=$(mktemp /tmp/orca-ide-XXXXXX.AppImage)
trap 'rm -f "$tmpfile"' EXIT

curl -fsSL "$url" -o "$tmpfile"
chmod +x "$tmpfile"
mv "$tmpfile" "$HOME/.local/bin/orca-ide"
trap - EXIT

echo "    [OK] orca-ide installed to ~/.local/bin/orca-ide"

# Check linger: the systemd user service stops at logout without it.
if loginctl show-user "$USER" 2>/dev/null | grep -q "Linger=no"; then
  echo "    [WARN] loginctl enable-linger is not set; the Orca service will stop at logout" >&2
  echo "    [WARN] run: sudo loginctl enable-linger $USER" >&2
fi

# Install the systemd user service when requested.
if [ "$service" = "true" ]; then
  echo "    [..] installing Orca systemd user service on port $port"
  args=("serve" "service" "install" "--port" "$port")
  if [ -n "$pairing_address" ]; then
    args+=("--pairing-address" "$pairing_address")
  fi
  "$HOME/.local/bin/orca-ide" "${args[@]}"
  echo "    [OK] Orca service installed"
else
  echo "    [SKIP] service install disabled (STRATUM_COMPONENT_SERVICE != true)"
fi

# Verify the binary works.
if "$HOME/.local/bin/orca-ide" --version >/dev/null 2>&1; then
  echo "    [OK] orca-ide --version works"
else
  echo "    [WARN] orca-ide --version failed; the binary may need a display or additional setup" >&2
fi
