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

3. **A worktree may be removed when its tree is clean - no modified,
   untracked or ignored files - and its `HEAD` is an ancestor of
   `origin/develop` or `origin/main`.**
   Copy this block as one piece; the removal lives inside the `if`:

   ```sh
   # Resolve the worktree from the main checkout, not from $PWD: this block
   # is meant to be runnable from anywhere, and `git rev-parse --show-toplevel`
   # inside .worktrees/<task-name> returns the worktree itself. The first
   # entry of `git worktree list` is always the main one.
   root=$(git worktree list --porcelain | sed -n '1s/^worktree //p')
   wt="$root/.worktrees/<task-name>"

   if [ ! -d "$wt" ]; then
     echo "refusing: $wt is not a worktree"
   elif [ -n "$(git -C "$wt" status --porcelain --ignored)" ]; then
     echo "refusing: uncommitted or gitignored files remain in $wt"
   elif ! git fetch --quiet origin; then
     echo "refusing: could not fetch origin, so the ancestor test would read stale refs"
   elif git -C "$wt" merge-base --is-ancestor HEAD origin/develop ||
        git -C "$wt" merge-base --is-ancestor HEAD origin/main; then
     git worktree remove "$wt"
   else
     echo "refusing: $wt is not merged into origin/develop or origin/main; see step 4"
   fi
   ```

   The removal runs only when **both** conditions hold: the status line is
   empty, and at least one ancestor check passes. Nothing else in the block
   removes anything.

   The block resolves `wt` from the main checkout on purpose. `.worktrees/`
   is a path under the main checkout, so a bare `wt=.worktrees/<task-name>`
   only works when `$PWD` is the main checkout - the one directory step 2
   tells you not to work in. Run from inside `.worktrees/<task-name>`, every
   `git -C "$wt"` call exits 128, the ancestor test fails, and the block
   reports an unmerged branch that it never inspected.

   The `git fetch` is part of the check, not a convenience: `origin/develop`
   is a local ref that only moves when you fetch, so without it the ancestor
   test answers a question about whenever you last fetched. It fails closed -
   a failed fetch refuses the removal instead of falling back to stale refs.

   Run it when the worktree is quiescent. The status test and the removal are
   two commands, so a process still writing into the tree can put ignored
   state back after the status line was read. Quiescence here means the task
   that owned the worktree has finished; it is not a lock.

   - The `if` is what gates the removal. The `||` inside it does one job: it
     merges the two ancestor checks into a single exit status, so "merged into
     either origin" is one test. A `||` between separate lines would **not**
     gate anything - a shell runs each line in turn whatever the last one
     returned, so a bare `git worktree remove` on the next line deletes before
     the checks have decided anything. Keep the removal inside the `if`.

   - The status test reads the output rather than trusting a comment. `git
     status --porcelain` exits 0 whether or not the tree is dirty, so a
     comment saying "must be empty" enforces nothing; only the `-n` test on
     its output does.

   Four things explain the checks:

   - **Why `--ignored`.** `git status --porcelain` reports tracked changes and
     non-ignored untracked files, but it hides anything gitignored - and this
     repo gitignores local-only state that exists nowhere else: `auth.json`
     (secret values), `*.local.json`, `locks/`, `dist/`. `git worktree
     remove` refuses a worktree with modified or untracked files but does not
     count ignored ones, so it will remove a worktree and take that state with
     it. The `--ignored` flag is what makes it surface first.

   - **Why not `git log origin/develop..HEAD`.** Every PR here merges with a
     **squash**, so the merge commit on `origin/develop` is not an ancestor of
     the branch tip, and `git log origin/develop..HEAD` keeps listing commits
     even for a branch that is fully merged. (`git log` exits 0 there, so use
     the ancestor test, not the exit status.) A commit count cannot tell you
     whether the work landed. A branch whose tip IS an ancestor of a base was
     integrated without a squash - fast-forward, rebase, or an ordinary merge
     commit all leave the tip an ancestor - and that is the case the check
     catches.

   - **Why two origins.** `origin/main` and `origin/develop` have diverged:
     develop is far ahead of main, and main has commits develop does not. A
     branch merged into one is not in the other, so testing only `develop`
     would refuse to remove a worktree whose work landed in `main` but not in
     `develop`. Merged into either one means the work is upstream.

   - **What is actually lost.** `git worktree remove` does not delete the
     branch, so commits already made stay reachable from it. What disappears is
     the checkout, everything uncommitted in it, and everything gitignored -
     the `locks/` that describe a fleet, the `auth.json` that holds secret
     values, a `dist/` build. That is why the status test comes first.

   If the `else` branch is taken, the worktree is not disposable by this rule.
   Go to step 4.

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
