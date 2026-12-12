#!/usr/bin/env bash
# Update Orca headless server.
#
# Contract: $1 = version ("latest" or a pinned version). The kit passes the
# manifest's install_version here.
#
# Re-downloads the AppImage and replaces the existing binary.
set -euo pipefail

version="${1:-latest}"

fail() { echo "    [FAIL] $*" >&2; exit 1; }

# The same pin as install.sh: the update path downloads and executes the
# same asset, so it needs the same guarantee.
# sha256 of orca-linux.AppImage from the v1.4.308 release.
ORCA_APPIMAGE_SHA256="927dc38bae2c514266687a07f7ba877c34f9b9a278fb249cc0ac6fb36719dff0"

# The unit the installer creates. The old name (orca-ide.service) never
# existed, so the restart below was a silent no-op.
ORCA_SERVICE_UNIT="orca-serve.service"

if [ "$version" = "latest" ]; then
  url="https://github.com/stablyai/orca/releases/latest/download/orca-linux.AppImage"
else
  url="https://github.com/stablyai/orca/releases/download/v${version}/orca-linux.AppImage"
fi

echo "    [..] downloading Orca AppImage from $url"
tmpfile=$(mktemp "${TMPDIR:-/tmp}/stratum-orca-ide.XXXXXX.AppImage")
trap 'rm -f "$tmpfile"' EXIT

curl -fsSL "$url" -o "$tmpfile" || fail "could not download the Orca AppImage from $url"

got="$( { sha256sum "$tmpfile" 2>/dev/null || shasum -a 256 "$tmpfile" 2>/dev/null; } | cut -d' ' -f1)"
if [ "$got" != "$ORCA_APPIMAGE_SHA256" ]; then
  echo "    [FAIL] AppImage digest $got != pinned $ORCA_APPIMAGE_SHA256" >&2
  echo "    [FAIL] The upstream asset changed; review it and update the pin deliberately" >&2
  fail "Orca AppImage digest mismatch"
fi

chmod +x "$tmpfile"
mv "$tmpfile" "$HOME/.local/bin/orca-ide"
trap - EXIT

echo "    [OK] orca-ide updated"

# Restart the service if it is running. The unit is named orca-serve,
# not orca-ide: the installer creates orca-serve.service.
if systemctl --user is-active "$ORCA_SERVICE_UNIT" >/dev/null 2>&1; then
  echo "    [..] restarting Orca service"
  systemctl --user restart "$ORCA_SERVICE_UNIT"
  echo "    [OK] Orca service restarted"
else
  echo "    [..] Orca service is not running; nothing to restart"
fi
