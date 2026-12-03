#!/usr/bin/env bash
# remote-unlink.sh - tear down this host's T3 pairing surface.
#
# Run on the TARGET by the kit, through the transport. This is the target
# half of unlinking; the control half (dropping the local link with
# `t3 environment unlink`) lives in unlink.sh and runs on the operator's
# machine.
#
# What it does here:
#   1. stops and disables the t3code user service
#   2. turns off the Tailscale Serve mapping that `t3 pair --tailscale`
#      installed
#
# Both steps are best-effort: a host half-torn-down must not fail the whole
# uninstall, and a host where nothing was installed must succeed too. Each
# step prints one line so the caller still knows what happened.
#
# Usage: remote-unlink.sh
set -uo pipefail

export PATH="$HOME/.local/bin:$PATH"

# --- 1. stop the t3code user service ----------------------------------------
#
# The unit is checked two ways: `systemctl --user cat` answers when a user
# manager is reachable, and the unit file answers when it is not (a non-login
# SSH session has no user D-Bus, so every `systemctl --user` call fails even
# though the unit was installed). The output is captured before matching:
# piping into `grep -q` ends the reader early, and under `pipefail` the
# resulting SIGPIPE made an installed service look absent.
unit_present=false
if systemctl --user cat t3code.service >/dev/null 2>&1; then
  unit_present=true
elif [ -f "$HOME/.config/systemd/user/t3code.service" ]; then
  unit_present=true
fi

if [ "$unit_present" = true ]; then
  systemctl --user stop t3code 2>/dev/null || true
  systemctl --user disable t3code 2>/dev/null || true
  echo "  stopped t3code.service"
else
  echo "  no t3code.service on this host"
fi

# --- 2. turn off the Tailscale Serve mapping ---------------------------------
#
# `t3 pair --tailscale` creates the mapping itself, so it is removed by
# turning the same path off. A missing mapping is not a failure.
if command -v tailscale >/dev/null 2>&1; then
  if tailscale serve status >/dev/null 2>&1; then
    if tailscale serve reset >/dev/null 2>&1; then
      echo "  removed the tailscale serve mapping"
    else
      echo "  could not remove the tailscale serve mapping; remove it by hand:" >&2
      echo "    tailscale serve --https=443 --set-path=/ off" >&2
    fi
  else
    echo "  no tailscale serve mapping on this host"
  fi
else
  echo "  tailscale is not installed on this host"
fi

exit 0
