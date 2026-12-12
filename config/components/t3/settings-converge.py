#!/usr/bin/env python3
"""Converge fleet-owned keys of t3's settings.json.

Reads STRATUM_COMPONENT_SETTINGS from the environment: a JSON object
whose top-level keys are t3 settings. Only keys in OWNED are written;
anything else is rejected so the operator cannot clobber machine-local
state (providerInstances, linkedEnvironmentsEnabled, secrets) through
this path. Keys the operator does not declare are left untouched, so a
user's local edits to undeclared keys survive.

Usage: settings-converge.py <settings.json path>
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
print("    [OK] t3 settings converged: " + ", ".join(sorted(changed)))
