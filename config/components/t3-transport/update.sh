#!/usr/bin/env bash
# update.sh - replace the proxy and restart it.
set -euo pipefail

VERSION="${1:-}"
LISTEN_PORT="${STRATUM_COMPONENT_LISTEN_PORT:-3774}"
BACKEND_PORT="${STRATUM_COMPONENT_BACKEND_PORT:-3773}"
LOG_FILE="${STRATUM_COMPONENT_LOG_FILE:-/tmp/t3-transport.log}"

# Reuse install.sh: it is idempotent and rewrites the same files.
DIR="$(cd "$(dirname "$0")" && pwd)"
"$DIR/install.sh" "$VERSION"
