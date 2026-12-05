#!/usr/bin/env bash
# Update herdr-core (hc) to the channel the manifest declares.
#
# Contract: $1 = version ("latest" or a pinned version).
set -euo pipefail

exec "$(dirname "$0")/install.sh" "${1:-latest}"
