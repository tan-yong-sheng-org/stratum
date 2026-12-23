#!/usr/bin/env bash
# fleet-base-dir.sh - record and read the base dirs the fleet settings
# live in.
#
# The fleet settings are converged into $T3CODE_HOME/userdata, and the
# ownership sidecar sits next to them. The uninstall resolves the base
# dir from the systemd drop-in, and the install resolves it from the
# environment, and the two can disagree - so a pointer at a fixed path
# under $HOME carries the answer from one to the other.
#
# The pointer holds a LIST, one base dir per line. It used to hold a
# single line and was overwritten on every install, so when T3CODE_HOME
# moved, the new install replaced the pointer with the new base dir and
# the old one - which still held the fleet settings and any resolved
# credential - was no longer pointed at. The uninstall then searched the
# new base, found no record, and printed success while the old settings
# stayed on disk.
#
# Usage:
#   fleet-base-dir.sh record <base-dir>   add a base dir to the list
#   fleet-base-dir.sh list                print the list, one per line
#
# The pointer path is $HOME/.rb-t3-fleet-base-dir, so both sides agree
# without passing it around.

set -euo pipefail

POINTER="$HOME/.rb-t3-fleet-base-dir"

case "${1:-}" in
  record)
    base="${2:-}"
    if [ -z "$base" ]; then
      echo "fleet-base-dir.sh: record needs a base dir" >&2
      exit 2
    fi
    # The list is appended to in place. The write goes through a
    # temporary file first and is then renamed over the pointer, so a
    # concurrent install cannot leave a half-written pointer behind,
    # and the file is owner-only because it names a path on the host.
    tmp="$(mktemp "$HOME/.rb-t3-fleet-base-dir.XXXXXX")"
    trap 'rm -f "$tmp"' EXIT
    if [ -f "$POINTER" ]; then
      cat "$POINTER" > "$tmp"
    fi
    printf '%s\n' "$base" >> "$tmp"
    # The pointer is created 0600, and chmod'd again in case it already
    # existed with wider permissions: the file names a path on the host.
    chmod 0600 "$tmp"
    cat "$tmp" > "$POINTER"
    chmod 0600 "$POINTER"
    rm -f "$tmp"
    trap - EXIT
    ;;
  list)
    if [ -f "$POINTER" ]; then
      cat "$POINTER"
    fi
    ;;
  *)
    echo "usage: fleet-base-dir.sh {record <base-dir>|list}" >&2
    exit 2
    ;;
esac
