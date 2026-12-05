#!/usr/bin/env bash
# unlink.sh - unlink a deployed host from the Herdr app on THIS machine.
#
# Run on the CONTROL PLANE by the kit.
#
# Usage: unlink.sh [access] [label] [ssh_config]
set -uo pipefail

ACCESS="${1:-full-access}"
LABEL="${2:-stratum}"
SSH_CONFIG="${3:-}"

export PATH="$HOME/.local/bin:$PATH"

if ! command -v hc >/dev/null 2>&1; then
  echo "    [OK] hc is not installed; nothing to unlink"
  exit 0
fi

# Remove the machine by name. hc machine rm forgets the machine; the
# remote hc server keeps running (remote-unlink.sh handles that).
if hc machine rm "$LABEL" 2>&1; then
  echo "    [OK] herdr machine unlinked: $LABEL"
else
  # It may already be gone, or the name may differ. Try listing to check.
  if hc machine ls 2>&1 | grep -q "$LABEL"; then
    echo "    [FAIL] hc machine rm $LABEL failed" >&2
    exit 1
  else
    echo "    [OK] herdr machine $LABEL is not linked"
  fi
fi

# The SSH config this link wrote is now dead: nothing references it.
SSH_CONFIG_FILE="${STRATUM_STATE_DIR:-$HOME/.config/stratum}/client-ssh/$LABEL.config"
if [ -f "$SSH_CONFIG_FILE" ]; then
  rm -f "$SSH_CONFIG_FILE"
  echo "    [OK] removed the ssh config for $LABEL"
fi
