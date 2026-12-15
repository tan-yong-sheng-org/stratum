#!/usr/bin/env python3
"""Converge fleet-owned keys of t3's settings.json.

Reads STRATUM_COMPONENT_SETTINGS from the environment: a JSON object
whose top-level keys are t3 settings. Only keys in OWNED are written;
anything else is rejected so the operator cannot clobber machine-local
state (providerInstances, linkedEnvironmentsEnabled, secrets) through
this path. Keys the operator does not declare are left untouched, so a
user's local edits to undeclared keys survive.

Usage: settings-converge.py <settings.json path>

Exit codes are the contract; an unknown answer must not look like a "no".
  0  converged (or nothing declared)
  1  the declared settings are unusable: not JSON, not a table, or a key
     that is not fleet-owned
  3  an apiKey carries a literal value; a secret must be referenced as
     {"secret": NAME} so it never lives in fleet config
  4  an apiKey is not a usable secret reference
  5  the referenced secret is not staged in STRATUM_SECRETS_DIR, or the
     staged file cannot be read
  6  the referenced secret is staged but empty
  7  the existing settings file could not be read
  8  the existing settings file is not valid JSON
  9  the ownership record could not be written, so nothing was changed
  10 the ownership record exists but could not be read, parsed or
     interpreted - it is unreadable, not JSON, not a table, an unknown
     version, or missing its base directory - so what stratum owns is
     unknown and nothing was changed
  11 the settings file holds a credential and its mode could not be
     tightened to 0600
  12 the settings file could not be written, so nothing was changed
  13 the settings file already holds a credential-bearing value that no
     ownership record names, so stratum cannot tell whether it owns it
  14 the settings file holds a credential in a key stratum does not own:
     taking it over would keep a second copy of it in the record
Only a secret's NAME is ever printed, never its value.

An ABSENT settings file is empty and is created. A PRESENT one that
cannot be read or parsed is never replaced: the machine-local keys this
script promises to preserve would be lost, and the run reports success.

OWNERSHIP. Converging overwrites the operator's value for a fleet-owned
key. So every value stratum writes is recorded in a sidecar next to the
settings file (.stratum-owned-settings), together with the value that
was there before stratum's first write. The record is what lets a later
removal take back only what stratum wrote and give the operator's own
value back.

  STRATUM_COMPONENT_SETTINGS_UNSET=1 removes what stratum wrote.

A key is removed only when settings.json still holds the value the
record names. A value the operator changed since is left alone and
reported. A key the operator never set is put back to absent, not to
an empty value.
"""

import json, os, sys, tempfile

# The modules that carry the work of this script - the ownership
# record, the credential rule, the declaration and the ownership
# decisions - live in sibling files next to it, so each file stays
# readable on its own.
#
# The directory holding this script is put on sys.path explicitly
# rather than relying on python3's own rule for it. python3 already
# puts the script's directory first when a script is run directly, but
# this script is also run through runpy by the tests that inject a
# failure, and runpy does not add that directory - so the import would
# be lost exactly where a failure has to be reported honestly.
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

# Importing a sibling normally leaves a __pycache__ directory next to
# it. This script runs on the host inside a directory the kit owns, and
# the bytecode is not part of the component: it would be litter beside
# the script, and it would be written a second time on every run. The
# modules are small, so they are simply not compiled to disk.
sys.dont_write_bytecode = True

from settings_owned import (
    owned_file_for,
    read_owned,
    resolve_base_dir,
    restore_owned,
    same_value,
    value_digest,
    write_owned,
)
from settings_declare import parse_declaration
from settings_flow import (
    operator_owned_keys,
    refuse_unowned_credentials,
    report_already_converged,
)
from settings_remove import remove_fleet_settings
from settings_secrets import settings_hold_a_secret

path = sys.argv[1]

wanted, unset = parse_declaration()

# Nothing declared, and this is not a removal: there is nothing to
# converge, so nothing is read and nothing is written.
#
# The run used to go on to read the settings file and the ownership
# record anyway. A malformed local settings.json - the operator's file,
# not stratum's - then failed the deployment with exit 8, even though
# the fleet declared nothing and the deployment was supposed to be a
# no-op. An unreadable ownership record failed it the same way, with
# exit 10.
#
# The no-op is now a no-op: the file is not opened, the record is not
# read, and the run exits 0.
if not unset and not wanted:
    print("    [OK] no fleet settings declared; nothing to converge")
    sys.exit(0)

try:
    with open(path) as fh:
        settings = json.load(fh)
    if not isinstance(settings, dict):
        raise ValueError("not a JSON object")
except FileNotFoundError:
    # Absent is the only state that means "nothing to preserve".
    settings = {}
except OSError as e:
    # Present but unreadable: fail closed. Treating it as empty would
    # let the write below destroy the machine-local keys the docstring
    # promises to preserve (providerInstances, linkedEnvironmentsEnabled).
    print(f"    [FAIL] cannot read {path}: {e}", file=sys.stderr)
    sys.exit(7)
except ValueError as e:
    print(f"    [FAIL] {path} is not a valid settings file: {e}", file=sys.stderr)
    sys.exit(8)

# The record of what stratum wrote, and of what was there before its
# first write. It is read before anything changes, so a failed run
# leaves the record exactly as it was.
owned, marker_base_dir = read_owned(path)
base_dir = resolve_base_dir(path)

# The comparison is type-sensitive: a declared true and a stored 1 are
# different values, so the key counts as changed and the declared value
# is written. A plain != would report the key as already converged and
# leave the operator's 1 in place.
changed = [k for k, v in wanted.items()
           if k not in settings or not same_value(settings[k], v)]

refuse_unowned_credentials(path, settings, owned, changed)
operator_owned, changed = operator_owned_keys(settings, owned, changed)

if unset:
    # The removal rewrites the record with the base dir the RECORD
    # names, not the one this run resolves: the record says where the
    # settings it owns were written, and a recomputed base dir would
    # point a later cleanup at the wrong tree.
    remove_fleet_settings(path, settings, owned, base_dir, marker_base_dir)

if not changed:
    report_already_converged(path, settings, wanted, owned, operator_owned)

# What the operator's value was, before stratum overwrote it. It is
# remembered only the FIRST time stratum writes a key: a later converge
# must not overwrite the record of the operator's original value with
# the fleet value stratum itself wrote.
previous = {}
previous_present = {}
for key in changed:
    if key in owned:
        entry = owned[key]
        previous[key] = entry.get("previous", None)
        present = entry.get("previous_present")
        if present is None:
            present = entry.get("previous", None) is not None
        previous_present[key] = bool(present)
    else:
        # The operator's own value, and whether the key was there at
        # all: a key the operator set to null was there, and a removal
        # has to put that null back rather than drop the key.
        previous[key] = settings.get(key, None)
        previous_present[key] = key in settings

# Only the keys this run actually CONVERGED are written.
#
# `settings.update(wanted)` would apply the whole declaration, and a
# key the operator owns is deliberately NOT in `changed`: overwriting it
# destroys the operator's later choice with no failure anywhere, while
# the record - built only from `changed` - still holds the old digest
# and the original value. The operator's value is lost for good, and a
# later removal puts the ORIGINAL value back rather than the one the
# operator chose.
settings.update({k: wanted[k] for k in changed})

# A file that holds a resolved credential must not stay world-readable,
# whatever mode it was created with. This is the same rule
# provider-env.py applies to a staged secret: preserving the operator's
# mode is right for a file with no credential in it and wrong for a file
# that holds a token.
#
# It is decided from the content that is about to be written, not from
# this run alone: a token written by an earlier converge is still a
# token, and the file must not become world-readable again just because
# this run had nothing new to write.
wrote_secret = settings_hold_a_secret(settings)

# The file's mode is the user's choice, not ours. mkstemp creates 0600, so
# a plain write would silently tighten every settings.json to owner-only.
# install.sh's own settings writers preserve the mode for the same reason.
try:
    mode = os.stat(path).st_mode & 0o777
except OSError:
    mode = 0o600

if wrote_secret:
    mode = 0o600

# The RECORD is committed FIRST, and the settings are written only after
# it lands - the reverse of the order this file used to use.
#
# The old order (settings, then record) had a window: a crash between
# the two writes left the settings holding the fleet credential and NO
# record at all. The next converge read no record, found the value
# already equal to the fleet value, reported "already converged" and
# wrote nothing - so the fleet credential sat in the settings with no
# ownership evidence, and the removal path saw nothing of stratum's and
# left it there for good.
#
# Writing the record first closes that window: a crash between the two
# writes leaves the record naming the fleet value while the settings
# still hold the operator's value. The next converge reads the record,
# sees the operator's value is NOT the value the record names, and so
# knows the operator has taken the key over - and the removal path still
# knows what to give back.
#
# The naive record-first order has the mirror failure: if the settings
# write then fails, the record names a fleet value the settings never
# got, so the removal path can never match it and keeps the key
# FOREVER. So the record is taken back when the settings write fails -
# the PRIOR record is restored unchanged, not merely the new one
# removed: a record that existed before this run carries the operator's
# original value, and dropping it would lose that value for good.
new_owned = dict(owned)
for key in changed:
    # The record holds a DIGEST of the value, not the value: the record
    # only has to tell stratum's own value from the operator's, and an
    # owned value can be a credential. The settings file already holds
    # it; the record must not hold a second copy.
    new_owned[key] = {
        "written": value_digest(wanted[key]),
        "previous": previous[key],
        "previous_present": previous_present[key],
    }

# The settings as they are now, so a failed write can put them back.
before = None
try:
    with open(path) as fh:
        before = fh.read()
except (OSError, UnicodeDecodeError):
    before = None

# The ownership record's EXACT bytes as they are now, so a failed
# settings write can put the record back the way it was. The bytes
# matter, not just the parsed table: the record may hold the operator's
# original value, and a record that loses it loses that value for good.
prior_record = None
try:
    with open(owned_file_for(path), "rb") as fh:
        prior_record = fh.read()
except FileNotFoundError:
    prior_record = None
except OSError as e:
    print(f"    [FAIL] cannot read the ownership record "
          f"{owned_file_for(path)}: {e}", file=sys.stderr)
    sys.exit(10)

# The credential-mode rule runs BEFORE the record is written. The
# record now goes first, so a crash between the two writes leaves the
# settings holding whatever they held before this run - and if that was
# a credential, the file has to already be owner-only by then, not
# after the settings write that may never happen.
if before is not None:
    try:
        on_disk = json.loads(before)
    except (ValueError, TypeError):
        on_disk = None
    if isinstance(on_disk, dict) and settings_hold_a_secret(on_disk):
        try:
            current_mode = os.stat(path).st_mode & 0o777
        except OSError:
            current_mode = 0o600
        if current_mode & 0o077:
            try:
                os.chmod(path, 0o600)
            except OSError as e:
                print(f"    [FAIL] cannot tighten the mode of {path} to 0600: {e}",
                      file=sys.stderr)
                sys.exit(11)

d = os.path.dirname(path) or "."

# The RECORD goes first. If it cannot be written the settings are never
# touched, so there is nothing to put back: the run reports that
# nothing was changed, and nothing was.
try:
    write_owned(path, new_owned, base_dir)
except OSError as e:
    print(f"    [FAIL] cannot write the ownership record: {e}", file=sys.stderr)
    print("    [..] the settings were not changed", file=sys.stderr)
    sys.exit(9)

tmp = None
try:
    fd, tmp = tempfile.mkstemp(dir=d, prefix=".settings.", suffix=".json")
    with os.fdopen(fd, "w") as fh:
        json.dump(settings, fh, indent=2)
        fh.write("\n")
    try:
        os.chmod(tmp, mode)
    except OSError:
        pass
    os.replace(tmp, path)
except OSError as e:
    # A failed write must not leave the settings content behind in a
    # temp file next to the user's settings directory.
    if tmp is not None:
        try:
            os.unlink(tmp)
        except OSError:
            pass
    # The settings were NOT written, so the record that was just written
    # names a value the settings never got. It is taken back: the PRIOR
    # record is restored unchanged, not merely the new one removed. A
    # record that existed before this run carries the operator's
    # original value, and dropping it would lose that value for good.
    try:
        restore_owned(path, prior_record)
    except OSError as re:
        print(f"    [FAIL] cannot write the ownership record: {e}", file=sys.stderr)
        print(f"    [FAIL] cannot put the ownership record back: {re}",
              file=sys.stderr)
        print("    [..] the settings were not changed", file=sys.stderr)
        sys.exit(12)
    # The settings were NOT written, so nothing was changed. The
    # failure gets its own exit code: an uncaught OSError used to end
    # as exit 1 with a traceback, and exit 1 is "the declared settings
    # are unusable" - the caller could not tell a broken settings file
    # from an unwritable directory.
    print(f"    [FAIL] cannot write {path}: {e}", file=sys.stderr)
    print("    [..] the settings were not changed", file=sys.stderr)
    sys.exit(12)
except BaseException:
    if tmp is not None:
        try:
            os.unlink(tmp)
        except OSError:
            pass
    raise

print("    [OK] t3 settings converged: " + ", ".join(sorted(changed)))  # names only, never values
