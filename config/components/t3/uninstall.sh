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
  # The tree holds the runtime and, under userdata, the server's own
  # state: settings.json and the database. Those belong to the operator,
  # and the permission-mode and fleet-settings cleanup below needs
  # settings.json in place to take back only the values stratum wrote -
  # deleting the tree first would destroy the operator's values and
  # leave that cleanup unreachable. So the runtime goes and userdata
  # stays, the way pi, codex and magpie leave their config directories
  # alone; STRATUM_PURGE is what removes the operator's data too.
  if [ "${STRATUM_PURGE:-false}" = "true" ]; then
    rm -rf "$HOME/.t3"
  elif [ -d "$HOME/.t3" ]; then
    find "$HOME/.t3" -mindepth 1 -maxdepth 1 ! -name userdata -exec rm -rf -- {} +
  fi
  rm -f "$HOME/.rb-installed-t3"
  # The runtime is gone, but the fleet-settings cleanup below still has
  # to run against settings.json, so the success line for the RUNTIME
  # is printed after it. Printing it here would report a removed
  # component while the fleet credential was still on disk.
  runtime_removed=1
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
#
# The drop-in also carries the T3CODE_HOME the install resolved, which
# is the only record of where service.env went. Read it before the
# drop-in is deleted: the uninstall below has to clean the file the
# install wrote, and the uninstalling shell usually has no T3CODE_HOME
# of its own, because the service reads it from the drop-in rather than
# from the shell that deployed it.
DROPIN="$HOME/.config/systemd/user/t3code.service.d/stratum.conf"
PERSISTED_T3CODE_HOME=""
if [ -f "$DROPIN" ]; then
  # The value is systemd-quoted, e.g. Environment="T3CODE_HOME=/path".
  # The quotes are stripped, and the trailing one is not left on the
  # path, because a directory name with a quote in it would then not
  # match the file the install wrote.
  PERSISTED_T3CODE_HOME="$(sed -n 's/^Environment="T3CODE_HOME=\(.*\)"$/\1/p' "$DROPIN" | head -1)"
  if [ -z "$PERSISTED_T3CODE_HOME" ]; then
    PERSISTED_T3CODE_HOME="$(sed -n 's/^Environment=T3CODE_HOME=\(.*\)$/\1/p' "$DROPIN" | head -1)"
  fi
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
#
# Two paths, because the file moved (issue #72). Upstream reads
# {T3CODE_HOME}/service.env, and stratum used to write
# ~/.t3/userdata/service.env, which upstream never read. A host
# provisioned before the fix still has stratum's keys in the old file,
# so the uninstall has to clean both.
#
# The install-time directory is the one to clean. The drop-in's value
# wins: it is what the install resolved and what the service reads, and
# the uninstalling shell usually has no T3CODE_HOME of its own.
#
# When the drop-in carries none - an install with the default base dir,
# or a host whose drop-in was already removed - the fallback is the
# same rule install.sh uses, so the two agree on where the file is.
SERVICE_ENV_DIR="${PERSISTED_T3CODE_HOME:-${T3CODE_HOME:-$HOME/.t3}}"
# The same ~ expansion upstream applies to T3CODE_HOME, so the uninstall
# looks in the same place the install wrote to.
case "$SERVICE_ENV_DIR" in
  "~") SERVICE_ENV_DIR="$HOME" ;;
  "~/"*) SERVICE_ENV_DIR="$HOME/${SERVICE_ENV_DIR#\~/}" ;;
esac
LEGACY_SERVICE_ENV="$HOME/.t3/userdata/service.env"
SERVICE_ENV_KEYS="$HOME/.rb-t3-service-env"

remove_owned_service_env_keys() {
  local service_env="$1"
  [ -f "$SERVICE_ENV_KEYS" ] || return 0
  [ -f "$service_env" ] || return 0
  local removed=0
  while IFS= read -r key; do
    [ -n "$key" ] || continue
    if grep -q "^${key}=" "$service_env" 2>/dev/null; then
      sed -i "/^${key}=/d" "$service_env"
      removed=$((removed + 1))
    fi
  done < "$SERVICE_ENV_KEYS"
  if [ "$removed" -gt 0 ]; then
    # The file is upstream's, so it stays; only an empty one goes.
    if ! grep -q '[^[:space:]]' "$service_env" 2>/dev/null; then
      rm -f "$service_env"
      echo "    [OK] removed service.env (only stratum's keys were present)"
    else
      echo "    [OK] removed stratum's keys from service.env"
    fi
  fi
}

remove_owned_service_env_keys "$SERVICE_ENV_DIR/service.env"
remove_owned_service_env_keys "$LEGACY_SERVICE_ENV"

if [ -f "$SERVICE_ENV_KEYS" ]; then
  # The marker goes whether or not service.env survived: it is what says
  # stratum owns those keys. Leaving it behind makes a later install
  # overwrite operator values as if stratum still owned them.
  rm -f "$SERVICE_ENV_KEYS"
fi

# The permission mode and its ownership sidecar go too. The sidecar
# says "stratum wrote this value", so leaving it behind makes a later
# install overwrite the operator's own choice as if stratum still owned
# it - and a later unset would then delete a value stratum never wrote.
#
# The sidecar sits next to the settings the server reads, so it follows
# the base dir. The key itself is only removed when the sidecar still
# names what settings.json holds - the same rule the "unset" path uses,
# so an operator's own value is not deleted.
#
# The key is removed by permission-mode.sh itself, which owns the
# unset semantics. It is given the settings dir, so it looks in the
# same place the install wrote.
SETTINGS_DIR="$SERVICE_ENV_DIR/userdata"
RECORD="$SETTINGS_DIR/.stratum-default-runtime-mode"
if [ -f "$RECORD" ]; then
  # The unset path in permission-mode.sh removes the key only when the
  # sidecar still names what settings.json holds, so an operator's own
  # value survives and only stratum's is taken back.
  unset_ok=0
  if [ -f "$(dirname "$0")/permission-mode.sh" ]; then
    if STRATUM_T3_SETTINGS_DIR="$SETTINGS_DIR" \
         STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=unset \
         bash "$(dirname "$0")/permission-mode.sh"; then
      unset_ok=1
    fi
  fi
  # The KEY decides, not the exit status. permission-mode.sh clears the
  # record itself when it removes the key, so the record is only ever
  # still there after a run that did NOT remove the key: a failed
  # write, or a value the operator now owns.
  #
  # Dropping the record then would leave defaultRuntimeMode in
  # settings.json with no record of who wrote it, so the next unset
  # treats it as the operator's own and never removes the gate. The
  # record is kept instead, so a later unset can still remove the
  # mode.
  #
  # grep's exit status decides which of the three things happened, and
  # they are not the same thing:
  #
  #   0  the key is in settings.json
  #   1  the key is CONFIRMED absent
  #   2  the file could not be read
  #
  # Treating every non-match as "absent" deleted the ownership record
  # while the mode was still in settings.json, because the file could
  # not be read. The run printed [OK] and the mode was left behind with
  # no record of who wrote it, so the next unset treated it as the
  # operator's own and never removed the gate.
  grep_status=0
  grep -q -F '"defaultRuntimeMode"' "$SETTINGS_DIR/settings.json" 2>/dev/null || grep_status=$?
  if [ "$grep_status" -eq 0 ]; then
    if [ "$unset_ok" -eq 1 ]; then
      echo "    [..] left the permission mode in settings.json; it is not the value stratum set"
    else
      echo "    [WARN] could not remove the permission mode; its ownership record was kept so it can still be unset" >&2
    fi
  elif [ "$grep_status" -eq 1 ]; then
    rm -f "$RECORD"
    echo "    [OK] removed the permission mode and its ownership record"
  else
    echo "    [WARN] could not read $SETTINGS_DIR/settings.json; its ownership record was kept so it can still be unset" >&2
  fi
fi

# The fleet settings keys go too. settings-converge.py wrote them and
# recorded what it wrote in a sidecar next to the settings file, so the
# removal path knows which values are stratum's and which are the
# operator's.
#
# The same rule as the permission mode applies: a key is taken back only
# when settings.json still holds the value the record names. A value the
# operator changed since is theirs and stays, and the record is kept so
# a later uninstall can still remove it.
#
# The removal is done by settings-converge.py itself, which owns the
# semantics. It is given the settings path, so it looks in the same
# place the install wrote.
FLEET_SETTINGS="$SETTINGS_DIR/settings.json"
FLEET_RECORD="$SETTINGS_DIR/.stratum-owned-settings"

# The base directory the fleet value was ACTUALLY written into is named
# by the ownership marker, not by the drop-in. The drop-in records the
# T3CODE_HOME the service was configured with, while the install wrote
# the settings under the T3CODE_HOME that was in the environment at the
# time; when the two disagree, the uninstall cleans up one directory
# and the fleet value stays in the other - and the run reports success.
#
# The marker knows where the value is, but the marker sits NEXT TO the
# settings it describes, so the uninstall has to find that settings
# file before it can read the marker that would have told it where to
# look. Checking only the drop-in's path breaks that circle the wrong
# way: the marker is never found, the relocation never runs, and the
# fleet settings - including any resolved credential - stay behind
# while the uninstall prints success.
#
# So the pointer the install wrote is consulted FIRST. It is at a fixed
# path under $HOME, so it is found whatever the drop-in says. The marker
# is still consulted afterwards, because the pointer is written on every
# install while the marker is written only when fleet settings are
# converged, and the marker is the more precise answer when both exist.
FLEET_BASE_POINTER="$HOME/.rb-t3-fleet-base-dir"
# Set before the removal, so the pointer's removal below does not depend
# on there having been a record to remove.
fleet_failed=0
# The pointer is read through fleet-base-dir.sh, the same helper the
# install writes it with, so the two cannot disagree about the format.
FLEET_BASE_DIRS="$SERVICE_ENV_DIR"
if [ -f "$(dirname "$0")/fleet-base-dir.sh" ]; then
  while IFS= read -r POINTER_BASE_DIR; do
    [ -z "$POINTER_BASE_DIR" ] && continue
    case "$POINTER_BASE_DIR" in
      "~") POINTER_BASE_DIR="$HOME" ;;
      "~/"*) POINTER_BASE_DIR="$HOME/${POINTER_BASE_DIR#\~/}" ;;
    esac
    [ -n "$POINTER_BASE_DIR" ] || continue
    case "
$FLEET_BASE_DIRS
" in
      *"
$POINTER_BASE_DIR
"*) ;;
      *) FLEET_BASE_DIRS="$FLEET_BASE_DIRS
$POINTER_BASE_DIR" ;;
    esac
  done <<EOF
$(bash "$(dirname "$0")/fleet-base-dir.sh" list)
EOF
fi
# The pointer holds one base dir per line, because the install keeps
# every base dir it has written fleet settings into: when T3CODE_HOME
# moves, the old one still holds the settings - and any resolved
# credential - and a single-line pointer lost it, so the uninstall
# searched the new base, found nothing and printed success.
#
# Every listed base dir that holds an ownership record is removed, not
# just the first, so a relocated fleet is cleaned up completely.
#
# The list is built first and then walked, because the removal below
# takes the fleet settings back and clears the record - and a base dir
# that is only reached while the list is being built would never be
# visited.
if [ -f "$FLEET_RECORD" ]; then
  MARKER_BASE_DIR="$(python3 -c 'import json,sys
try:
    with open(sys.argv[1]) as fh:
        record = json.load(fh)
except Exception:
    sys.exit(0)
base = record.get("base_dir") if isinstance(record, dict) else None
if isinstance(base, str) and base:
    print(base)
' "$FLEET_RECORD")"
  if [ -n "$MARKER_BASE_DIR" ]; then
    case "
$FLEET_BASE_DIRS
" in
      *"
$MARKER_BASE_DIR
"*) ;;
      *) FLEET_BASE_DIRS="$FLEET_BASE_DIRS
$MARKER_BASE_DIR" ;;
    esac
  fi
fi

# The fleet settings are taken back from EVERY base dir that holds an
# ownership record: the one the drop-in names, the ones the pointer
# recorded, and the one a record's marker names. A base dir with no
# record is skipped - there is nothing of stratum's there to take back.
#
# Every base dir is visited, not just the first that had a record. The
# pointer used to name one base dir and was overwritten by the next
# install, so a fleet whose T3CODE_HOME had moved kept its settings -
# and any resolved credential - in the old base dir with nothing
# pointing at it. The uninstall found nothing, printed success, and the
# credential stayed on disk.
while IFS= read -r FLEET_BASE_DIR; do
  [ -z "$FLEET_BASE_DIR" ] && continue
  FLEET_RECORD="$FLEET_BASE_DIR/userdata/.stratum-owned-settings"
  [ -f "$FLEET_RECORD" ] || continue
  FLEET_SETTINGS="$FLEET_BASE_DIR/userdata/settings.json"
  fleet_removed=0
  fleet_failed=0
  if [ -f "$(dirname "$0")/settings-converge.py" ]; then
    if STRATUM_COMPONENT_SETTINGS_UNSET=1 \
         STRATUM_T3_BASE_DIR="$FLEET_BASE_DIR" \
         python3 "$(dirname "$0")/settings-converge.py" "$FLEET_SETTINGS"; then
      fleet_removed=1
    else
      fleet_failed=1
    fi
  else
    fleet_failed=1
  fi
  # The KEY decides, not the exit status. The removal path clears the
  # record itself when it takes the keys back, so the record is only
  # still there after a run that did NOT remove them: a failed write, or
  # a value the operator now owns.
  #
  # Dropping the record then would leave the fleet keys in settings.json
  # with no record of who wrote them, so the next install overwrites the
  # operator's value as if stratum still owned it, and a later removal
  # treats the operator's value as stratum's and deletes it. The record
  # is kept instead.
  if [ -f "$FLEET_RECORD" ]; then
    if [ "$fleet_removed" -eq 1 ]; then
      echo "    [..] left the fleet settings in $FLEET_SETTINGS; they are not the value stratum set"
    else
      echo "    [WARN] could not remove the fleet settings in $FLEET_SETTINGS; their ownership record was kept so they can still be removed" >&2
    fi
  else
    echo "    [OK] removed the fleet settings stratum set and its ownership record"
  fi

  # A cleanup that did not COMPLETE must not be reported as a success.
  #
  # The record is still there and the fleet value is still in
  # settings.json, so the fleet credential survives the uninstall. The
  # run used to print "[OK] t3 removed" and exit 0, and the Go apply
  # layer trusts the exit code alone, so `stratum delete` reported
  # "[ok] component t3 uninstalled" while the credential was still
  # there. The removal is not complete, so it exits nonzero.
  if [ "$fleet_failed" -eq 1 ]; then
    echo "    [FAIL] the fleet settings were not removed; the fleet credential is still in $FLEET_SETTINGS" >&2
    exit 1
  fi
done <<EOF
$FLEET_BASE_DIRS
EOF

# The pointer has done its job, so it goes - but only when every base
# dir it named is really clear of stratum's ownership records.
#
# The KEY is what decides, not the exit status. A run that removed the
# fleet keys but left a key the operator had since changed keeps the
# ownership RECORD for that key: the record names a value stratum set
# that is no longer in settings.json, so a later removal can still take
# the rest back. Deleting the pointer then would lose the only thing
# that knows where that record lives - and for a custom T3CODE_HOME the
# drop-in, which holds the same path, is already gone by this point. A
# later uninstall would search the default base, find no record, and
# report success while the fleet credential stayed on disk.
fleet_record_left=0
while IFS= read -r FLEET_BASE_DIR; do
  [ -z "$FLEET_BASE_DIR" ] && continue
  if [ -f "$FLEET_BASE_DIR/userdata/.stratum-owned-settings" ]; then
    fleet_record_left=1
  fi
done <<EOF
$FLEET_BASE_DIRS
EOF

if [ "$fleet_failed" -eq 0 ] && [ "$fleet_record_left" -eq 0 ]; then
  rm -f "$FLEET_BASE_POINTER"
else
  echo "    [..] kept the fleet base directory pointer; it is the only record of where the surviving fleet settings are" >&2
fi

# A purge removes the operator's data too, and that includes a fleet
# whose T3CODE_HOME was not the default. The default tree went at the
# top of this script; a custom base dir is only known once the drop-in
# has been read, so its data is removed here, after the ownership
# cleanup has had its chance to take the operator's values back.
if [ "${STRATUM_PURGE:-false}" = "true" ] \
   && [ -n "${SERVICE_ENV_DIR:-}" ] \
   && [ "$SERVICE_ENV_DIR" != "$HOME/.t3" ] \
   && [ -d "$SERVICE_ENV_DIR" ]; then
  rm -rf -- "$SERVICE_ENV_DIR"
  echo "    [OK] purged the operator data in $SERVICE_ENV_DIR"
fi

# The runtime is gone and the fleet settings that belonged to it are
# gone, so the component is really removed. The success line comes
# AFTER the cleanup, because a line printed before it described a
# removal that had not happened yet.
if [ "${runtime_removed:-0}" = "1" ]; then
  echo "    [OK] t3 removed"
fi
