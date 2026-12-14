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
Only a secret's NAME is ever printed, never its value.

An ABSENT settings file is empty and is created. A PRESENT one that
cannot be read or parsed is never replaced: the machine-local keys this
script promises to preserve would be lost, and the run reports success.
"""

import json, os, sys, tempfile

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
raw = os.environ.get("STRATUM_COMPONENT_SETTINGS", "").strip()
if not raw:
    sys.exit(0)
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
if gens is not None:
    items = gens.values() if isinstance(gens, dict) else gens if isinstance(gens, list) else None
    if items is None:
        print("    [FAIL] textGenerators must be a table or array", file=sys.stderr)
        sys.exit(1)
    for gen in items:
        if not isinstance(gen, dict) or gen.get("apiKey") in (None, ""):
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

changed = [k for k, v in wanted.items() if settings.get(k) != v]
if not changed:
    print("    [OK] t3 settings already converged")
    sys.exit(0)
settings.update(wanted)

# The file's mode is the user's choice, not ours. mkstemp creates 0600, so
# a plain write would silently tighten every settings.json to owner-only.
# install.sh's own settings writers preserve the mode for the same reason.
try:
    mode = os.stat(path).st_mode & 0o777
except OSError:
    mode = 0o600

d = os.path.dirname(path) or "."
fd, tmp = tempfile.mkstemp(dir=d, prefix=".settings.", suffix=".json")
try:
    with os.fdopen(fd, "w") as fh:
        json.dump(settings, fh, indent=2)
        fh.write("\n")
    try:
        os.chmod(tmp, mode)
    except OSError:
        pass
    os.replace(tmp, path)
except BaseException:
    # A failed write must not leave the settings content behind in a
    # temp file next to the user's settings directory.
    try:
        os.unlink(tmp)
    except OSError:
        pass
    raise
print("    [OK] t3 settings converged: " + ", ".join(sorted(changed)))  # names only, never values
