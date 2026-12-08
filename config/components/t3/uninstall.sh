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

# service.env is upstream's file; only remove the keys stratum set, and
# only when nothing else is in the file.
SERVICE_ENV="$HOME/.t3/userdata/service.env"
if [ -f "$SERVICE_ENV" ]; then
  if grep -q '^T3CODE_HOST=127\.0\.0\.1$' "$SERVICE_ENV" 2>/dev/null && \
     grep -q '^T3CODE_PORT=3773$' "$SERVICE_ENV" 2>/dev/null; then
    # Check if these are the only keys; if so, remove the file.
    non_stratum=$(grep -v '^T3CODE_HOST=127\.0\.0\.1$' "$SERVICE_ENV" | grep -v '^T3CODE_PORT=3773$' | grep -v '^$' | wc -l)
    if [ "$non_stratum" -eq 0 ]; then
      rm -f "$SERVICE_ENV"
      echo "    [OK] removed service.env (only stratum's keys were present)"
    else
      # Remove just the stratum keys, keep the rest.
      grep -v '^T3CODE_HOST=127\.0\.0\.1$' "$SERVICE_ENV" | grep -v '^T3CODE_PORT=3773$' > "$SERVICE_ENV.tmp" && mv "$SERVICE_ENV.tmp" "$SERVICE_ENV"
      echo "    [OK] removed stratum's keys from service.env"
    fi
  fi
fi
