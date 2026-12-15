#!/usr/bin/env python3
"""The decisions a converge makes about what it owns.

settings-converge.py has three answers to give before it writes
anything, and each of them is a refusal or a take-back rather than a
write:

  - a key whose OPERATOR value holds a credential is not taken over
    (exit 14): recording the operator's value would keep a second
    cleartext copy of the credential in the ownership record, and a
    digest could not put the credential back;
  - a key stratum wrote before, whose value the operator has since
    changed, belongs to the operator and is not overwritten;
  - a removal takes back only what stratum wrote.

They live here so the script that writes settings.json is about
writing, and the decisions that decide what may be written are
readable on their own.

Usage: imported by settings-converge.py, not run.
"""

import os, sys

from settings_owned import same_value, value_digest
from settings_secrets import settings_hold_a_secret, value_holds_a_secret


def refuse_unowned_credentials(path, settings, owned, changed):
    """Refuse to take over a key whose operator value holds a credential.

    Exits 14 when such a key is in the set to be written, and changes
    nothing at all when it is not.
    """
    # A key whose OPERATOR value holds a credential is not taken over.
    #
    # The record has to answer two questions: is the value in the settings
    # still the value stratum wrote, and what was there before stratum's
    # first write so it can be put back exactly. The second question needs
    # the operator's value ITSELF, not a digest of it, because a digest
    # cannot be written back into the settings file.
    #
    # So for a key whose operator value holds a credential, recording the
    # operator's value means a SECOND cleartext copy of that credential on
    # disk, in a sidecar whose whole job is to sit next to the settings
    # file. The record is written 0600 next to a settings file that is
    # tightened to 0600, so the copy is not newly exposed to another
    # reader - but it is still a second copy, and a copy that outlives the
    # settings file it was copied from: remove the settings and the
    # credential is still on disk, in a file no one knows to look in.
    #
    # The alternative - a digest of the operator's value - cannot restore
    # it, so a removal would leave the operator's credential REPLACED by
    # the fleet's, or dropped. That is worse than either other option: it
    # destroys the operator's credential silently.
    #
    # So neither is done. A key whose operator value holds a credential is
    # NOT taken over: stratum refuses, names the key, and changes nothing.
    # The operator's credential stays exactly where it is, in the one file
    # that is supposed to hold it, and the fleet value for that key is not
    # applied until the operator clears the credential themselves. The
    # refusal is a nonzero exit, so the apply layer does not report a
    # convergence that did not happen.
    #
    # Refusing the takeover is also what makes the rule above hold for
    # EVERY record, not just for the ones written today: the only way a
    # credential could reach the record is as the `previous` of a key
    # stratum took over, and a credential-bearing operator value is never
    # taken over. So the record is credential-free by construction, and a
    # removal can always put the operator's original value back exactly,
    # without keeping a second copy of anything.
    #
    # A key stratum ALREADY owns is not affected: the operator's value was
    # recorded at the first write, and that first write could only happen
    # for a value that holds no credential. This refusal is about
    # recording a credential for the FIRST time.
    refused = []
    for key in changed:
        entry = owned.get(key)
        if entry is not None:
            # Already recorded. The credential (if any) is already in the
            # record from the first write; refusing now would strand the
            # key and leave the record and the settings disagreeing.
            continue
        if not value_holds_a_secret(settings.get(key)):
            continue
        refused.append(key)

    if refused:
        for key in refused:
            print(f"    [FAIL] {path} holds a credential in {key}, and stratum does "
                  f"not own that key: taking it over would keep a second copy of "
                  f"the credential in the ownership record, and a digest could not "
                  f"put the credential back", file=sys.stderr)
        print(f"    [..] clear the credential in {', '.join(sorted(refused))} first, "
              f"or leave that key to the operator")
        sys.exit(14)


def operator_owned_keys(settings, owned, changed):
    """The keys the operator has taken over, and the keys left to write.

    A key stratum wrote before, whose value in settings.json is no
    longer the one stratum wrote, belongs to the operator. Overwriting
    it would destroy the operator's later choice with no failure
    anywhere, and the record - which still names the operator's
    ORIGINAL value - makes a later removal give THAT value back, so
    the value the operator chose after stratum's write is lost for
    good.

    The fleet value does not win here. Ownership is decided by who
    wrote the value that is in the file, not by who declared it.
    """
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

    return operator_owned, [k for k in changed if k not in operator_owned]



def report_already_converged(path, settings, wanted, owned, operator_owned):
    """Report a file that already holds what this run would write.

    Exits 0. A file that holds a credential must not stay readable by
    everyone, even when this run had nothing to write, so the mode is
    tightened first.
    """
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

    # The settings ALREADY hold the value this run was going to write,
    # and NO ownership record names it.
    #
    # The record is written BEFORE the settings, so a value in the file
    # without a record naming it means the record was lost, or the value
    # was put there by someone else, or the settings were copied in from
    # another machine. What it does NOT mean is that stratum owns the
    # value: nothing here says so.
    #
    # The old behaviour was to report "already converged" and exit 0.
    # That is a success report for a state whose ownership is unknown.
    # It matters most when the value holds a CREDENTIAL: the removal
    # path takes back only what a record names, so a credential nothing
    # names survives `stratum delete` for good, while the uninstall
    # reports success and the converge reported success too. Nothing
    # ever says the credential is still on disk.
    #
    # So a credential-bearing value that no record names is REFUSED.
    # The mode was tightened above, so the credential is at least
    # owner-only by the time the refusal is printed.
    #
    # A value that holds no credential is not refused. There is nothing
    # secret to leave behind, and refusing would break the two ordinary
    # cases this path serves: a declared value the operator already had
    # (a null that is already there, for one), and a fleet value the
    # operator had set to the same thing themselves. Neither is a
    # credential, and neither can be taken back wrongly - the removal
    # path leaves a value it does not own alone, which is the right
    # answer for a value that is not stratum's.
    #
    # The refusal is per KEY, not per FILE. A record that exists but
    # names some OTHER key does not make this key owned: the question
    # is whether a record names THIS key, and "the record is not empty"
    # is not the same answer. Gating the whole block on an empty
    # record let a machine with a record for one key skip the refusal
    # for a credential-bearing key no record named.
    for key in sorted(wanted):
        if key in owned:
            continue
        if key not in settings or not same_value(settings[key], wanted[key]):
            continue
        if not value_holds_a_secret(wanted[key]):
            continue
        print(f"    [FAIL] {path} already holds the value of {key}, and that "
              f"value holds a credential, but no ownership record names it: "
              f"stratum cannot tell whether it owns the credential",
              file=sys.stderr)
        print(f"    [..] delete {key} from {path} and converge again: stratum "
              f"will then write it and record it without keeping a copy "
              f"of the credential")
        sys.exit(13)

    print("    [OK] t3 settings already converged")
    if operator_owned:
        print("    [..] left the fleet settings the operator owns: "
              + ", ".join(sorted(operator_owned)))
    sys.exit(0)
