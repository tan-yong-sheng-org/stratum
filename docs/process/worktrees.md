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
   git -C .worktrees/<task-name> status --porcelain --ignored   # must be empty
   git -C .worktrees/<task-name> merge-base --is-ancestor HEAD origin/develop || \
   git -C .worktrees/<task-name> merge-base --is-ancestor HEAD origin/main
   git worktree remove .worktrees/<task-name>
   ```

   The status line must be empty, and **at least one** of the two
   `--is-ancestor` checks must exit 0. The `||` is deliberate: it makes the
   whole check one exit status, so it can be run as a single gate.

   Three things explain this form:

   - **Why `--ignored`.** `git status --porcelain` reports tracked changes and
     non-ignored untracked files, but it hides anything gitignored - and this
     repo gitignores local-only state that exists nowhere else: `auth.json`
     (secret values), `*.local.json`, `locks/`, `dist/`. `git worktree
     remove` silently deletes those, so without `--ignored` a worktree can
     pass the gate and still lose state that is not in any commit. The
     `--ignored` flag is what makes them surface before removal.

   - **Why not `git log origin/develop..HEAD`.** Every PR here merges with a
     **squash**, so the merge commit on `origin/develop` is not an ancestor of
     the branch tip and `log origin/develop..HEAD` stays non-zero even for a
     branch that is fully merged. A commit count cannot tell you whether the
     work landed. A branch whose tip IS an ancestor of a base was merged by
     fast-forward or rebased onto it, and that is the case the check catches.

   - **Why two origins.** `origin/main` and `origin/develop` have diverged:
     develop is far ahead of main, and main has commits develop does not. A
     branch merged into one is not in the other, so testing only `develop`
     would refuse to remove a worktree whose work landed in `main` but not in
     `develop`. Merged into either one means the work is upstream and the
     local copy is disposable.

   If neither check passes, the branch carries work that exists nowhere
   else. Go to step 4.

4. **A worktree with unmerged commits or uncommitted changes is never
   removed without an explicit approval that names the paths.** Removing a
   worktree destroys local state that exists nowhere else, including uncommitted
   changes. If the check in step 3 does not pass, stop and ask.

Note that step 3 will not clear a branch that was merged by squash and then
left behind - its tip is not an ancestor of anything. Such a worktree holds
no work that is missing upstream, but the ancestor check cannot prove that,
so it needs the human path in step 4. That is deliberate: clearing those by
hand is a judgment call, not a mechanical one.

## Why this exists

Four agents shared one working tree. Over time that left stale worktrees,
helper scripts, and branch directories nobody owned, and two agents ended up
driving the same branch. The check in step 3 is the one that matters: it is
what stops the next cleanup cycle from rebuilding the same debris.
