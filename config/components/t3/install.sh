#!/usr/bin/env bash
# services/t3/install.sh - install T3 Code and run `t3 serve` as a
# systemd user service.
#
# Contract: $1 = version; STRATUM_COMPONENT_* env; $STRATUM_SECRETS_DIR staged
# secrets. Idempotent.

set -euo pipefail

# shellcheck disable=SC2034  # part of the install contract: the kit
# passes the upstream version as $1. Scripts that do not pin it may
# ignore it.
version="${1:-latest}"
fail() { echo "    [FAIL] $*" >&2; exit 1; }

export PATH="$HOME/.local/bin:$PATH"

t3_installed_by_us=false
# A launcher without its runtime is a broken install, not an install: the
# t3 installer writes ~/.local/bin/t3 as a wrapper pointing into
# ~/.t3/runtime/versions/<v>/. A previous uninstall that removed the
# runtime but left the wrapper would make `command -v t3` succeed while
# every run of it exits 127, and the service would crash-loop.
t3_present=false
if command -v t3 >/dev/null 2>&1; then
  if t3 --version >/dev/null 2>&1; then
    t3_present=true
  else
    echo "    [repair] t3 is present but does not run; reinstalling it"
    rm -f "$HOME/.local/bin/t3"
    rm -rf "$HOME/.t3"
  fi
fi

if [ "$t3_present" != true ]; then
  # Install only what was actually downloaded: piping a failed `curl`
  # into `bash` runs an empty script and exits 0, so the deploy would
  # go on believing T3 was installed.
  installer="$(curl -fsSL https://t3.codes/install.sh 2>/dev/null || true)"
  [ -n "$installer" ] || fail "could not download the T3 installer from https://t3.codes"
  printf '%s\n' "$installer" | bash
  export PATH="$HOME/.local/bin:$PATH"
  t3_installed_by_us=true
fi

command -v t3 >/dev/null 2>&1 || fail "t3 is not on PATH after the install; see https://t3.codes"
# The launcher existing is not the program working: run it.
t3 --version >/dev/null 2>&1 || fail "t3 is on PATH but does not run; see https://t3.codes"
echo "    [OK] t3 installed: $(t3 --version 2>/dev/null | head -1)"

if [ "$t3_installed_by_us" = true ]; then
  # Ownership marker: uninstall removes ~/.t3 and the launcher only when
  # this file is present, so a pre-existing t3 survives.
  printf 't3\n' > "$HOME/.rb-installed-t3"
fi

# --- systemd user service (upstream-owned) -------------------------------
#
# Upstream T3 owns the t3code.service unit: `t3 service install`, `t3 up`
# and `t3 update` all render and write it from the same template. Writing
# our own unit at the same path meant two writers with two different
# templates, and `t3 service status` reported "needs an update or repair"
# forever because the on-disk unit never matched upstream's. See issue #28.
#
# The bind address and port go in {T3CODE_HOME}/service.env, which is the
# file upstream's `readServiceEnvironment` reads: it joins the base dir
# with SERVICE_ENV_FILE ("service.env"), and the base dir is T3CODE_HOME
# when set, else ~/.t3. The state directory ~/.t3/userdata is a
# different thing - it holds settings.json and the database - and
# upstream never looks for service.env there. PATH cannot go into
# service.env either (it is a managed name upstream refuses), so
# provider CLI visibility comes from a systemd drop-in under the unit's
# .d directory.

# Remove the hand-written unit a previous version of this script left
# behind, so `t3 service install` can write its own template without
# tripping over ours.
if [ -f "$HOME/.config/systemd/user/t3code.service" ]; then
  if grep -q 'stratum' "$HOME/.config/systemd/user/t3code.service" 2>/dev/null; then
    rm -f "$HOME/.config/systemd/user/t3code.service"
    echo "    [..] removed the stratum-written t3code.service"
  fi
fi

# Write the bind config upstream reads. Only set the keys that are not
# already present, so a host that has been configured by hand keeps its
# values.
#
# The base dir, not the state dir. Upstream reads {baseDir}/service.env
# and the base dir is T3CODE_HOME when the operator set it, else ~/.t3.
# Writing to ~/.t3/userdata/service.env put the file where upstream
# never looked, so T3CODE_HOST and T3CODE_PORT were silently ignored
# while the apply log printed "[OK] ... in service.env". See issue #72.
SERVICE_ENV_DIR="${T3CODE_HOME:-$HOME/.t3}"
# Upstream expands a leading ~ before using the value (its
# expandHomePath), so T3CODE_HOME=~/t3 means $HOME/t3 there. The script
# must agree: a literal "~" directory in the working directory would be a
# different path from the one upstream reads.
case "$SERVICE_ENV_DIR" in
  "~") SERVICE_ENV_DIR="$HOME" ;;
  "~/"*) SERVICE_ENV_DIR="$HOME/${SERVICE_ENV_DIR#\~/}" ;;
esac
SERVICE_ENV="$SERVICE_ENV_DIR/service.env"
# The ownership list: the keys this kit wrote into service.env. A key the
# operator already had is not on it, so the uninstall never removes it.
SERVICE_ENV_KEYS="$HOME/.rb-t3-service-env"
mkdir -p "$SERVICE_ENV_DIR"

# Migrate a host provisioned before the path fix (issue #72). Such a host
# has stratum-owned keys in the OLD location, ~/.t3/userdata/service.env,
# and the ownership list still names them. Upstream never read that file,
# so those keys were inert; leaving them behind means two files claim to
# hold the same key and a later operator edit to the old one silently
# does nothing.
#
# This runs BEFORE the marker-consistency check below, because that check
# deletes the ownership list when the new file is absent - and on a
# legacy host the new file IS absent. Deleting the list first would
# destroy the record of which keys are ours, and with it the migration.
#
# The keys move, not the whole file: the old file may also hold keys the
# operator owns, and those stay where upstream will not read them. Only
# the keys on the ownership list are ours to move.
LEGACY_SERVICE_ENV="$HOME/.t3/userdata/service.env"
if [ -f "$LEGACY_SERVICE_ENV" ] && [ -f "$SERVICE_ENV_KEYS" ]; then
  moved=0
  while IFS= read -r key; do
    [ -n "$key" ] || continue
    if grep -q "^${key}=" "$LEGACY_SERVICE_ENV" 2>/dev/null; then
      # The new file may already hold the key (from a deploy that
      # already ran with the corrected path). Do not overwrite it: the
      # newer file is the one upstream reads, and its value is the
      # effective one.
      if ! { [ -f "$SERVICE_ENV" ] && grep -q "^${key}=" "$SERVICE_ENV"; }; then
        # The new file may end without a newline - a hand-edited file
        # often does - and appending onto that line would glue the
        # migrated key onto the operator's last value. The key would
        # then not be at the start of a line, so set_service_env would
        # not see it and would append a second copy. A newline goes in
        # first when the file does not end with one.
        if [ -s "$SERVICE_ENV" ] && [ "$(tail -c 1 "$SERVICE_ENV" | wc -l)" -eq 0 ]; then
          printf '\n' >> "$SERVICE_ENV"
        fi
        grep -m1 "^${key}=" "$LEGACY_SERVICE_ENV" >> "$SERVICE_ENV"
      fi
      sed -i "/^${key}=/d" "$LEGACY_SERVICE_ENV"
      moved=$((moved + 1))
    fi
  done < "$SERVICE_ENV_KEYS"
  # The legacy file goes only when it holds nothing but what we removed.
  if [ "$moved" -gt 0 ] && ! grep -q '[^[:space:]]' "$LEGACY_SERVICE_ENV" 2>/dev/null; then
    rm -f "$LEGACY_SERVICE_ENV"
    echo "    [OK] moved stratum's service.env keys to $SERVICE_ENV (issue #72)"
  elif [ "$moved" -gt 0 ]; then
    echo "    [OK] moved stratum's service.env keys to $SERVICE_ENV; left the operator's own keys in $LEGACY_SERVICE_ENV"
  fi
fi

# A marker without the file it describes owns nothing: the values it
# recorded are gone, so the list starts empty and this deploy rebuilds it.
if [ ! -f "$SERVICE_ENV" ] && [ -f "$SERVICE_ENV_KEYS" ]; then
  rm -f "$SERVICE_ENV_KEYS"
fi

set_service_env() {
  local key="$1" value="$2"
  if grep -qx "$key" "$SERVICE_ENV_KEYS" 2>/dev/null; then
    # We added this key on an earlier deploy, so the value in service.env
    # is ours and updating it is ours to do. Replace the line in place.
    if [ -f "$SERVICE_ENV" ] && grep -q "^${key}=" "$SERVICE_ENV"; then
      sed -i "s|^${key}=.*|${key}=${value}|" "$SERVICE_ENV"
    else
      # The file or the key is gone even though we still own it, so put
      # it back. Appending keeps the other keys in the file; writing it
      # would drop them.
      printf '%s=%s\n' "$key" "$value" >> "$SERVICE_ENV"
    fi
    echo "    [OK] $key=$value in service.env"
    return 0
  fi
  if [ -f "$SERVICE_ENV" ] && grep -q "^${key}=" "$SERVICE_ENV"; then
    # The host already has this key, so it is the operator's value and not
    # ours to replace or to remove later. Record nothing for it.
    echo "    [..] $key already set in service.env, left as is"
    return 0
  fi
  printf '%s=%s\n' "$key" "$value" >> "$SERVICE_ENV"
  # Ownership marker: uninstall removes a key only when it is listed here,
  # so a value that was already present before this deploy survives.
  printf '%s\n' "$key" >> "$SERVICE_ENV_KEYS"
  echo "    [OK] $key=$value in service.env"
}

set_service_env T3CODE_HOST 127.0.0.1
set_service_env T3CODE_PORT 3773

# Telemetry: upstream enables product analytics by default outside CI, so
# every machine the kit provisions would send events unless the operator
# said otherwise. The decision and the upstream evidence are in
# telemetry.sh; the ownership path it uses is the same one the bind
# address above uses, so `stratum delete` removes the key again.
SERVICE_ENV="$SERVICE_ENV" SERVICE_ENV_KEYS="$SERVICE_ENV_KEYS" \
  bash "$(dirname "$0")/telemetry.sh"

# PATH drop-in: a user unit starts with a minimal PATH, so provider CLIs
# (pi, node) under the user's home would be invisible to the T3 server it
# launches. Upstream's unit does not set PATH and refuses it in
# service.env, so this is the only place it can go.
#
# T3CODE_HOME goes in the same drop-in, and only when the deploy shell
# had one. The unit does not inherit the deploying shell's environment,
# and upstream resolves its base dir from T3CODE_HOME in its own
# process environment: a unit that does not see the T3CODE_HOME the
# deploy shell had reads ~/.t3/service.env, while the script writes
# $T3CODE_HOME/service.env - the same silent loss of the bind config
# that issue #72 was about. With the value in the drop-in, the unit
# reads the file the script wrote.
DROPIN_DIR="$HOME/.config/systemd/user/t3code.service.d"
DROPIN="$DROPIN_DIR/stratum.conf"
mkdir -p "$DROPIN_DIR"
{
  echo "[Service]"
  echo "Environment=PATH=$HOME/.local/bin:/usr/local/bin:/usr/bin:/bin"
  if [ -n "${T3CODE_HOME:-}" ]; then
    # systemd quotes the value, so a path with a space in it survives.
    printf 'Environment="T3CODE_HOME=%s"\n' "$SERVICE_ENV_DIR"
  fi
} > "$DROPIN"
echo "    [OK] PATH drop-in at $DROPIN"

# Let upstream install and start the service. This renders the unit from
# its own template, pins the runtime, and writes service-state.json - the
# things `t3 service status` checks.
systemctl --user daemon-reload || fail "systemctl --user daemon-reload failed; the t3code unit is not loaded"
if t3 service install; then
  echo "    [OK] t3 service installed by upstream"
else
  fail "t3 service install failed; the t3code service is not running"
fi

# --- browser host setup ------------------------------------------------------
#
# The browser's host support - the AppArmor profile, the libraries and
# fonts, and the launch check that proves the sandbox actually starts -
# lives in browser-setup.sh, so this file stays under the per-file size
# budget. It is best-effort: a host without passwordless sudo still gets a
# working T3 server, just without the browser.
bash "$(dirname "$0")/browser-setup.sh"

# Lingering lets user services run without a login session. The marker
# records that the deploy is what turned it on, so uninstall can put it
# back; a host that already lingered keeps lingering.
if [ "$(loginctl show-user "$USER" -p Linger --value 2>/dev/null || echo unknown)" != "yes" ]; then
  if linger_err="$(sudo loginctl enable-linger "$USER" 2>&1)"; then
    : > "$HOME/.rb-enabled-linger"
  else
    echo "    [WARN] could not enable lingering; the t3code service stops at logout: $linger_err" >&2
  fi
fi

# Tailscale Serve config is denied unless this user is a node operator.
# `t3 pair --tailscale` calls `tailscale serve` as the user, so grant the
# operator role once or pairing fails with "serve config denied".
if command -v tailscale >/dev/null 2>&1; then
  if sudo -n tailscale set --operator="$USER" 2>/dev/null; then
    echo "    [OK] tailscale operator set for $USER"
  else
    echo "    [WARN] could not set tailscale operator; 't3 pair --tailscale' will fail" >&2
  fi
fi

# Enable the Labs "Linked environments" gate in the target's settings.
# Without this, the peer refuses to register a client with "Linked
# environments is off on that machine" - a settings-file flag, not a human
# approval. See docs/design/proposals/headless-pairing.md section "Two things block
# the link". Write-then-rename so a crash mid-dump cannot leave a
# truncated settings.json behind.
#
# The state dir follows the base dir, not the home dir. Upstream reads
# {baseDir}/userdata/settings.json and the base dir is T3CODE_HOME when
# the operator set one, else ~/.t3. Writing to a hardcoded
# $HOME/.t3/userdata put the file where upstream never looked when
# T3CODE_HOME was set: the install printed "[OK]" and the machine stayed
# on upstream's full-access default with no approval gate. The same
# silent loss the service.env path fix was about (issue #72).
#
# The base dir is SERVICE_ENV_DIR, already resolved and expanded above
# from T3CODE_HOME with the same ~ handling upstream applies.
SETTINGS_DIR="$SERVICE_ENV_DIR/userdata"
SETTINGS="$SETTINGS_DIR/settings.json"
if [ -d "$SETTINGS_DIR" ] || mkdir -p "$SETTINGS_DIR" 2>/dev/null; then
  python3 - "$SETTINGS" <<'PY'
import json, os, sys, tempfile

path = sys.argv[1]
try:
    with open(path) as fh:
        settings = json.load(fh)
    if not isinstance(settings, dict):
        settings = {}
except (OSError, ValueError):
    settings = {}

was_off = not settings.get("linkedEnvironmentsEnabled")
settings["linkedEnvironmentsEnabled"] = True

try:
    mode = os.stat(path).st_mode & 0o777
except OSError:
    mode = 0o600

fd, tmp = tempfile.mkstemp(dir=os.path.dirname(path), prefix=".settings-", suffix=".tmp")
try:
    with os.fdopen(fd, "w") as fh:
        json.dump(settings, fh, indent=2)
        fh.write("\n")
    try:
        os.chmod(tmp, mode)
    except OSError:
        pass
    os.replace(tmp, path)
    if was_off:
        print('    [OK] enabled Labs "Linked environments" in settings.json')
except BaseException:
    try:
        os.unlink(tmp)
    except OSError:
        pass
    raise
PY
else
  echo "    [WARN] could not create $SETTINGS_DIR; skipping the Labs gate" >&2
fi

# The server's default agent permission mode; the decision and the
# upstream evidence are in permission-mode.sh.
STRATUM_T3_SETTINGS_DIR="$SETTINGS_DIR" \
  bash "$(dirname "$0")/permission-mode.sh"

# Enable provider instances listed in enable_providers when their CLI is
# present. T3 Code disables several providers by default (pi, opencode,
# antigravity, cursor, fx, kiro, muse); without an explicit enabled flag
# the orchestrator refuses to launch them. See
# DEFAULT_DISABLED_PROVIDER_DRIVERS in the T3 Code server source.
#
# STRATUM_COMPONENT_ENABLE_PROVIDERS is either a comma-separated list of
# driver names (e.g. "pi" or "pi,claudeAgent") or a JSON array whose
# entries are driver names or tables with a driver and an environment
# array. The table form carries per-machine provider environment (issue
# #82): a custom endpoint, an API key staged as a secret, a second
# account's config dir. provider-env.py does the merge.
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
enable_providers="${STRATUM_COMPONENT_ENABLE_PROVIDERS:-}"
if [ -n "$enable_providers" ] && [ -d "$SETTINGS_DIR" ]; then
  python3 "$SCRIPT_DIR/provider-env.py" "$SETTINGS"
elif [ -n "$enable_providers" ]; then
  echo "    [WARN] $SETTINGS_DIR does not exist; skipping enable_providers" >&2
fi

# Fleet-wide model/favorite settings (issue #92). settings-converge.py
# writes only an allowlist of keys and leaves everything else alone.
#
# A declaration that cannot be converged FAILS the install. It used to
# be a warning: the fleet declared settings, the settings directory was
# not there, the converge was skipped, and the deploy reported success
# with the declared settings never applied. An unsupported key - one
# that is not fleet-owned - would then deploy without ever being
# validated, because the validation is the converge.
if [ -n "${STRATUM_COMPONENT_SETTINGS:-}" ]; then
  # An EMPTY declaration declares nothing, so it needs no settings
  # directory and fails nothing. Only a declaration with something in
  # it has to be converged.
  fleet_declares_something=0
  if python3 -c 'import json,sys
try:
    d = json.loads(sys.argv[1])
except Exception:
    sys.exit(1)
sys.exit(0 if isinstance(d, dict) and d else 1)' "$STRATUM_COMPONENT_SETTINGS"; then
    fleet_declares_something=1
  fi
  if [ "$fleet_declares_something" -eq 1 ] && [ ! -d "$SETTINGS_DIR" ]; then
    echo "    [FAIL] $SETTINGS_DIR does not exist, so the declared fleet settings cannot be converged" >&2
    fail "the declared fleet settings were not applied"
  fi
  if [ -d "$SETTINGS_DIR" ]; then
    STRATUM_T3_BASE_DIR="$SERVICE_ENV_DIR" \
      python3 "$SCRIPT_DIR/settings-converge.py" "$SETTINGS"
  fi
fi

# Remember the base dir the fleet settings were written into, at a path
# the uninstall can always find.
#
# The uninstall resolves the base dir from the systemd drop-in, and the
# install resolves it from the environment, and the two can disagree.
# When they do, the uninstall cleans up the drop-in's directory and the
# fleet value stays in the install's directory - including any resolved
# credential - and the run reports success.
#
# The ownership marker names the right directory, but the marker sits
# NEXT TO the settings it describes, so the uninstall has to find that
# settings file before it can read the marker that would have told it
# where to look. The pointer breaks the circle: it is at a fixed path
# under $HOME, and it names the base dir the marker is in.
#
# The pointer holds a LIST, one base dir per line, because it is
# overwritten on every install and a single line loses the old one. If
# T3CODE_HOME moves, or a later deploy declares no fleet settings at
# all, the previous base dir was the only pointer to the settings (and
# any resolved credential) that were written there. The uninstall then
# searched the new base, found nothing, and printed success while the
# old settings stayed on disk. Every base dir the kit has written fleet
# settings into is kept until the uninstall clears them.
#
# The list itself lives in fleet-base-dir.sh, so the install and the
# uninstall cannot disagree about the format or the path.
if [ -f "$SERVICE_ENV_DIR/userdata/.stratum-owned-settings" ]; then
  bash "$SCRIPT_DIR/fleet-base-dir.sh" record "$SERVICE_ENV_DIR"
fi

# The server read settings.json when it started, which was before the
# blocks above wrote it. The permission mode, the provider enablement and
# the fleet settings would then never reach the running server while the
# install reports [OK]. Restart it once, here, so the deploy applies
# what it converged.
#
# restart.sh is the same script the kit runs when a component
# invalidates this one, so a host with no systemctl or no unit is
# skipped rather than failed - there is nothing to restart there.
bash "$SCRIPT_DIR/restart.sh" || fail "could not restart the t3code service; the converged settings would not reach the server"

# Register the declared project. project.sh no-ops when the machine does
# not declare project_path, and converges idempotently when it does:
# upstream `t3 serve` never auto-bootstraps a project, so without this a
# provisioned host serves nothing.
bash project.sh
