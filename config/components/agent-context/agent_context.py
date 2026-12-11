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
    copy_tree,
    expand,
    fail,
    inside,
    load_receipt,
    merge_agents_md,
    read_block,
    save_receipt,
    sha256_file,
    state_dir,
    walk_files,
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
                owned, errors = copy_tree(portable_skills, dst)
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
                        for rel, digest in list(merged.items()):
                            if rel in owned:
                                continue
                            p = os.path.join(dst, rel)
                            if os.path.isfile(p) and sha256_file(p) == digest:
                                os.remove(p)
                                print(f"    [ok] {name}: removed retired skill {rel}")
                            merged.pop(rel, None)
                merged.update(owned)
                entry["skills"] = merged
                save_receipt(receipt)
                print(f"    [ok] {name}: skills -> {dst} ({len(owned)} files)")

        if dotfiles_on and agent.get("dotfiles_dir") and os.path.isdir(portable_dotfiles):
            dst = expand(agent["dotfiles_dir"])
            if inside(dst, home):
                print(f"    [skip] {name}: dotfiles dir is inside the isolated home ({dst})")
            else:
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
                            os.makedirs(os.path.dirname(target), exist_ok=True)
                            shutil.copy2(src, target)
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
                receipt.setdefault(name, {})["dotfiles"] = owned
                save_receipt(receipt)
                print(f"    [ok] {name}: dotfiles -> {dst}")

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
        malformed_block = False
        # AGENTS.md managed block: strip it.
        dotfiles = agent.get("dotfiles_dir")
        agents_md = os.path.join(expand(dotfiles), "AGENTS.md") if dotfiles else ""
        if dotfiles and "dotfiles" in cats:
            if os.path.exists(agents_md):
                with open(agents_md) as f:
                    text = f.read()
                state = block_state(text)
                if state == "malformed":
                    # Leave that one file alone, but keep going: the skills
                    # and the other dotfiles of this agent are still ours.
                    # The record of the block is kept too: the file still
                    # carries our markers, so dropping the receipt would
                    # lose the only proof of what we put there.
                    print(f"    [warn] {name}: malformed AGENTS.md managed block, left untouched")
                    malformed_block = True
                elif state == "ok":
                    begin = text.find(BEGIN)
                    end = text.find(END)
                    remainder = text[:begin] + text[end + len(END):]
                    if not remainder.strip():
                        # The file held only our block: remove it rather than
                        # leave an empty file the agent never asked for.
                        # The resolved target is removed, not the symlink:
                        # remove has link semantics, so removing the path
                        # would delete the operator's own link while the
                        # block we wrote stays behind in the target.
                        os.remove(os.path.realpath(agents_md))
                    else:
                        write_atomic(agents_md, remainder.strip("\n") + "\n")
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
                p = os.path.join(root, rel)
                if not os.path.isfile(p):
                    # The file is gone: nothing of ours is left to protect,
                    # so the record goes too. Keeping it would make every
                    # later uninstall re-walk it and never clear the receipt.
                    continue
                if sha256_file(p) == digest:
                    os.remove(p)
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
                prov = entry.get("prov") if isinstance(entry, dict) else entry
                if prov == "managed-block":
                    if malformed_block and os.path.isfile(agents_md):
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
                    if os.path.islink(p):
                        # The path is a symlink: isfile and sha256_file
                        # follow it, but remove has link semantics, so
                        # deleting p would remove the link and leave the
                        # content we wrote behind in whatever it points at
                        # (the operator's dotfiles repo, say). Remove the
                        # resolved target instead, which is the file that
                        # actually holds our content.
                        os.remove(os.path.realpath(p))
                    else:
                        os.remove(p)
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

