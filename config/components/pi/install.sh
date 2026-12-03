#!/usr/bin/env bash
# services/pi/install.sh - install the pi coding agent CLI.
#
# Contract: $1 = version (the npm package spec); STRATUM_COMPONENT_* env;
# $STRATUM_SECRETS_DIR staged secrets. Idempotent.

set -euo pipefail

version="${1:-latest}"
fail() { echo "    [FAIL] $*" >&2; exit 1; }

export PATH="$HOME/.local/bin:$HOME/.bun/bin:$PATH"

if command -v pi >/dev/null 2>&1; then
  echo "    [OK] pi already installed: $(pi --version 2>/dev/null | head -1 || echo present)"
  exit 0
fi

# Which package manager? "auto" picks the first that exists, honouring
# the user's own npmCommand setting when it names a wrapper.
pkg_mgr="${STRATUM_COMPONENT_PACKAGE_MANAGER:-auto}"
pkg="${STRATUM_COMPONENT_PACKAGE:-${version}}"

if [ "$pkg_mgr" = "auto" ]; then
  if command -v bun >/dev/null 2>&1 || [ -x "$HOME/.bun/bin/bun" ]; then
    pkg_mgr="bun"
  elif command -v pnpm >/dev/null 2>&1; then
    pkg_mgr="pnpm"
  elif command -v npm >/dev/null 2>&1; then
    pkg_mgr="npm"
  else
    fail "no supported package manager found (bun, pnpm, npm)"
  fi
fi

case "$pkg_mgr" in
  bun)
    export PATH="$HOME/.bun/bin:$PATH"
    bun install -g "$pkg" || fail "bun install -g $pkg failed"
    ;;
  pnpm)
    pnpm install -g "$pkg" || fail "pnpm install -g $pkg failed"
    ;;
  npm)
    npm install -g --ignore-scripts "$pkg" || fail "npm install -g $pkg failed"
    ;;
  *)
    fail "unsupported package manager: $pkg_mgr"
    ;;
esac

# Record which manager installed it so uninstall removes it the same way.
printf '%s\n' "$pkg_mgr" > "$HOME/.rb-installed-pi"

echo "    [OK] pi installed via $pkg_mgr"
