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
Only a secret's NAME is ever printed, never its value.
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
            gen["apiKey"] = fh.read().strip()

try:
    with open(path) as fh:
        settings = json.load(fh)
    if not isinstance(settings, dict):
        settings = {}
except (OSError, ValueError):
    settings = {}

changed = [k for k, v in wanted.items() if settings.get(k) != v]
if not changed:
    print("    [OK] t3 settings already converged")
    sys.exit(0)
settings.update(wanted)

d = os.path.dirname(path) or "."
fd, tmp = tempfile.mkstemp(dir=d, prefix=".settings.", suffix=".json")
with os.fdopen(fd, "w") as fh:
    json.dump(settings, fh, indent=2)
    fh.write("\n")
os.replace(tmp, path)
print("    [OK] t3 settings converged: " + ", ".join(sorted(changed)))  # names only, never values
