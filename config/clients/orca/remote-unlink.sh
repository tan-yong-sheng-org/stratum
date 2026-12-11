#!/usr/bin/env bash
# remote-unlink.sh - tear down this host's Orca pairing surface.
#
# Run on the TARGET by the kit, through the transport. This is the target
# half of unlinking; the control half (dropping the paired environment
# with `orca-ide environment rm`) lives in unlink.sh and runs on the
# operator's machine.
#
# Orca's pairing is one-directional: the operator's Orca connects TO this
# host's runtime, and the pairing is recorded on the operator's machine,
# not here. The runtime keeps no per-client entry this script could
# remove, and Orca exposes no CLI to revoke one. Stopping the runtime
# itself is the Orca server component's job, not the client plugin's: it
# is shared infrastructure that other paired clients may be using.
#
# So there is nothing to tear down here. The script reports the state and
# succeeds, so a host where nothing was installed does not fail the whole
# uninstall.
#
# Usage: remote-unlink.sh
set -uo pipefail

export PATH="$HOME/.local/bin:$PATH"

if ! command -v orca-ide >/dev/null 2>&1; then
  echo "  orca-ide is not installed on this host"
  exit 0
fi

# The state is read with python3. Without it the state cannot be read,
# so say so rather than reporting the runtime as not running: the
# runtime may well be up.
if ! command -v python3 >/dev/null 2>&1; then
  echo "  the Orca runtime state could not be read: python3 is not installed on this host"
  exit 0
fi

STATE="$(orca-ide status --json 2>/dev/null | python3 -c '
import json, sys
try:
    d = json.load(sys.stdin)
except Exception:
    print("unknown"); raise SystemExit
r = (d.get("result") or {}).get("runtime") or {}
print(r.get("state") or "unknown")
' 2>/dev/null)"

case "$STATE" in
  ready)
    echo "  the Orca runtime is running; the pairing lives on the operator's machine, nothing to remove here"
    ;;
  *)
    echo "  the Orca runtime is not running; nothing to remove here"
    ;;
esac

exit 0
