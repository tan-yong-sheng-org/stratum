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
for index, entry in enumerate(providers):
    if isinstance(entry, str):
        driver = entry
        environment = None
        declares_environment = False
        # A plain driver name declares nothing. It does not say the
        # environment was dropped either - it says nothing at all about
        # the environment, so an existing one is left alone.
        drops_environment = False
    elif isinstance(entry, dict):
        driver = entry.get("driver", "")
        environment = entry.get("environment")
        # A table that carries no environment key has DROPPED the
        # environment it used to declare; a table that carries one owns
        # it. A plain driver name declares nothing, so an existing
        # environment is left alone.
        declares_environment = "environment" in entry
        drops_environment = not declares_environment
    else:
        # Never echo the entry: it may carry a literal credential.
        print(f'    [SKIP] enable_providers entry {index} is not a string or table', file=sys.stderr)
        continue
    if not driver:
        print(f'    [SKIP] enable_providers entry {index} has no driver', file=sys.stderr)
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

    env_out = None
    if environment is not None:
        if not isinstance(environment, list):
            print(f'    [FAIL] {driver}: environment is not an array', file=sys.stderr)
            sys.exit(1)
        env_out = []
        for env_index, env_entry in enumerate(environment):
            if not isinstance(env_entry, dict):
                # Report the position, never the contents: an entry may
                # carry a literal secret.
                print(f'    [FAIL] {driver}: environment entry {env_index} is not a table', file=sys.stderr)
                sys.exit(1)
            name = env_entry.get("name", "")
            if not name:
                print(f'    [FAIL] {driver}: environment entry {env_index} has no name', file=sys.stderr)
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
                    secret_value = sf.read().rstrip("\n")
                if not secret_value.strip():
                    # An empty staged file would enable the provider with
                    # an empty credential.
                    print(f'    [FAIL] {driver}: secret "{secret_name}" is empty', file=sys.stderr)
                    sys.exit(1)
                out["value"] = secret_value
                out["sensitive"] = True
            if "valueRedacted" in env_entry:
                out["valueRedacted"] = env_entry["valueRedacted"]
            env_out.append(out)

    # The declared environment is compared with what is already there,
    # so a rotated secret or a changed endpoint reaches settings.json
    # instead of the first write winning forever.
    if declares_environment:
        if existing.get("environment") == env_out and existing.get("enabled") is True:
            continue
        existing["environment"] = env_out
    elif drops_environment and "environment" in existing:
        # The fleet dropped the environment it used to declare. Only a
        # table without an environment key says that: a plain driver
        # name says nothing about the environment at all, so it must not
        # be read as a request to delete one.
        del existing["environment"]

    existing["enabled"] = True
    existing["driver"] = driver

    changed.append(driver)

if changed:
    mode = 0o600
    try:
        mode = os.stat(path).st_mode & 0o777
    except OSError:
        pass
    # A file that holds a staged secret must not stay world-readable,
    # whatever mode it was created with.
    for prov in changed:
        entry = instances.get(prov)
        if not isinstance(entry, dict):
            continue
        for env_entry in entry.get("environment") or []:
            if isinstance(env_entry, dict) and env_entry.get("sensitive"):
                mode = 0o600
                break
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
