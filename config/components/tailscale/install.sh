#!/usr/bin/env bash
# services/tailscale/install.sh - install Tailscale and join the tailnet.
#
# Contract: $1 = version; STRATUM_COMPONENT_* env; $STRATUM_SECRETS_DIR/<file> staged
# secrets, mode 0600. Idempotent: a second run re-checks, it does not
# fail on an existing install.

set -euo pipefail

# shellcheck disable=SC2034  # part of the install contract: the kit
# passes the upstream version as $1. Scripts that do not pin it may
# ignore it.
version="${1:-latest}"
secrets_dir="${STRATUM_SECRETS_DIR:-}"

fail() { echo "    [FAIL] $*" >&2; exit 1; }

# sha256 of https://tailscale.com/install.sh as reviewed on 2026-11-22.
# Tailscale ships installer updates; when this pin fails, fetch the new
# script, review the diff, and update the pin deliberately.
TS_INSTALL_SHA256="4207f322e10ad26b3054abe7c99dfb54da09843c8d0a50d0a82f8eff4972a0d1"

# Nothing may outlive this script on any exit path - the staged key and
# the downloaded installer are secrets and executable-from-disk.
ts_key=""
ts_login_out=""
ts_install_sh=""
cleanup() {
  [ -z "$ts_key" ] || rm -f "$ts_key"
  [ -z "$ts_login_out" ] || rm -f "$ts_login_out"
  [ -z "$ts_install_sh" ] || rm -f "$ts_install_sh"
}
trap cleanup EXIT

if ! command -v tailscale >/dev/null 2>&1; then
  ts_install_sh="$(mktemp "${TMPDIR:-/tmp}/rb-ts-install.XXXXXX")"
  curl -fsSL https://tailscale.com/install.sh -o "$ts_install_sh" \
    || fail "could not download the Tailscale installer"
  got="$( { sha256sum "$ts_install_sh" 2>/dev/null || shasum -a 256 "$ts_install_sh" 2>/dev/null; } | cut -d' ' -f1)"
  if [ "$got" != "$TS_INSTALL_SHA256" ]; then
    echo "    [FAIL] installer digest $got != pinned $TS_INSTALL_SHA256" >&2
    echo "    [FAIL] The vendor script changed; review https://tailscale.com/install.sh" >&2
    fail "Tailscale installer digest mismatch"
  fi
  sh "$ts_install_sh" || fail "Tailscale installer failed"
  # Marker so uninstall knows this deploy installed it. A host that
  # already had Tailscale keeps no marker and is left alone.
  touch "$HOME/.rb-installed-tailscale"
  echo "    [OK] tailscale installed"
else
  echo "    [OK] tailscale already installed: $(tailscale version 2>/dev/null | head -1)"
fi

# Already joined? `tailscale up --auth-key` fails on a node that is
# already logged in, so check BackendState first and skip the join.
if sudo tailscale status --json 2>/dev/null \
  | python3 -c 'import json,sys; print(json.load(sys.stdin).get("BackendState",""))' 2>/dev/null \
  | grep -qx 'Running'; then
  echo "    [OK] tailscale already connected"
  exit 0
fi

# --- join the tailnet -----------------------------------------------------
# The key arrives staged, mode 0600, at the path the binding names.
key_file="${secrets_dir:+$secrets_dir/tailscale/auth_key}"
if [ -z "${key_file:-}" ] || [ ! -r "$key_file" ]; then
  echo "    [skip] no auth key staged; the node stays logged out"
  exit 0
fi

ts_key="$(mktemp "${TMPDIR:-/tmp}/.ts_key.XXXXXX")"
chmod 600 "$ts_key"
cat "$key_file" > "$ts_key"

up_args=()
while IFS= read -r flag; do
  [ -n "$flag" ] && up_args+=("$flag")
done < <(printf '%s\n' "${STRATUM_COMPONENT_UP_FLAGS:-}" | tr ',' '\n' | sed 's/^ *//;s/ *$//')

# --auth-key=file: reads the key from disk, so the key never appears in
# `tailscale up`'s own argv.
ts_login_out="$(mktemp "${TMPDIR:-/tmp}/rb-ts-login.XXXXXX")"
# The redirect is done by THIS shell, not by sudo: the login output file
# must stay owned by the invoking user so the EXIT trap can delete it.
# (ShellCheck SC2024 assumes the opposite intent; here it is correct.)
# shellcheck disable=SC2024
if ! sudo tailscale up "${up_args[@]}" --auth-key="file:$ts_key" > "$ts_login_out" 2>&1; then
  # Redact the key if the vendor echoed our invocation.
  sed -E 's/--auth-key=[^ ]*/--auth-key=***REDACTED***/g' "$ts_login_out" | tail -3 >&2
  fail "tailscale up failed"
fi
echo "    [OK] tailscale up succeeded"

# t3's pairing step writes a Serve mapping as the machine user, and tailscaled
# refuses that unless the user is the operator. Without this every fresh
# machine fails its t3 link with TailscaleOperatorRequiredError.
if ! sudo tailscale set --operator="$(id -un)" >/dev/null 2>&1; then
  fail "tailscale set --operator failed"
fi
