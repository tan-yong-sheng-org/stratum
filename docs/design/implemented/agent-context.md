# What is implemented: agent-context

An operator who runs several coding agents wants the same skills and
dotfiles on every one of them, and wants drift reconciled by
`stratum apply` rather than by hand. Upstream has no surface for "the same
context on every agent": each agent keeps its own skills directory and its
own dotfiles tree, and nothing copies between them.

`config/components/agent-context` is a `kind = "configure"` component that
converges the control plane's portable tree into each targeted agent. The
dotfiles tree converges by default. The skills copy does not: one writer owns
`skills_dir`.

Which agents get the context, and which categories, are per-machine
settings: `agents`, `skills` and `dotfiles` are declared `per_machine`, so
a machine can narrow the wildcard or switch a category off or on through
`[machines.<name>.overrides.agent-context]` without failing validation.

## Portable paths come from the agent contract

The component never names an agent or learns a config layout. The kit
passes each targeted agent's directory-shaped portable paths as JSON in
`STRATUM_COMPONENT_AGENT_PATHS` (`internal/apply/agentpaths.go`), built
from the agent contract's `skills_dir`, `dotfiles_dir` and
`extensions_dir`. An agent with only file-shaped paths (config_path,
config_dir) is omitted: there is no directory to converge into. An agent
whose home is isolated (`AgentContract.ClientHome`) is marked `isolated`
and skipped, because writing into an isolated home would be invisible to
the agent that reads it.

## What converges, and what is preserved

- **skills**: off by default, so one writer owns `skills_dir`. The kit's
  portable tree under `portable/skills` is not copied into the agent's
  `skills_dir` unless a machine turns the category on. The operator's own
  repo is the source, and a sync component (`kind = "sync"`, `destination =
  "{target.skills_dir}"`) ships that tree into the agent. The copy code
  stays as the off-switch: when it is on, it copies, never mirror-deletes,
  so a skill the agent added itself survives, and a same-name file is
  overwritten (the control plane wins for content it owns).
- **dotfiles/AGENTS.md**: merged by replacing only the managed marked
  block (`<!-- stratum:agent-context -->` ... `<!-- stratum:agent-context:end -->`).
  Foreign content outside the block is preserved; re-running replaces the
  block rather than duplicating it.
- **dotfiles/other files**: added when absent, and refreshed when the
  control plane wrote the file and the agent has not edited it since. A
  file the agent owns - one it wrote, or one it has since changed - is
  never overwritten. The portable dotfiles tree is walked recursively, so
  subdirectories (`config/nvim/`) converge too, and hidden files
  (`.editorconfig`) are converged as well - only the `.gitkeep` placeholder
  and a `.git` directory are skipped.

The receipt (`$XDG_STATE_HOME/stratum/agent-context/receipt.json`) records
the content hash of every file the control plane wrote, so `uninstall`
removes only what it can prove it owns: the AGENTS.md managed block, the
skills whose hash still matches, and the dotfiles the receipt records as
added whose hash still matches. A dotfile the agent has edited since is
left on disk and its receipt entry is kept, so the ownership proof is
never dropped while the file it describes survives. A record whose file
is gone from disk is dropped instead: there is nothing left to prove
ownership of, and keeping it would make every later uninstall re-walk
it and never clear the receipt. Foreign content is left alone.

The dotfile receipt entry is `{"prov": ..., "sha": ...}`: the provenance
says who wrote the file (`added` or `foreign-preserved`) and the hash says
whether it still holds what was pushed. That is what makes a refresh
safe - the control plane refreshes only what it can still prove it wrote.

Two failure modes are handled explicitly: the AGENTS.md merge writes
through a temp file and replaces atomically, so an interrupted apply
cannot truncate operator-owned text, and a destination file carrying only
one of the two markers is left untouched (and the apply fails) rather
than spliced, because splicing it would delete the foreign lines around
the orphan marker. A duplicated managed block is treated the same way: the
second copy would survive every apply as foreign content, so the block
would not stay single.

The temp file is created with an exclusive, unpredictable name in the
destination's own directory. A predictable name would be followed as a
symlink: an agent that planted a link at that path would make the write,
the mode copy and the rename all act on the link's target, which can sit
outside the agent's tree. That is the same promise the containment rules
make - the component never writes outside the tree it manages - so the
temp path cannot be the weak link in it. The receipt write follows the
same rule: its temp file is named the same way, because the state
directory sits in the user's own home and the agent runs as that same
user, so a planted link there would redirect the write just as
effectively.

Containment is judged against the RESOLVED dotfiles root, and both sides
are resolved before the comparison. The operator's normal layout - the
dotfiles directory itself symlinked into their repo - therefore works
end to end: `AGENTS.md` is a regular file inside the resolved root, so the
managed block is merged into it and stripped from it like any other, and
the directory link is never touched. A per-file `AGENTS.md` symlink whose
target resolves OUTSIDE that root is a different case: the file is not
inside the tree the component manages, so it is skipped on install and
left alone on uninstall, record kept. The atomic write resolves a
symlinked destination first regardless, because rename has link
semantics: replacing the path would replace the LINK with a regular file
and the target would stop receiving the content.

A portable skills tree that cannot be read this run skips the retirement
step: a missing file is not a retired one. The same holds for a tree that
holds nothing but the `.gitkeep` placeholder - an empty kit is far more
likely a packaging fault than a deliberate retirement of every skill.

A file that was found but not written - a destination that resolves outside
the agent's own tree, or a copy that failed - is a property of that one
destination, not of the tree. It is recorded as a skip and does not
suppress retirement for the rest of the tree; only a genuine walk failure
does. A skipped file was not retired upstream either, so its record is
kept and the file is left alone: the copy refused to write through that
link, so the retirement must not delete through it either.

The dotfiles tree has the same retirement rule: a dotfile removed from the
portable tree has its copy in the agent's tree removed while the receipt
still proves the control plane wrote it, so a stale dotfile is not left
behind forever. A retired managed block is stripped from the agent's
`AGENTS.md` rather than merely forgotten - the agent must not keep
instructions the control plane no longer ships, and the record is the only
proof that the block was ours.

A file the agent has edited since keeps its record, whether the edit
came to a dotfile or to a skill. The ownership proof is never dropped
while the file it describes survives: dropping it would orphan the file -
no later uninstall could hash-match it - and the agent would keep loading
a skill or reading a dotfile the control plane no longer ships. Only a
file that is gone retires its record.

A key read back from the receipt is never joined onto a destination
before it has been checked. The receipt is plain JSON in the user's own
state directory, and the agent runs as that same user, so a key like
`../.ssh/id_rsa` or an absolute path could name a file outside the
agent's tree - and it would carry the digest of that file, which defeats
the ownership proof. Such a key is refused and its record dropped: it
names a path the control plane never wrote.

Lexical safety is not enough, because a key can also escape through a
link. `escape/victim.txt`, where `escape` is a symlink inside the agent's
own tree pointing outside it, resolves outside the tree while looking
perfectly innocent, and it carries the digest of the file it wants
deleted. The guard therefore judges the key's PARENT directory: it must
resolve inside the agent's tree. The final component is deliberately
exempt. A file the control plane wrote can be replaced by the agent with
a symlink - into its own dotfiles repo, say - and the uninstall removes
the target so that content is not orphaned there; that is a reviewed
behaviour with its own tests, and it is the one place a link is followed
on purpose. What must not happen is a key whose parent is a link, because
then it is the key, not the agent's own edit, that reaches outside the
tree. A key that fails the parent check is refused and its record
dropped, exactly like a lexical escape.

A symlinked destination is never written through. The destination is
resolved and checked against the resolved target root, so a skills or
dotfiles entry that points outside the agent's own tree is skipped rather
than overwriting the file it points at. A dangling symlink is not refused
on its own: its target does not exist yet, and whether that target is
inside the tree is exactly the question the containment check answers. A
link pointing outside is refused, because the copy would create the file
outside the agent's tree; a link pointing inside is followed and the
target created there, which is what every other destination does.
Refusing the in-tree case would mean a skill or dotfile whose
destination is an in-tree link never converges, while `stratum apply`
still reports success. The `AGENTS.md` merge runs
the same check, because it is the one destination written without going
through `safe_copy`; a link that leaves the tree is skipped with a warning
and nothing is recorded. A dangling link whose target lies INSIDE the tree
is not refused, though: the target is simply not there yet, and creating
it is what every other destination does. Refusing it would mean an agent
whose dotfiles link points at a file the control plane has not shipped yet
never receives the managed block, while the tree it would be written into
is the agent's own. The uninstall
applies the same containment rule when it strips the block: a path that
resolves outside the resolved dotfiles root is left alone and its record
kept, so `stratum apply` never rewrites or deletes a file the agent does
not own - a target holding only the block would otherwise be removed
outright. For a link whose target IS inside the tree, the resolved target
is removed rather than the link, because `remove` has link semantics:
removing the link would leave the content the component wrote behind in
whatever it points at, with its ownership record dropped because the hash
matched. The link is removed with it, so the uninstall leaves no dangling
pointer behind: a link with no target is not a thing the operator asked
for either. A path that is not a regular
file at all - a directory named `AGENTS.md`, or a link to one - is
reported `notafile` rather than opened, on both the install and the
uninstall path, because reading it would raise and abort the whole run,
leaving every later agent unconverged. It is a separate state from
`skipped` (which means the path resolves outside the agent's tree) because
the receipt treats them differently: a directory cannot hold the managed
block, so its record is retired, while a regular file behind an
outside-tree link may still hold it and keeps the record. The
`notafile` check runs before the containment check for the same reason -
a path can be both, and only the first answer that applies should win.

A path that cannot be read, written, or have its parent directory created -
a read-only parent, or an in-tree link whose target's parent is an occupied
regular file - is reported `ioerror` rather than raised. The record is kept,
because the file may still hold the block, and the apply continues: one
unwritable path must not leave every later agent unconverged.

The Python is three modules so that each stays small enough to read in one
sitting: `agent_context_io` holds the path and file primitives (containment,
atomic write, copy guard, receipt store), `agent_context_block` holds the
`AGENTS.md` managed-block rules, and `agent_context_lib` holds the
tree convergence and re-exports the rest for `agent_context.py`, which
keeps only the install and uninstall flows. Only the last one imports the
other two, so there is no cycle.

## Deferred

- **Plan-time diff preview**: `stratum plan` stays offline and today cannot
  diff the source against the last push per machine. The receipt carries
  hashes, not content, so a live diff needs a follow-up that extends the
  receipt. Until then the PR/plan shows the component's portable tree, not
  a per-machine diff.
- **File-shaped capabilities** (hooks, mcp, rules inside a config file):
  these are config-file-shaped, not directory-shaped, and need a
  file-shaped marked-block merge. They are a follow-up once that merge
  exists.
- **Extensions**: the path is passed (`extensions_dir`) but no category
  converges into it yet.
