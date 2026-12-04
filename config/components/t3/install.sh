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

# --- systemd user unit ----------------------------------------------------
mkdir -p "$HOME/.config/systemd/user"

# ExecStart names the binary that was actually installed, and PATH is set
# for the service: a user unit starts with a minimal PATH, so provider
# CLIs (pi, node) under the user's home would be invisible to the T3
# server it launches.
t3_bin="$(command -v t3)"
unit_path="$HOME/.local/bin:/usr/local/bin:/usr/bin:/bin"

serve_flags="${STRATUM_COMPONENT_SERVE_FLAGS:-}"
serve_args=""
while IFS= read -r flag; do
  [ -n "$flag" ] && serve_args="$serve_args $flag"
done < <(printf '%s\n' "$serve_flags" | tr ',' '\n' | sed 's/^ *//;s/ *$//')

cat <<EOF > "$HOME/.config/systemd/user/t3code.service"
[Unit]
Description=T3 Code Headless Server
After=network.target

[Service]
Type=simple
Environment=PATH=$unit_path
ExecStart=$t3_bin serve --host 127.0.0.1 --port 3773$serve_args
Restart=on-failure
RestartSec=5

[Install]
WantedBy=default.target
EOF

# Neither of these is best-effort: without them the unit is not loaded
# and not running, and a swallowed failure would report a working T3
# server.
systemctl --user daemon-reload || fail "systemctl --user daemon-reload failed; the t3code unit is not loaded"
systemctl --user enable --now t3code || fail "could not enable the t3code service"
# A unit left enabled but crash-looping (its ExecStart pointed at a
# binary that was reinstalled) is not restarted by `enable --now`: it is
# already "active" as far as systemd is concerned. Restart it so the
# new ExecStart takes effect.
systemctl --user restart t3code || fail "could not restart the t3code service"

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
