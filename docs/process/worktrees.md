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
   git -C .worktrees/<task-name> merge-base --is-ancestor HEAD origin/develop
   git worktree remove .worktrees/<task-name>
   ```

   The second command must succeed (exit 0) - the branch tip is an ancestor
   of the base, so its work is upstream. Use that, not
   `git log origin/develop..HEAD`: every PR here merges with a **squash**, so
   the merge commit on `origin/develop` is not an ancestor of the branch tip
   and `log origin/develop..HEAD` stays non-zero even for a branch that is
   fully merged. A branch whose tip IS an ancestor of `origin/develop` was
   merged by fast-forward or rebased onto it, and that is the case the
   check is meant to catch.

   If the branch tip is not an ancestor of `origin/develop`, check
   `origin/main` the same way before assuming it is unmerged.

4. **A worktree with unmerged commits or uncommitted changes is never
   removed without an explicit approval that names the paths.** Removing a
   worktree destroys local state that exists nowhere else, including uncommitted
   changes. If the check in step 3 does not pass, stop and ask.

Note the asymmetry in step 3: "merged into `origin/develop` **or**
`origin/main`" counts as merged. The two branches have diverged, so a branch
merged into `develop` is still not in `main` and vice versa. Merged into
either one means the work is upstream and the local copy is disposable.

## Why this exists

Four agents shared one working tree. Over time that left stale worktrees,
helper scripts, and branch directories nobody owned, and two agents ended up
driving the same branch. The check in step 3 is the one that matters: it is
what stops the next cleanup cycle from rebuilding the same debris.
