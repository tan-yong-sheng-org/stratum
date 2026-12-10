#!/usr/bin/env python3
"""t3-mcp-endpoint: register linked T3 environments as MCP servers.

The kit passes each targeted agent's command templates in
STRATUM_COMPONENT_AGENT_MCP as JSON:

    [{"name": "pi", "cli": "pi",
      "add": "pi mcp add {name} --url {url}",
      "remove": "pi mcp remove {name}",
      "login": "pi mcp login {name}",
      "list": "pi mcp list --json"}]

{name} and {url} are substituted into those templates, quoted, so the agent's
own CLI does the write in the agent's own format. This script never names an
agent and never parses an agent's config file.

The endpoint comes from this machine's live `t3 environment list`, and a
candidate address is used only when its own descriptor reports the
environment id the list entry carries - the same identity check upstream
asks for, so a stale or unrelated address cannot be registered.

State lives in $XDG_STATE_HOME/stratum/t3-mcp-endpoint/entries.tsv: the
entries this component wrote, so a later apply updates them in place and the
uninstall removes exactly those and nothing else.
"""

import fcntl
import json
import os
import re
import re
import shlex
import shutil
import subprocess
import sys
import urllib.parse
import urllib.request

COMPONENT = "t3-mcp-endpoint"


class Skip(Exception):
    """Nothing to do, and that is not a failure."""


class Fatal(Exception):
    """A failure the caller may choose to absorb (uninstall's fallback)."""


def env(key, default=""):
    return os.environ.get(key, default)


def config(key, default=""):
    """One of this component's settings.

    The kit passes the merged component config as STRATUM_COMPONENT_*, the
    same prefix every other component script reads, so a setting named in
    the manifest arrives here under its own name.
    """
    return env("STRATUM_COMPONENT_" + key.upper(), default)


def log(msg):
    print(COMPONENT + ": " + msg)


def warn(msg):
    print(COMPONENT + ": WARN " + msg, file=sys.stderr)


def die(msg):
    raise Fatal(msg)


def skip(msg):
    raise Skip(msg)


# --- configuration ---------------------------------------------------------

SERVER_NAME = config("SERVER_NAME", "t3")
ENDPOINT_OVERRIDE = config("ENDPOINT", "").strip()
ENVIRONMENT = config("ENVIRONMENT", "").strip()
LOGIN = config("LOGIN", "true").strip().lower() not in ("0", "false", "no")
try:
    LOGIN_TIMEOUT = int(config("LOGIN_TIMEOUT", "20") or 20)
except ValueError:
    LOGIN_TIMEOUT = 20
OVERWRITE = config("OVERWRITE", "false").strip().lower() in ("1", "true", "yes")


def agent_list():
    """Every agent the kit targeted, whether or not it has an add command."""
    raw = env("STRATUM_COMPONENT_AGENT_MCP", "[]")
    try:
        data = json.loads(raw)
    except Exception:
        return []
    return [a for a in data if isinstance(a, dict)]


def cli_of(agent):
    return agent.get("cli") or agent.get("name") or ""


def name_of(agent):
    return agent.get("name") or cli_of(agent)


# --- address resolution ----------------------------------------------------

def usable(url):
    """https:// anywhere, or http:// on loopback: the only schemes OAuth can
    complete over.

    The host is parsed rather than prefix-matched, so a name that merely
    starts with "localhost" is not mistaken for one.
    """
    u = url.strip()
    parsed = urllib.parse.urlparse(u)
    if not parsed.netloc:
        return False
    if parsed.scheme == "https":
        return True
    if parsed.scheme != "http":
        return False
    return (parsed.hostname or "").lower() in ("localhost", "127.0.0.1", "::1")


def slug(text):
    out = re.sub(r"[^a-z0-9]+", "-", text.lower()).strip("-")
    return out or "environment"

def unique_name(base, taken):
    """A server name not used by an environment already in `taken`.

    Two labels can slug to the same string ("Box A" and "box-a"), and a
    second entry of the same name replaces the first in the agent's config,
    which would leave one environment unregistered. The second one gets a
    suffix instead.
    """
    used = {name for name, _, _ in taken}
    if base not in used:
        return base
    n = 2
    while "%s-%d" % (base, n) in used:
        n += 1
    return "%s-%d" % (base, n)


def probe(base):
    """The environment id a candidate address answers as, or None."""
    url = base.rstrip("/") + "/.well-known/t3/environment"
    try:
        with urllib.request.urlopen(url, timeout=10) as response:
            data = json.loads(response.read().decode("utf-8", "replace"))
    except Exception:
        return None
    if not isinstance(data, dict):
        return None
    eid = data.get("environmentId")
    return eid if isinstance(eid, str) and eid else None


def environment_list():
    try:
        r = subprocess.run(
            ["t3", "environment", "list", "--json"],
            capture_output=True, text=True, timeout=30,
        )
    except Exception as exc:
        die("could not run 't3 environment list --json': %s" % exc)
    if r.returncode != 0:
        die("'t3 environment list --json' exited %d: %s"
            % (r.returncode, (r.stderr or "").strip()[:300]))
    try:
        data = json.loads(r.stdout)
    except Exception:
        die("could not parse 't3 environment list --json'")
    if not isinstance(data, list):
        die("'t3 environment list --json' did not return a list of environments")
    return data


def resolve():
    """[(server_name, endpoint_url, label)] for the environments to register.

    Raises Skip when there is nothing to register.
    """
    if ENDPOINT_OVERRIDE:
        if not usable(ENDPOINT_OVERRIDE):
            die("endpoint %r is not https:// and not loopback; MCP OAuth cannot "
                "complete over plain http" % ENDPOINT_OVERRIDE)
        return [(SERVER_NAME, ENDPOINT_OVERRIDE.rstrip("/") + "/mcp", "override")]

    envs = [e for e in environment_list() if isinstance(e, dict)]
    if ENVIRONMENT:
        envs = [e for e in envs
                if e.get("label") == ENVIRONMENT or e.get("environmentId") == ENVIRONMENT]
        if not envs:
            skip("no linked T3 environment matches %r" % ENVIRONMENT)
    if not envs:
        skip("no linked T3 environments on this machine")

    # One environment gets the configured name; several get one name each, so
    # they cannot collide in the same agent config.
    single = bool(ENVIRONMENT) or len(envs) == 1
    out = []
    for e in envs:
        eid = e.get("environmentId")
        eid = eid if isinstance(eid, str) and eid else ""
        label = str(e.get("label") or eid or "environment")
        urls = [u for u in (e.get("urls") or []) if isinstance(u, str)]
        # https first: it is the only scheme that works everywhere, and the
        # identity probe below is what actually decides.
        candidates = sorted((u for u in urls if usable(u)),
                            key=lambda u: 0 if u.startswith("https://") else 1)
        chosen = None
        for u in candidates:
            # The probe returns None when it cannot answer, so a missing
            # environment id would otherwise match that None and register an
            # address that never identified itself.
            if eid and probe(u) == eid:
                chosen = u
                break
        if not chosen:
            warn("no address for %r confirmed itself as environment %s; "
                 "leaving it unregistered" % (label, eid or "<no id>"))
            continue
        name = SERVER_NAME if single else unique_name(SERVER_NAME + "-" + slug(label), out)
        out.append((name, chosen.rstrip("/") + "/mcp", label))
    return out


# --- agent commands --------------------------------------------------------

def render(template, name, url):
    return (template
            .replace("{name}", shlex.quote(name))
            .replace("{url}", shlex.quote(url)))


def sh(command, timeout=None, capture=True):
    """Run one command template. `exec` makes the shell replace itself, so a
    timeout kills the agent's CLI and not just the shell around it.
    """
    try:
        return subprocess.run(
            ["exec " + command], shell=True,
            stdin=subprocess.DEVNULL, capture_output=capture, text=True,
            timeout=timeout,
        )
    except subprocess.TimeoutExpired:
        return None


AUTH_URL = re.compile(r"https?://[^\s'\"<>)\]]+")


def auth_url(text):
    """The authorization URL an agent CLI printed, or None.

    A sign-in through a browser prints the URL the operator has to open.
    The CLI's stream can also carry a device code or a token, so only the
    URL is re-emitted: the apply log is retained, and it is sometimes
    pasted into a bug report or a support bundle.
    """
    if not text:
        return None
    for line in text.splitlines():
        match = AUTH_URL.search(line)
        if match:
            return match.group(0)
    return None


def entries(agent):
    """{server_name: url} for the agent's current MCP servers, or None when
    the agent cannot say."""
    template = agent.get("list")
    if not template:
        return None
    r = sh(template, timeout=30)
    if r is None or r.returncode != 0:
        return None
    try:
        data = json.loads(r.stdout)
    except Exception:
        return None
    # pi answers {"servers": [{"name": ..., "transport": "<url>"}]}; codex
    # answers [{"name": ..., "transport": {"url": ...}}]. Both are read here
    # rather than guessed at from the command's name.
    items = data.get("servers") if isinstance(data, dict) else data
    if not isinstance(items, list):
        return None
    out = {}
    for item in items:
        if not isinstance(item, dict):
            continue
        name = item.get("name")
        transport = item.get("transport")
        if isinstance(transport, str):
            url = transport
        elif isinstance(transport, dict):
            url = transport.get("url")
        else:
            url = None
        if isinstance(name, str):
            out[name] = url if isinstance(url, str) else None
    return out


# --- what this component owns ----------------------------------------------

def marker_path():
    base = env("XDG_STATE_HOME") or os.path.join(env("HOME", ""), ".local", "state")
    return os.path.join(base, "stratum", COMPONENT, "entries.tsv")


def marker_lock_path():
    return marker_path() + ".lock"


class marker_lock:
    """Serialize the marker read-modify-write across invocations.

    Two runs of this component at the same time - an apply and a purge, or
    two applies - would otherwise read the same marker, each decide what it
    owns, and each write the file back: the second write loses the first
    one's ownership changes, and an entry it recorded becomes unowned and
    leaked in the agent's config.

    The lock is an exclusive file lock, so it is released even if the
    process is killed, and it does not leave a stale lock file behind.
    """

    def __enter__(self):
        self.handle = None
        try:
            os.makedirs(os.path.dirname(marker_lock_path()), exist_ok=True)
            self.handle = open(marker_lock_path(), "a+", encoding="utf-8")
            fcntl.flock(self.handle.fileno(), fcntl.LOCK_EX)
        except OSError:
            # A lock that cannot be taken must not stop the work: the
            # component still converges the agent configs, which is the
            # part that matters. It only risks the marker.
            if self.handle is not None:
                self.handle.close()
                self.handle = None
        return self

    def __exit__(self, *exc):
        if self.handle is not None:
            try:
                fcntl.flock(self.handle.fileno(), fcntl.LOCK_UN)
            finally:
                self.handle.close()
        return False


def read_marker():
    """{(agent, server_name): url} for the entries this component wrote."""
    out = {}
    try:
        with open(marker_path(), encoding="utf-8") as handle:
            for line in handle:
                parts = line.rstrip("\n").split("\t")
                if len(parts) == 3:
                    out[(parts[0], parts[1])] = parts[2]
    except OSError:
        pass
    return out


def write_marker(owned):
    path = marker_path()
    try:
        os.makedirs(os.path.dirname(path), exist_ok=True)
        # Written to a temporary file and moved into place, so a reader
        # never sees a half-written marker.
        tmp = path + ".tmp"
        with open(tmp, "w", encoding="utf-8") as handle:
            for (agent, name), url in sorted(owned.items()):
                handle.write("%s\t%s\t%s\n" % (agent, name, url))
        os.replace(tmp, path)
    except OSError as exc:
        warn("could not write %s: %s" % (path, exc))


def remove_entry(agent, name, url):
    template = agent.get("remove")
    if not template:
        warn("%s: no mcp_remove command; left %s in place" % (name_of(agent), name))
        return False
    r = sh(render(template, name, url), timeout=60)
    if r is not None and r.returncode == 0:
        log("%s: removed %s" % (name_of(agent), name))
        return True
    warn("%s: could not remove %s" % (name_of(agent), name))
    return False


# --- install ---------------------------------------------------------------

def install():
    with marker_lock():
        return install_locked()


def install_locked():
    agents = [a for a in agent_list() if a.get("add")]
    if not agents:
        skip("no agent on this machine declares an mcp_add command")

    present = []
    for agent in agents:
        cli = cli_of(agent)
        if shutil.which(cli):
            present.append(agent)
        else:
            log("%s: %s is not installed; skipping" % (name_of(agent), cli))
    if not present:
        skip("none of the mcp-capable agents is installed")

    targets = resolve()
    if not targets:
        skip("no linked T3 environment has a confirmed address")

    owned = read_marker()
    changed = []

    for agent in present:
        aname = name_of(agent)
        current = entries(agent)
        if current is None:
            # The agent cannot say what it has, so the component cannot tell
            # an entry it owns from one the operator wrote. Registering
            # anyway would let `mcp add` replace a hand-configured server
            # even with overwrite off, so the agent is left alone unless
            # overwrite says the operator does not mind.
            if not OVERWRITE:
                warn("%s: could not read its current MCP servers; leaving "
                     "them alone" % aname)
                continue
            warn("%s: could not read its current MCP servers; registering "
                 "without checking" % aname)
            current = {}

        # Entries this component wrote that are no longer wanted.
        wanted = {name for name, _, _ in targets}
        for (ma, mn), murl in list(owned.items()):
            if ma != aname or mn in wanted:
                continue
            if current.get(mn) == murl:
                # Keep the marker row when the removal did not happen: it is
                # the only record that the entry is ours, and dropping it
                # would leak the entry in the agent config forever.
                if not remove_entry(agent, mn, murl):
                    continue
            del owned[(ma, mn)]

        for name, url, _label in targets:
            have = current.get(name)
            if have == url:
                owned[(aname, name)] = url
                continue
            # Ours when the marker says we wrote exactly what is there now;
            # anything else belongs to someone else unless overwrite says so.
            ours = have is not None and owned.get((aname, name)) == have
            if have is not None and not ours and not OVERWRITE:
                owned.pop((aname, name), None)
                warn("%s: %s already has %r pointing at %s, which this "
                     "component did not write; leaving it"
                     % (aname, name, have, url))
                continue
            r = sh(render(agent["add"], name, url), timeout=60)
            if r is None:
                warn("%s: registering %s timed out" % (aname, name))
                continue
            if r.returncode != 0:
                detail = (r.stderr or r.stdout or "").strip().replace("\n", " ")[:300]
                warn("%s: registering %s failed: %s" % (aname, name, detail))
                continue
            log("%s: registered %s -> %s" % (aname, name, url))
            owned[(aname, name)] = url
            changed.append((agent, name, url))

    if LOGIN:
        for agent, name, url in changed:
            template = agent.get("login")
            if not template:
                continue
            command = render(template, name, url)
            # Captured, and only the authorization URL is re-emitted: the
            # CLI's stream can also carry a device code or a token, and the
            # apply log is retained and sometimes pasted into a bug report.
            r = sh(command, timeout=LOGIN_TIMEOUT)
            if r is None:
                warn("%s: sign-in for %s did not finish within %ds; run it "
                     "by hand: %s" % (name_of(agent), name, LOGIN_TIMEOUT, command))
                continue
            url_hint = auth_url(r.stdout)
            if r.returncode != 0:
                warn("%s: sign-in for %s failed; run it by hand: %s"
                     % (name_of(agent), name, command))
            else:
                log("%s: signed in to %s" % (name_of(agent), name))
            if url_hint:
                log("%s: open this to finish signing in to %s: %s"
                    % (name_of(agent), name, url_hint))

    write_marker(owned)


# --- uninstall -------------------------------------------------------------

def uninstall():
    with marker_lock():
        return uninstall_locked()


def uninstall_locked():
    agents = [a for a in agent_list() if a.get("remove")]
    if not agents:
        skip("no agent on this machine declares an mcp_remove command")

    owned = read_marker()
    try:
        targets = resolve()
    except (Skip, Fatal) as exc:
        # Uninstall must not depend on the live environment list: the
        # environment may be gone, or this machine may have no t3 CLI left.
        # The marker still names what this component wrote.
        warn("could not resolve this machine's T3 endpoints (%s); removing "
             "only the entries the state file names" % exc)
        targets = []
    target_urls = {name: url for name, url, _ in targets}

    for agent in agents:
        aname = name_of(agent)
        cli = cli_of(agent)
        if not shutil.which(cli):
            log("%s: %s is not installed; nothing to remove" % (aname, cli))
            continue
        current = entries(agent)
        if current is None:
            warn("%s: could not read its current MCP servers; leaving them "
                 "in place" % aname)
            continue

        handled = set()
        # What the marker says this component wrote.
        for (ma, mn), murl in list(owned.items()):
            if ma != aname:
                continue
            handled.add(mn)
            if current.get(mn) == murl:
                if not remove_entry(agent, mn, murl):
                    # The removal did not happen. Keep the marker row: it is
                    # the only record that the entry is ours, and dropping it
                    # would leave the entry in the agent config with nobody
                    # to remove it later.
                    continue
            # Either way it is no longer ours: removed, or the user changed it.
            del owned[(ma, mn)]

        # Fallback for a lost marker: the recomputed target URLs.
        for name, url in target_urls.items():
            if name in handled:
                continue
            if current.get(name) == url:
                remove_entry(agent, name, url)

    write_marker(owned)


def main():
    command = sys.argv[1] if len(sys.argv) > 1 else "install"
    try:
        if command == "install":
            install()
        elif command == "uninstall":
            uninstall()
        else:
            die("unknown command %r" % command)
    except Skip as exc:
        log(str(exc))
        return 0
    except Fatal as exc:
        sys.stderr.write(COMPONENT + ": " + str(exc) + "\n")
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
