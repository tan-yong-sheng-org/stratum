#!/usr/bin/env python3
"""Validate the remote-agent-bootstrap config directory.

Checks, in order:
  1. Every TOML parses.
  2. Every JSON parses.
  3. Every JSON Schema is itself a valid schema.
  4. config.toml, origin.toml, component.toml and client.toml validate
     against their schemas.
  5. Cross-references resolve: secret bindings, machine component lists
     and origin instances all point at things that exist.

Usage: validate.py [config-dir]
Exit 0 = clean, 1 = at least one problem.
"""
import glob
import json
import os
import sys
import tomllib

try:
    from jsonschema import Draft7Validator
    from referencing import Registry, Resource
except ImportError:  # pragma: no cover
    sys.exit("needs jsonschema: pip install jsonschema referencing")

ROOT = os.path.abspath(sys.argv[1] if len(sys.argv) > 1 else os.path.dirname(__file__))
SCHEMA_DIR = os.path.join(ROOT, "schema")

problems = []


def fail(msg):
    problems.append(msg)


def load_toml(path):
    try:
        with open(path, "rb") as fh:
            return tomllib.load(fh)
    except Exception as exc:
        fail(f"{rel(path)}: TOML parse error: {exc}")
        return None


def rel(path):
    return os.path.relpath(path, ROOT)


def load_schemas():
    schemas = {}
    for path in sorted(glob.glob(os.path.join(SCHEMA_DIR, "*.json"))):
        try:
            with open(path) as fh:
                schema = json.load(fh)
        except Exception as exc:
            fail(f"{rel(path)}: JSON parse error: {exc}")
            continue
        try:
            Draft7Validator.check_schema(schema)
        except Exception as exc:
            fail(f"{rel(path)}: not a valid JSON Schema: {exc}")
        schemas[os.path.basename(path)] = schema
    return schemas


def build_registry(schemas):
    resources = []
    for name, schema in schemas.items():
        uri = schema.get("$id", name)
        resources.append((uri, Resource.from_contents(schema)))
    return Registry().with_resources(resources)


def validate_against(schema_name, schemas, registry, path, data):
    schema = schemas.get(schema_name)
    if schema is None:
        fail(f"{rel(path)}: schema {schema_name} not found")
        return
    validator = Draft7Validator(schema, registry=registry)
    for error in sorted(validator.iter_errors(data), key=lambda e: list(e.path)):
        where = "/".join(str(p) for p in error.path) or "<root>"
        fail(f"{rel(path)}: {where}: {error.message}")


def main():
    schemas = load_schemas()
    registry = build_registry(schemas)

    for path in sorted(glob.glob(os.path.join(ROOT, "**", "*.toml"), recursive=True)):
        load_toml(path)
    for path in sorted(glob.glob(os.path.join(ROOT, "**", "*.json"), recursive=True)):
        if path.startswith(SCHEMA_DIR):
            continue
        try:
            with open(path) as fh:
                json.load(fh)
        except Exception as exc:
            fail(f"{rel(path)}: JSON parse error: {exc}")

    cfg_path = os.path.join(ROOT, "config.toml")
    cfg = load_toml(cfg_path)
    if cfg is not None:
        validate_against("config.schema.json", schemas, registry, cfg_path, cfg)

    for path in sorted(glob.glob(os.path.join(ROOT, "origins", "*", "origin.toml"))):
        data = load_toml(path)
        if data is not None:
            validate_against("origin.schema.json", schemas, registry, path, data)

    components = {}
    for path in sorted(glob.glob(os.path.join(ROOT, "components", "*", "component.toml"))):
        data = load_toml(path)
        if data is None:
            continue
        validate_against("component.schema.json", schemas, registry, path, data)
        components[data.get("name", os.path.basename(os.path.dirname(path)))] = data

    clients = {}
    for path in sorted(glob.glob(os.path.join(ROOT, "clients", "*", "client.toml"))):
        data = load_toml(path)
        if data is None:
            continue
        validate_against("client.schema.json", schemas, registry, path, data)
        clients[data.get("name", os.path.basename(os.path.dirname(path)))] = data

    # --- cross references ---------------------------------------------------
    if cfg is not None:
        registered = set(cfg.get("secrets", {}))
        plugin_names = {
            os.path.basename(os.path.dirname(p))
            for p in glob.glob(os.path.join(ROOT, "origins", "*", "origin.toml"))
        }
        component_names = set(components)
        client_names = set(clients)
        instances = set(cfg.get("origins", {}))

        for name, inst in cfg.get("origins", {}).items():
            otype = inst.get("type")
            if otype and "/" not in otype and otype not in plugin_names:
                fail(f"config.toml: origins.{name}.type = '{otype}' has no origins/{otype}/")

        for mname, machine in cfg.get("machines", {}).items():
            if "address" not in machine and "origin" not in machine:
                fail(f"config.toml: machines.{mname} has neither origin nor address")
            orig = machine.get("origin")
            if orig and orig not in instances:
                fail(f"config.toml: machines.{mname}.origin = '{orig}' is not an origin instance")
            for comp in machine.get("components", []):
                if "/" not in comp and comp not in component_names:
                    fail(f"config.toml: machines.{mname}.components has '{comp}' but components/{comp}/ does not exist")
            for cl in machine.get("clients", []):
                if "/" not in cl and cl not in client_names:
                    fail(f"config.toml: machines.{mname}.clients has '{cl}' but clients/{cl}/ does not exist")
            for sec in machine.get("secrets", []):
                if sec not in registered:
                    fail(f"config.toml: machines.{mname}.secrets has '{sec}' but it is not in [secrets]")
            for cname, overrides in machine.get("overrides", {}).items():
                if cname not in components:
                    fail(f"config.toml: machines.{mname}.overrides.{cname}: no such component")
                    continue
                allowed = set(components[cname].get("per_machine", []))
                for key in overrides:
                    if key not in allowed:
                        fail(
                            f"config.toml: machines.{mname}.overrides.{cname}.{key} "
                            f"is not in the component's per_machine list {sorted(allowed)}"
                        )

        for cname, manifest in components.items():
            for bname in manifest.get("secret_bindings", {}):
                if bname not in registered:
                    fail(f"components/{cname}: secret_bindings.{bname} is not in [secrets] in config.toml")
            for ref in manifest.get("after", []) + manifest.get("after_optional", []) + manifest.get("requires", []):
                if ref not in component_names:
                    fail(f"components/{cname}: names '{ref}', which is not a component")
            target = manifest.get("targets")
            if target:
                if target not in component_names:
                    fail(f"components/{cname}: targets = '{target}', which is not a component")
                elif components[target].get("kind") != "agent":
                    fail(f"components/{cname}: targets = '{target}' is a '{components[target].get('kind')}' component, not an agent")
            for ref in manifest.get("config", {}).get("agents", []):
                if ref not in component_names:
                    fail(f"components/{cname}: config.agents names '{ref}', which is not a component")
                elif components[ref].get("kind") != "agent":
                    fail(f"components/{cname}: config.agents names '{ref}', which is not an agent")

        for cname, manifest in clients.items():
            for ref in manifest.get("requires", []):
                if ref not in component_names:
                    fail(f"clients/{cname}: requires names '{ref}', which is not a component")

        # every [secrets] entry has a source (or defaults to auth.json)
        for sname, spec in cfg.get("secrets", {}).items():
            src = spec.get("source", f"auth.json://secrets.{sname}")
            if src.startswith("auth.json://"):
                path = src[len("auth.json://"):]
                auth_path = os.path.join(ROOT, "auth.json")
                if os.path.exists(auth_path):
                    try:
                        with open(auth_path) as fh:
                            auth = json.load(fh)
                    except Exception:
                        auth = {}
                    cur = auth
                    for part in path.split("."):
                        cur = cur.get(part) if isinstance(cur, dict) else None
                        if cur is None:
                            break
                    if cur is None:
                        fail(f"config.toml: secrets.{sname}.source points at '{path}' which is not in auth.json")

    if problems:
        print(f"{len(problems)} problem(s):")
        for p in problems:
            print(f"  - {p}")
        return 1
    print("clean")
    return 0


if __name__ == "__main__":
    sys.exit(main())
