#!/usr/bin/env python3
"""The ownership record of t3's settings.json.

settings-converge.py writes fleet-owned keys into settings.json and has
to take them back later. To do that it has to know two things: which
keys it wrote, and what the operator's value was before its first write.
Both live in a sidecar next to the settings file
(.stratum-owned-settings), and this module owns that sidecar.

The record is the v2 marker: `version`, `base_dir`, and an `owned`
table whose entries name a DIGEST of the value stratum wrote, so that a
later removal can tell its own value from one the operator set, plus
the operator's own value and whether it was there at all, so a removal
can put it back exactly.

Usage: imported by settings-converge.py, not run.
"""

import json, os, sys, tempfile
import hashlib

# The version of the ownership marker this stratum reads and writes.
# The marker is a table whose top-level keys are metadata (the version,
# the base directory) and whose `owned` table holds the per-key entries.
# The version is explicit because the marker changed shape, and a reader
# that treats every top-level marker key as an owned SETTING would write
# "version" into settings.json. A version this reader does not know is
# refused (exit 13), not guessed at.
MARKER_VERSION = 2

# The base directory the fleet value was written into.
#
# The uninstall resolves the settings directory from the systemd drop-in
# (T3CODE_HOME) while the install resolves it from the environment, and
# the two can disagree. When they do, the uninstall cleans up one
# directory and the fleet value stays in the other, and the run reports
# success. The marker names the directory the value is actually in, so
# the cleanup can find it.
def resolve_base_dir(path):
    """The base directory the settings file lives in."""
    env = os.environ.get("STRATUM_T3_BASE_DIR", "").strip()
    if env:
        return env
    return os.path.dirname(os.path.dirname(os.path.abspath(path)))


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

    The record is the v2 marker: `version`, `base_dir`, and an `owned`
    table whose entries name a DIGEST of the value stratum wrote, so
    that a later removal can tell its own value from one the operator
    set.

    A record that EXISTS but cannot be read or parsed is fatal (exit
    10), not "no record". Treating it as no record looked safe but was
    not: the converge then recorded the operator's value as the fleet
    value it had just found, so a later removal gave the fleet value
    back and cleared the record - the injected setting survived
    `stratum delete` while the run reported success. A missing record
    is a different thing: there is nothing to know, and that is a
    normal first run.

    A record that this reader cannot INTERPRET is fatal on the same
    code (exit 10), not on a different one: an unknown version, a
    missing base directory and a non-table `owned` all mean the same
    thing - what stratum owns is unknown - and they are the same
    condition as a record that does not parse. A newer marker may hold
    entries this reader cannot interpret, and treating them as "not
    owned" would leave the fleet's credential in place while reporting
    success.

    Exit 13 is NOT used here. It is reserved for the one refusal that
    is about the SETTINGS rather than the record: the settings file
    holds a credential-bearing value that no ownership record names.
    A caller that sees 13 has to be able to say "a credential is
    involved and stratum refused to take it over"; a record it cannot
    read is a different question, and reusing the code would make the
    two indistinguishable.
    """
    try:
        with open(owned_file_for(path)) as fh:
            record = json.load(fh)
    except FileNotFoundError:
        return {}, None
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

    version = record.get("version")
    if version != MARKER_VERSION:
        print(f"    [FAIL] the ownership record {owned_file_for(path)} "
              f"has version {version!r}, but this stratum reads version "
              f"{MARKER_VERSION}; refusing to touch settings it cannot "
              f"interpret", file=sys.stderr)
        sys.exit(10)

    base_dir = record.get("base_dir")
    if not isinstance(base_dir, str) or not base_dir:
        print(f"    [FAIL] the ownership record {owned_file_for(path)} "
              f"does not name the base directory it was written into",
              file=sys.stderr)
        sys.exit(10)

    entries = record.get("owned")
    if not isinstance(entries, dict):
        print(f"    [FAIL] the ownership record {owned_file_for(path)} "
              f"does not describe the settings it owns as a table",
              file=sys.stderr)
        sys.exit(10)
    for key, entry in entries.items():
        if not isinstance(entry, dict):
            print(f"    [FAIL] the ownership record {owned_file_for(path)} "
                  f"does not describe {key} as a table", file=sys.stderr)
            sys.exit(10)
        # The entry shape is checked, not just its type. An entry with
        # no "written" digest is not an entry this reader can act on:
        # settings_flow.py compares the value in settings.json against
        # entry["written"] to decide whether the operator took the key
        # over, and a missing digest compares unequal, so the key reads
        # as operator-owned, the converge reports success without
        # applying the declared value, and the credential refusal is
        # skipped because the key IS in the record. A half-written entry
        # therefore fails in the one place that must not fail quietly.
        #
        # The same applies to the restore metadata: a removal gives the
        # operator's previous value back, so an entry with no
        # "previous_present" flag or a "previous" of the wrong type
        # would restore the wrong thing, or clear a key that was never
        # there.
        if not isinstance(entry.get("written"), str) or not entry["written"]:
            print(f"    [FAIL] the ownership record {owned_file_for(path)} "
                  f"does not record what stratum wrote for {key}: the "
                  f"'written' digest is missing or not a string",
                  file=sys.stderr)
            sys.exit(10)
        if not isinstance(entry.get("previous_present"), bool):
            print(f"    [FAIL] the ownership record {owned_file_for(path)} "
                  f"does not record whether {key} was there before stratum "
                  f"wrote it: 'previous_present' is missing or not a bool",
                  file=sys.stderr)
            sys.exit(10)
        if "previous" not in entry:
            print(f"    [FAIL] the ownership record {owned_file_for(path)} "
                  f"does not record the value {key} had before stratum "
                  f"wrote it: 'previous' is missing", file=sys.stderr)
            sys.exit(10)
    return entries, base_dir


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


def same_value(left, right):
    """Whether two settings values are the same value.

    Plain equality is not enough. In Python, True == 1 and False == 0,
    so a declared value of true compares equal to a settings file that
    holds 1. A converge would then read the key as already converged,
    report success, and leave the operator's 1 in place when the
    declaration said true.

    The comparison is therefore type-sensitive: a boolean and an
    integer are different values even when Python says they are equal.
    Numbers of different types still compare by value, because JSON
    does not distinguish 1 from 1.0 the way it distinguishes 1 from
    true, and a declared 1 against a stored 1.0 is the same number.
    """
    if isinstance(left, bool) != isinstance(right, bool):
        return False
    if isinstance(left, (int, float)) and isinstance(right, (int, float)):
        return left == right
    if type(left) is not type(right):
        return False
    if isinstance(left, dict):
        if set(left) != set(right):
            return False
        return all(same_value(left[k], right[k]) for k in left)
    if isinstance(left, list):
        if len(left) != len(right):
            return False
        return all(same_value(a, b) for a, b in zip(left, right))
    return left == right


def write_owned(path, entries, base_dir):
    """Record what stratum wrote, so a later removal can recognise it."""
    target = owned_file_for(path)
    record = {
        "version": MARKER_VERSION,
        "base_dir": base_dir,
        "owned": entries,
    }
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
    """Remove the ownership record.

    An ABSENT record is the wanted state, so it is not an error. Any
    other failure to remove it IS an error and is raised: the record
    still names what stratum owns, and a caller that reports success
    while the record survives leaves the uninstaller claiming that
    stratum still owns settings that are not there.

    Swallowing every OSError here made the exit 9 guards in
    settings-converge.py unreachable, because the only call they guard
    could not fail.
    """
    try:
        os.unlink(owned_file_for(path))
    except FileNotFoundError:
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
