#!/usr/bin/env python3
"""Enable provider instances in t3's settings.json.

Reads STRATUM_COMPONENT_ENABLE_PROVIDERS from the environment, which is
either a comma-separated list of driver names (the historical form) or
a JSON array whose entries are driver names or tables with a driver and
an environment array. Each environment entry carries a name and either
a literal value or a secret name staged in STRATUM_SECRETS_DIR.

A secret is written to settings.json with sensitive = true so t3code
redacts it in logs and diffs.

Usage: provider-env.py <settings.json path>
"""

import json, os, sys, tempfile

path = sys.argv[1]
providers_raw = os.environ.get("STRATUM_COMPONENT_ENABLE_PROVIDERS", "")
secrets_dir = os.environ.get("STRATUM_SECRETS_DIR", "")
cli_for = {"claudeAgent": "claude"}

try:
    with open(path) as fh:
        settings = json.load(fh)
    if not isinstance(settings, dict):
        settings = {}
except (OSError, ValueError):
    settings = {}

instances = settings.setdefault("providerInstances", {})
if not isinstance(instances, dict):
    instances = {}
    settings["providerInstances"] = instances

import shutil

if providers_raw.lstrip().startswith("["):
    try:
        providers = json.loads(providers_raw)
    except ValueError as e:
        print(f'    [FAIL] enable_providers is not valid JSON: {e}', file=sys.stderr)
        sys.exit(1)
    if not isinstance(providers, list):
        print('    [FAIL] enable_providers JSON is not an array', file=sys.stderr)
        sys.exit(1)
else:
    providers = [p.strip() for p in providers_raw.split(",") if p.strip()]

changed = []
for entry in providers:
    if isinstance(entry, str):
        driver = entry
        environment = None
    elif isinstance(entry, dict):
        driver = entry.get("driver", "")
        environment = entry.get("environment")
    else:
        print(f'    [SKIP] enable_providers entry is not a string or table: {entry!r}', file=sys.stderr)
        continue
    if not driver:
        print('    [SKIP] enable_providers table has no driver', file=sys.stderr)
        continue

    cli = cli_for.get(driver, driver)
    if shutil.which(cli) is None:
        print(f'    [SKIP] {driver}: CLI "{cli}" not on PATH', file=sys.stderr)
        continue

    existing = instances.get(driver)
    if not isinstance(existing, dict):
        existing = {"driver": driver}
        instances[driver] = existing
    if existing.get("enabled") is False:
        print(f'    [SKIP] {driver}: enabled=false already set', file=sys.stderr)
        continue
    if existing.get("enabled") is True and existing.get("environment") is not None:
        continue

    existing["enabled"] = True
    existing["driver"] = driver

    if environment is not None:
        if not isinstance(environment, list):
            print(f'    [FAIL] {driver}: environment is not an array', file=sys.stderr)
            sys.exit(1)
        env_out = []
        for env_entry in environment:
            if not isinstance(env_entry, dict):
                print(f'    [FAIL] {driver}: environment entry is not a table: {env_entry!r}', file=sys.stderr)
                sys.exit(1)
            name = env_entry.get("name", "")
            if not name:
                print(f'    [FAIL] {driver}: environment entry has no name', file=sys.stderr)
                sys.exit(1)
            out = {"name": name}
            if "value" in env_entry:
                out["value"] = env_entry["value"]
            if "secret" in env_entry:
                secret_name = env_entry["secret"]
                secret_path = os.path.join(secrets_dir, secret_name) if secrets_dir else ""
                if not secret_path or not os.path.isfile(secret_path):
                    print(f'    [FAIL] {driver}: secret "{secret_name}" not found at {secret_path or "(no STRATUM_SECRETS_DIR)"}', file=sys.stderr)
                    sys.exit(1)
                with open(secret_path) as sf:
                    out["value"] = sf.read().rstrip("\n")
                out["sensitive"] = True
            if "valueRedacted" in env_entry:
                out["valueRedacted"] = env_entry["valueRedacted"]
            env_out.append(out)
        existing["environment"] = env_out

    changed.append(driver)

if changed:
    mode = 0o600
    try:
        mode = os.stat(path).st_mode & 0o777
    except OSError:
        pass
    fd, tmp = tempfile.mkstemp(dir=os.path.dirname(path), prefix=".settings-", suffix=".tmp")
    try:
        with os.fdopen(fd, "w") as fh:
            json.dump(settings, fh, indent=2)
            fh.write("\n")
        try:
            os.chmod(tmp, mode)
        except OSError:
            pass
        os.replace(tmp, path)
        for prov in changed:
            print(f'    [OK] enabled provider instance "{prov}" in settings.json')
    except BaseException:
        try:
            os.unlink(tmp)
        except OSError:
            pass
        raise
