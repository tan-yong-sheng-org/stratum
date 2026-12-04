#!/usr/bin/env bash
# components/pi/install.sh - install the pi coding agent CLI via the
# upstream managed installer (https://pi.dev/install.sh).
#
# Contract: $1 = version (unused - the installer always takes latest;
# `pi update --self` handles upgrades); STRATUM_COMPONENT_* env;
# $STRATUM_SECRETS_DIR staged secrets. Idempotent.
#
# The upstream installer is a ~1900-line shell script that:
#   - requires Node.js >= 22.19 and npm on PATH (it can install Node
#     itself, but only interactively - so we check first and fail fast)
#   - downloads a managed release into ~/.pi/agent/install/releases/<v>
#   - links the launcher into ~/.local/bin/pi (or another writable PATH dir)
#   - is interactive on /dev/tty but auto-continues headless
#
# We pipe it to `sh` with stdin closed so no prompt can block a remote
# apply. A pi that is already on PATH is left alone entirely - the
# installer would otherwise try to migrate or reinstall it.

set -euo pipefail

# shellcheck disable=SC2034  # part of the install contract: the kit
# passes the upstream version as $1. The managed installer always
# installs latest; pinning a version is `pi update`'s job, not ours.
version="${1:-latest}"
fail() { echo "    [FAIL] $*" >&2; exit 1; }

export PATH="$HOME/.local/bin:$PATH"

if command -v pi >/dev/null 2>&1 && pi --version >/dev/null 2>&1; then
  echo "    [OK] pi already installed: $(pi --version 2>/dev/null | head -1 || echo present)"
  exit 0
fi

# The managed installer needs Node >= 22.19 and npm. It can bootstrap
# Node itself but only through an interactive prompt, which a remote
# apply cannot answer - fail fast with a clear message instead.
if ! command -v node >/dev/null 2>&1; then
  fail "node is not on PATH; the pi installer needs Node.js >= 22.19 (install it first)"
fi
node_major="$(node -p 'process.versions.node.split(".")[0]' 2>/dev/null || echo 0)"
if [ "$node_major" -lt 22 ]; then
  fail "node $(node --version 2>/dev/null) is too old; the pi installer needs Node.js >= 22.19"
fi
if ! command -v npm >/dev/null 2>&1; then
  fail "npm is not on PATH; the pi installer needs it for the managed release"
fi

# Download the installer to a temp file first: piping curl straight
# into sh means a failed download runs an empty script and exits 0,
# and the deploy would go on believing pi was installed.
installer="$(mktemp "${TMPDIR:-/tmp}/pi-install.XXXXXX")"
trap 'rm -f "$installer"' EXIT
if ! curl -fsSL https://pi.dev/install.sh -o "$installer" 2>/dev/null; then
  fail "could not download the pi installer from https://pi.dev/install.sh"
fi
[ -s "$installer" ] || fail "the pi installer download was empty"

# Run it with stdin closed (/dev/null) so the interactive action menu
# on /dev/tty cannot block. The installer detects no TTY on stdin and
# continues with the default action (install). PATH already includes
# ~/.local/bin so the launcher lands somewhere the service can find.
if ! sh "$installer" </dev/null; then
  fail "the pi installer failed; see https://pi.dev for manual install steps"
fi

export PATH="$HOME/.local/bin:$PATH"
command -v pi >/dev/null 2>&1 || fail "pi is not on PATH after the install"
pi --version >/dev/null 2>&1 || fail "pi is on PATH but does not run"

# Record that the kit installed pi so uninstall knows it may remove the
# managed tree. The upstream installer does not leave this marker.
printf 'managed\n' > "$HOME/.rb-installed-pi"

echo "    [OK] pi installed: $(pi --version 2>/dev/null | head -1)"
