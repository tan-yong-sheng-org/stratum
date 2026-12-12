# Working in worktrees

This repo is worked on by several agents at once. They share one root
checkout, so a branch switch in the root checkout changes what every other
agent sees. Worktrees are how that is avoided.

## The rule

1. **One worktree per task, under `.worktrees/<task-name>`, on a branch
   named for the task.** Create it from the branch you are targeting:

   ```
   git fetch origin
   git worktree add .worktrees/<task-name> -b <branch-name> origin/develop
   ```

   PRs here target `develop`. `main` is the release view and does not carry
   the current work.

2. **Never work in the shared root checkout.** No edits, no builds, no test
   runs, no branch switches. The root checkout is where the fleet config
   lives and where every other agent starts; mutating it mid-run is how
   branch collisions and untracked debris accumulate.

3. **A worktree whose branch is already merged into `origin/develop` or
   `origin/main`, and which has no uncommitted changes, may be removed:**

   ```
   git -C .worktrees/<task-name> status --porcelain     # must be empty
   git -C .worktrees/<task-name> log origin/develop..HEAD   # must be empty
   git worktree remove .worktrees/<task-name>
   ```

4. **A worktree with unmerged commits or uncommitted changes is never
   removed without an explicit approval that names the paths.** Removing a
   worktree destroys local state that exists nowhere else, including uncommitted
   changes. If the check in step 3 is not empty, stop and ask.

Note the asymmetry in step 3: "merged into `origin/develop` **or**
`origin/main`" counts as merged. The two branches have diverged, so a branch
merged into `develop` is still not in `main` and vice versa. Merged into
either one means the work is upstream and the local copy is disposable.

## Why this exists

Four agents shared one working tree. Over time that left stale worktrees,
helper scripts, and branch directories nobody owned, and two agents ended up
driving the same branch. The check in step 3 is the one that matters: it is
what stops the next cleanup cycle from rebuilding the same debris.
