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
# The `|| true` keeps a failing curl or an empty grep from ending the
# script inside the assignment; the explicit fail below reports it.
if [ "$version" = "latest" ]; then
  tag="$(curl -fsSL https://api.github.com/repos/stablyai/orca/releases/latest \
    | grep -o '"tag_name": *"[^"]*"' | head -1 | cut -d'"' -f4 || true)"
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

installed="$HOME/.local/bin/orca-ide"

# A marker written after the binary is replaced and removed only once
# the service has been restarted (or is confirmed not running). A failed
# restart leaves it behind, so the next update retries the restart even
# though the installed binary already matches the pin.
#
# The marker lives under XDG_STATE_HOME, the same base the other
# components' state files use, and in this component's own subdirectory
# so it cannot collide with another component's state.
state_dir="${XDG_STATE_HOME:-$HOME/.local/state}/stratum/orca-serve"
pending="$state_dir/restart-pending"

# If the installed binary already hashes to the pinned digest and no
# restart is pending, the update has nothing to do. Re-downloading and
# restarting anyway would drop the live terminals and agent sessions
# the service keeps alive.
need_download=1
if [ -f "$installed" ]; then
  have="$( { sha256sum "$installed" 2>/dev/null || shasum -a 256 "$installed" 2>/dev/null; } | cut -d' ' -f1 || true)"
  if [ "$have" = "$expected_sha256" ]; then
    if [ ! -f "$pending" ]; then
      echo "    [OK] orca-ide already matches the pinned $version build; nothing to update"
      exit 0
    fi
    echo "    [..] orca-ide already matches the pinned $version build; retrying the pending restart"
    need_download=0
  fi
fi

if [ "$need_download" = 1 ]; then
echo "    [..] downloading Orca AppImage from $url"
mkdir -p "$HOME/.local/bin"
# The temp file is created in the destination directory so the final
# mv is a rename on the same filesystem, never a copy that could be
# interrupted halfway over the installed binary.
tmpfile=$(mktemp "$HOME/.local/bin/.stratum-orca-ide.XXXXXX")
trap 'rm -f "$tmpfile"' EXIT

curl -fsSL "$url" -o "$tmpfile" || fail "could not download the Orca AppImage from $url"

got="$( { sha256sum "$tmpfile" 2>/dev/null || shasum -a 256 "$tmpfile" 2>/dev/null; } | cut -d' ' -f1 || true)"
if [ "$got" != "$expected_sha256" ]; then
  echo "    [FAIL] $asset digest $got != pinned $expected_sha256" >&2
  echo "    [FAIL] The upstream asset changed; review it and update the pin deliberately" >&2
  fail "Orca AppImage digest mismatch"
fi

chmod +x "$tmpfile"
mv -f "$tmpfile" "$installed"
trap - EXIT

mkdir -p "$state_dir"
: > "$pending"

echo "    [OK] orca-ide updated"
fi

# Restart the service if it is running. The unit is named orca-serve,
# not orca-ide: the installer creates orca-serve.service.
#
# A failed systemctl call (no user bus, for example) is NOT "not
# running": it means the running service cannot be checked, so the
# update says so instead of succeeding while the old binary is still
# in use.
state="$(systemctl --user is-active "$ORCA_SERVICE_UNIT" 2>/dev/null || true)"
case "$state" in
  active|activating|reloading)
    echo "    [..] restarting Orca service"
    if ! systemctl --user restart "$ORCA_SERVICE_UNIT"; then
      fail "could not restart $ORCA_SERVICE_UNIT; the running service still uses the old binary, and the pending restart is retried on the next update"
    fi
    rm -f "$pending"
    echo "    [OK] Orca service restarted"
    ;;
  inactive|deactivating|unknown)
    rm -f "$pending"
    echo "    [..] Orca service is not running; nothing to restart"
    ;;
  *)
    fail "could not determine the state of $ORCA_SERVICE_UNIT (systemctl is-active answered: ${state:-nothing}); the running service may still use the old binary, and the pending restart is retried on the next update"
    ;;
esac
