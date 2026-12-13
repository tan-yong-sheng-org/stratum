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
#
# OWNERSHIP
#
# "the key stratum owns" needs a definition, or "unset" would delete a
# mode the operator set in the T3 Code app - quietly returning the
# fleet to upstream's full-access default, with no approval gate. That
# is the exact failure this key exists to prevent.
#
# So stratum records what it wrote: the value it set, in a sidecar file
# next to the settings. "unset" deletes the key only when the sidecar
# matches what is in settings.json - i.e. only when the value in the
# file is the one stratum wrote. A value the operator changed since is
# left alone and reported as such. The sidecar is removed when the key
# is removed, so a later deploy that writes a mode starts clean.

set -euo pipefail

fail() { echo "    [FAIL] $*" >&2; exit 1; }

# The settings dir the server actually reads. Upstream reads
# {baseDir}/userdata/settings.json and the base dir is T3CODE_HOME when
# the operator set one, else ~/.t3 - so a hardcoded $HOME/.t3/userdata
# pointed at a settings.json the server never reads whenever
# T3CODE_HOME was set, and the write reported success while the machine
# stayed on upstream's full-access default with no approval gate.
#
# install.sh resolves the base dir and passes it in as
# STRATUM_T3_SETTINGS_DIR. When it is not passed - the script run on its
# own - the same resolution applies here, so both paths agree.
T3_BASE_DIR="${T3CODE_HOME:-$HOME/.t3}"
# Upstream expands a leading ~ before using the value (its
# expandHomePath), so T3CODE_HOME=~/t3 means $HOME/t3 there. A literal
# "~" directory in the working directory would be a different path from
# the one upstream reads.
case "$T3_BASE_DIR" in
  "~") T3_BASE_DIR="$HOME" ;;
  "~/"*) T3_BASE_DIR="$HOME/${T3_BASE_DIR#\~/}" ;;
esac
SETTINGS_DIR="${STRATUM_T3_SETTINGS_DIR:-$T3_BASE_DIR/userdata}"
SETTINGS="$SETTINGS_DIR/settings.json"

# What stratum wrote into settings.json, so a later "unset" can tell its
# own value from one the operator set.
OWNED_FILE="$SETTINGS_DIR/.stratum-default-runtime-mode"

RUNTIME_MODE_KEY="defaultRuntimeMode"

mode="${STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE-unset}"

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

python3 - "$SETTINGS" "$mode" "$RUNTIME_MODE_KEY" "$OWNED_FILE" <<'PY'
import json, os, sys, tempfile

path, mode, key, owned_file = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]


def read_owned():
    """What stratum wrote into settings.json, or None if it never did."""
    try:
        with open(owned_file) as fh:
            return fh.read().strip()
    except (OSError, ValueError):
        return None


def write_owned(value):
    """Record the value stratum wrote, so a later "unset" can recognise it."""
    fd, tmp = tempfile.mkstemp(
        dir=os.path.dirname(owned_file), prefix=".owned-", suffix=".tmp")
    try:
        with os.fdopen(fd, "w") as fh:
            fh.write(value + "\n")
        os.chmod(tmp, 0o600)
        os.replace(tmp, owned_file)
    except BaseException:
        try:
            os.unlink(tmp)
        except OSError:
            pass
        raise


def clear_owned():
    try:
        os.unlink(owned_file)
    except OSError:
        pass

def restore_owned(previous_owned):
    """Put the ownership record back to what it was before this run.

    The record names the value STRATUM wrote, so it may only ever name
    a value stratum wrote. A failed settings write leaves settings.json
    holding its old value, and the record has to go back to what it
    named before this run - not to whatever settings.json happens to
    hold.

    Recording the value settings.json holds would be wrong: that value
    may be one the OPERATOR set, and stratum never wrote it. A record
    naming it claims ownership of the operator's choice, and a later
    unset - which deletes the key when the record still names what
    settings.json holds - would delete the operator's approval gate and
    drop the host to upstream's full-access default with no gate at all.
    That is the failure the record exists to prevent.

    So: the previously owned value comes back, or nothing does. A
    missing record makes a later unset treat the value as the
    operator's own and leave it alone, which fails toward keeping the
    gate rather than toward deleting it.
    """
    if previous_owned is None:
        clear_owned()
        return
    try:
        write_owned(previous_owned)
    except BaseException:
        clear_owned()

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
# What stratum last wrote into settings.json, read from the record before
# this run rewrites it. The record names what STRATUM wrote, not what
# settings.json happens to hold: the value in the file may be one the
# OPERATOR set, and stratum never wrote it.
stale_owned = False
owned = read_owned()
if mode == "unset":
    current = settings.get(key)
    if key not in settings:
        message = f"    [..] {key} not set in settings.json; upstream's default applies"
        stale_owned = owned is not None
    elif owned is None:
        # No record of writing it: the operator set it, so it stays.
        message = (f"    [..] {key}={current} in settings.json was not set by stratum, "
                   f"left as is")
    elif current != owned:
        # The operator changed it since stratum wrote it. Deleting it would
        # silently drop their choice, so it stays.
        message = (f"    [..] {key}={current} in settings.json was changed since "
                   f"stratum set it to {owned}, left as is")
        stale_owned = True
    else:
        del settings[key]
        changed = True
        stale_owned = True
        message = f"    [OK] removed {key} from settings.json; upstream's default applies"
else:
    current = settings.get(key)
    if current != mode:
        settings[key] = mode
        changed = True
        message = f"    [OK] {key}={mode} in settings.json"
    else:
        message = f"    [..] {key} already {mode} in settings.json, left as is"
        # Nothing was written, but the record can still be stale: the
        # operator may have changed the value since stratum wrote it, and
        # a record naming that old value would let a later unset delete
        # a value stratum never wrote.
        stale_owned = owned is not None and owned != current

if not changed:
    # No settings.json write is pending, so there is nothing to commit
    # before the record is dropped.
    if stale_owned:
        clear_owned()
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
    # The two record operations need opposite orders, because they
    # protect against opposite failures.
    #
    # Writing the record (a non-unset apply) goes BEFORE the settings
    # write commits. If the settings write then fails, the settings
    # still hold the old value and the record already names the new
    # one - stale. But the write of the record happens first, so a
    # failure there leaves the settings untouched AND the record naming
    # the value they still hold. A stale record must never survive: a
    # later unset compares the current value against it, and a record
    # matching an operator's later choice makes stratum delete a value
    # it never wrote - dropping the fleet to upstream's full-access
    # default with no approval gate.
    #
    # Dropping the record (an unset) goes AFTER the settings write
    # commits. If it went first and the settings write then failed,
    # the settings would still hold the value with no record of who
    # wrote it, so a later unset would treat the value as the
    # operator's own and the gate could never be removed again.
    if mode != "unset":
        write_owned(mode)
    try:
        os.replace(tmp, path)
    except BaseException:
        # The settings write failed, so settings.json still holds the
        # value it held before this run. If this run had rewritten the
        # record, it must go back to what it named before this run -
        # never to whatever settings.json holds, which may be a value
        # the operator set and stratum never wrote. If this run had not
        # touched the record - the unset path clears it only after the
        # write commits - there is nothing to undo, and rewriting it
        # would replace a correct record with one the run had no
        # business changing.
        #
        # A record is only restored when it still names the value
        # settings.json holds. A record that was already stale before
        # this run - the operator changed the value since stratum wrote
        # it - names a value the operator chose, and restoring it would
        # re-arm the hazard the record exists to prevent: if the
        # operator later picks that value again, a later unset sees
        # current == owned and deletes the key, dropping the host to
        # upstream's full-access with no approval gate. So a stale
        # record is cleared instead of restored.
        if mode != "unset":
            try:
                restore_owned(owned if owned == current else None)
            except BaseException:
                pass
        raise
    if mode == "unset":
        clear_owned()
    print(message)
except BaseException:
    try:
        os.unlink(tmp)
    except OSError:
        pass
    raise
PY
