#!/usr/bin/env python3
"""agent_context_block: the AGENTS.md managed-block rules.

The block is the only thing this component writes into a file the operator
also writes into, so the rules are exact: one block, markers kept on both
sides, foreign content preserved, a malformed block refused rather than
repaired, and never a write through a link that leaves the agent's tree.
"""

import os

from agent_context_io import fail, inside, write_atomic

BEGIN = "<!-- stratum:agent-context -->"
END = "<!-- stratum:agent-context:end -->"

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


def merge_agents_md(dst, block, root):
    """Replace the managed block in dst's AGENTS.md, preserving foreign
    content. Creates the file when absent.

    Returns "changed", "unchanged", or "skipped" when the destination
    resolves outside root. The guard is the one safe_copy applies: a
    symlinked AGENTS.md - including a dangling one, which os.path.exists
    reports as absent - would otherwise have its target created or
    rewritten outside the agent's own tree.

    A dangling link whose target lies INSIDE the tree is not refused: the
    target is simply not there yet, and creating it is what every other
    destination does. Refusing it would mean an agent whose dotfiles link
    points at a file the control plane has not shipped yet never gets the
    block at all - while the tree it would be written into is the agent's
    own. Only a link that leaves the tree is refused.

    Returns "notafile" when the destination exists but is not a regular
    file - a directory named AGENTS.md, say. Opening it would raise
    IsADirectoryError and abort the whole apply, leaving every later
    agent unconverged, so the destination is left alone instead.
    """
    resolved = os.path.realpath(dst)
    # A directory (or any other non-regular file) named AGENTS.md cannot
    # hold the block wherever it resolves, so this is decided before the
    # containment check. The two questions are independent: answering
    # "outside the tree" first would keep a receipt record for a path that
    # provably holds no block.
    if os.path.exists(dst) and not os.path.isfile(dst):
        return "notafile"
    if not inside(resolved, root):
        return "skipped"
    # The target's parent may not exist yet: an in-tree dangling link can
    # point into a directory the tree does not have. Creating it is part of
    # the write, so a failure here is reported like any other IO failure
    # rather than escaping and aborting the whole apply - a path whose
    # parent is an occupied regular file, or a read-only parent, must not
    # leave every later agent unconverged.
    try:
        os.makedirs(os.path.dirname(resolved), exist_ok=True)
    except OSError as e:
        print(f"    [warn] {dst}: cannot create the directory for the merged AGENTS.md: {e}")
        return "ioerror"
    existing = ""
    try:
        if os.path.exists(dst):
            with open(dst) as f:
                existing = f.read()
    except OSError as e:
        # A permission problem (EACCES) at the read: this path cannot be
        # merged into, and it is reported with a message the operator can
        # act on rather than a traceback. The apply continues, the way it
        # continues for a directory named AGENTS.md: one unreadable path
        # must not leave every later agent unconverged. The file may still
        # hold our block, so the caller keeps its record.
        print(f"    [warn] {dst}: cannot read the AGENTS.md to merge into: {e}")
        return "ioerror"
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
        return "unchanged"
    # Write through a temp file and replace atomically: an interrupted write
    # must never leave the operator's AGENTS.md empty or half-written.
    try:
        write_atomic(dst, new)
    except OSError as e:
        # Same reasoning as the read above: the path cannot be written, so
        # it is reported and skipped, and the apply carries on.
        print(f"    [warn] {dst}: cannot write the merged AGENTS.md: {e}")
        return "ioerror"
    return "changed"


def strip_block(path, root):
    """Remove the managed block from path, leaving foreign content alone.

    Returns "ok" when the block was removed, "malformed" when the file
    carries only one of the two markers (left untouched), "none" when there
    was no block, "gone" when the file does not exist, "notafile" when the
    path is not a regular file, and "skipped" when it resolves outside
    root. A file that held only our block is removed; one with foreign
    content around it is rewritten with the block taken out.

    "notafile" and "skipped" are separate because the receipt treats them
    differently: a directory cannot hold the block, so its record is
    retired, while a regular file behind an outside-tree link may still
    hold it and keeps the record. This mirrors merge_agents_md.

    The root guard is the one merge_agents_md applies: the block is written
    only where the destination stays inside the agent's own tree, so
    stripping it must not reach further than that. A symlinked AGENTS.md
    pointing outside the resolved dotfiles root - into the operator's repo
    or anywhere else - would otherwise have that file rewritten or deleted,
    and the record retired with it. When the whole dotfiles directory is
    the link, the file resolves inside the root and is stripped normally.
    """
    if not os.path.exists(path):
        return "gone"
    if not os.path.isfile(path):
        # A directory (or anything else that is not a regular file) named
        # AGENTS.md is not a file we ever wrote. Opening it would raise and
        # abort the whole uninstall, leaving every later agent untouched.
        # It cannot hold the block either, so the record of the block goes.
        return "notafile"
    if not inside(os.path.realpath(path), root):
        return "skipped"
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
        # wrote stays behind in the target. The link is removed with it,
        # so the uninstall leaves no dangling pointer behind: a link with
        # no target is not a thing the operator asked for either.
        os.remove(os.path.realpath(path))
        if os.path.islink(path):
            os.remove(path)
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
