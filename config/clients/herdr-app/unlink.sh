#!/usr/bin/env bash
# unlink.sh - unlink a deployed host from the Herdr app on THIS machine.
#
# Run on the CONTROL PLANE by the kit.
#
# Usage: unlink.sh <machine-name>
#
# The kit passes the machine name, the same argument t3's unlink.sh takes.
# link.sh records the label it used in
# <state>/client-links/herdr-app/<machine>.json; this script reads that
# first. When the record is absent (a link made before recording existed,
# or a hand-made link) it falls back to the configured default label.
#
# `hc machine rm` needs the exact machine name, and the name is derived
# from config this script cannot recompute - hence the record.
#
# Exit 0 when the machine is gone, including when it was never linked.
set -uo pipefail

MACHINE="${1:-}"

export PATH="$HOME/.local/bin:$PATH"

if [ -z "$MACHINE" ]; then
  echo "UNLINK_FAIL: no machine name given" >&2
  exit 6
fi

STATE_DIR="${STRATUM_STATE_DIR:-$HOME/.config/stratum}"
# The record directory is given by stratum when it runs this script: a
# source-qualified client ("user/herdr-app") keeps its records apart from
# a same-named client from another source, and only stratum knows which
# one this is. The default is the unqualified client's directory, so a
# script run by hand still works.
LINKS_DIR="${STRATUM_CLIENT_RECORD_DIR:-$STATE_DIR/client-links/herdr-app}"
RECORDED="$LINKS_DIR/$MACHINE.json"

# Resolve the label: recorded value first. Without a record the label is
# ambiguous: links made before link.sh recorded labels were added as
# "stratum", newer links as the machine name. Prefer the machine name
# when Herdr lists it, else the legacy "stratum" default.
LABEL=""
if [ -f "$RECORDED" ]; then
  LABEL="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1])).get("label",""))' "$RECORDED" 2>/dev/null || true)"
fi
if ! command -v hc >/dev/null 2>&1; then
  echo "    [OK] hc is not installed; nothing to unlink"
  exit 0
fi
if [ -z "$LABEL" ]; then
  LABEL="$MACHINE"
  MACHINES="$(hc machine ls --json 2>/dev/null || true)"
  if ! printf '%s' "$MACHINES" | grep -qF "\"name\":\"$MACHINE\"" \
    && printf '%s' "$MACHINES" | grep -qF '"name":"stratum"'; then
    LABEL="stratum"
  fi
fi

# Remove the machine by name. hc machine rm forgets the machine; the
# remote hc server keeps running (remote-unlink.sh handles that).
if hc machine rm "$LABEL" 2>&1; then
  echo "    [OK] herdr machine unlinked: $LABEL"
else
  # It may already be gone, or the name may differ. Check before failing.
  if hc machine ls --json 2>/dev/null | grep -qF "\"name\":\"$LABEL\""; then
    echo "    [FAIL] hc machine rm $LABEL failed" >&2
    exit 1
  else
    echo "    [OK] herdr machine $LABEL is not linked"
  fi
fi

# The SSH config this link wrote is now dead: nothing references it.
SSH_CONFIG_FILE="$STATE_DIR/client-ssh/$LABEL.config"
if [ -f "$SSH_CONFIG_FILE" ]; then
  rm -f "$SSH_CONFIG_FILE"
  echo "    [OK] removed the ssh config for $LABEL"
fi

# Drop the record so a later unlink does not act on a stale label.
if [ -f "$RECORDED" ]; then
  rm -f "$RECORDED"
  echo "    [note] removed the link record for $MACHINE"
fi
