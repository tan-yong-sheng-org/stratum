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


def copy_tree(src, dst):
    """Copy src's files into dst, overwriting same-name files, never deleting
    dst-only files. Hidden files (dot-prefixed) are skipped: the portable
    source tree uses them for VCS placeholders, not as convergence targets.
    Returns {relpath: sha256} for the copied files."""
    owned = {}
    for root, _dirs, files in os.walk(src):
        rel_root = os.path.relpath(root, src)
        for name in files:
            if name.startswith("."):
                continue
            s = os.path.join(root, name)
            rel = name if rel_root == "." else os.path.join(rel_root, name)
            d = os.path.join(dst, rel)
            os.makedirs(os.path.dirname(d), exist_ok=True)
            shutil.copy2(s, d)
            owned[rel] = sha256_file(d)
    return owned


def merge_agents_md(dst, block):
    """Replace the managed block in dst's AGENTS.md, preserving foreign
    content. Creates the file when absent. Returns True if changed."""
    os.makedirs(os.path.dirname(dst), exist_ok=True)
    existing = ""
    if os.path.exists(dst):
        with open(dst) as f:
            existing = f.read()
    begin = existing.find(BEGIN)
    end = existing.find(END)
    if begin != -1 and end != -1 and end > begin:
        new = existing[:begin] + block + existing[end + len(END):]
        # Trim leading blank lines left by a removed block, keep one newline.
        new = new.rstrip("\n") + "\n"
    else:
        new = (existing.rstrip("\n") + "\n\n" + block + "\n") if existing.strip() else (block + "\n")
    if new == existing:
        return False
    with open(dst, "w") as f:
        f.write(new)
    return True


def read_block(src):
    """Read a portable file that carries the managed block. Returns the block
    text (BEGIN..END inclusive) when present, else the whole file."""
    with open(src) as f:
        text = f.read()
    begin = text.find(BEGIN)
    end = text.find(END)
    if begin != -1 and end != -1 and end > begin:
        return text[begin:end + len(END)]
    return text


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
        if agent.get("isolated"):
            print(f"    [skip] {name}: isolated home (client_home set)")
            continue

        if skills_on and agent.get("skills_dir") and os.path.isdir(portable_skills):
            dst = expand(agent["skills_dir"])
            owned = copy_tree(portable_skills, dst)
            receipt.setdefault(name, {})["skills"] = owned
            print(f"    [ok] {name}: skills -> {dst} ({len(owned)} files)")

        if dotfiles_on and agent.get("dotfiles_dir") and os.path.isdir(portable_dotfiles):
            dst = expand(agent["dotfiles_dir"])
            owned = {}
            for fname in sorted(os.listdir(portable_dotfiles)):
                if fname.startswith("."):
                    continue
                src = os.path.join(portable_dotfiles, fname)
                if not os.path.isfile(src):
                    continue
                target = os.path.join(dst, fname)
                if fname == "AGENTS.md":
                    block = read_block(src)
                    if merge_agents_md(target, block):
                        print(f"    [ok] {name}: dotfiles/AGENTS.md merged")
                    owned["AGENTS.md"] = "managed-block"
                else:
                    # Never overwrite a foreign file: only add when absent.
                    if not os.path.exists(target):
                        os.makedirs(os.path.dirname(target), exist_ok=True)
                        shutil.copy2(src, target)
                        print(f"    [ok] {name}: dotfiles/{fname} added")
                    owned[fname] = "foreign-preserved" if os.path.exists(target) else "added"
            receipt.setdefault(name, {})["dotfiles"] = owned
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

    for name, cats in receipt.items():
        agent = paths.get(name, {})
        # AGENTS.md managed block: strip it.
        dotfiles = agent.get("dotfiles_dir")
        if dotfiles and "dotfiles" in cats:
            agents_md = os.path.join(expand(dotfiles), "AGENTS.md")
            if os.path.exists(agents_md):
                with open(agents_md) as f:
                    text = f.read()
                begin = text.find(BEGIN)
                end = text.find(END)
                if begin != -1 and end != -1 and end > begin:
                    new = (text[:begin] + text[end + len(END):]).strip("\n") + "\n"
                    with open(agents_md, "w") as f:
                        f.write(new)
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

    save_receipt({})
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
