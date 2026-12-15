#!/usr/bin/env python3
"""The fleet declaration: what settings converge was asked to write.

settings-converge.py reads STRATUM_COMPONENT_SETTINGS from the
environment: a JSON object whose top-level keys are t3 settings. Only
the keys in OWNED are written; anything else is rejected so the operator
cannot clobber machine-local state (providerInstances,
linkedEnvironmentsEnabled, secrets) through this path.

A declaration may name a SECRET rather than a value: an apiKey of
{"secret": NAME} is read from STRATUM_SECRETS_DIR/NAME, so a credential
never lives in fleet config. The resolution happens here, before the
settings are touched, so a staging failure is reported without having
changed anything.

Usage: imported by settings-converge.py, not run.
"""

import json, os, sys

OWNED = {
    "favorites",
    "providerModelPreferences",
    "defaultModelSelection",
    "fallbackModelSelection",
    "textGenerationModelSelection",
    "reviewGuideModelSelection",
    "textGenerators",
}


def parse_declaration():
    """The settings this run was asked to write, and whether it removes.

    Returns the wanted table and whether this is a removal. A removal
    does not use the declaration at all: it reads the sidecar and gives
    the operator back what stratum wrote. So the declaration is not
    parsed and the secrets it names are not resolved on that path.

    That matters because a removal is not run with the secrets
    directory: `stratum delete` builds the environment without
    STRATUM_SECRETS_DIR (internal/apply/delete.go adds only
    STRATUM_PURGE, unlike component.go), so a declaration naming a
    secret would fail resolution with exit 5 before the removal was
    ever reached - and every fleet setting declared with
    {secret = NAME} would survive `stratum delete`.
    """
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
    # Key PRESENCE, not a non-None value. `wanted.get("textGenerators")`
    # returns None for both an absent key and an explicit
    # `textGenerators = null`, so a null passed the shape check and was
    # written into settings.json as an invalid value while the run
    # reported success. An explicit null is not a value stratum can
    # write, so it is refused.
    has_gens = "textGenerators" in wanted
    gens = wanted.get("textGenerators")
    if has_gens and gens is None:
        print("    [FAIL] textGenerators is null; it must be a table or an "
              "array of tables", file=sys.stderr)
        sys.exit(1)
    if has_gens and not unset:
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
            # An ABSENT apiKey is a keyless endpoint: allowed. An EXPLICIT
            # null is not: `gen.get("apiKey") in (None, "")` treats both the
            # same, so a null bypassed the malformed-reference refusal
            # below and was written as a keyless generator. Presence and
            # value are different questions here.
            if "apiKey" not in gen:
                continue
            key = gen["apiKey"]
            if key == "":
                continue
            if key is None:
                print("    [FAIL] textGenerators entry has apiKey = null; "
                      "an endpoint with no key omits apiKey entirely, and a "
                      "keyed endpoint must be {secret = NAME}",
                      file=sys.stderr)
                sys.exit(4)
            # The entry is identified by its INDEX, never by its
            # label or baseUrl. Both are operator-controlled strings and
            # either can hold a credential: printing them put a secret
            # into the deploy log, which is exactly the thing the
            # {secret = NAME} form exists to prevent. The index says
            # which entry to look at and reveals nothing.
            where = f"entry {index}" if isinstance(gens, list) else "an entry"
            if isinstance(key, str):
                # The value itself is never printed; only where it was found.
                print(f"    [FAIL] textGenerators {where}: apiKey is a literal value;"
                      " it must be {secret = NAME} so the secret stays out of fleet config",
                      file=sys.stderr)
                sys.exit(3)
            if not isinstance(key, dict) or set(key) != {"secret"} or not isinstance(key["secret"], str) or not key["secret"]:
                print(f"    [FAIL] textGenerators {where}: apiKey must be {{secret = NAME}}", file=sys.stderr)
                sys.exit(4)
            name = key["secret"]
            sp = os.path.join(secrets_dir, name) if secrets_dir and "/" not in name else ""
            if not sp or not os.path.isfile(sp):
                print(f'    [FAIL] textGenerators {where}: secret "{name}" not staged in {secrets_dir or "(no STRATUM_SECRETS_DIR)"}',
                      file=sys.stderr)
                sys.exit(5)
            # A staged secret that exists but cannot be read, or that is not
            # UTF-8, must not crash the run. An uncaught OSError or
            # UnicodeDecodeError exits 1, the code reserved for an unusable
            # DECLARATION, which hides the real fault behind a wrong
            # reason. The read is guarded and fails with the same code as
            # the other staging failures, naming the secret.
            try:
                with open(sp) as fh:
                    value = fh.read().strip()
            except (OSError, UnicodeDecodeError) as e:
                print(f'    [FAIL] textGenerators {where}: secret "{name}" could not be read: {e}',
                      file=sys.stderr)
                sys.exit(5)
            # A staged secret that is present but empty carries no credential.
            # Deploying it as "" would write a keyless endpoint into the
            # fleet config and report success. A DECLARED empty apiKey (the
            # keyless-endpoint form) is a different thing and stays allowed.
            if not value:
                print(f'    [FAIL] textGenerators {where}: secret "{name}" is empty',
                      file=sys.stderr)
                sys.exit(6)
            gen["apiKey"] = value

    return wanted, unset

