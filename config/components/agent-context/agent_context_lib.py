#!/usr/bin/env python3
"""agent_context_lib: the shared helpers of the agent-context component.

The convergence logic lives in agent_context.py; this module holds the
primitives both sides need - the receipt store, the tree walk, the atomic
write and the managed-block rules.

It is a separate module on purpose: one file per concern keeps each of
them small enough to read and to change.
"""

import hashlib
import json
import os
import shutil
import sys

BEGIN = "<!-- stratum:agent-context -->"
END = "<!-- stratum:agent-context:end -->"

def fail(msg):
    print(f"    [FAIL] agent-context: {msg}", file=sys.stderr)
    sys.exit(1)


def expand(path):
    if not path:
        return path
    if path == "~" or path.startswith("~/"):
        return os.path.join(os.path.expanduser("~"), path[2:])
    return path


def inside(path, home):
    """True when path lies inside home. An empty home means the agent is not
    isolated, so nothing is inside it.

    Both sides are resolved first: a skills_dir that is itself a symlink
    (or has a symlinked parent) pointing into the isolated home would
    otherwise be judged outside it, and the context would land where the
    agent never reads it.
    """
    if not home:
        return False
    path = os.path.realpath(path)
    home = os.path.realpath(home)
    return path == home or path.startswith(home + os.sep)


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


def remove_owned(path):
    """Remove a file the receipt proves the control plane wrote.

    A symlinked path is resolved first: isfile and sha256_file follow the
    link while remove has link semantics, so removing the path would delete
    the link and leave the content we wrote behind in whatever it points at
    - the operator's dotfiles repo, say - with its record dropped because
    the hash matched. Removing the resolved target removes the file that
    actually holds our content.
    """
    if os.path.islink(path):
        os.remove(os.path.realpath(path))
    else:
        os.remove(path)


def state_dir():
    base = os.environ.get("XDG_STATE_HOME") or os.path.join(os.path.expanduser("~"), ".local", "state")
    return os.path.join(base, "stratum", "agent-context")


def load_receipt():
    path = os.path.join(state_dir(), "receipt.json")
    try:
        with open(path) as f:
            return json.load(f)
    except (OSError, json.JSONDecodeError):
        return {}


def save_receipt(receipt):
    d = state_dir()
    os.makedirs(d, exist_ok=True)
    tmp = os.path.join(d, "receipt.json.tmp")
    with open(tmp, "w") as f:
        json.dump(receipt, f, indent=2, sort_keys=True)
    os.replace(tmp, os.path.join(d, "receipt.json"))


def walk_files(src):
    """List the files under src as (relpath, abspath) pairs.

    The .gitkeep placeholder is skipped: it only keeps an empty directory in
    git. Every other file counts, hidden ones included - a dotfiles tree is
    mostly hidden files by nature.

    Returns (files, errors). An error means a directory could not be read:
    the caller must not treat the missing files as retired.
    """
    files = []
    errors = []

    def onerror(e):
        errors.append(str(e))

    for root, dirs, names in os.walk(src, onerror=onerror):
        # A version-control directory is not context: copying it would
        # bring a whole repository into the agent's directory.
        dirs[:] = [d for d in dirs if d != ".git"]
        for name in names:
            if name == ".gitkeep":
                continue
            s = os.path.join(root, name)
            rel = os.path.relpath(s, src)
            files.append((rel, s))
    return sorted(files), errors


def copy_tree(src, dst):
    """Copy src's files into dst, overwriting same-name files, never deleting
    dst-only files.

    Returns (owned, errors), where owned maps a relative path to the sha256
    of the copied file. A non-empty errors list means part of the tree could
    not be read, so the caller must not conclude that the missing files were
    retired.

    A destination that resolves outside dst - a symlink the agent or the
    operator left in the tree - is skipped, not written through: following it
    would overwrite the file it points at, which is not ours.
    """
    owned = {}
    errors = []
    files, read_errors = walk_files(src)
    errors.extend(read_errors)
    root = os.path.realpath(dst)
    for rel, s in files:
        d = os.path.join(dst, rel)
        if not inside(os.path.realpath(d), root):
            errors.append(f"{rel}: the destination resolves outside the target, skipping")
            continue
        os.makedirs(os.path.dirname(d), exist_ok=True)
        try:
            shutil.copy2(s, d)
        except OSError as e:
            errors.append(f"{rel}: could not copy: {e}")
            continue
        owned[rel] = sha256_file(d)
    return owned, errors


def write_atomic(dst, text):
    """Write text to dst through a temp file and replace it atomically, so an
    interrupted write never leaves the file empty or half-written.

    A symlinked destination is resolved first: rename has link semantics, so
    replacing the path would replace the LINK with a regular file and the
    target would stop receiving the content. That is the normal shape for a
    dotfiles-managed AGENTS.md that points into the operator's dotfiles repo.
    """
    dst = os.path.realpath(dst)
    tmp = dst + ".agent-context.tmp"
    with open(tmp, "w") as f:
        f.write(text)
        f.flush()
        os.fsync(f.fileno())
    if os.path.exists(dst):
        shutil.copymode(dst, tmp)
    os.replace(tmp, dst)


def block_state(text):
    """Classify the managed block in text: "none", "ok", or "malformed".

    "malformed" covers a half-marked file (one marker without the other,
    or the wrong order) AND a duplicated block. Both are not ours to
    repair: splicing a half-marked file would delete the foreign lines
    around the orphan marker, and a duplicated block would be preserved as
    foreign content and survive every apply, so the managed block would
    not stay single.
    """
    n_begin = text.count(BEGIN)
    n_end = text.count(END)
    if n_begin == 0 and n_end == 0:
        return "none"
    if n_begin != 1 or n_end != 1:
        return "malformed"
    begin = text.find(BEGIN)
    end = text.find(END)
    if end <= begin:
        return "malformed"
    return "ok"


def merge_agents_md(dst, block):
    """Replace the managed block in dst's AGENTS.md, preserving foreign
    content. Creates the file when absent. Returns True if changed."""
    os.makedirs(os.path.dirname(dst), exist_ok=True)
    existing = ""
    if os.path.exists(dst):
        with open(dst) as f:
            existing = f.read()
    state = block_state(existing)
    if state == "malformed":
        # Not ours to repair. Fail loudly and leave the file untouched.
        fail(f"{dst}: malformed agent-context managed block")
    begin = existing.find(BEGIN)
    end = existing.find(END)
    if state == "ok":
        new = existing[:begin] + block + existing[end + len(END):]
        # Trim leading blank lines left by a removed block, keep one newline.
        new = new.rstrip("\n") + "\n"
    else:
        new = (existing.rstrip("\n") + "\n\n" + block + "\n") if existing.strip() else (block + "\n")
    if new == existing:
        return False
    # Write through a temp file and replace atomically: an interrupted write
    # must never leave the operator's AGENTS.md empty or half-written.
    write_atomic(dst, new)
    return True


def read_block(src):
    """Read a portable file that carries the managed block.

    Returns the block text (BEGIN..END inclusive) when present. A portable
    file with no markers is wrapped in the markers, so the merge stays
    idempotent: without markers the appended text could not be recognised
    on the next apply and the file would grow by one copy every time."""
    with open(src) as f:
        text = f.read()
    state = block_state(text)
    if state == "ok":
        begin = text.find(BEGIN)
        end = text.find(END)
        return text[begin:end + len(END)]
    if state == "malformed":
        fail(f"{src}: malformed agent-context managed block")
    return f"{BEGIN}\n{text.rstrip()}\n{END}"


