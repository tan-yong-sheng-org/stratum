#!/usr/bin/env python3
"""agent-context install/uninstall: converge portable agent context.

Contract (same as every component script):
  $1 = version (install) or nothing meaningful (uninstall)
  STRATUM_COMPONENT_AGENT_PATHS = JSON array of per-agent portable paths
  STRATUM_COMPONENT_SKILLS / STRATUM_COMPONENT_DOTFILES = "true"/"false"

The portable source tree is portable/skills and portable/dotfiles next to
this script. Everything here preserves foreign content: skills are copied
(never mirror-deleted), AGENTS.md is merged by replacing only the managed
marked block, and any other dotfile is added only when absent.

The primitives live in agent_context_lib.py.
"""

import json
import os
import shutil
import sys

from agent_context_lib import (
    BEGIN,
    END,
    block_state,
    converge_dotfiles,
    copy_tree,
    expand,
    fail,
    inside,
    load_receipt,
    remove_owned,
    inside_tree,
    save_receipt,
    sha256_file,
    state_dir,
    strip_block,
    write_atomic,
)


def install(src_root):
    raw = os.environ.get("STRATUM_COMPONENT_AGENT_PATHS", "")
    if not raw:
        print("    agent-context: no agents targeted (STRATUM_COMPONENT_AGENT_PATHS empty)")
        return
    try:
        agents = json.loads(raw)
    except json.JSONDecodeError as e:
        fail(f"STRATUM_COMPONENT_AGENT_PATHS is not JSON: {e}")

    skills_on = os.environ.get("STRATUM_COMPONENT_SKILLS", "true") == "true"
    dotfiles_on = os.environ.get("STRATUM_COMPONENT_DOTFILES", "true") == "true"

    portable_skills = os.path.join(src_root, "portable", "skills")
    portable_dotfiles = os.path.join(src_root, "portable", "dotfiles")
    receipt = load_receipt()

    for agent in agents:
        name = agent.get("name", "?")
        # An isolated home is skipped per category, not per agent: only a
        # destination INSIDE the isolated home is invisible to the agent.
        # A skills_dir outside it still receives the shared context.
        home = expand(agent.get("client_home", ""))

        if skills_on and agent.get("skills_dir") and os.path.isdir(portable_skills):
            dst = expand(agent["skills_dir"])
            if inside(dst, home):
                print(f"    [skip] {name}: skills dir is inside the isolated home ({dst})")
            else:
                owned, errors, skipped = copy_tree(portable_skills, dst)
                for rel, reason in skipped:
                    print(f"    [warn] {name}: skills/{rel}: {reason}")
                entry = receipt.setdefault(name, {})
                merged = entry.get("skills") or {}
                if errors:
                    # The tree could not be read this run: a missing file is
                    # not a retired one. Removing them would delete skills the
                    # control plane still ships, so the retirement is skipped.
                    print(f"    [warn] {name}: portable skills tree unreadable, retirement skipped: {errors[0]}")
                else:
                    # A portable skill that was retired upstream leaves its
                    # old copy in the agent's directory; remove it while the
                    # receipt still proves the control plane wrote it, so a
                    # stale skill is not loaded forever.
                    #
                    # A kit whose portable skills tree holds nothing but the
                    # .gitkeep placeholder yields no files and no read
                    # errors. That is indistinguishable from "everything
                    # was retired upstream", so the retirement is skipped:
                    # an empty kit is far more likely a packaging fault than
                    # a deliberate removal of every skill.
                    if not owned and merged:
                        print(f"    [warn] {name}: portable skills tree is empty, retirement skipped")
                    else:
                        skipped_paths = {rel for rel, _ in skipped}
                        for rel, digest in list(merged.items()):
                            if rel in owned:
                                continue
                            if rel in skipped_paths:
                                # The copy refused to write this file, so it
                                # was not retired upstream either. Its record
                                # stays, and the file stays: retiring it here
                                # would delete through the very link the copy
                                # refused to follow.
                                continue
                            if not inside_tree(rel, dst):
                                # A key that escapes the agent's tree names a
                                # file we never wrote. The receipt is
                                # user-writable JSON, so joining it onto dst
                                # would delete a file outside the tree - and
                                # it can escape through a link inside the
                                # tree, not only through "..". The record is
                                # dropped; nothing is touched.
                                print(f"    [warn] {name}: {rel} is not a path inside the agent's tree, record dropped")
                                merged.pop(rel, None)
                                continue
                            p = os.path.join(dst, rel)
                            if not os.path.isfile(p):
                                # The file is gone: the record retired with
                                # it, so nothing is left to prove ownership.
                                merged.pop(rel, None)
                                continue
                            if sha256_file(p) == digest:
                                remove_owned(p)
                                print(f"    [ok] {name}: removed retired skill {rel}")
                                merged.pop(rel, None)
                                continue
                            # The agent edited it: the file stays on disk, so
                            # its record must stay too - the same rule the
                            # dotfiles retirement follows. Dropping it here
                            # would orphan the file: no later uninstall could
                            # hash-match it, and the agent would keep loading
                            # a skill the control plane no longer ships.
                            merged[rel] = digest
                merged.update(owned)
                entry["skills"] = merged
                save_receipt(receipt)
                print(f"    [ok] {name}: skills -> {dst} ({len(owned)} files)")

        if dotfiles_on and agent.get("dotfiles_dir") and os.path.isdir(portable_dotfiles):
            dst = expand(agent["dotfiles_dir"])
            if inside(dst, home):
                print(f"    [skip] {name}: dotfiles dir is inside the isolated home ({dst})")
            else:
                converge_dotfiles(name, dst, portable_dotfiles, receipt)
    save_receipt(receipt)
    print("    agent-context: converged")


def uninstall(src_root):
    receipt = load_receipt()
    if not receipt:
        print("    agent-context: nothing recorded, nothing to remove")
        return
    raw = os.environ.get("STRATUM_COMPONENT_AGENT_PATHS", "")
    agents = []
    if raw:
        try:
            agents = json.loads(raw)
        except json.JSONDecodeError:
            agents = []
    paths = {a.get("name"): a for a in agents}

    retained = set()
    for name, cats in receipt.items():
        agent = paths.get(name, {})
        # True when the managed block could not be proven removed: the file
        # is malformed, or it is not a file we may touch. The record of the
        # block stays in that case, because the block may still be there.
        block_unproven = False
        # AGENTS.md managed block: strip it.
        dotfiles = agent.get("dotfiles_dir")
        agents_md = os.path.join(expand(dotfiles), "AGENTS.md") if dotfiles else ""
        if dotfiles and "dotfiles" in cats:
            state = strip_block(agents_md, os.path.realpath(expand(dotfiles)))
            if state == "malformed":
                # Leave that one file alone, but keep going: the skills
                # and the other dotfiles of this agent are still ours.
                # The record of the block is kept too: the file still
                # carries our markers, so dropping the receipt would
                # lose the only proof of what we put there.
                print(f"    [warn] {name}: malformed AGENTS.md managed block, left untouched")
                block_unproven = True
            elif state == "skipped":
                # Not a regular file, or it resolves outside the agent's
                # tree. The block may still be there and the record is the
                # only proof that it is ours, so it stays.
                print(f"    [warn] {name}: AGENTS.md is not a file we may strip, left untouched")
                block_unproven = True
            elif state == "ok":
                print(f"    [ok] {name}: removed AGENTS.md managed block")
        # Skills: remove only files whose hash still matches the receipt,
        # proving the control plane wrote them and not the agent.
        skills = agent.get("skills_dir")
        remaining_skills = {}
        if "skills" in cats and not skills:
            # The agent no longer carries a skills directory (its CLI was
            # renamed, its contract edited, its skills_dir moved). The
            # loop below cannot run, so the records are kept as they are:
            # the files may still sit on the old path, and dropping the
            # records would orphan them and lose the ownership proof.
            remaining_skills = cats["skills"]
        if skills and "skills" in cats:
            root = expand(skills)
            removed = 0
            for rel, digest in cats["skills"].items():
                if not inside_tree(rel, root):
                    # A key that escapes the agent's tree names a file we
                    # never wrote. The receipt is user-writable JSON, so
                    # joining it onto the skills dir would delete a file
                    # outside the tree. Nothing is touched and the record
                    # is dropped: it names a path we never owned.
                    print(f"    [warn] {name}: {rel} is not a path inside the agent's tree, record dropped")
                    continue
                p = os.path.join(root, rel)
                if not os.path.isfile(p):
                    # The file is gone: nothing of ours is left to protect,
                    # so the record goes too. Keeping it would make every
                    # later uninstall re-walk it and never clear the receipt.
                    continue
                if sha256_file(p) == digest:
                    remove_owned(p)
                    removed += 1
                else:
                    # The agent edited it: the file stays on disk, so its
                    # record must stay too.
                    remaining_skills[rel] = digest
            print(f"    [ok] {name}: removed {removed} control-plane skills")
        # Dotfiles: remove the files the receipt records as added by the
        # control plane, and only when their content still matches the
        # recorded hash. A file the agent has edited since is left alone:
        # it is the agent's now, and the receipt entry is kept so a later
        # uninstall can still prove what we wrote.
        dotfiles_root = expand(dotfiles) if dotfiles else ""
        kept_dotfiles = {}
        if "dotfiles" in cats and not dotfiles_root:
            # The agent no longer carries a dotfiles directory, so the loop
            # below cannot run. The records are kept as they are: the files
            # may still sit on the old path, and the managed-block record is
            # the only proof that the block in that AGENTS.md is ours.
            kept_dotfiles = cats["dotfiles"]
        if dotfiles_root and "dotfiles" in cats:
            kept = {}
            removed = 0
            for rel, entry in cats["dotfiles"].items():
                if not inside_tree(rel, dotfiles_root):
                    # A key that escapes the agent's tree names a file we
                    # never wrote. The receipt is user-writable JSON, so
                    # joining it onto the dotfiles dir would delete a file
                    # outside the tree. Nothing is touched and the record
                    # is dropped: it names a path we never owned.
                    print(f"    [warn] {name}: {rel} is not a path inside the agent's tree, record dropped")
                    continue
                prov = entry.get("prov") if isinstance(entry, dict) else entry
                if prov == "managed-block":
                    if block_unproven and os.path.isfile(agents_md):
                        # The block could not be stripped and the file still
                        # holds our markers, so the record of it stays.
                        kept[rel] = entry
                    # Otherwise the AGENTS.md block was stripped above, or
                    # the file is gone and there is nothing to keep.
                    continue
                if prov != "added":
                    # A foreign file was never ours to remove. Its record
                    # is only worth keeping while the file survives: once
                    # it is gone, the record is noise that would keep the
                    # receipt alive forever.
                    if os.path.isfile(os.path.join(dotfiles_root, rel)):
                        kept[rel] = entry
                    continue
                p = os.path.join(dotfiles_root, rel)
                digest = entry.get("sha") if isinstance(entry, dict) else None
                if not os.path.isfile(p):
                    # Gone: there is nothing left to prove ownership of.
                    continue
                if digest and sha256_file(p) == digest:
                    # isfile and sha256_file follow a symlink while remove
                    # has link semantics; remove_owned resolves it, so the
                    # file that actually holds our content is removed.
                    remove_owned(p)
                    removed += 1
                else:
                    # The agent edited it: the file stays on disk, so its
                    # record must stay too.
                    kept[rel] = entry
            kept_dotfiles = kept
            if removed:
                print(f"    [ok] {name}: removed {removed} control-plane dotfiles")
        # The agent keeps its record when something of it is still on disk: a
        # dotfile the agent edited, or a skill whose hash no longer matches.
        # Dropping the record would orphan those files and lose the only
        # proof of what we wrote.
        if kept_dotfiles or remaining_skills:
            cats = dict(cats)
            if "dotfiles" in cats:
                cats["dotfiles"] = kept_dotfiles
            if "skills" in cats:
                cats["skills"] = remaining_skills
            receipt[name] = cats
            retained.add(name)

    # Only the entries that were processed lose their ownership record. An
    # agent that is no longer in the machine config keeps its record, so a
    # later uninstall can still hash-match its files; wiping the whole
    # receipt would orphan them forever. An agent whose files could not be
    # removed keeps its record for the same reason.
    remaining = {}
    for name, cats in receipt.items():
        if name in retained or name not in paths:
            remaining[name] = cats
    save_receipt(remaining)
    print("    agent-context: uninstalled")


def main():
    mode = sys.argv[1] if len(sys.argv) > 1 else "install"
    here = os.path.dirname(os.path.abspath(__file__))
    if mode == "uninstall":
        uninstall(here)
    else:
        install(here)


if __name__ == "__main__":
    main()

