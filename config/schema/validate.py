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


def has_plugin_dirs(d):
    """A config dir carrying plugin dirs is its own kit dir (matches KitDir in Go)."""
    for axis in ("origins", "components", "clients"):
        adir = os.path.join(d, axis)
        if not os.path.isdir(adir):
            continue
        if any(os.path.isdir(os.path.join(adir, n)) for n in os.listdir(adir)):
            return True
    return False


def kit_dir():
    """Built-ins are program code and live outside the fleet config (ADR-002)."""
    explicit = os.environ.get("STRATUM_KIT_DIR")
    if explicit:
        return os.path.abspath(explicit)
    if has_plugin_dirs(ROOT):
        return ROOT
    cand = os.path.join(os.path.expanduser("~"), ".stratum", "kit")
    return cand if os.path.isdir(cand) else ROOT


KIT = kit_dir()
SCHEMA_DIR = os.path.join(KIT, "schema")
if not os.path.isdir(SCHEMA_DIR):
    SCHEMA_DIR = os.path.join(ROOT, "schema")
USER_HOME = os.environ.get("STRATUM_USER_HOME") or os.path.join(
    os.path.expanduser("~"), ".stratum", "plugins"
)
# Roots whose manifests the kit loads: built-ins, then user plugins when present.
PLUGIN_ROOTS = [KIT]
if has_plugin_dirs(USER_HOME):
    PLUGIN_ROOTS.append(USER_HOME)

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
    for base in (ROOT, KIT, USER_HOME):
        if path == base or path.startswith(base + os.sep):
            return os.path.relpath(path, base)
    return path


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

    # Validate every manifest the kit would load. Built-ins from the kit dir
    # are named bare; user plugins are named user/<key> (ADR-002).
    def scan(axis, manifest):
        for root in PLUGIN_ROOTS:
            for path in sorted(glob.glob(os.path.join(root, axis, "*", manifest))):
                yield root, path

    def plugin_key(root, path, data):
        name = data.get("name") or os.path.basename(os.path.dirname(path))
        return name if root == KIT else "user/" + name

    for _, path in scan("origins", "origin.toml"):
        data = load_toml(path)
        if data is not None:
            validate_against("origin.schema.json", schemas, registry, path, data)

    components = {}
    for root, path in scan("components", "component.toml"):
        data = load_toml(path)
        if data is None:
            continue
        validate_against("component.schema.json", schemas, registry, path, data)
        components[plugin_key(root, path, data)] = data

    clients = {}
    for root, path in scan("clients", "client.toml"):
        data = load_toml(path)
        if data is None:
            continue
        validate_against("client.schema.json", schemas, registry, path, data)
        clients[plugin_key(root, path, data)] = data

    # --- cross references ---------------------------------------------------
    if cfg is not None:
        registered = set(cfg.get("secrets", {}))
        plugin_names = {
            os.path.basename(os.path.dirname(p))
            for p in glob.glob(os.path.join(KIT, "origins", "*", "origin.toml"))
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
                # A name is either a component or a client; both allow overrides.
                if cname not in components and cname not in clients:
                    fail(f"config.toml: machines.{mname}.overrides.{cname}: no such component or client")
                    continue
                allowed = set(components.get(cname, {}).get("per_machine", []))
                allowed |= set(clients.get(cname, {}).get("per_machine", []))
                for key in overrides:
                    if key not in allowed:
                        fail(
                            f"config.toml: machines.{mname}.overrides.{cname}.{key} "
                            f"is not in that component's per_machine list {sorted(allowed)}"
                        )

        for cname, manifest in components.items():
            for bname in manifest.get("secret_bindings", {}):
                if bname not in registered:
                    fail(f"components/{cname}: secret_bindings.{bname} is not in [secrets] in config.toml")
            for ref in manifest.get("after", []) + manifest.get("after_optional", []) + manifest.get("requires", []) + manifest.get("invalidates", []):
                if ref not in component_names:
                    fail(f"components/{cname}: names '{ref}', which is not a component")
            target = manifest.get("targets")
            if target:
                if target not in component_names:
                    fail(f"components/{cname}: targets = '{target}', which is not a component")
                elif components[target].get("kind") != "agent":
                    fail(f"components/{cname}: targets = '{target}' is a '{components[target].get('kind')}' component, not an agent")
            for ref in manifest.get("config", {}).get("agents", []):
                if ref == "*":
                    # The wildcard means every agent-kind component on the
                    # machine (TargetAllAgents), so there is nothing to resolve.
                    continue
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
