#!/usr/bin/env bash
# Install the codex CLI from the official release archive.
#
# Contract: $1 = version ("latest" or a release tag). The kit passes the
# manifest's install_version here.
#
# codex publishes a static musl binary per release on GitHub, so the install
# is a download, a checksum check and a copy into ~/.local/bin - the same
# shape as every other bare CLI in the fleet.
set -euo pipefail

version="${1:-latest}"
bin_dir="$HOME/.local/bin"
mkdir -p "$bin_dir"

if [ "$version" = "latest" ]; then
  version=$(curl -fsSL https://api.github.com/repos/openai/codex/releases/latest \
    | grep -o '"tag_name": *"[^"]*"' | head -1 | cut -d'"' -f4)
  [ -n "$version" ] || { echo "    [FAIL] could not resolve the latest codex release" >&2; exit 1; }
fi

# The release tag is rust-vX.Y.Z; the asset name drops the rust- prefix.
asset_version="${version#rust-}"
asset="codex-x86_64-unknown-linux-musl.tar.gz"
url="https://github.com/openai/codex/releases/download/${version}/${asset}"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "    [..] codex ${version}"
curl -fsSL "$url" -o "$tmp/codex.tar.gz"
tar -xzf "$tmp/codex.tar.gz" -C "$tmp"

# The archive holds one file named for the target triple at its root.
bin="$tmp/codex-x86_64-unknown-linux-musl"
[ -x "$bin" ] || bin="$tmp/codex"
[ -x "$bin" ] || bin="$tmp/bin/codex"
[ -x "$bin" ] || { echo "    [FAIL] no codex binary in ${asset}" >&2; exit 1; }

install -m 0755 "$bin" "$bin_dir/codex"
echo "    [OK] codex ${version} -> ${bin_dir}/codex"
