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

# The same pins as install.sh: the update path downloads and executes
# the same asset, so it needs the same guarantee. The pin is keyed by the
# VERSION, for the reason given in install.sh: "latest" is resolved to a
# concrete version first, and a version with no reviewed digest is
# refused rather than installed unpinned.
ORCA_APPIMAGE_SHA256_V1_4_308_X86_64="927dc38bae2c514266687a07f7ba877c34f9b9a278fb249cc0ac6fb36719dff0"
ORCA_APPIMAGE_SHA256_V1_4_308_ARM64="8c73bd461b4598662e836081199bed465a8d17a95ec357497fcb7c3f5d24136f"

# The unit the installer creates. The old name (orca-ide.service) never
# existed, so the restart below was a silent no-op.
ORCA_SERVICE_UNIT="orca-serve.service"

# The asset for THIS host's architecture, the same choice install.sh
# makes.
case "$(uname -m)" in
  x86_64|amd64)
    asset="orca-linux.AppImage"
    arch_key="X86_64"
    ;;
  aarch64|arm64)
    asset="orca-linux-arm64.AppImage"
    arch_key="ARM64"
    ;;
  *)
    fail "the Orca component does not support this host's architecture ($(uname -m)); upstream publishes assets for x86_64 and arm64"
    ;;
esac

# Resolve "latest" to a concrete version, so the pin can be keyed to it.
if [ "$version" = "latest" ]; then
  tag="$(curl -fsSL https://api.github.com/repos/stablyai/orca/releases/latest \
    | grep -o '"tag_name": *"[^"]*"' | head -1 | cut -d'"' -f4)"
  [ -n "$tag" ] || fail "could not resolve the latest Orca release"
  version="${tag#v}"
fi

expected_sha256=""
case "$version" in
  1.4.308)
    if [ "$arch_key" = "ARM64" ]; then
      expected_sha256="$ORCA_APPIMAGE_SHA256_V1_4_308_ARM64"
    else
      expected_sha256="$ORCA_APPIMAGE_SHA256_V1_4_308_X86_64"
    fi
    ;;
  *)
    fail "no reviewed AppImage digest is pinned for Orca version $version; review the new release and add its digest to the pin deliberately"
    ;;
esac

url="https://github.com/stablyai/orca/releases/download/v${version}/${asset}"

echo "    [..] downloading Orca AppImage from $url"
tmpfile=$(mktemp "${TMPDIR:-/tmp}/stratum-orca-ide.XXXXXX.AppImage")
trap 'rm -f "$tmpfile"' EXIT

curl -fsSL "$url" -o "$tmpfile" || fail "could not download the Orca AppImage from $url"

got="$( { sha256sum "$tmpfile" 2>/dev/null || shasum -a 256 "$tmpfile" 2>/dev/null; } | cut -d' ' -f1)"
if [ "$got" != "$expected_sha256" ]; then
  echo "    [FAIL] $asset digest $got != pinned $expected_sha256" >&2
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
