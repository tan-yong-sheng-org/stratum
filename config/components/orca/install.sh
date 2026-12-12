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

fail() { echo "    [FAIL] $*" >&2; exit 1; }

# --- digest pin ------------------------------------------------------------
# sha256 of orca-linux.AppImage from the v1.4.308 release, taken from the
# GitHub release API's asset digest and confirmed by hashing the
# downloaded asset:
#   sha256:927dc38bae2c514266687a07f7ba877c34f9b9a278fb249cc0ac6fb36719dff0
#
# The AppImage is executable from disk and runs as the operator on every
# apply, so an unpinned download means anything that can influence the
# release asset or the redirect chain runs as the operator's user. When
# the pin fails, fetch the new asset, review it, and update the pin
# deliberately. Same fail-closed pattern as magpie/install.sh and
# tailscale/install.sh.
ORCA_APPIMAGE_SHA256="927dc38bae2c514266687a07f7ba877c34f9b9a278fb249cc0ac6fb36719dff0"

# The name of the systemd user unit the installer creates. Verified
# against the real installer: it installs orca-serve.service.
ORCA_SERVICE_UNIT="orca-serve.service"

# Resolve the download URL.
if [ "$version" = "latest" ]; then
  url="https://github.com/stablyai/orca/releases/latest/download/orca-linux.AppImage"
else
  url="https://github.com/stablyai/orca/releases/download/v${version}/orca-linux.AppImage"
fi

echo "    [..] downloading Orca AppImage from $url"
mkdir -p "$HOME/.local/bin"
# A predictable temp path lets another user on the host swap the file
# between the download and the move. mktemp makes the name unique.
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
  echo "    [OK] Orca service installed ($ORCA_SERVICE_UNIT)"
else
  echo "    [SKIP] service install disabled (STRATUM_COMPONENT_SERVICE != true)"
fi

# Verify the binary works.
if "$HOME/.local/bin/orca-ide" --version >/dev/null 2>&1; then
  echo "    [OK] orca-ide --version works"
else
  echo "    [WARN] orca-ide --version failed; the binary may need a display or additional setup" >&2
fi
