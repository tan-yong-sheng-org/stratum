#!/usr/bin/env bash
# Remove herdr-core (hc) and its server.
#
# The binary lives in ~/.local/bin, which the kit does not own, so this
# removes only the files the installer placed. The hc server state
# (~/.local/share/hc or similar) is left alone unless STRATUM_PURGE is set.
set -euo pipefail

export PATH="$HOME/.local/bin:$PATH"

# Stop the server first so it does not restart.
if command -v hc >/dev/null 2>&1; then
  hc server stop >/dev/null 2>&1 || true
fi

removed=0
for f in "$HOME/.local/bin/hc" "$HOME/.local/bin/herdr-core"; do
  if [ -e "$f" ]; then
    rm -f "$f"
    echo "    [OK] removed $f"
    removed=$((removed + 1))
  fi
done

if [ "$removed" -eq 0 ]; then
  echo "    [OK] hc is not installed"
fi

if [ "${STRATUM_PURGE:-}" = "true" ]; then
  rm -rf "$HOME/.local/share/hc" "$HOME/.config/hc"
  echo "    [OK] removed hc state"
fi
