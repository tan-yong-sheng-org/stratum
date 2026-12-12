#!/usr/bin/env python3
"""agent_context_lib: the convergence of a portable tree into an agent's tree.

This module copies the portable skills tree and converges the portable
dotfiles tree, including the retirement of files the control plane no longer
ships. The primitives it uses live in agent_context_io, and the AGENTS.md
managed-block rules in agent_context_block; both are re-exported here so
agent_context.py has a single import site.

It is a separate module on purpose: one file per concern keeps each of
them small enough to read and to change.
"""

from agent_context_block import (
    BEGIN,
    END,
    block_state,
    merge_agents_md,
    read_block,
    strip_block,
)
from agent_context_io import (
    expand,
    fail,
    inside,
    inside_tree,
    load_receipt,
    remove_owned,
    safe_copy,
    save_receipt,
    sha256_file,
    state_dir,
    walk_files,
    write_atomic,
)

import os
import shutil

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
            prior = (receipt.get(name, {}).get("dotfiles") or {}).get(fname)
            state = merge_agents_md(target, block, os.path.realpath(dst))
            if state == "skipped":
                # The destination would be written through a link that
                # leaves the agent's own tree, so nothing is written and
                # nothing is claimed. A prior record is kept: the file may
                # still hold our block.
                print(f"    [warn] {name}: dotfiles/AGENTS.md resolves outside the target, left untouched")
                if prior:
                    owned[fname] = prior
                continue
            if state == "notafile":
                # A directory named AGENTS.md: not a file we ever wrote.
                # Nothing is claimed, and a prior record is dropped: the
                # block cannot be there, so the record proves nothing.
                print(f"    [warn] {name}: dotfiles/AGENTS.md is not a regular file, left untouched")
                continue
            if state == "ioerror":
                # The path could not be read or written (a permission
                # problem, say). It may still hold our block, so a prior
                # record is kept and nothing new is claimed.
                if prior:
                    owned[fname] = prior
                continue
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
            if not inside_tree(rel, dst):
                # A key that escapes the agent's tree is not ours to act
                # on: the receipt is user-writable JSON, and joining it
                # onto dst would delete a file outside the tree - and it
                # can escape through a link inside the tree, not only
                # through "..". The record is dropped - it names a path
                # we never wrote.
                print(f"    [warn] {name}: {rel} is not a path inside the agent's tree, record dropped")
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
                state = strip_block(p, os.path.realpath(dst))
                if state == "malformed":
                    # A malformed block cannot be stripped safely, so the
                    # record stays: the file still carries our markers.
                    kept[rel] = entry
                    continue
                if state == "skipped":
                    # The path resolves outside the agent's tree. It is not
                    # ours to touch, and being a regular file it may still
                    # hold the block, so the record stays.
                    print(f"    [warn] {name}: {rel} is not a file we may strip, left untouched")
                    kept[rel] = entry
                    continue
                if state == "notafile":
                    # A directory where the block was: it cannot hold the
                    # block, so the record retires with it.
                    print(f"    [warn] {name}: {rel} is not a regular file, left untouched")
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
