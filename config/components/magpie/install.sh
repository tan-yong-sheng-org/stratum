#!/usr/bin/env bash
# services/magpie/install.sh - install the magpie CLI, register the
# fleet's gateway provider, and install the web daemon when enabled.
#
# Contract (the kit stages and runs this on the target machine):
#   $1                      service version from service.toml ("latest" ok)
#   STRATUM_COMPONENT_<KEY>        merged settings as env vars, e.g.
#                           STRATUM_COMPONENT_GATEWAY_URL, STRATUM_COMPONENT_DAEMON_FLAGS,
#                           STRATUM_COMPONENT_DAEMON ("true"/"false")
#   $STRATUM_SECRETS_DIR/<file>  staged secret files, mode 0600, one per
#                           [secret_bindings] entry, at the path the
#                           binding names (here: magpie/gateway_key)
#
# Must be idempotent: a second run re-checks or upgrades, it does not
# fail on an existing install. Secrets arrive as files, never argv -
# an argument is visible in the machine's process table.

set -euo pipefail

# shellcheck disable=SC2034  # part of the install contract: the kit
# passes the upstream version as $1. Scripts that do not pin it may
# ignore it.
version="${1:-latest}"
secrets_dir="${STRATUM_SECRETS_DIR:?kit must stage secrets before install}"

fail() { echo "    [FAIL] $*" >&2; exit 1; }

# --- CLI ------------------------------------------------------------------
# sha256 of https://usemagpie.ai/install.sh as reviewed on 2026-11-22.
# When this pin fails, fetch the new script, review the diff, and update
# the pin deliberately. Same fail-closed pattern as tailscale/install.sh.
MAGPIE_INSTALL_SHA256="85a2eb1ad2ddbe546030b60e6eb0f13e71724114f69cadf8b575560fe19e62da"

# The downloaded installer is executable-from-disk; it must not outlive
# this script on any exit path.
magpie_install_sh=""
cleanup() { [ -z "$magpie_install_sh" ] || rm -f "$magpie_install_sh"; }
trap cleanup EXIT

export PATH="$HOME/.local/bin:$HOME/.magpie/bin:$PATH"

if ! command -v magpie >/dev/null 2>&1; then
  magpie_install_sh="$(mktemp "${TMPDIR:-/tmp}/stratum-magpie-install.XXXXXX")"
  curl -fsSL https://usemagpie.ai/install.sh -o "$magpie_install_sh" \
    || fail "could not download the magpie installer"
  got="$( { sha256sum "$magpie_install_sh" 2>/dev/null || shasum -a 256 "$magpie_install_sh" 2>/dev/null; } | cut -d' ' -f1)"
  if [ "$got" != "$MAGPIE_INSTALL_SHA256" ]; then
    echo "    [FAIL] installer digest $got != pinned $MAGPIE_INSTALL_SHA256" >&2
    echo "    [FAIL] The vendor script changed; review https://usemagpie.ai/install.sh" >&2
    fail "magpie installer digest mismatch"
  fi
  sh "$magpie_install_sh" --tui || fail "magpie installer failed"
  rm -f "$magpie_install_sh"; magpie_install_sh=""
  export PATH="$HOME/.local/bin:$HOME/.magpie/bin:$PATH"
  echo "    [OK] magpie installed"
  # Ownership marker: uninstall removes the magpie CLI and its config
  # only when this file is present, so a magpie the user installed
  # first survives the teardown with its own state intact.
  printf 'magpie\n' > "$HOME/.rb-installed-magpie"
else
  echo "    [OK] magpie already installed: $(magpie --version 2>/dev/null | head -1)"
fi
command -v magpie >/dev/null 2>&1 || fail "magpie not on PATH after install"

# --- provider -------------------------------------------------------------
# `provider set` when hub exists, `provider add` when it does not:
# `rm` + `add` would leave the machine with no working provider if the
# add fails, and `set` preserves operator customizations (models,
# fallbacks). Same rule as the kit's scripts/provider.sh.
gateway_url="${STRATUM_COMPONENT_GATEWAY_URL:-}"
# The kit stages each bound secret at $STRATUM_SECRETS_DIR/<file> from the
# service's [secret_bindings] (see service.toml), mode 0600.
gateway_key_file="$secrets_dir/magpie/gateway_key"

if [ -n "$gateway_url" ] && [ -r "$gateway_key_file" ]; then
  key="$(cat "$gateway_key_file")"
  if magpie provider hub >/dev/null 2>&1; then
    magpie provider set hub url="$gateway_url" key="$key" \
      || fail "magpie provider set failed"
  else
    magpie provider add remote-magpie "$key" url="$gateway_url" id=hub \
      || fail "magpie provider add failed"
  fi
  # The provider test is a health check, not part of the install. A
  # gateway key that is HELD (limited to group/* models, a budget, or a
  # model list) cannot serve the plain model ids magpie probes by
  # default, and the probe's 403 comes back as "no answer", which would
  # fail the install even though the provider is registered and its
  # models list fine. So: ask the gateway which models this key may
  # use, test one of those, and treat a failed test as a warning
  # rather than a fatal error.
  test_model=""
  models_json="$(curl -fsS --max-time 20 -H "Authorization: Bearer $key" \
    "$gateway_url/v1/models" 2>/dev/null || true)"
  if [ -n "$models_json" ]; then
    # First model id the key is offered is one it may use.
    test_model="$(printf '%s' "$models_json" | sed -n 's/.*"id"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -1)"
  fi
  if [ -n "$test_model" ]; then
    if magpie provider test hub "$test_model"; then
      echo "    [OK] magpie provider 'hub' -> $gateway_url (tested model $test_model)"
    else
      echo "    [warn] magpie provider 'hub' -> $gateway_url registered, but the test of $test_model failed" >&2
      echo "           The provider is in place; a later model call may still work." >&2
    fi
  else
    echo "    [OK] magpie provider 'hub' -> $gateway_url (no model list to test with)"
  fi
elif [ -n "$gateway_url" ]; then
  echo "    [skip] no gateway_key staged; provider not configured"
fi
unset key 2>/dev/null || true

# --- daemon ---------------------------------------------------------------
# STRATUM_COMPONENT_DAEMON is the merged value: manifest default <- service
# config.toml <- [machines.<name>.overrides.magpie].
if [ "${STRATUM_COMPONENT_DAEMON:-false}" = "true" ]; then
  # Unquoted on purpose: a flag list, same as the kit's
  # `magpie daemon install $FLAGS`.
  flags="${STRATUM_COMPONENT_DAEMON_FLAGS:---web --lan}"
  magpie daemon install $flags || fail "magpie daemon install failed"
  magpie provider hub >/dev/null 2>&1 || true
  magpie daemon restart   || fail "magpie daemon restart failed"
  magpie daemon status    || fail "magpie daemon status failed"
  # Lingering lets the user service run from boot with no login session.
  # The marker records that THIS deploy turned it on, so uninstall can put
  # it back; a host that already lingered keeps lingering.
  if [ "$(loginctl show-user "$USER" -p Linger --value 2>/dev/null || echo unknown)" != "yes" ]; then
    if linger_err="$(sudo loginctl enable-linger "$USER" 2>&1)"; then
      : > "$HOME/.rb-enabled-linger-magpie"
    else
      echo "    [WARN] could not enable lingering; the magpie daemon stops at logout: $linger_err" >&2
    fi
  fi
  echo "    [OK] magpie daemon installed ($flags)"
else
  echo "    [skip] daemon disabled for this machine"
fi
