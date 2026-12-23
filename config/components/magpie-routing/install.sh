#!/usr/bin/env bash
# Install magpie-routing: converge magpie's providers, groups and their order.
#
# magpie's own CLI does every write; this script only checks it is there
# and hands over to converge.py, which also edits the order arrays in
# providers.json (the one thing the CLI has no verb for).
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"

# magpie installs to ~/.local/bin or ~/.magpie/bin; put both on PATH before
# looking for it.
PATH="$HOME/.local/bin:$HOME/.magpie/bin:$PATH"
export PATH

if ! command -v magpie >/dev/null 2>&1; then
  echo "magpie-routing: magpie CLI not found on PATH; install magpie first (https://github.com/yetone/magpie)" >&2
  exit 1
fi
if ! command -v python3 >/dev/null 2>&1; then
  echo "magpie-routing: python3 not found; this component needs it to edit magpie's providers.json" >&2
  exit 1
fi

exec python3 "$here/converge.py" install
