#!/usr/bin/env bash
# link.sh - link a deployed host into the Herdr app on THIS machine.
#
# Run on the CONTROL PLANE by the kit. This is the control half of linking;
# the target half (ensuring hc is running) lives in remote-link.sh.
#
# The kit runs remote-link.sh on the target and pipes its output here:
#
#   remote-link.sh | link.sh [access] [label] [ssh_config] [machine]
#
# $3 is the origin's ssh-config Host block (empty when the origin has no
# ssh-config verb). When present, this script writes it to a temp file and
# points `ssh -F` at it, so the key material never touches ~/.ssh/config.
#
# Herdr's `hc machine add` connects over SSH. The --via option accepts a
# command that receives a shell line as its last argument, which is how
# stratum's transport could substitute for ssh - but the ssh-config block
# is the simpler path when the origin provides one.
#
# Exit 0 when the machine is linked.
set -uo pipefail

ACCESS="${1:-full-access}"
SSH_CONFIG="${3:-}"

# The Herdr machine name must be unique per host. Herdr keeps one flat
# namespace of machine names, and this script removes any machine already
# holding the name before adding its own, so a shared name means every
# link replaces the previous one and the fleet ends up with a single
# entry. The kit passes the machine name as $4; a per-machine label
# override wins, and the machine name is the fallback.
MACHINE="${4:-}"
LABEL="${2:-}"
if [ -z "$LABEL" ]; then
  LABEL="$MACHINE"
fi
if [ -z "$LABEL" ]; then
  LABEL="stratum"
fi

export PATH="$HOME/.local/bin:$PATH"

if ! command -v hc >/dev/null 2>&1; then
  echo "    [FAIL] hc is not installed on this machine" >&2
  exit 1
fi

# --- 1. check the target is ready ---------------------------------------------
READY=""
while IFS= read -r l; do
  case "$l" in
    HC_READY:*) READY="${l#HC_READY: }" ;;
    HC_FAIL:*)  echo "    [FAIL] target: ${l#HC_FAIL: }" >&2; exit 1 ;;
  esac
done

if [ -z "$READY" ]; then
  echo "    [FAIL] target did not report HC_READY" >&2
  exit 1
fi

# --- 2. write the SSH config to a stable file --------------------------------
# hc stores the --via command and runs it LATER, when it connects to the
# machine. A temp file deleted on exit would break that connection, so
# the config lives at a stable path that outlives this script. The path
# is per-label, so two linked hosts do not fight over one file.
SSH_CONFIG_FILE=""
if [ -n "$SSH_CONFIG" ]; then
  SSH_CONFIG_DIR="${STRATUM_STATE_DIR:-$HOME/.config/stratum}/client-ssh"
  mkdir -p "$SSH_CONFIG_DIR"
  SSH_CONFIG_FILE="$SSH_CONFIG_DIR/$LABEL.config"
  printf '%s\n' "$SSH_CONFIG" > "$SSH_CONFIG_FILE"
  chmod 600 "$SSH_CONFIG_FILE"
fi

# --- 3. add the machine --------------------------------------------------------
# hc machine add takes an SSH target. With a config file, the Host name
# from the block is the target; without one, we cannot link.
if [ -z "$SSH_CONFIG_FILE" ]; then
  echo "    [FAIL] no SSH config from origin; herdr-app needs an origin with ssh-config" >&2
  exit 1
fi

# Extract the Host name from the config block.
HOST_NAME="$(grep -m1 '^Host ' "$SSH_CONFIG_FILE" | awk '{print $2}')"
if [ -z "$HOST_NAME" ]; then
  echo "    [FAIL] ssh-config block has no Host entry" >&2
  exit 1
fi

# hc machine add --via takes a command prefix; it appends a shell line to
# run on the remote as the last argument. The host goes inside the command
# itself, not as a positional target (which --via rejects).
VIA_CMD="ssh -F $SSH_CONFIG_FILE $HOST_NAME"

# Linking must be idempotent: hc refuses a name it already knows
# ("name_taken"), so a re-link of the same host would fail every time
# after the first. Forget the old entry first, then add it back with the
# current SSH config. A host that was linked under a different name is
# left alone - only our own label is replaced.
if hc machine ls --json 2>/dev/null | grep -qF "\"name\":\"$LABEL\""; then
  echo "    replacing existing herdr machine $LABEL"
  hc machine rm "$LABEL" >/dev/null 2>&1 || true
fi

if hc machine add --via "$VIA_CMD" --name "$LABEL" 2>&1; then
  echo "    [OK] herdr machine linked: $LABEL ($HOST_NAME)"
else
  echo "    [FAIL] hc machine add failed" >&2
  exit 1
fi

# --- 4. record what we linked -------------------------------------------------
# The kit passes the machine name as the fourth argument. Record the label
# so unlink.sh can find this link later even when the label is not the
# default - `hc machine rm` needs the exact name, and the name is derived
# from config the unlink half cannot recompute.
MACHINE="${4:-}"
if [ -n "$MACHINE" ]; then
  # The record directory is given by stratum when it runs this script: a
  # source-qualified client ("user/herdr-app") keeps its records apart
  # from a same-named client from another source, and only stratum knows
  # which one this is. The default is the unqualified client's directory,
  # so a script run by hand still works.
  LINKS_DIR="${STRATUM_CLIENT_RECORD_DIR:-${STRATUM_STATE_DIR:-$HOME/.config/stratum}/client-links/herdr-app}"
  mkdir -p "$LINKS_DIR"
  RECORDED="$LINKS_DIR/$MACHINE.json"
  printf '{"label": "%s", "host": "%s", "linked_at": "%s"}\n' \
    "$LABEL" "$HOST_NAME" "$(date -u +%Y-%m-%dT%H:%M:%SZ)" > "$RECORDED"
  chmod 600 "$RECORDED"
  echo "    [note] recorded herdr link for $MACHINE in $RECORDED"
fi
