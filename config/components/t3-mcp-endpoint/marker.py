#!/usr/bin/env python3
"""Marker file management for t3-mcp-endpoint.

The marker records which MCP server entries this component wrote, so a
later apply updates them in place and the uninstall removes exactly those
and nothing else. It lives in $XDG_STATE_HOME/stratum/t3-mcp-endpoint/.

This module is configured by endpoint.py at startup: the kit's env
prefix, the component name, and the shared helpers (log, warn, sh,
render, name_of) are injected so marker.py stays free of endpoint.py's
imports.
"""

import fcntl
import json
import os
import shutil
import tempfile

# Injected by endpoint.py.
_env = None
_component = None
_log = None
_warn = None
_sh = None
_render = None
_name_of = None

def configure(env_fn, component, log_fn, warn_fn, sh_fn, render_fn, name_of_fn):
    global _env, _component, _log, _warn, _sh, _render, _name_of
    _env = env_fn
    _component = component
    _log = log_fn
    _warn = warn_fn
    _sh = sh_fn
    _render = render_fn
    _name_of = name_of_fn

def marker_path():
    base = _env("XDG_STATE_HOME") or os.path.join(_env("HOME", ""), ".local", "state")
    return os.path.join(base, "stratum", _component, "entries.tsv")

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

def _umask():
    """Read the process umask without leaving it changed."""
    current = os.umask(0)
    os.umask(current)
    return current

def write_marker(owned):
    path = marker_path()
    try:
        os.makedirs(os.path.dirname(path), exist_ok=True)
        # Written to a private temporary file and moved into place, so a
        # reader never sees a half-written marker and a planted symlink at
        # a predictable temp path cannot redirect the write outside the
        # state directory.
        fd, tmp = tempfile.mkstemp(dir=os.path.dirname(path),
                                   prefix=".entries.", suffix=".tmp")
        try:
            with os.fdopen(fd, "w", encoding="utf-8") as handle:
                for (agent, name), url in sorted(owned.items()):
                    handle.write("%s\t%s\t%s\n" % (agent, name, url))
                handle.flush()
                os.fsync(handle.fileno())
            if os.path.exists(path):
                shutil.copymode(path, tmp)
            else:
                os.chmod(tmp, 0o666 & ~_umask())
            os.replace(tmp, path)
        except BaseException:
            try:
                os.unlink(tmp)
            except OSError:
                pass
            raise
    except OSError as exc:
        _warn("could not write %s: %s" % (path, exc))

def remove_entry(agent, name, url):
    template = agent.get("remove")
    if not template:
        _warn("%s: no mcp_remove command; left %s in place" % (_name_of(agent), name))
        return False
    r = _sh(_render(template, name, url), timeout=60)
    if r is not None and r.returncode == 0:
        _log("%s: removed %s" % (_name_of(agent), name))
        return True
    _warn("%s: could not remove %s" % (_name_of(agent), name))
    return False
