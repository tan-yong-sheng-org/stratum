#!/usr/bin/env python3
"""agent_context_io: the filesystem primitives of the agent-context component.

Every helper here is about one path and one file: expanding it, proving it
sits inside the agent's own tree, copying it without following a link out of
that tree, writing it atomically, and keeping the receipt that proves the
control plane wrote it.

It is a leaf module on purpose - nothing here imports the convergence logic
or the managed-block rules - so the two modules above it can both use it.
"""

import hashlib
import json
import os
import shutil
import sys
import tempfile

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

    The link itself is removed too, once its target is gone, so the
    uninstall leaves no dangling pointer behind: a link with no target is
    not a thing the operator asked for either.
    """
    if os.path.islink(path):
        os.remove(os.path.realpath(path))
        os.remove(path)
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
    """Write the receipt, replacing it atomically.

    The temp file gets an exclusive, unpredictable name, like write_atomic
    does. A predictable one would be followed as a symlink: the state
    directory sits in the user's own home and the agent runs as that same
    user, so a planted link at the temp path would make this write land on
    a file outside the receipt's directory - the operator's .bashrc, say.

    os.replace is used rather than write_atomic, because replace has link
    semantics: it replaces the receipt path itself, so a receipt.json that
    is a symlink is replaced by a real file instead of being written
    through to its target. Note that only the WRITE side has link
    semantics - load_receipt reads through a symlinked receipt. The
    asymmetry fails safe: a foreign receipt either fails to parse (giving
    an empty receipt, so nothing is removed) or its keys have to clear
    safe_rel, inside_tree and the content-hash gate before anything is
    touched.
    """
    d = state_dir()
    os.makedirs(d, exist_ok=True)
    fd, tmp = tempfile.mkstemp(dir=d, prefix=".receipt.", suffix=".tmp")
    try:
        with os.fdopen(fd, "w") as f:
            json.dump(receipt, f, indent=2, sort_keys=True)
        os.chmod(tmp, 0o666 & ~_umask())
        os.replace(tmp, os.path.join(d, "receipt.json"))
    except BaseException:
        try:
            os.unlink(tmp)
        except OSError:
            pass
        raise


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


def safe_rel(rel):
    """True when rel is a relative path that stays inside its tree.

    A walk cannot produce an escaping path, but the RECEIPT can: it is
    plain JSON in the user's own state directory, and the agent runs as
    that same user, so a skill could plant a key like "../.ssh/id_rsa" or
    an absolute path. Joining such a key onto the destination would drop
    the destination entirely, and the hash the receipt supplies defeats
    the ownership proof, so the next apply would delete an arbitrary file
    with the control plane's authority. Every key read back from the
    receipt must pass this guard before it is joined onto anything.
    """
    if not rel or os.path.isabs(rel):
        return False
    parts = rel.replace(os.sep, "/").split("/")
    return ".." not in parts

def inside_tree(rel, root):
    """True when the DIRECTORY a receipt key names resolves inside root.

    safe_rel only rejects a key that escapes LEXICALLY. A key can also
    escape through a SYMLINK: "escape/passwd", where "escape" is a link
    to the operator's home directory, resolves outside the tree while
    looking perfectly innocent. Joining such a key onto the destination
    would delete a file the control plane never wrote, with the receipt
    supplying the digest that defeats the ownership proof.

    Only the PARENT of the key is judged, and the final component is
    deliberately exempt. A file we wrote can legitimately be replaced by
    the agent with a symlink - into its own dotfiles repo, say - and the
    uninstall removes the target so our content is not orphaned there;
    that is a reviewed behaviour with tests, and it is the one place a
    link is followed on purpose. What must not happen is a key naming a
    path through a symlinked DIRECTORY, because then the key itself, not
    the agent's own edit, is what reaches outside the tree.
    """
    if not safe_rel(rel):
        return False
    parent = os.path.dirname(rel)
    if not parent:
        return True
    resolved = os.path.realpath(os.path.join(root, parent))
    return inside(resolved, root)

def safe_copy(src, dst, root):
    """Copy src to dst, refusing to write through a link that leaves root.

    Returns None on success, or a reason string explaining the refusal.

    A dotfiles tree is normally a repo the operator symlinks into, and a
    skills tree is often a symlinked repo as well. Copying blindly would
    write into the operator's own files: a symlinked parent directory sends
    the whole subtree into the repo, and a link that leaves the tree would
    have its target overwritten. The destination is resolved and checked
    against the resolved root first, so only content that lands inside the
    agent's own tree is ever written.

    A DANGLING symlink is not refused on its own. Its target does not exist
    yet, and whether that target is inside the tree is exactly the question
    the containment check answers: a link pointing outside is refused
    because the file would be created outside the tree, while a link
    pointing inside is followed and the target created there, which is what
    every other destination does. Refusing it would mean a skill or dotfile
    whose destination is an in-tree link never converges, while
    "stratum apply" still reports success.
    """
    if not inside(os.path.realpath(dst), root):
        return "the destination resolves outside the target"
    try:
        os.makedirs(os.path.dirname(dst), exist_ok=True)
        shutil.copy2(src, dst)
    except OSError as e:
        return f"could not copy: {e}"
    return None


def write_atomic(dst, text):
    """Write text to dst through a temp file and replace it atomically, so an
    interrupted write never leaves the file empty or half-written.

    A symlinked destination is resolved first: rename has link semantics, so
    replacing the path would replace the LINK with a regular file and the
    target would stop receiving the content. That is the normal shape for a
    dotfiles-managed AGENTS.md that points into the operator's dotfiles repo.

    The temp file is created with an exclusive, unpredictable name in the
    destination's own directory. A predictable name would be followed as a
    symlink: a link planted at that path by an agent would make the write,
    the mode copy and the rename all act on its target, which can sit
    outside the agent's tree. That would destroy a file the component
    promises never to touch.
    """
    dst = os.path.realpath(dst)
    directory = os.path.dirname(dst) or "."
    fd, tmp = tempfile.mkstemp(dir=directory, prefix=".agent-context.",
                                suffix=".tmp")
    try:
        with os.fdopen(fd, "w") as f:
            f.write(text)
            f.flush()
            os.fsync(f.fileno())
        if os.path.exists(dst):
            shutil.copymode(dst, tmp)
        else:
            # mkstemp creates the file 0600. A file the component creates
            # from scratch should carry the usual mode instead, so the
            # umask decides it the same way it decides every other file
            # the process creates.
            os.chmod(tmp, 0o666 & ~_umask())
        os.replace(tmp, dst)
    except BaseException:
        try:
            os.unlink(tmp)
        except OSError:
            pass
        raise

def _umask():
    """Read the process umask without leaving it changed.

    Reading it means setting it to 0 and putting it back, so this touches
    a process-global value. It is safe in these single-threaded scripts;
    anything concurrent must not call it.
    """
    current = os.umask(0)
    os.umask(current)
    return current
