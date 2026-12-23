#!/usr/bin/env python3
"""Taking the fleet settings back out of settings.json.

When a converge is asked to REMOVE what stratum wrote, it takes back
only the values the ownership record names, and only while
settings.json still holds them. A value the operator changed since
belongs to the operator and stays.

This is the removal path of the t3 converge, in a file of its own so
the file that WRITES settings.json stays about writing.

Usage: imported by settings-converge.py, not run.
"""

import json, os, sys, tempfile

from settings_owned import clear_owned, value_digest, write_owned
from settings_secrets import settings_hold_a_secret


def remove_fleet_settings(path, settings, owned, base_dir, marker_base_dir=None):
    """Take back only what stratum wrote.

    A key is removed only when settings.json still holds the value the
    record names. If the operator changed it since, the value is theirs
    and stays. The key's previous value is put back, and a key the
    operator never had is removed rather than set to an empty value.

    marker_base_dir is the base directory the RECORD names, which is
    not always the one this run resolves. The record is rewritten with
    the recorded base dir, not the resolved one: a record that says it
    was written into /old/base must keep saying that, or a later
    cleanup looks in the wrong settings tree for the record.
    """
    if marker_base_dir:
        base_dir = marker_base_dir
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
                write_owned(path, remaining, base_dir)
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
            write_owned(path, remaining, base_dir)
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

