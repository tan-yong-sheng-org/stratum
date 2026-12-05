#!/usr/bin/env bash
# Update codex to the channel the manifest declares.
#
# Contract: $1 = version ("latest" or a pinned release tag). The kit passes
# the manifest's install_version here, so an update re-resolves the channel
# rather than assuming whatever is newest.
set -euo pipefail

exec "$(dirname "$0")/install.sh" "${1:-latest}"
