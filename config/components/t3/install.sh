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
# The server's built-in browser downloads a headless Chromium on first
# use, and Chrome's sandbox needs the host to allow it. On Ubuntu 23.10+
# and minimal containers the host blocks unprivileged user namespaces,
# so the browser cannot start until an AppArmor profile is installed -
# upstream's `sudo t3 browser setup` does that and installs the
# libraries and fonts the browser needs.
#
# Without this the failure is lazy: the apply succeeds, the environment
# reports reachable, and the breakage only shows the first time someone
# opens a browser tab.
#
# This is best-effort, like the linger and operator grants below: a host
# without passwordless sudo still gets a working T3 server, just without
# the browser. The warning is loud because the failure is invisible
# otherwise.
#
# The step is bounded. `t3 browser setup` runs `apt-get update` and
# `apt-get install` for the browser's libraries and fonts, which on a
# fresh host with a slow mirror can outlive the origin exec timeout
# (STRATUM_ORIGIN_EXEC_TIMEOUT, 600s by default). A timeout kills the
# exec and the whole apply with it, so the command gets its own ceiling
# and the apply carries on without the browser. The step is idempotent,
# so an operator can re-run it, and the probe reports the outcome.
#
# The ceiling is derived from the run's own exec timeout rather than
# hard-coded: STRATUM_ORIGIN_EXEC_TIMEOUT is operator-configurable, and a
# fixed 300 above it would let the outer exec fire first and kill the
# whole apply, which is exactly what this ceiling exists to prevent.
# Half the budget leaves room for the rest of the apply.
#
# `timeout` is GNU coreutils. The host is Linux in practice, but a host
# without it runs the step unbounded rather than not at all - the exec
# timeout is still the outer bound.
#
# `sudo env "PATH=$PATH"` keeps the user's PATH, so the setup finds the
# t3 the kit installed rather than a different one in root's PATH. This is
# what upstream itself prints when the CLI is not in a root directory.
browser_budget="${STRATUM_ORIGIN_EXEC_TIMEOUT:-600}"
case "$browser_budget" in
  ''|*[!0-9]*) browser_budget=600 ;;
esac
# Half the budget, and never more than 300: a long apt run is a mirror
# problem, not something to wait out inside a deploy. The 10# prefix
# forces base 10: a value like 08 is a valid decimal timeout but an
# invalid octal one, and $(( )) would refuse it and abort the script.
browser_budget=$((10#$browser_budget / 2))
[ "$browser_budget" -gt 300 ] && browser_budget=300
[ "$browser_budget" -lt 1 ] && browser_budget=1
if command -v timeout >/dev/null 2>&1; then
  browser_cmd=(timeout "$browser_budget" sudo -n env "PATH=$PATH" t3 browser setup)
else
  browser_cmd=(sudo -n env "PATH=$PATH" t3 browser setup)
fi
if browser_out="$("${browser_cmd[@]}" 2>&1)"; then
  echo "    [OK] browser host setup done"
else
  browser_rc=$?
  echo "    [WARN] 'sudo t3 browser setup' did not complete on this host (exit $browser_rc): $browser_out" >&2
  echo "    [WARN] the server's built-in browser will fail to start until it is run" >&2
fi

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
# approval. See docs/design/headless-pairing.md section "Two things block
# the link". Write-then-rename so a crash mid-dump cannot leave a
# truncated settings.json behind.
SETTINGS_DIR="$HOME/.t3/userdata"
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

# Enable provider instances listed in enable_providers when their CLI is
# present. T3 Code disables several providers by default (pi, opencode,
# antigravity, cursor, fx, kiro, muse); without an explicit enabled flag
# the orchestrator refuses to launch them. See
# DEFAULT_DISABLED_PROVIDER_DRIVERS in the T3 Code server source.
#
# STRATUM_COMPONENT_ENABLE_PROVIDERS is a comma-separated list of driver
# names (e.g. "pi" or "pi,claudeAgent"). The default instance id is the
# driver name itself. Merge into existing providerInstances without
# touching other providers' settings.
enable_providers="${STRATUM_COMPONENT_ENABLE_PROVIDERS:-}"
if [ -n "$enable_providers" ] && [ -d "$SETTINGS_DIR" ]; then
  python3 - "$SETTINGS" "$enable_providers" <<'PY'
import json, os, sys, tempfile

path = sys.argv[1]
providers_raw = sys.argv[2]
# Map driver names to the CLI command used for the presence check.
# Most drivers share the name; claudeAgent's CLI is `claude`.
cli_for = {
    "claudeAgent": "claude",
}

try:
    with open(path) as fh:
        settings = json.load(fh)
    if not isinstance(settings, dict):
        settings = {}
except (OSError, ValueError):
    settings = {}

instances = settings.setdefault("providerInstances", {})
if not isinstance(instances, dict):
    instances = {}
    settings["providerInstances"] = instances

import shutil
changed = []
for prov in providers_raw.split(","):
    prov = prov.strip()
    if not prov:
        continue
    cli = cli_for.get(prov, prov)
    if shutil.which(cli) is None:
        print(f'    [SKIP] {prov}: CLI "{cli}" not on PATH', file=sys.stderr)
        continue
    existing = instances.get(prov)
    if not isinstance(existing, dict):
        existing = {"driver": prov}
        instances[prov] = existing
    # Respect an explicit enabled=false set by the user; only flip when
    # absent or already true. The default for disabled drivers is false,
    # so absence means disabled.
    if existing.get("enabled") is False:
        print(f'    [SKIP] {prov}: enabled=false already set', file=sys.stderr)
        continue
    if existing.get("enabled") is True:
        continue
    existing["enabled"] = True
    # Ensure driver field is present and correct.
    existing["driver"] = prov
    changed.append(prov)

if changed:
    mode = 0o600
    try:
        mode = os.stat(path).st_mode & 0o777
    except OSError:
        pass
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
        for prov in changed:
            print(f'    [OK] enabled provider instance "{prov}" in settings.json')
    except BaseException:
        try:
            os.unlink(tmp)
        except OSError:
            pass
        raise
PY
elif [ -n "$enable_providers" ]; then
  echo "    [WARN] $SETTINGS_DIR does not exist; skipping enable_providers" >&2
fi

# Register the declared project. project.sh no-ops when the machine does
# not declare project_path, and converges idempotently when it does:
# upstream `t3 serve` never auto-bootstraps a project, so without this a
# provisioned host serves nothing.
bash project.sh
