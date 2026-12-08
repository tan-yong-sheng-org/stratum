#!/usr/bin/env bash
# components/t3/restart.sh - restart the T3 Code server so it re-reads the
# state it caches at boot.
#
# The T3 server probes each provider's status and model list when it
# starts and caches the answer. A component that changes a provider's
# configuration after that leaves the server reporting the old answer, so
# the fleet sees a healthy machine as broken. This script is what the kit
# runs when another component invalidates t3.
#
# Contract: no arguments; run on the target by the kit.
#
# A host without the unit is not a failure: there is no cached state to
# refresh, so there is nothing to restart.

set -uo pipefail

export PATH="$HOME/.local/bin:$PATH"

if ! command -v systemctl >/dev/null 2>&1; then
  echo "    [skip] no systemctl on this host; t3 was not restarted"
  exit 0
fi

# The unit is checked two ways: `systemctl --user cat` answers when a user
# manager is reachable, and the unit file answers when it is not (a
# non-login SSH session has no user D-Bus, so every `systemctl --user`
# call fails even though the unit is installed).
if systemctl --user cat t3code.service >/dev/null 2>&1; then
  unit_present=true
elif [ -f "$HOME/.config/systemd/user/t3code.service" ]; then
  unit_present=true
else
  unit_present=false
fi

if [ "$unit_present" != true ]; then
  echo "    [skip] no t3code.service on this host; t3 was not restarted"
  exit 0
fi

# A restart that fails must be reported: the daemon would keep serving the
# stale answer, and a swallowed failure would make the fleet look healthy.
if ! systemctl --user restart t3code; then
  echo "    [FAIL] could not restart the t3code service" >&2
  exit 1
fi

echo "    [OK] t3code.service restarted"
