#!/usr/bin/env python3
"""Converge magpie's providers, groups and their order with this component.

`stratum install` / `stratum apply` hand the component's tables over as
STRATUM_COMPONENT_* (JSON for the tables, comma lists for the ordered
ones). Every write goes through magpie's own CLI; the single direct edit
is the order arrays in providers.json, which the CLI has no verb for.

Running it twice converges: the second run prints nothing and calls
magpie only where the state actually differs.
"""

import json
import os
import shutil
import subprocess
import sys
import tempfile

from values import CANONICALS, as_str, pair_text, same_value

COMPONENT = "magpie-routing"
STATE_REL = os.path.join("stratum", "magpie-routing")
OWNED_FILE = "owned.json"

# Config key -> (providers.json key, kind). "str" compares as text, "list"
# as a list of strings, "int"/"float" numerically. A key that is not here is
# still passed to `magpie provider set` / `magpie group set` verbatim -
# magpie validates it - but it is not compared, so it is re-sent on every
# apply. That keeps the common fields idempotent without re-implementing
# magpie's whole key vocabulary.
PROVIDER_FIELDS = {
    "name": ("name", "str"),
    "url": ("chat", "str"), "chat": ("chat", "str"), "openai": ("chat", "str"),
    "responses": ("responses", "str"),
    "anthropic": ("anthropic", "str"),
    "gemini": ("gemini", "str"),
    "decide": ("decide", "str"),
    "catalog": ("catalog", "str"),
    "website": ("website", "str"),
    "icon": ("icon", "str"),
    "keys": ("keysUrl", "str"),
    "models.url": ("modelsURL", "str"),
    "media.url": ("mediaURL", "str"),
    "media.api": ("mediaAPI", "str"),
    "balance": ("balanceURL", "str"),
    "balance.path": ("balancePath", "str"),
    "balance.method": ("balanceMethod", "str"),
    "routing": ("routing", "str", "routing"),
    "strategy": ("routing", "str", "routing"),
    "family": ("family", "str"), "tag": ("family", "str"),
    "models": ("models", "list"),
}

# Config keys magpie accepts elsewhere but `provider set` rejects. Passing
# them through would fail with magpie's own "unknown field" error, so they
# are refused here with the verb that does accept them.
PROVIDER_NOT_SETTABLE = {
    "fallback": "`magpie provider fallback <id> ...`",
}

GROUP_FIELDS = {
    "name": ("name", "str"),
    "note": ("note", "str"), "description": ("note", "str"),
    "desc": ("note", "str"), "remark": ("note", "str"),
    "routing": ("routing", "str", "routing"),
    "strategy": ("routing", "str", "routing"),
    "stays": ("affinity", "str", "stays"),
    "stay": ("affinity", "str", "stays"),
    "affinity": ("affinity", "str", "stays"),
    "pick": ("pick", "str"), "use": ("pick", "str"),
    "review": ("review", "str"),
    "family": ("family", "str"), "tag": ("family", "str"),
    "effort": ("effort", "str", "effort"),
    "reasoning": ("effort", "str", "effort"),
    "speed": ("speed", "str"),
    "classify-prompt": ("classifyPrompt", "str"),
    "classifyprompt": ("classifyPrompt", "str"),
    "classifier-prompt": ("classifyPrompt", "str"),
    "intent-sure": ("intentSure", "float"),
    "intentSure": ("intentSure", "float"),
    "members": ("members", "list"), "models": ("members", "list"),
    "model": ("members", "list"),
    "levels": ("levels", "list"), "level": ("levels", "list"),
    "fast": ("fast", "list"),
    "ultra": ("ultra", "list"),
    "standard": ("standard", "list"),
    "context": ("context", "int", "context"),
    "compact": ("compact", "int", "tokens"),
    "compact-at": ("compact", "int", "tokens"),
    "output": ("output", "int", "tokens"),
    "max-output": ("output", "int", "tokens"),
}

# magpie's group verbs also accept additive/subtractive members syntax. It
# is not convergent - `models+` only ever adds - so it is refused rather
# than silently accumulated on every apply.
GROUP_DELTA_KEYS = ("models+", "members+", "model+", "models-", "members-", "model-")

# Add-only provider keys: they pick the preset `magpie provider add` starts
# from and have no `provider set` equivalent.
PROVIDER_ADD_ONLY = ("kind", "api", "preset")


class Fatal(Exception):
    pass


def env(name, default=""):
    return os.environ.get(name, default)


def die(message):
    raise Fatal(message)


def log(message):
    print("%s: %s" % (COMPONENT, message), flush=True)


# --- configuration handed over by the kit ---------------------------------


def table(name):
    raw = env("STRATUM_COMPONENT_" + name).strip()
    if not raw:
        return {}
    try:
        value = json.loads(raw)
    except ValueError as exc:
        die("STRATUM_COMPONENT_%s is not valid JSON: %s" % (name, exc))
    if not isinstance(value, dict):
        die("STRATUM_COMPONENT_%s must be a JSON object, got %s"
            % (name, type(value).__name__))
    return value


def id_list(name):
    raw = env("STRATUM_COMPONENT_" + name)
    return [part.strip() for part in raw.split(",") if part.strip()]


# --- magpie and its state file --------------------------------------------


def magpie_bin():
    exe = shutil.which("magpie")
    if not exe:
        die("magpie CLI not found on PATH; install magpie first "
            "(https://github.com/yetone/magpie) and re-run")
    return exe


def run_magpie(args):
    return subprocess.run([magpie_bin()] + args, capture_output=True, text=True)


def must_magpie(args, what):
    proc = run_magpie(args)
    if proc.returncode == 0:
        return proc
    detail = (proc.stderr or proc.stdout or "").strip()
    message = "magpie %s failed: %s" % (what, detail or "no output")
    if "needs an API key" in detail:
        message += ("\nmagpie-routing does not manage API keys: add one with "
                    "`magpie provider key <id> <key>` or magpie's own "
                    "sign-in, then re-run")
    raise Fatal(message)


def config_dir():
    """Where magpie keeps providers.json.

    Mirrors magpie's own resolution closely enough for a component: a
    portable magpie (a .portable marker or a data/ directory beside the
    binary) keeps its state beside the binary, otherwise
    XDG_CONFIG_HOME/magpie or ~/.config/magpie.
    """
    exe = shutil.which("magpie")
    if exe:
        base = os.path.dirname(os.path.realpath(exe))
        if (os.path.exists(os.path.join(base, ".portable"))
                or os.path.isdir(os.path.join(base, "data"))):
            return base
    xdg = env("XDG_CONFIG_HOME")
    if xdg and os.path.isabs(xdg):
        return os.path.join(xdg, "magpie")
    return os.path.join(env("HOME") or os.path.expanduser("~"), ".config", "magpie")


def providers_path():
    return os.path.join(config_dir(), "providers.json")


def load_providers():
    path = providers_path()
    try:
        with open(path, "r", encoding="utf-8") as handle:
            data = json.load(handle)
    except FileNotFoundError:
        return {}
    except (OSError, ValueError) as exc:
        die("cannot read %s: %s" % (path, exc))
    return data if isinstance(data, dict) else {}


def entries(data, key):
    value = data.get(key)
    if not isinstance(value, list):
        return []
    return [entry for entry in value if isinstance(entry, dict)]


def find_entry(item_list, wanted):
    wanted = wanted.strip().lower()
    for entry in item_list:
        if str(entry.get("id", "")).strip().lower() == wanted:
            return entry
    return None


def state_dir():
    base = env("XDG_STATE_HOME")
    if not base or not os.path.isabs(base):
        base = os.path.join(env("HOME") or os.path.expanduser("~"),
                            ".local", "state")
    return os.path.join(base, STATE_REL)


def owned_path():
    return os.path.join(state_dir(), OWNED_FILE)


def read_owned():
    try:
        with open(owned_path(), "r", encoding="utf-8") as handle:
            data = json.load(handle)
    except (OSError, ValueError):
        return None
    if not isinstance(data, dict):
        return None

    def ids(key):
        value = data.get(key)
        if not isinstance(value, list):
            return []
        return [str(item).strip() for item in value if str(item).strip()]

    return {"providers": ids("providers"), "groups": ids("groups")}


def write_owned(provider_ids, group_ids):
    path = owned_path()
    os.makedirs(os.path.dirname(path), exist_ok=True)
    payload = {"providers": sorted(provider_ids), "groups": sorted(group_ids)}
    fd, tmp = tempfile.mkstemp(dir=os.path.dirname(path), prefix=".owned.")
    with os.fdopen(fd, "w", encoding="utf-8") as handle:
        json.dump(payload, handle, indent=2)
        handle.write("\n")
    os.replace(tmp, path)


# --- providers -------------------------------------------------------------


def reject_secrets(kind, item_id, fields):
    for key in fields:
        lowered = key.lower()
        if (lowered == "key" or lowered.startswith("access.")
                or lowered == "balance.token"):
            die("%s %r sets %r, which is a credential; this component does "
                "not manage secrets. Store it with magpie itself "
                "(`magpie provider key <id> <key>`) or use the "
                "magpie-hub-provider component, then re-run"
                % (kind, item_id, key))


def reject_unsettable(item_id, fields):
    for key in fields:
        if key in PROVIDER_NOT_SETTABLE:
            die("provider %r sets %r, which `magpie provider set` does not "
                "accept; use %s instead"
                % (item_id, key, PROVIDER_NOT_SETTABLE[key]))


def provider_diff(entry, fields):
    """The k=v pairs whose value differs from magpie's current state."""
    pairs = []
    for key in sorted(fields):
        if key in PROVIDER_ADD_ONLY:
            continue
        value = fields[key]
        if key.startswith("header."):
            header = key[len("header."):]
            headers = entry.get("headers")
            current = headers.get(header) if isinstance(headers, dict) else None
            want = as_str(value)
            if current is None or str(current) != want:
                pairs.append((key, want))
            continue
        spec = PROVIDER_FIELDS.get(key)
        if spec is None:
            pairs.append((key, pair_text(value)))
            continue
        json_key, kind = spec[0], spec[1]
        canon = CANONICALS.get(spec[2]) if len(spec) > 2 else None
        if not same_value(kind, entry.get(json_key), value, canon):
            pairs.append((key, pair_text(value)))
    return pairs


def group_diff(entry, fields):
    pairs = []
    for key in sorted(fields):
        value = fields[key]
        spec = GROUP_FIELDS.get(key)
        if spec is None:
            pairs.append((key, pair_text(value)))
            continue
        json_key, kind = spec[0], spec[1]
        canon = CANONICALS.get(spec[2]) if len(spec) > 2 else None
        if not same_value(kind, entry.get(json_key), value, canon):
            pairs.append((key, pair_text(value)))
    return pairs


def add_pairs(fields, skip):
    pairs = []
    for key in sorted(fields):
        if key in skip:
            continue
        pairs.append("%s=%s" % (key, pair_text(fields[key])))
    return pairs


def converge_provider(pid, fields, provider_list):
    if not isinstance(fields, dict):
        die("provider %r must be a table of k=v pairs, got %s"
            % (pid, type(fields).__name__))
    reject_secrets("provider", pid, fields)
    reject_unsettable(pid, fields)
    entry = find_entry(provider_list, pid)
    if entry is None:
        kind = ""
        for candidate in PROVIDER_ADD_ONLY:
            if candidate in fields:
                kind = as_str(fields[candidate])
                break
        name = as_str(fields.get("name")) or pid
        first = kind or name
        args = ["provider", "add", first]
        args += add_pairs(fields, PROVIDER_ADD_ONLY)
        args.append("id=%s" % pid.strip())
        must_magpie(args, "provider add %s" % pid)
        log("added provider %s" % pid)
        return
    pairs = provider_diff(entry, fields)
    if not pairs:
        return
    args = ["provider", "set", pid.strip()]
    args += ["%s=%s" % (key, value) for key, value in pairs]
    must_magpie(args, "provider set %s" % pid)
    log("updated provider %s (%d field%s)"
        % (pid, len(pairs), "" if len(pairs) == 1 else "s"))


def converge_group(gid, fields, group_list):
    if not isinstance(fields, dict):
        die("group %r must be a table of k=v pairs, got %s"
            % (gid, type(fields).__name__))
    for key in fields:
        if key in GROUP_DELTA_KEYS:
            die("group field %r is additive/subtractive and cannot converge; "
                "set the whole list with members = [...] instead" % key)
    entry = find_entry(group_list, gid)
    if entry is not None and entry.get("hidden"):
        must_magpie(["group", "restore", gid.strip()], "group restore %s" % gid)
        # The restore rewrote providers.json; read the group back rather
        # than adding one that now exists.
        entry = find_entry(entries(load_providers(), "groups"), gid)
    if entry is None:
        name = as_str(fields.get("name")) or gid
        args = ["group", "add", name]
        args += add_pairs(fields, ())
        args.append("id=%s" % gid.strip())
        must_magpie(args, "group add %s" % gid)
        log("added group %s" % gid)
        return
    pairs = group_diff(entry, fields)
    if not pairs:
        return
    args = ["group", "set", gid.strip()]
    args += ["%s=%s" % (key, value) for key, value in pairs]
    must_magpie(args, "group set %s" % gid)
    log("updated group %s (%d field%s)"
        % (gid, len(pairs), "" if len(pairs) == 1 else "s"))


# --- removals --------------------------------------------------------------


def remove_provider(pid, provider_list):
    if find_entry(provider_list, pid) is None:
        return
    must_magpie(["provider", "rm", pid.strip()], "provider rm %s" % pid)
    log("removed provider %s" % pid)


def remove_group(gid, group_list):
    entry = find_entry(group_list, gid)
    if entry is None or entry.get("hidden"):
        return
    must_magpie(["group", "rm", gid.strip()], "group rm %s" % gid)
    log("removed group %s" % gid)


# --- order -----------------------------------------------------------------


def apply_order(data, item_list, wanted, key):
    """Converge data[key] ("order" or "groupOrder").

    Configured ids that exist come first in the declared order; every
    other existing id follows in its current relative order. Returns True
    when the file's array has to change.
    """
    ids = [str(entry.get("id", "")) for entry in item_list if entry.get("id")]
    lower = {item.lower(): item for item in ids}
    current = data.get(key)
    current = [str(item) for item in current] if isinstance(current, list) else []

    base = [item for item in current if item in ids]
    base += [item for item in ids if item not in base]

    named = []
    for want in wanted:
        actual = lower.get(want.lower())
        if actual is None:
            log("%s names unknown id %r; ignored" % (key, want))
        elif actual not in named:
            named.append(actual)

    new = named + [item for item in base if item not in named]
    if new == current:
        return False
    if new:
        data[key] = new
    else:
        data.pop(key, None)
    return True


def write_providers(data):
    path = providers_path()
    os.makedirs(os.path.dirname(path), exist_ok=True)
    fd, tmp = tempfile.mkstemp(dir=os.path.dirname(path), prefix=".providers.")
    with os.fdopen(fd, "w", encoding="utf-8") as handle:
        json.dump(data, handle, indent=2, ensure_ascii=False)
        handle.write("\n")
    os.chmod(tmp, 0o600)
    os.replace(tmp, path)


# --- commands --------------------------------------------------------------


def converge():
    providers_cfg = table("PROVIDERS")
    groups_cfg = table("GROUPS")
    order_cfg = id_list("ORDER")
    group_order_cfg = id_list("GROUP_ORDER")
    removed = id_list("REMOVED")
    removed_groups = id_list("REMOVED_GROUPS")

    for label, declared, dropped in (("provider", providers_cfg, removed),
                                     ("group", groups_cfg, removed_groups)):
        clash = sorted({str(item).strip().lower() for item in declared}
                       & {item.lower() for item in dropped})
        if clash:
            die("%s(s) %s are both declared and listed in removed; pick one"
                % (label, ", ".join(clash)))

    data = load_providers()
    provider_list = entries(data, "providers")
    group_list = entries(data, "groups")

    owned_providers = []
    for pid in sorted(providers_cfg, key=str.lower):
        converge_provider(pid, providers_cfg[pid], provider_list)
        owned_providers.append(pid)

    owned_groups = []
    for gid in sorted(groups_cfg, key=str.lower):
        converge_group(gid, groups_cfg[gid], group_list)
        owned_groups.append(gid)

    for pid in removed:
        remove_provider(pid, provider_list)
    for gid in removed_groups:
        remove_group(gid, group_list)

    # The CLI rewrote providers.json on every add/set/rm, so the order edit
    # reads it again rather than the copy taken before those calls.
    data = load_providers()
    provider_list = entries(data, "providers")
    group_list = [entry for entry in entries(data, "groups")
                  if not entry.get("hidden")]
    changed = False
    if order_cfg:
        changed |= apply_order(data, provider_list, order_cfg, "order")
    if group_order_cfg:
        changed |= apply_order(data, group_list, group_order_cfg, "groupOrder")
    if changed:
        write_providers(data)
        log("updated provider/group order in providers.json")

    write_owned(owned_providers, owned_groups)


def uninstall():
    purge = env("STRATUM_PURGE").strip().lower() in ("1", "true", "yes")
    owned = read_owned()
    if owned is None:
        # No readable ownership record means this component cannot prove
        # it owns anything, so purge removes nothing rather than guessing
        # from the current declarations.
        owned = {"providers": [], "groups": []}

    if not purge:
        if owned["providers"] or owned["groups"]:
            log("magpie left as-is; this component owns provider(s) %s and "
                "group(s) %s"
                % (", ".join(owned["providers"]) or "-",
                   ", ".join(owned["groups"]) or "-"))
        else:
            log("magpie left as-is; this component owns nothing")
        return

    data = load_providers()
    provider_list = entries(data, "providers")
    group_list = entries(data, "groups")
    removed_any = False
    for pid in owned["providers"]:
        if find_entry(provider_list, pid) is not None:
            must_magpie(["provider", "rm", pid], "provider rm %s" % pid)
            log("removed provider %s" % pid)
            removed_any = True
    for gid in owned["groups"]:
        entry = find_entry(group_list, gid)
        if entry is not None and not entry.get("hidden"):
            must_magpie(["group", "rm", gid], "group rm %s" % gid)
            log("removed group %s" % gid)
            removed_any = True

    try:
        os.remove(owned_path())
    except OSError:
        pass
    if not removed_any:
        log("nothing this component owns is left in magpie")


def main(argv):
    if len(argv) != 2 or argv[1] not in ("install", "uninstall"):
        die("usage: converge.py install|uninstall")
    try:
        if argv[1] == "install":
            converge()
        else:
            uninstall()
    except Fatal as exc:
        print("%s: %s" % (COMPONENT, exc), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
