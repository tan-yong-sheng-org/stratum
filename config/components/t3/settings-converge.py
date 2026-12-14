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
  5  the referenced secret is not staged in STRATUM_SECRETS_DIR
  6  the referenced secret is staged but empty
  7  the existing settings file could not be read
  8  the existing settings file is not valid JSON
  9  the ownership record could not be written, so nothing was changed
  10 the ownership record exists but could not be read or parsed, so
     what stratum owns is unknown and nothing was changed
  11 the settings file holds a credential and its mode could not be
     tightened to 0600
  12 the settings file could not be written, so nothing was changed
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
import hashlib

OWNED = {
    "favorites",
    "providerModelPreferences",
    "defaultModelSelection",
    "fallbackModelSelection",
    "textGenerationModelSelection",
    "reviewGuideModelSelection",
    "textGenerators",
}

path = sys.argv[1]


def owned_file_for(path):
    """The sidecar that records what stratum wrote into settings.json.

    It sits next to the settings file, the way permission-mode.sh's
    .stratum-default-runtime-mode does, so both writers read and write
    in the same place.
    """
    d = os.path.dirname(os.path.abspath(path))
    return os.path.join(d, ".stratum-owned-settings")


def read_owned(path):
    """What stratum last wrote for each owned key, or {} if never.

    The record names a DIGEST of the value stratum wrote, so that a
    later removal can tell its own value from one the operator set.

    A record that EXISTS but cannot be read or parsed is fatal (exit
    10), not "no record". Treating it as no record looked safe but was
    not: the converge then recorded the operator's value as the fleet
    value it had just found, so a later removal gave the fleet value
    back and cleared the record - the injected setting survived
    `stratum delete` while the run reported success. A missing record
    is a different thing: there is nothing to know, and that is a
    normal first run.
    """
    try:
        with open(owned_file_for(path)) as fh:
            record = json.load(fh)
    except FileNotFoundError:
        return {}
    except OSError as e:
        print(f"    [FAIL] cannot read the ownership record "
              f"{owned_file_for(path)}: {e}", file=sys.stderr)
        sys.exit(10)
    except ValueError as e:
        print(f"    [FAIL] the ownership record {owned_file_for(path)} "
              f"is not valid JSON: {e}", file=sys.stderr)
        sys.exit(10)
    if not isinstance(record, dict):
        print(f"    [FAIL] the ownership record {owned_file_for(path)} "
              f"is not a table", file=sys.stderr)
        sys.exit(10)
    for key, entry in record.items():
        if not isinstance(entry, dict):
            print(f"    [FAIL] the ownership record {owned_file_for(path)} "
                  f"does not describe {key} as a table", file=sys.stderr)
            sys.exit(10)
    return record


def value_digest(value):
    """A digest of a settings value, for the ownership record.

    The record only has to answer one question: is the value in
    settings.json still the value stratum wrote? A digest answers that
    without keeping the value itself.

    That matters because an owned value can hold a credential. The
    settings file already holds the resolved token, and a record holding
    it too would put a SECOND copy of the credential on disk - in a file
    whose whole job is to be written next to the settings and read by
    whoever can read them. The digest is one way, so the record cannot
    leak what the settings file is already obliged to hold.
    """
    encoded = json.dumps(value, sort_keys=True, default=str)
    return hashlib.sha256(encoded.encode("utf-8")).hexdigest()


def write_owned(path, record):
    """Record what stratum wrote, so a later removal can recognise it."""
    target = owned_file_for(path)
    fd, tmp = tempfile.mkstemp(dir=os.path.dirname(target), prefix=".owned-", suffix=".tmp")
    try:
        with os.fdopen(fd, "w") as fh:
            json.dump(record, fh, indent=2)
            fh.write("\n")
        os.chmod(tmp, 0o600)
        os.replace(tmp, target)
    except BaseException:
        try:
            os.unlink(tmp)
        except OSError:
            pass
        raise


def clear_owned(path):
    try:
        os.unlink(owned_file_for(path))
    except OSError:
        pass

def restore_owned(path, prior):
    """Put the ownership record back the way it was before this run.

    The record is committed BEFORE the settings are written, so a
    settings write that fails has to take that back: a record naming a
    value the settings never got makes the removal path compare the
    current value against a digest it can never match, and keep the key
    FOREVER. `prior` is the record's bytes as they were, or None when
    there was no record.
    """
    if prior is None:
        clear_owned(path)
        return
    target = owned_file_for(path)
    fd, tmp = tempfile.mkstemp(dir=os.path.dirname(target), prefix=".owned-", suffix=".tmp")
    try:
        with os.fdopen(fd, "wb") as fh:
            fh.write(prior)
        os.chmod(tmp, 0o600)
        os.replace(tmp, target)
    except BaseException:
        try:
            os.unlink(tmp)
        except OSError:
            pass
        raise


def settings_hold_a_secret(settings):
    """True when the settings hold a resolved credential.

    A credential that was resolved from a staged secret is written into
    settings.json as a plain string. Such a file must not be readable
    by everyone on the box, so the file's mode is tightened to 0600.
    """
    gens = settings.get("textGenerators")
    if gens is None:
        return False
    items = gens.values() if isinstance(gens, dict) else gens if isinstance(gens, list) else []
    for gen in items:
        if not isinstance(gen, dict):
            continue
        key = gen.get("apiKey")
        # A declared empty apiKey is a keyless endpoint, not a credential.
        if isinstance(key, str) and key != "":
            return True
    return False


raw = os.environ.get("STRATUM_COMPONENT_SETTINGS", "").strip()
unset = os.environ.get("STRATUM_COMPONENT_SETTINGS_UNSET", "").strip() not in ("", "0")

# The removal path needs no declaration: it takes back what stratum
# wrote, as the sidecar records it.
if not raw and not unset:
    sys.exit(0)
wanted = {}
# A removal does not use the declaration at all: it reads the sidecar
# and gives the operator back what stratum wrote. So the declaration is
# not parsed and the secrets it names are not resolved on this path.
#
# That matters because a removal is not run with the secrets directory:
# `stratum delete` builds the environment without STRATUM_SECRETS_DIR
# (internal/apply/delete.go adds only STRATUM_PURGE, unlike
# component.go), so a declaration naming a secret would fail resolution
# with exit 5 before the removal was ever reached - and every fleet
# setting declared with {secret = NAME} would survive `stratum delete`.
if not unset:
    try:
        wanted = json.loads(raw)
    except ValueError as e:
        print(f"    [FAIL] settings is not valid JSON: {e}", file=sys.stderr)
        sys.exit(1)
    if not isinstance(wanted, dict):
        print("    [FAIL] settings must be a table", file=sys.stderr)
        sys.exit(1)
    unknown = sorted(set(wanted) - OWNED)
    if unknown:
        print("    [FAIL] settings keys not fleet-owned: " + ", ".join(unknown)
              + " (allowed: " + ", ".join(sorted(OWNED)) + ")", file=sys.stderr)
        sys.exit(1)

# textGenerators is the only owned key that can carry a credential.
# A plain-string apiKey is refused so a secret never lives in fleet
# config; it must be {"secret": NAME}, read from STRATUM_SECRETS_DIR.
secrets_dir = os.environ.get("STRATUM_SECRETS_DIR", "")
gens = wanted.get("textGenerators")
if gens is not None and not unset:
    items = gens.values() if isinstance(gens, dict) else gens if isinstance(gens, list) else None
    if items is None:
        print("    [FAIL] textGenerators must be a table or array", file=sys.stderr)
        sys.exit(1)
    for index, gen in enumerate(items):
        if not isinstance(gen, dict):
            # A generator entry that is not a table cannot be read for
            # its apiKey, so it cannot be checked for a credential. It is
            # refused rather than skipped: writing it into settings.json
            # and reporting success breaks the contract that an unknown
            # answer must not look like a success.
            where = f"entry {index}" if isinstance(gens, list) else "an entry"
            print(f"    [FAIL] textGenerators {where} is not a table;"
                  " every generator must be a table with its apiKey",
                  file=sys.stderr)
            sys.exit(1)
        if gen.get("apiKey") in (None, ""):
            # An absent or empty apiKey is a keyless endpoint: allowed.
            continue
        key = gen["apiKey"]
        label = gen.get("label") or gen.get("baseUrl") or "?"
        if isinstance(key, str):
            # The value itself is never printed; only where it was found.
            print(f"    [FAIL] textGenerators {label}: apiKey is a literal value;"
                  " it must be {secret = NAME} so the secret stays out of fleet config",
                  file=sys.stderr)
            sys.exit(3)
        if not isinstance(key, dict) or set(key) != {"secret"} or not isinstance(key["secret"], str) or not key["secret"]:
            print(f"    [FAIL] textGenerators {label}: apiKey must be {{secret = NAME}}", file=sys.stderr)
            sys.exit(4)
        name = key["secret"]
        sp = os.path.join(secrets_dir, name) if secrets_dir and "/" not in name else ""
        if not sp or not os.path.isfile(sp):
            print(f'    [FAIL] textGenerators {label}: secret "{name}" not staged in {secrets_dir or "(no STRATUM_SECRETS_DIR)"}',
                  file=sys.stderr)
            sys.exit(5)
        with open(sp) as fh:
            value = fh.read().strip()
        # A staged secret that is present but empty carries no credential.
        # Deploying it as "" would write a keyless endpoint into the
        # fleet config and report success. A DECLARED empty apiKey (the
        # keyless-endpoint form) is a different thing and stays allowed.
        if not value:
            print(f'    [FAIL] textGenerators {label}: secret "{name}" is empty',
                  file=sys.stderr)
            sys.exit(6)
        gen["apiKey"] = value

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
owned = read_owned(path)

changed = [k for k, v in wanted.items() if k not in settings or settings[k] != v]

# A key stratum wrote before, whose value in settings.json is no longer
# the one stratum wrote: the operator has taken it over.
#
# Such a key must NOT be overwritten. Overwriting it destroys the
# operator's later choice with no failure anywhere, and the record -
# which still names the operator's ORIGINAL value - makes a later
# removal give THAT value back, so the value the operator chose after
# stratum's write is lost for good.
#
# The fleet value does not win here. Ownership is decided by who wrote
# the value that is in the file, not by who declared it.
operator_owned = []
for key in changed:
    entry = owned.get(key)
    if entry is None:
        continue
    if value_digest(settings.get(key)) != entry.get("written"):
        operator_owned.append(key)
changed = [k for k in changed if k not in operator_owned]


if os.environ.get("STRATUM_COMPONENT_SETTINGS_UNSET", "").strip() not in ("", "0"):
    # REMOVAL. Take back only what stratum wrote.
    #
    # A key is removed only when settings.json still holds the value the
    # record names. If the operator changed it since, the value is theirs
    # and stays. The key's previous value is put back, and a key the
    # operator never had is removed rather than set to an empty value.
    #
    # A key the record names that is NOT in settings.json any more has
    # no value left to take back, so it is not stratum's to keep
    # owning: leaving its entry in the record keeps the uninstaller on
    # the "stratum still owns something" branch for a setting that is
    # already gone.
    removed, kept, absent = [], [], []
    for key, entry in owned.items():
        if key not in settings:
            absent.append(key)
            continue
        if value_digest(settings.get(key)) != entry.get("written"):
            kept.append(key)
            continue
        # An operator's value that was EXPLICITLY null and a key the
        # operator never had are different things. The record says
        # which: previous_present is true when the key was there, even
        # when its value was null. An older record without that flag
        # falls back to "a previous value that is not null means the
        # key was there".
        present = entry.get("previous_present")
        if present is None:
            present = entry.get("previous", None) is not None
        if present:
            settings[key] = entry.get("previous", None)
        else:
            settings.pop(key, None)
        removed.append(key)

    # What the record keeps naming after this run: only the keys whose
    # value the operator owns now. The keys taken back and the keys that
    # are already gone are dropped from it.
    remaining = {k: v for k, v in owned.items() if k in kept}

    if not removed:
        # Nothing to take back, but the record still has to say what it
        # owns. A record whose keys are all gone is cleared: keeping it
        # would leave the uninstaller reporting that stratum still owns
        # settings that are not there.
        try:
            if remaining:
                write_owned(path, remaining)
            elif owned:
                clear_owned(path)
        except OSError as e:
            print(f"    [FAIL] cannot write the ownership record: {e}", file=sys.stderr)
            sys.exit(9)
        if kept:
            print("    [..] left the fleet settings in settings.json: "
                  + ", ".join(sorted(kept))
                  + " no longer hold the value stratum set")
        else:
            print("    [..] nothing of stratum's is in settings.json")
        sys.exit(0)

    # The settings file is written FIRST, and the record is cleared only
    # after the rename succeeds.
    #
    # The record-first order was wrong here. If the record went first and
    # the settings write then failed, the settings still held the fleet
    # key and the resolved secret while the record was already gone: the
    # uninstall would report that the settings and the ownership record
    # were removed, and a later healthy converge would see the fleet
    # value still in place, report "already converged" and never restore
    # the record - so the ownership of that key was lost for good.
    #
    # Writing the file first makes the failure the other way round: the
    # settings still hold the fleet value AND the record still names it,
    # so the ownership survives and a later removal can take it back.
    try:
        mode = os.stat(path).st_mode & 0o777
    except OSError:
        mode = 0o600
    # A file that still holds a credential must not stay readable by
    # everyone, whether or not this run wrote the credential itself.
    if settings_hold_a_secret(settings):
        mode = 0o600
    d = os.path.dirname(path) or "."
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
        # temp file next to the user's settings directory, and the
        # failure gets its own exit code so the caller can tell an
        # unwritable settings directory from an unusable settings file.
        if tmp is not None:
            try:
                os.unlink(tmp)
            except OSError:
                pass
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

    # The settings are written and carry the operator's value back. Now
    # the record can go: it names what stratum wrote, and that is what
    # has just been taken back.
    try:
        if remaining:
            write_owned(path, remaining)
        else:
            clear_owned(path)
    except OSError as e:
        print("    [FAIL] cannot write the ownership record: %s" % e, file=sys.stderr)
        print("    [..] the settings were written, but the ownership record "
              "still names what stratum wrote")
        sys.exit(9)

    print("    [OK] removed the fleet settings stratum set: " + ", ".join(sorted(removed)))
    if kept:
        print("    [..] left the fleet settings the operator owns: " + ", ".join(sorted(kept)))
    sys.exit(0)

if not changed:
    # A file that holds a credential must not stay readable by everyone,
    # even when this run had nothing to write. The write path below
    # tightens the mode; the already-converged path has to do the same
    # or a file left at 0644 by an earlier run (or by the operator)
    # keeps a token readable by everyone.
    if settings_hold_a_secret(settings):
        try:
            mode = os.stat(path).st_mode & 0o777
        except OSError:
            mode = 0o600
        if mode & 0o077:
            try:
                os.chmod(path, 0o600)
            except OSError as e:
                print(f"    [FAIL] cannot tighten the mode of {path} to 0600: {e}",
                      file=sys.stderr)
                sys.exit(11)
    print("    [OK] t3 settings already converged")
    if operator_owned:
        print("    [..] left the fleet settings the operator owns: "
              + ", ".join(sorted(operator_owned)))
    sys.exit(0)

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

settings.update(wanted)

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
    write_owned(path, new_owned)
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
