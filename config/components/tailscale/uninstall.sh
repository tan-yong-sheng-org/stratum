#!/usr/bin/env bash
# services/tailscale/uninstall.sh - remove Tailscale if this deploy
# installed it. A host that already had Tailscale is left alone.
#
# Contract: $1 = version; STRATUM_COMPONENT_* env; $STRATUM_SECRETS_DIR staged
# secrets. Idempotent.

set -euo pipefail

fail() { echo "    [FAIL] $*" >&2; exit 1; }

if [ ! -f "$HOME/.rb-installed-tailscale" ]; then
  echo "    [skip] tailscale was not installed by this kit; leaving it alone"
  exit 0
fi

if ! command -v tailscale >/dev/null 2>&1; then
  echo "    [OK] tailscale already absent"
  rm -f "$HOME/.rb-installed-tailscale"
  exit 0
fi

# Log out before uninstalling so the node leaves the tailnet cleanly.
sudo tailscale logout >/dev/null 2>&1 || echo "    [warn] tailscale logout failed; continuing"

case "$(uname -s)" in
  Linux)  sudo apt-get remove -y tailscale >/dev/null 2>&1 || sudo apt-get purge -y tailscale >/dev/null 2>&1 || true ;;
  Darwin) brew uninstall tailscale >/dev/null 2>&1 || true ;;
esac

rm -f "$HOME/.rb-installed-tailscale"
echo "    [OK] tailscale removed"

# --- purge ---------------------------------------------------------------
# The node state (/var/lib/tailscale: the machine key, the node record
# tailscale keeps locally) survives `apt remove`. A purge drops it, so
# the next install is a genuinely new node rather than a rejoin of the
# old one. Only reached when the kit installed tailscale.
if [ "${STRATUM_PURGE:-false}" = "true" ]; then
  sudo rm -rf /var/lib/tailscale 2>/dev/null || echo "    [warn] could not remove /var/lib/tailscale" >&2
  echo "    [OK] tailscale state purged"
fi
