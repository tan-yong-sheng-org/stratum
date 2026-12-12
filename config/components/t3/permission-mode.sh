#!/usr/bin/env bash
# permission-mode.sh - set the T3 server's default agent permission mode.
#
# Contract: $STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE = one of
#   approval-required | auto-accept-edits | auto | full-access | unset
# The default (unset value) leaves the setting alone.
#
# WHY THIS EXISTS
#
# Upstream's default is Full access (bypass approvals):
# packages/contracts/src/providerPolicy.ts declares
#   DEFAULT_RUNTIME_MODE = "full-access"
# and a fresh install resolves newThreads to full-access. So every
# agent stratum starts on a fleet machine ran with no approval gate,
# and the operator had no way to lower it: the t3 component had no
# surface for it at all.
#
# The server reads the mode from `defaultRuntimeMode` in
# {baseDir}/userdata/settings.json (apps/server/src/serverSettings.ts:
# ServerSettings.defaultRuntimeMode, with the decoding default being
# upstream's DEFAULT_RUNTIME_MODE). That is the file this component
# already edits, so no new file and no new machinery is needed.
#
# THE VALUE
#
# The literal is upstream's RuntimeMode, whose members are
# "approval-required", "auto-accept-edits", "auto" and "full-access".
# Note that upstream's WORD for the supervised mode is
# "approval-required", NOT "supervised" - "supervised" is only the
# human-facing label ("Supervised" in managedPolicy.ts) and is not a
# value the schema accepts. Writing "supervised" would leave the
# setting invalid, and an invalid settings.json makes upstream fall
# back to its defaults, which is full-access again.
#
# "unset" removes the key stratum owns, so upstream's default applies
# again. A value the operator set themselves is left alone.

set -euo pipefail

fail() { echo "    [FAIL] $*" >&2; exit 1; }

SETTINGS_DIR="${STRATUM_T3_SETTINGS_DIR:-$HOME/.t3/userdata}"
SETTINGS="$SETTINGS_DIR/settings.json"

RUNTIME_MODE_KEY="defaultRuntimeMode"

mode="${STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE:-unset}"

case "$mode" in
  approval-required|auto-accept-edits|auto|full-access) ;;
  unset) ;;
  *)
    fail "STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE is \"$mode\"; it must be one of: approval-required, auto-accept-edits, auto, full-access, unset"
    ;;
esac

if [ ! -d "$SETTINGS_DIR" ]; then
  if [ "$mode" = "unset" ]; then
    echo "    [..] no settings.json on this host; upstream's default applies"
    exit 0
  fi
  # The server is not installed here. That is not an error the fleet
  # should abort on - install.sh creates this directory best-effort and
  # warns, so refusing here turns a warning into a failed install on
  # exactly the hosts where the directory could not be created.
  #
  # But the mode was NOT applied, and the server runs on upstream's
  # full-access default - no approval gate. The message has to say so,
  # because a line that reads like "nothing to do" lets the caller
  # believe a requested mode is in force when it is not.
  echo "    [WARN] no settings directory $SETTINGS_DIR on this host; the requested permission mode \"$mode\" was NOT applied - the server will run on upstream's full-access default (no approval gate)" >&2
  exit 0
fi

python3 - "$SETTINGS" "$mode" "$RUNTIME_MODE_KEY" <<'PY'
import json, os, sys, tempfile

path, mode, key = sys.argv[1], sys.argv[2], sys.argv[3]

try:
    with open(path) as fh:
        settings = json.load(fh)
    if not isinstance(settings, dict):
        sys.exit(f"    [FAIL] {path} is not a JSON object; refusing to overwrite it")
except FileNotFoundError:
    settings = {}
except OSError as exc:
    sys.exit(f"    [FAIL] cannot read {path}: {exc}; refusing to overwrite it")
except ValueError as exc:
    sys.exit(f"    [FAIL] {path} is not valid JSON: {exc}; refusing to overwrite it")

changed = False
if mode == "unset":
    if key in settings:
        del settings[key]
        changed = True
        message = f"    [OK] removed {key} from settings.json; upstream's default applies"
    else:
        message = f"    [..] {key} not set in settings.json; upstream's default applies"
else:
    if settings.get(key) != mode:
        settings[key] = mode
        changed = True
        message = f"    [OK] {key}={mode} in settings.json"
    else:
        message = f"    [..] {key} already {mode} in settings.json, left as is"

if not changed:
    print(message)
    raise SystemExit(0)

try:
    mode_bits = os.stat(path).st_mode & 0o777
except OSError:
    mode_bits = 0o600

fd, tmp = tempfile.mkstemp(dir=os.path.dirname(path), prefix=".settings-", suffix=".tmp")
try:
    with os.fdopen(fd, "w") as fh:
        json.dump(settings, fh, indent=2)
        fh.write("\n")
    try:
        os.chmod(tmp, mode_bits)
    except OSError:
        pass
    os.replace(tmp, path)
    print(message)
except BaseException:
    try:
        os.unlink(tmp)
    except OSError:
        pass
    raise
PY
