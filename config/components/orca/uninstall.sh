#!/usr/bin/env bash
# Uninstall Orca headless server.
#
# Removes the systemd user service (if installed) and the orca-ide binary.
set -euo pipefail

bin="$HOME/.local/bin/orca-ide"
unit="orca-serve.service"

if [ -x "$bin" ]; then
  echo "    [..] stopping Orca service"
  "$bin" serve service stop >/dev/null 2>&1 || true

  # The service is optional (service = false), so an absent unit is not
  # a failure. Ask systemd (or the unit file) whether it exists: if it
  # does, a failed uninstall must stop the teardown before the binary
  # is removed, otherwise the unit stays registered and points at a
  # deleted executable.
  load_state="$(systemctl --user show --property=LoadState --value "$unit" 2>/dev/null || true)"
  unit_file="$HOME/.config/systemd/user/$unit"
  if [ "$load_state" = "not-found" ] || { [ -z "$load_state" ] && [ ! -f "$unit_file" ]; }; then
    echo "    [SKIP] $unit is not installed"
  elif ! out="$("$bin" serve service uninstall 2>&1)"; then
    if [ -n "$out" ]; then
      printf '%s\n' "$out" >&2
    fi
    echo "    [FAIL] could not uninstall $unit; the binary was left in place" >&2
    exit 1
  fi
fi

if [ -f "$bin" ]; then
  rm -f "$bin"
  echo "    [OK] removed ~/.local/bin/orca-ide"
else
  echo "    [SKIP] orca-ide not found in ~/.local/bin"
fi
