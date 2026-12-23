#!/usr/bin/env bash
# telemetry.sh - decide whether the T3 server sends product telemetry.
#
# Contract: $STRATUM_COMPONENT_TELEMETRY = off | on | unset (default off).
# Writes through the same ownership path install.sh uses for the bind
# address, so `stratum delete` removes the key again. The service env
# paths come from the caller: $SERVICE_ENV and $SERVICE_ENV_KEYS.
#
# WHY THIS EXISTS
#
# Upstream enables product analytics by default outside CI
# (AnalyticsService.ts: enabledAtStartup = !isCiEnvironment), and a
# stratum-provisioned VM has none of the CI variables, so every machine
# the kit provisions would send events to ingest.t3.codes unless the
# operator said otherwise. A fleet of unattended machines should not
# phone home by default, so the default here is off.
#
# THE VALUE
#
# AnalyticsService.ts reads the flag with effect's Config.Boolean, which
# accepts only "true" and "false". Any other word is an invalid value,
# the config falls back to "absent", and the server then uses its
# default - which outside CI is ON. So the value written into
# service.env is "true" or "false", never "on" or "off", even though
# upstream's other flag helper (otelEnvironment's flag()) does
# understand those words.
#
# Upstream reads the flag from the process environment, and service.env
# is the file its readServiceEnvironment merges into that environment:
# T3CODE_TELEMETRY_ENABLED is not one of the managed names it refuses
# (PATH, T3CODE_HOME, T3_BOOT_SERVICE_UNIT, T3_SERVICE_LAUNCHER_CONTEXT).

set -euo pipefail

fail() { echo "    [FAIL] $*" >&2; exit 1; }

# The service.env upstream actually reads: {T3CODE_HOME}/service.env, or
# ~/.t3/service.env when the operator set no base dir. The default has to
# agree with install.sh's: writing to $HOME/.t3/service.env while the
# operator set T3CODE_HOME puts the key in a file upstream never reads, so
# telemetry stays on behind an "[OK]" line.
SERVICE_ENV_DIR="${T3CODE_HOME:-$HOME/.t3}"
# Upstream expands a leading ~ before using the value, so T3CODE_HOME=~/t3
# means $HOME/t3 there. The script must agree.
case "$SERVICE_ENV_DIR" in
  "~") SERVICE_ENV_DIR="$HOME" ;;
  "~/"*) SERVICE_ENV_DIR="$HOME/${SERVICE_ENV_DIR#\~/}" ;;
esac
SERVICE_ENV="${SERVICE_ENV:-$SERVICE_ENV_DIR/service.env}"
SERVICE_ENV_KEYS="${SERVICE_ENV_KEYS:-$HOME/.rb-t3-service-env}"

TELEMETRY_KEY="T3CODE_TELEMETRY_ENABLED"

# set_owned writes a key this kit owns, so a later uninstall removes it.
# A key the operator set themselves is left alone: their value is not
# ours to replace or to remove.
set_owned() {
  local key="$1" value="$2"
  # A service.env whose last line has no newline would get the key
  # glued onto the operator's last value, and readServiceEnvironment
  # would never see it. install.sh guards the same way.
  ensure_trailing_newline "$SERVICE_ENV"
  # The ownership file gets the key appended too, and the same hazard
  # applies there: a key glued onto the previous entry never matches
  # `grep -qx`, so the kit stops recognising it as its own and can no
  # longer remove it. Telemetry would stay ON after `unset`.
  ensure_trailing_newline "$SERVICE_ENV_KEYS"
  if grep -qx "$key" "$SERVICE_ENV_KEYS" 2>/dev/null; then
    if [ -f "$SERVICE_ENV" ] && grep -q "^${key}=" "$SERVICE_ENV"; then
      sed -i "s|^${key}=.*|${key}=${value}|" "$SERVICE_ENV"
    else
      printf '%s=%s\n' "$key" "$value" >> "$SERVICE_ENV"
    fi
    echo "    [OK] $key=$value in service.env"
    return 0
  fi
  if [ -f "$SERVICE_ENV" ] && grep -q "^${key}=" "$SERVICE_ENV"; then
    # The key is in service.env but not in the keys file, so the
    # operator set it. Reporting success here would leave telemetry
    # ON while the log says the fleet owns it. Say what was found and
    # what was asked for, and let the operator decide.
    local found
    # The EFFECTIVE assignment, not the first one. systemd and
    # readServiceEnvironment both resolve a duplicated key last-wins, so
    # the first assignment in the file is not the value the server
    # actually sees. Reading the first match would report "already set
    # to the requested value, left as is" while the effective value was
    # the other one - telemetry left on behind a success line.
    found="$(grep "^${key}=" "$SERVICE_ENV" | tail -1 | cut -d= -f2- || true)"
    if [ "$found" = "$value" ]; then
      # The operator's value already IS the value the fleet asked for,
      # so there is nothing to change and nothing to disagree about.
      # Failing here would abort the whole install over a key that is
      # already correct.
      echo "    [..] $key is already set in service.env to '$found' by the operator, left as is"
      return 0
    fi
    echo "    [!!] $key is already set in service.env to '$found' and is not owned by stratum;"
    echo "         the fleet asked for '$value'. Fix service.env by hand, or remove the key"
    echo "         and re-apply to let stratum own it."
    return 1
  fi
  printf '%s=%s\n' "$key" "$value" >> "$SERVICE_ENV"
  printf '%s\n' "$key" >> "$SERVICE_ENV_KEYS"
  echo "    [OK] $key=$value in service.env"
}

# ensure_trailing_newline makes sure a file ends with a newline, so an
# append cannot be glued onto its last line.
ensure_trailing_newline() {
  local file="$1"
  [ -f "$file" ] || return 0
  [ -s "$file" ] || return 0
  if [ "$(tail -c 1 "$file" | wc -l)" -eq 0 ]; then
    printf '\n' >> "$file"
  fi
}

# remove_owned drops a key this kit owns. A key the operator set is
# left alone.
remove_owned() {
  local key="$1"
  if ! grep -qx "$key" "$SERVICE_ENV_KEYS" 2>/dev/null; then
    if [ -f "$SERVICE_ENV" ] && grep -q "^${key}=" "$SERVICE_ENV"; then
      echo "    [..] $key already set in service.env by the operator, left as is"
    else
      echo "    [..] $key not set, nothing to remove"
    fi
    return 0
  fi
  if [ -f "$SERVICE_ENV" ] && grep -q "^${key}=" "$SERVICE_ENV"; then
    sed -i "/^${key}=/d" "$SERVICE_ENV"
  fi
  grep -vx "$key" "$SERVICE_ENV_KEYS" > "$SERVICE_ENV_KEYS.tmp" || true
  mv "$SERVICE_ENV_KEYS.tmp" "$SERVICE_ENV_KEYS"
  echo "    [OK] removed stratum's $key from service.env; upstream's default applies"
}

telemetry="${STRATUM_COMPONENT_TELEMETRY:-off}"
case "$telemetry" in
  off)
    set_owned "$TELEMETRY_KEY" false
    ;;
  on)
    set_owned "$TELEMETRY_KEY" true
    ;;
  unset)
    # "unset" means "leave upstream's default in place". On a host where
    # an earlier deploy already wrote the key, that means removing the
    # key stratum owns - otherwise the old value would keep deciding the
    # flag and "unset" would be a lie.
    remove_owned "$TELEMETRY_KEY"
    ;;
  *)
    fail "STRATUM_COMPONENT_TELEMETRY is \"$telemetry\"; it must be one of: off, on, unset"
    ;;
esac
