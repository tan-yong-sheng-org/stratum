# What is implemented: agent-context

An operator who runs several coding agents wants the same skills and
dotfiles on every one of them, and wants drift reconciled by
`stratum apply` rather than by hand. Upstream has no surface for "the same
context on every agent": each agent keeps its own skills directory and its
own dotfiles tree, and nothing copies between them.

`config/components/agent-context` is a `kind = "configure"` component that
converges the control plane's portable tree into each targeted agent.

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

- **skills**: the portable tree under `portable/skills` is copied into the
  agent's `skills_dir`. Copy, never mirror-delete: a skill the agent added
  itself survives, and a same-name file is overwritten (the control plane
  wins for content it owns).
- **dotfiles/AGENTS.md**: merged by replacing only the managed marked
  block (`<!-- stratum:agent-context -->` ... `<!-- stratum:agent-context:end -->`).
  Foreign content outside the block is preserved; re-running replaces the
  block rather than duplicating it.
- **dotfiles/other files**: added only when absent. A foreign file of the
  same name is never overwritten. The portable dotfiles tree is walked
  recursively, so subdirectories (`config/nvim/`) converge too, and hidden
  files (`.editorconfig`) are converged as well - only the `.gitkeep`
  placeholder is skipped.

The receipt (`$XDG_STATE_HOME/stratum/agent-context/receipt.json`) records
the content hash of every file the control plane wrote, so `uninstall`
removes only what it can prove it owns: the AGENTS.md managed block and
the skills whose hash still matches. Foreign content is left alone.

Two failure modes are handled explicitly: the AGENTS.md merge writes
through a temp file and replaces atomically, so an interrupted apply
cannot truncate operator-owned text, and a destination file carrying only
one of the two markers is left untouched (and the apply fails) rather
than spliced, because splicing it would delete the foreign lines around
the orphan marker. A duplicated managed block is treated the same way: the
second copy would survive every apply as foreign content, so the block
would not stay single.

A portable skills tree that cannot be read this run skips the retirement
step: a missing file is not a retired one. The same holds for a tree that
holds nothing but the `.gitkeep` placeholder - an empty kit is far more
likely a packaging fault than a deliberate retirement of every skill.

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
