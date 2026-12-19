#!/usr/bin/env python3
"""agent-browser: register the browser's MCP server with the agents.

The browser is a stdio server: `agent-browser mcp` speaks MCP over stdin
and stdout, so there is no URL to point an agent at. The agent has to be
told to start the command itself, through the agent's own CLI.

The kit passes each targeted agent's command templates in
STRATUM_COMPONENT_AGENT_MCP as JSON:

    [{"name": "pi", "cli": "pi",
      "add": "pi mcp add {name} --url {url}",
      "command_add": "pi mcp add {name} -- {command}",
      "remove": "pi mcp remove {name}",
      "list": "pi mcp list --json"}]

{name} and {command} are substituted into the command_add template, quoted,
so the agent's own CLI does the write in the agent's own format. This script
never names an agent and never parses an agent's config file.

Only the agents that declare a command_add template are touched: an agent
that can take a server over a URL but not over stdio has nothing to offer
here.
"""

import json
import os
import shlex
import shutil
import subprocess
import sys

COMPONENT = "agent-browser"

class Skip(Exception):
    """Nothing to do, and that is not a failure."""

class Fatal(Exception):
    """A failure the caller may choose to absorb."""


def env(key, default=""):
    return os.environ.get(key, default)

def config(key, default=""):
    """One of this component's settings.

    The kit passes the merged component config as STRATUM_COMPONENT_*, so a
    setting named in the manifest arrives here under its own name.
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

COMMAND = config("MCP_COMMAND", "agent-browser mcp").strip()
SERVER_NAME = config("MCP_SERVER_NAME", "agent-browser").strip()

def agent_list():
    """Every agent the kit targeted, whatever templates it declares."""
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


# --- agent commands --------------------------------------------------------

def command_words(command):
    """The command as shell words, each quoted on its own.

    A stdio server is a command and its arguments: the agent has to be
    able to start `agent-browser` with the argument `mcp`. Quoting the
    whole string as one word would ask the agent to run a program whose
    NAME contains a space, which no such program has.
    """
    return [shlex.quote(word) for word in shlex.split(command)]

def render(template, name, command):
    return (template
            .replace("{name}", shlex.quote(name))
            .replace("{command}", " ".join(command_words(command))))

def sh(command, timeout=None):
    """Run one command template. `exec` makes the shell replace itself, so a
    timeout kills the agent's CLI and not just the shell around it.
    """
    try:
        return subprocess.run(
            ["exec " + command], shell=True,
            stdin=subprocess.DEVNULL, capture_output=True, text=True,
            timeout=timeout,
        )
    except subprocess.TimeoutExpired:
        return None

def transport_of(item):
    """The transport of one entry of an agent's MCP list, as a string.

    pi answers {"servers": [{"name": ..., "transport": "<command>"}]} and
    codex answers [{"name": ..., "transport": {"type": "stdio",
    "command": ..., "args": [...]}}]. Both are read here rather than
    guessed at from the command's name.
    """
    transport = item.get("transport")
    if isinstance(transport, str):
        return transport.strip()
    if isinstance(transport, dict):
        command = transport.get("command")
        if not isinstance(command, str):
            return None
        args = transport.get("args")
        words = [command]
        if isinstance(args, list):
            words += [str(a) for a in args]
        return " ".join(words).strip()
    return None

def entries(agent):
    """{server_name: transport} for the agent's current MCP servers, or None
    when the agent cannot say.
    """
    template = agent.get("list")
    if not template:
        return None
    r = sh(template, timeout=60)
    if r is None or not r.stdout:
        return None
    try:
        data = json.loads(r.stdout)
    except Exception:
        return None
    if r.returncode != 0:
        # pi exits nonzero when one of its configured servers fails a
        # health check, while still printing the complete list and an
        # empty errors array. A list that itself failed has a non-empty
        # errors array; trust nonzero output only when the agent says the
        # list was complete.
        errors = data.get("errors") if isinstance(data, dict) else None
        if not isinstance(errors, list) or errors:
            return None
    items = data.get("servers") if isinstance(data, dict) else data
    if not isinstance(items, list):
        return None
    out = {}
    for item in items:
        if not isinstance(item, dict):
            continue
        name = item.get("name")
        if isinstance(name, str):
            out[name] = transport_of(item)
    return out


# --- install ---------------------------------------------------------------

def install():
    agents = [a for a in agent_list() if a.get("command_add")]
    if not agents:
        skip("no agent on this machine declares a stdio mcp_add_command template")

    present = []
    for agent in agents:
        cli = cli_of(agent)
        if shutil.which(cli):
            present.append(agent)
        else:
            log("%s: %s is not installed; skipping" % (name_of(agent), cli))
    if not present:
        skip("none of the stdio-capable agents is installed")

    wanted = " ".join(shlex.split(COMMAND))
    failed = []
    for agent in present:
        aname = name_of(agent)
        current = entries(agent)
        if current is None:
            warn("%s: could not read the agent's MCP servers; leaving them alone" % aname)
            continue
        if SERVER_NAME in current:
            have = current[SERVER_NAME]
            if have == wanted:
                log("%s: %s already points at %s; leaving it" % (aname, SERVER_NAME, wanted))
            elif have is None:
                warn("%s: %s already exists with a transport this component "
                     "does not recognise; leaving it" % (aname, SERVER_NAME))
            else:
                warn("%s: %s already points at %s, which this component did not "
                     "write; leaving it" % (aname, SERVER_NAME, have))
            continue
        r = sh(render(agent["command_add"], SERVER_NAME, COMMAND), timeout=60)
        if r is None:
            warn("%s: registering %s timed out" % (aname, SERVER_NAME))
            failed.append(aname)
            continue
        if r.returncode != 0:
            detail = (r.stderr or r.stdout or "").strip().replace("\n", " ")[:300]
            warn("%s: registering %s failed: %s" % (aname, SERVER_NAME, detail))
            failed.append(aname)
            continue
        log("%s: registered %s -> %s" % (aname, SERVER_NAME, wanted))
    if failed:
        raise Fatal("could not register %s with %s" % (SERVER_NAME, ", ".join(failed)))


# --- uninstall -------------------------------------------------------------

def uninstall():
    agents = [a for a in agent_list() if a.get("remove") and a.get("command_add")]
    if not agents:
        skip("no agent on this machine declares a stdio mcp_add_command template")

    wanted = " ".join(shlex.split(COMMAND))
    failed = []
    for agent in agents:
        aname = name_of(agent)
        current = entries(agent)
        if current is None:
            warn("%s: could not read the agent's MCP servers; leaving them alone" % aname)
            continue
        if SERVER_NAME not in current:
            log("%s: no %s entry; nothing to remove" % (aname, SERVER_NAME))
            continue
        have = current[SERVER_NAME]
        if have is None:
            log("%s: %s has a transport this component does not recognise; leaving it"
                % (aname, SERVER_NAME))
            continue
        if have != wanted:
            # An entry of the same name that points somewhere else was not
            # written by this component, so it is not ours to remove.
            log("%s: %s points at %s, not at %s; leaving it"
                % (aname, SERVER_NAME, have, wanted))
            continue
        r = sh(render(agent["remove"], SERVER_NAME, COMMAND), timeout=60)
        if r is None:
            warn("%s: removing %s timed out" % (aname, SERVER_NAME))
            failed.append(aname)
            continue
        if r.returncode != 0:
            detail = (r.stderr or r.stdout or "").strip().replace("\n", " ")[:300]
            warn("%s: removing %s failed: %s" % (aname, SERVER_NAME, detail))
            failed.append(aname)
            continue
        log("%s: removed %s" % (aname, SERVER_NAME))
    if failed:
        raise Fatal("could not remove %s from %s" % (SERVER_NAME, ", ".join(failed)))


def main(argv):
    if len(argv) < 2:
        die("usage: mcp_register.py install|uninstall")
    command = argv[1]
    try:
        if command == "install":
            install()
        elif command == "uninstall":
            uninstall()
        else:
            die("unknown command %r" % command)
    except Skip as exc:
        log("skipped: %s" % exc)
    return 0

if __name__ == "__main__":
    try:
        sys.exit(main(sys.argv))
    except Fatal as exc:
        print(COMPONENT + ": " + str(exc), file=sys.stderr)
        sys.exit(1)
