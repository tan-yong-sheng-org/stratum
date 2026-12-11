#!/usr/bin/env bash
# browser-setup.sh - host support for the T3 server's built-in browser.
#
# The server downloads a headless Chromium on first use, and Chrome's
# sandbox needs the host to allow it. On Ubuntu 23.10+ and minimal
# containers the host blocks unprivileged user namespaces, so the browser
# cannot start until an AppArmor profile is installed - upstream's
# `sudo t3 browser setup` does that and installs the libraries and fonts
# the browser needs.
#
# Contract: run from the component directory on the machine. install.sh
# treats every outcome here as best-effort, so this script reports and
# never fails the install: a host without passwordless sudo still gets a
# working T3 server, just without the browser. The warning is loud
# because the failure is invisible otherwise.
#
# The step is bounded. `t3 browser setup` runs `apt-get update` and
# `apt-get install` for the browser's libraries and fonts, which on a
# fresh host with a slow mirror can outlive the origin exec timeout
# (STRATUM_ORIGIN_EXEC_TIMEOUT, 600s by default). A timeout kills the
# exec and the whole apply with it, so the command gets its own ceiling
# and the apply carries on without the browser. The step is idempotent,
# so an operator can re-run it, and the probe reports the outcome.
#
# The ceiling is derived from the run's own exec timeout rather than
# hard-coded: STRATUM_ORIGIN_EXEC_TIMEOUT is operator-configurable, and a
# fixed 300 above it would let the outer exec fire first and kill the
# whole apply, which is exactly what this ceiling exists to prevent.
# Half the budget leaves room for the rest of the apply.
#
# `timeout` is GNU coreutils. The host is Linux in practice, but a host
# without it runs the step unbounded rather than not at all - the exec
# timeout is still the outer bound.
#
# `sudo env "PATH=$PATH"` keeps the user's PATH, so the setup finds the
# t3 the kit installed rather than a different one in root's PATH. This is
# what upstream itself prints when the CLI is not in a root directory.

set -uo pipefail

echo "    [..] browser host setup"

browser_budget="${STRATUM_ORIGIN_EXEC_TIMEOUT:-600}"
case "$browser_budget" in
  ''|*[!0-9]*) browser_budget=600 ;;
esac
# Half the budget, and never more than 300: a long apt run is a mirror
# problem, not something to wait out inside a deploy. The 10# prefix
# forces base 10: a value like 08 is a valid decimal timeout but an
# invalid octal one, and $(( )) would refuse it and abort the script.
browser_budget=$((10#$browser_budget / 2))
[ "$browser_budget" -gt 300 ] && browser_budget=300
[ "$browser_budget" -lt 1 ] && browser_budget=1
if command -v timeout >/dev/null 2>&1; then
  browser_cmd=(timeout "$browser_budget" sudo -n env "PATH=$PATH" t3 browser setup)
else
  browser_cmd=(sudo -n env "PATH=$PATH" t3 browser setup)
fi

setup_ok=false
if browser_out="$("${browser_cmd[@]}" 2>&1)"; then
  setup_ok=true
  echo "    [OK] browser host setup done"
else
  browser_rc=$?
  echo "    [WARN] 'sudo t3 browser setup' did not complete on this host (exit $browser_rc): $browser_out" >&2
  echo "    [WARN] the server's built-in browser will fail to start until it is run" >&2
fi

# --- verify the sandbox actually starts --------------------------------------
#
# A successful `t3 browser setup` is NOT proof the sandbox works. Upstream
# reports success when the AppArmor profile is on disk, and on a container
# guest (LXC, Incus, LXD) the profile can be on disk inside the guest
# while the guest's HOST still denies user namespaces - Chrome then
# refuses with "No usable sandbox". Only a launch proves the outcome, so
# launch the browser once and read what it says.
#
# A host with no browser yet is not a failure: "not installed yet" is a
# different state from "installed and cannot start". The launch is capped
# at 15 seconds, the cap upstream uses, so a wedged browser cannot hold the
# apply.
if [ "$setup_ok" = true ]; then
  browser_bin=""
  for candidate in "${T3CODE_HOME:-$HOME/.t3}"/tools/chrome-headless-shell/*/*/chrome-headless-shell; do
    [ -x "$candidate" ] && { browser_bin="$candidate"; break; }
  done
  if [ -n "$browser_bin" ]; then
    if command -v timeout >/dev/null 2>&1; then
      launch_out="$(timeout 15 "$browser_bin" --headless --dump-dom about:blank 2>&1 || true)"
    else
      launch_out="$("$browser_bin" --headless --dump-dom about:blank 2>&1 || true)"
    fi
    case "$launch_out" in
      *"No usable sandbox"*)
        echo "    [WARN] the browser still cannot start its sandbox although 't3 browser setup' succeeded." >&2
        echo "    [WARN] if this machine is a container guest, the AppArmor profile must be loaded on the container's HOST, not inside the guest: copy /etc/apparmor.d/t3-chrome-headless-shell to the host and run 'apparmor_parser -r' on it there." >&2
        echo "    [WARN] otherwise set T3CODE_SERVER_BROWSER_SANDBOX=0 in the server's environment and restart the server; that disables Chrome's sandbox." >&2
        ;;
    esac
  fi
fi

exit 0
