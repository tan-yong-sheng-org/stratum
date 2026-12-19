#!/usr/bin/env bash
# Uninstall magpie-routing.
#
# Without STRATUM_PURGE this changes nothing in magpie: the providers,
# groups and order this component converged stay exactly as they are, and
# the script only reports what it owns. With STRATUM_PURGE=1 it removes
# precisely the provider and group ids recorded by the last successful
# converge - never a provider or group this component does not own.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"

PATH="$HOME/.local/bin:$HOME/.magpie/bin:$PATH"
export PATH

exec python3 "$here/converge.py" uninstall
