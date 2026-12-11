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
    isolated, so nothing is inside it."""
    if not home:
        return False
    path = os.path.normpath(path)
    home = os.path.normpath(home)
    return path == home or path.startswith(home + os.sep)


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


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
    """
    owned = {}
    files, errors = walk_files(src)
    for rel, s in files:
        d = os.path.join(dst, rel)
        os.makedirs(os.path.dirname(d), exist_ok=True)
        shutil.copy2(s, d)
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
                            # of the tree.
                            print(f"    [warn] {name}: dotfiles/{fname} target is not a file, left untouched")
                            owned[fname] = {"prov": "foreign-preserved"}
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
        if dotfiles and "dotfiles" in cats:
            agents_md = os.path.join(expand(dotfiles), "AGENTS.md")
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
                        os.remove(agents_md)
                    else:
                        write_atomic(agents_md, remainder.strip("\n") + "\n")
                    print(f"    [ok] {name}: removed AGENTS.md managed block")
        # Skills: remove only files whose hash still matches the receipt,
        # proving the control plane wrote them and not the agent.
        skills = agent.get("skills_dir")
        if skills and "skills" in cats:
            root = expand(skills)
            removed = 0
            for rel, digest in cats["skills"].items():
                p = os.path.join(root, rel)
                if os.path.isfile(p) and sha256_file(p) == digest:
                    os.remove(p)
                    removed += 1
            print(f"    [ok] {name}: removed {removed} control-plane skills")
        # Dotfiles: remove the files the receipt records as added by the
        # control plane, and only when their content still matches the
        # recorded hash. A file the agent has edited since is left alone:
        # it is the agent's now, and the receipt entry is kept so a later
        # uninstall can still prove what we wrote.
        dotfiles_root = expand(dotfiles) if dotfiles else ""
        if dotfiles_root and "dotfiles" in cats:
            kept = {}
            removed = 0
            for rel, entry in cats["dotfiles"].items():
                prov = entry.get("prov") if isinstance(entry, dict) else entry
                if prov == "managed-block":
                    if malformed_block:
                        # The block could not be stripped: the file still
                        # holds our markers, so the record of it stays.
                        kept[rel] = entry
                    # Otherwise the AGENTS.md block was stripped above.
                    continue
                if prov != "added":
                    # A foreign file was never ours to remove.
                    kept[rel] = entry
                    continue
                p = os.path.join(dotfiles_root, rel)
                digest = entry.get("sha") if isinstance(entry, dict) else None
                if os.path.isfile(p) and digest and sha256_file(p) == digest:
                    os.remove(p)
                    removed += 1
                else:
                    # Either the agent edited it or we cannot prove it:
                    # keep the record rather than orphan the file.
                    kept[rel] = entry
            if removed:
                print(f"    [ok] {name}: removed {removed} control-plane dotfiles")
            if kept:
                cats = dict(cats)
                cats["dotfiles"] = kept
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
