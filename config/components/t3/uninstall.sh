#!/usr/bin/env bash
# services/t3/uninstall.sh - stop and remove the T3 Code server.
#
# Contract: $1 = version; STRATUM_COMPONENT_* env; $STRATUM_SECRETS_DIR staged
# secrets. Idempotent.

set -euo pipefail

fail() { echo "    [FAIL] $*" >&2; exit 1; }

# Only remove what this kit installed.
if [ ! -f "$HOME/.rb-installed-t3" ]; then
  echo "    [skip] t3 was not installed by this kit; leaving it alone"
else
  export PATH="$HOME/.local/bin:$PATH"
  systemctl --user disable --now t3code >/dev/null 2>&1 || true
  rm -f "$HOME/.config/systemd/user/t3code.service"
  systemctl --user daemon-reload >/dev/null 2>&1 || true
  # The launcher (~/.local/bin/t3) is a wrapper into the runtime under
  # ~/.t3. Leaving it behind makes the next apply believe t3 is
  # installed, and every run of it exits 127.
  rm -f "$HOME/.local/bin/t3"
  rm -rf "$HOME/.t3"
  rm -f "$HOME/.rb-installed-t3"
  echo "    [OK] t3 removed"
fi

# Lingering is only turned off if this deploy turned it on.
if [ -f "$HOME/.rb-enabled-linger" ]; then
  sudo loginctl disable-linger "$USER" >/dev/null 2>&1 || true
  rm -f "$HOME/.rb-enabled-linger"
  echo "    [OK] lingering disabled"
fi

# The PATH drop-in is stratum's, at a stratum-specific path. Remove it
# whether or not stratum installed t3, since a pre-existing t3 would have
# gotten the drop-in on the next apply.
DROPIN="$HOME/.config/systemd/user/t3code.service.d/stratum.conf"
if [ -f "$DROPIN" ]; then
  rm -f "$DROPIN"
  systemctl --user daemon-reload >/dev/null 2>&1 || true
  echo "    [OK] removed the PATH drop-in"
fi

# The browser host setup (install.sh runs `t3 browser setup`) leaves
# root-owned state on the host: an AppArmor profile under /etc/apparmor.d
# that relaxes the user-namespace restriction for the headless shell, plus
# apt packages for the browser's libraries and fonts.
#
# The AppArmor profile is undone. It changes the host's security posture,
# so leaving it behind after an uninstall means the host is not the host
# the operator had before the deploy.
#
# The apt packages are NOT removed. They are shared system libraries
# (libnss3, libgbm, fonts) that other software on the host may use, and
# removing them could break things the deploy never touched. Only the
# security-relevant state is reverted.
APPARMOR_PROFILE="/etc/apparmor.d/t3-chrome-headless-shell"
if [ -f "$APPARMOR_PROFILE" ]; then
  # Unload BEFORE removing the file: apparmor_parser -R reads the
  # profile out of that path to know which profiles to remove, so with
  # the file already gone it exits non-zero with "file not found" and
  # the loaded policy stays in the kernel. A host would keep the
  # relaxed restriction until reboot.
  if ! sudo apparmor_parser -R "$APPARMOR_PROFILE" >/dev/null 2>&1; then
    echo "    [WARN] could not unload $APPARMOR_PROFILE; the kernel may keep the relaxed user-namespace restriction until reboot" >&2
  fi
  if sudo rm -f "$APPARMOR_PROFILE" 2>/dev/null; then
    echo "    [OK] removed the t3 browser AppArmor profile"
  else
    echo "    [WARN] could not remove $APPARMOR_PROFILE; the host keeps the relaxed user-namespace restriction" >&2
  fi
fi

# service.env is upstream's file; only remove the keys stratum added, and
# only when nothing else is in the file.
#
# The ownership list is what makes that safe: install.sh records a key
# there only when it wrote the key itself. A key the operator already had
# with the same value is not on the list, so it survives the uninstall.
SERVICE_ENV="$HOME/.t3/userdata/service.env"
SERVICE_ENV_KEYS="$HOME/.rb-t3-service-env"
if [ -f "$SERVICE_ENV_KEYS" ]; then
  removed=0
  if [ -f "$SERVICE_ENV" ]; then
    while IFS= read -r key; do
      [ -n "$key" ] || continue
      if grep -q "^${key}=" "$SERVICE_ENV" 2>/dev/null; then
        sed -i "/^${key}=/d" "$SERVICE_ENV"
        removed=$((removed + 1))
      fi
    done < "$SERVICE_ENV_KEYS"
    if [ "$removed" -gt 0 ]; then
      # The file is upstream's, so it stays; only an empty one goes.
      if ! grep -q '[^[:space:]]' "$SERVICE_ENV" 2>/dev/null; then
        rm -f "$SERVICE_ENV"
        echo "    [OK] removed service.env (only stratum's keys were present)"
      else
        echo "    [OK] removed stratum's keys from service.env"
      fi
    fi
  fi
  # The marker goes whether or not service.env survived: it is what says
  # stratum owns those keys. Leaving it behind makes a later install
  # overwrite operator values as if stratum still owned them.
  rm -f "$SERVICE_ENV_KEYS"
fi
