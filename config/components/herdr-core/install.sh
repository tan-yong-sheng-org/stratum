#!/usr/bin/env bash
# Install herdr-core (hc) from the official installer.
#
# Contract: $1 = version ("latest" or a pinned version). The kit passes the
# manifest's install_version here.
#
# The installer is https://releases.herdr.dev/core/install.sh - it downloads
# the release archive, verifies the checksum, and places hc in ~/.local/bin.
set -euo pipefail

version="${1:-latest}"

if [ "$version" = "latest" ]; then
  # The installer tracks latest when HC_VERSION is unset.
  curl -fsSL https://releases.herdr.dev/core/install.sh | sh
else
  HC_VERSION="$version" curl -fsSL https://releases.herdr.dev/core/install.sh | sh
fi

export PATH="$HOME/.local/bin:$PATH"
if command -v hc >/dev/null 2>&1; then
  echo "    [OK] hc installed: $(hc --version 2>/dev/null | head -1)"
else
  echo "    [FAIL] hc is not on PATH after install" >&2
  exit 1
fi
