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

    The link itself is removed too, once its target is gone. A dangling
    link left behind would be judged as resolving outside the target by
    the next install, so the file could never be converged again.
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


def safe_copy(src, dst, root):
    """Copy src to dst, refusing to write through a link that leaves root.

    Returns None on success, or a reason string explaining the refusal.

    A dotfiles tree is normally a repo the operator symlinks into, and a
    skills tree is often a symlinked repo as well. Copying blindly would
    write into the operator's own files: a dangling symlink at the target
    makes copy2 create the file at whatever the link points at, and a
    symlinked parent directory sends the whole subtree into the repo. The
    destination is resolved and checked against the resolved root first, so
    only content that lands inside the agent's own tree is ever written.
    """
    if os.path.islink(dst):
        resolved = os.path.realpath(dst)
        if not os.path.exists(resolved):
            return "the destination is a dangling symlink"
    if not inside(os.path.realpath(dst), root):
        return "the destination resolves outside the target"
    try:
        os.makedirs(os.path.dirname(dst), exist_ok=True)
        shutil.copy2(src, dst)
    except OSError as e:
        return f"could not copy: {e}"
    return None


def copy_tree(src, dst):
    """Copy src's files into dst, overwriting same-name files, never deleting
    dst-only files.

    Returns (owned, errors, skipped). owned maps a relative path to the
    sha256 of the copied file. errors holds walk failures: a non-empty list
    means part of the tree could not be read, so the caller must not
    conclude that the missing files were retired. skipped holds (relative
    path, reason) pairs for files that were found but not written - a
    destination resolving outside the target, or a copy that failed. A
    skipped file is a property of one destination, not of the tree, so it
    must not suppress retirement for the rest; and it was not retired
    upstream either, so the caller must not retire it.
    """
    owned = {}
    errors = []
    skipped = []
    files, read_errors = walk_files(src)
    errors.extend(read_errors)
    root = os.path.realpath(dst)
    for rel, s in files:
        d = os.path.join(dst, rel)
        reason = safe_copy(s, d, root)
        if reason:
            skipped.append((rel, reason))
            continue
        owned[rel] = sha256_file(d)
    return owned, errors, skipped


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


def strip_block(path):
    """Remove the managed block from path, leaving foreign content alone.

    Returns "ok" when the block was removed, "malformed" when the file
    carries only one of the two markers (left untouched), "none" when there
    was no block, and "gone" when the file does not exist. A file that held
    only our block is removed; one with foreign content around it is
    rewritten with the block taken out.
    """
    if not os.path.exists(path):
        return "gone"
    with open(path) as f:
        text = f.read()
    state = block_state(text)
    if state == "malformed":
        return "malformed"
    if state == "none":
        return "none"
    begin = text.find(BEGIN)
    end = text.find(END)
    remainder = text[:begin] + text[end + len(END):]
    if not remainder.strip():
        # The file held only our block: remove it rather than leave an
        # empty file the agent never asked for. The resolved target is
        # removed, not the symlink: remove has link semantics, so removing
        # the path would delete the operator's own link while the block we
        # wrote stays behind in the target.
        os.remove(os.path.realpath(path))
    else:
        write_atomic(path, remainder.strip("\n") + "\n")
    return "ok"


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


def converge_dotfiles(name, dst, portable_dotfiles, receipt):
    """Converge the portable dotfiles tree into one agent's tree.

    Returns nothing; the receipt is updated in place and saved.
    """
    owned = {}
    # The portable dotfiles tree is walked recursively: a
    # dotfiles tree normally has subdirectories (config/nvim/),
    # and skipping them would silently converge nothing.
    files, errors = walk_files(portable_dotfiles)
    if errors:
        print(f"    [warn] {name}: portable dotfiles tree unreadable: {errors[0]}")
    prior_dotfiles = receipt.get(name, {}).get("dotfiles") or {}
    for fname, src in files:
        # Guard the relative path: a walk cannot escape the tree,
        # but an absolute or escaping path must never be written.
        if os.path.isabs(fname) or fname == ".." or fname.startswith(".." + os.sep):
            continue
        target = os.path.join(dst, fname)
        if fname == "AGENTS.md":
            block = read_block(src)
            # A malformed destination block aborts the apply
            # from inside merge_agents_md. The files this run
            # already copied are then written nowhere, so the
            # next apply sees them as foreign and uninstall
            # cannot prove ownership. Persist them first.
            if owned:
                entry = receipt.setdefault(name, {})
                recorded = dict(entry.get("dotfiles") or {})
                recorded.update(owned)
                entry["dotfiles"] = recorded
                save_receipt(receipt)
            if merge_agents_md(target, block):
                print(f"    [ok] {name}: dotfiles/AGENTS.md merged")
            owned[fname] = {"prov": "managed-block"}
        else:
            # A file the control plane wrote earlier is ours to
            # refresh: the receipt proves we wrote it, and the
            # recorded hash proves the agent has not edited it
            # since. Any other existing file is foreign and is
            # never overwritten - it is only recorded as
            # foreign-preserved.
            #
            # The receipt entry is {"prov": ..., "sha": ...}:
            # the provenance says who wrote the file, the hash
            # says whether it still holds what we pushed.
            prior = (receipt.get(name, {}).get("dotfiles") or {}).get(fname)
            existed = os.path.exists(target)
            ours = False
            if existed and not os.path.isfile(target):
                # A directory or other non-file at the target is
                # never overwritten, and it cannot be hashed, so
                # it must not abort the convergence of the rest
                # of the tree. Nothing was written here, so
                # nothing is recorded: the entry would keep the
                # agent's receipt alive forever although the
                # component never owned that path.
                print(f"    [warn] {name}: dotfiles/{fname} target is not a file, left untouched")
                continue
            if existed:
                if isinstance(prior, dict):
                    if prior.get("prov") == "added":
                        ours = prior.get("sha") == sha256_file(target)
                    elif prior.get("prov") == "foreign-preserved":
                        ours = False
                    else:
                        # An older receipt recorded a bare
                        # provenance string; a hash proves
                        # ownership only when it is present.
                        ours = bool(prior.get("sha")) and prior.get("sha") == sha256_file(target)
            if not existed or ours:
                reason = safe_copy(src, target, os.path.realpath(dst))
                if reason:
                    # The destination would be written through a
                    # link that leaves the agent's own tree, so
                    # nothing is written and nothing is claimed.
                    # A prior record is kept: the file may still
                    # hold our content, and dropping the record
                    # would let it be retired as if it were gone.
                    print(f"    [warn] {name}: dotfiles/{fname} {reason}, left untouched")
                    if prior:
                        owned[fname] = prior
                    continue
                action = "added" if not existed else "refreshed"
                print(f"    [ok] {name}: dotfiles/{fname} {action}")
                owned[fname] = {"prov": "added", "sha": sha256_file(target)}
            else:
                owned[fname] = {"prov": "foreign-preserved", "sha": sha256_file(target)}
    if errors or (not files and prior_dotfiles):
        # A partially readable tree, or a kit whose dotfiles tree
        # holds only the .gitkeep placeholder, must not drop the
        # ownership records of files this run could not see: a
        # missing file is not a retired file. Merge what this run
        # did see into the existing map, the same way the skills
        # path skips retirement on an unreadable tree.
        merged_dotfiles = dict(prior_dotfiles)
        merged_dotfiles.update(owned)
        owned = merged_dotfiles
    else:
        # A complete walk: a prior record this run did not see
        # belongs to a file retired from the portable tree. Its
        # copy in the agent's tree is removed while the receipt
        # still proves the control plane wrote it, so a stale
        # dotfile is not left behind forever. A file the agent
        # edited since keeps its record, because the content is
        # the agent's now and must not be removed.
        kept = {}
        for rel, entry in list(prior_dotfiles.items()):
            if rel in owned:
                continue
            if not isinstance(entry, dict):
                continue
            prov = entry.get("prov")
            p = os.path.join(dst, rel)
            if prov == "managed-block":
                # The managed block was retired upstream: the AGENTS.md in
                # the agent's tree still carries it, so the block is
                # stripped, the way the uninstall does it. Dropping the
                # record alone would leave the agent with instructions the
                # control plane no longer ships, and lose the only proof
                # that the block was ours.
                state = strip_block(p)
                if state == "malformed":
                    # A malformed block cannot be stripped safely, so the
                    # record stays: the file still carries our markers.
                    kept[rel] = entry
                    continue
                # "ok" stripped the block; "none" found no markers to strip
                # and "gone" found no file. In every one of those the file
                # no longer carries our block, so the record is retired.
                print(f"    [ok] {name}: removed retired managed block {rel}")
                continue
            if prov != "added":
                # A foreign file was never ours to remove. Its record is
                # only worth keeping while the file survives.
                if os.path.isfile(p):
                    kept[rel] = entry
                continue
            digest = entry.get("sha")
            if digest and os.path.isfile(p) and sha256_file(p) == digest:
                remove_owned(p)
                print(f"    [ok] {name}: removed retired dotfile {rel}")
            elif os.path.isfile(p):
                # The agent edited it: the file stays on disk, so its
                # record must stay too.
                kept[rel] = entry
        merged = dict(owned)
        merged.update(kept)
        owned = merged
    receipt.setdefault(name, {})["dotfiles"] = owned
    save_receipt(receipt)
    print(f"    [ok] {name}: dotfiles -> {dst}")
