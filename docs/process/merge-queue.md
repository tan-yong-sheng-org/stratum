# Merge queue

GitHub gives merge queues only to public repositories owned by an
organization, and `stratum` lives in a personal account. This file records
what is in place now, what the move to `tan-yong-sheng-org` costs, and the
steps to run after the transfer.

## In place now

- `.github/workflows/ci.yml` also triggers on `merge_group`. The trigger is
  inert until a queue exists, so the `merge_group` path stays unverified
  until the transfer; it is there so the queue has a check to wait on the
  day it is enabled. The trigger lands on `develop` with this change, and
  `main` gets it when `develop` is promoted.
- The merge gate is live: two repository level rulesets, one for `develop`
  and one for `main`. Each requires the `test` check to pass before any
  pull request merges into that branch, and requires every change to
  arrive as a pull request. Rulesets are server side settings and are not
  committed to this repo, so the payloads are recorded below, to be
  recreated after a transfer. Read them back with
  `gh api repos/tan-yong-sheng/stratum/rulesets`.

The rulesets close a real gap. The Go checks only started running on
`main` on 2026-12-22 and on `develop` on 2026-12-23. Of the 19 pull
requests opened in the week before that, 13 merged with no `test` run at
all.

The check name is the job id `test` in `.github/workflows/ci.yml`. Renaming
that job renames the check, and the rulesets have to be updated with the
new name in the same change.

The required check is deliberately not strict. A strict check also demands
that the branch is up to date before merging. Over the same 19 pull
requests, 7 merged with a base branch that had moved under them, so
strict mode would have asked for a rebase and a second CI run on about
one merge in three. The merge queue gives the same guarantee without the
rebase, so strict mode belongs with the queue.

### Payloads

For `develop`:

```json
{
  "name": "require-test-on-develop",
  "target": "branch",
  "enforcement": "active",
  "conditions": {
    "ref_name": {
      "include": ["refs/heads/develop"],
      "exclude": []
    }
  },
  "rules": [
    {
      "type": "required_status_checks",
      "parameters": {
        "required_status_checks": [
          {"context": "test", "integration_id": 15368}
        ],
        "strict_required_status_checks_policy": false,
        "do_not_enforce_on_create": false
      }
    },
    {
      "type": "pull_request",
      "parameters": {
        "required_approving_review_count": 0,
        "dismiss_stale_reviews_on_push": false,
        "require_code_owner_review": false,
        "require_last_push_approval": false,
        "required_review_thread_resolution": false
      }
    }
  ]
}
```

For `main`: the same payload with `"name": "require-test-on-main"` and
`"include": ["refs/heads/main"]`.

Recreate one with:

```
gh api --method POST repos/tan-yong-sheng/stratum/rulesets --input ruleset.json
```

As of 2026-12-24 the two rulesets are live: `require-test-on-develop` is
ruleset 30411638 and `require-test-on-main` is 30411642, both with
`enforcement: active`. The API fills in what the payload leaves out: all
three merge methods stay allowed, and no reviewer is required.

`integration_id` 15368 is the GitHub Actions app, so the check has to come
from a workflow run rather than from a status posted by a script. It does
not pin the check to this file: a pull request that edits `ci.yml` changes
what `test` runs. Until the workflow file is protected, that is a hole in
the gate.

What the rulesets do not do, on purpose:

- No linear history. The history holds merge commits, and the rule would
  stop new ones. It does not reject the history that already has them.
- No required approvals. This is a solo repository, so the count stays at
  zero and the gate never waits for a reviewer that does not exist. The
  pull request rule is still there, so nothing lands without a CI run.
- No bypass actors. The owner can edit or delete a ruleset when a check
  fails to report; a standing bypass is one line more when it is wanted.
- No strict checks. See above; the queue replaces them.

## The move to tan-yong-sheng-org

The transfer is a later step on purpose: the merge queue is worth little
without the CI trigger that this change adds, and a transfer is a settings
change with code attached.

What the transfer does:

- The repository moves to `tan-yong-sheng-org/stratum`. Old links keep
  working, GitHub redirects them.
- The organization's default repository permissions apply from then on.
  Set that to none or read before the transfer, or the transfer hands
  write access to every member of the organization. Afterwards, check the
  member list, the collaborators, the secrets, the webhooks and the
  installed apps, because the transfer carries them across.
- Accepting the transfer needs `admin` on the organization.
  `tan-yong-sheng` is an admin of `tan-yong-sheng-org`.

What it costs in this repo:

- The Go module path is `github.com/tan-yong-sheng/stratum` (`go.mod`
  line 1). It appears 195 times across 126 `.go` files.
- The same path is written down in `AGENTS.md` line 4, `README.md` line 88
  and `docs/design/implemented/build-version.md` line 21, the last one in
  the `-ldflags "-X ..."` build command.
- Every clone needs its remote repointed:
  `git remote set-url origin https://github.com/tan-yong-sheng-org/stratum.git`

The module path can stay as it is. GitHub redirects the old repository
location, so `go get github.com/tan-yong-sheng/stratum` keeps working and
the 195 import paths keep compiling. The redirect holds only while the
personal namespace is not reused, so the long term answer is the module
path that matches the owner.

Renaming it is a separate mechanical change if it is wanted:
`go mod edit -module github.com/tan-yong-sheng-org/stratum`, which rewrites
`go.mod` itself, then the import paths in the `.go` files, the three docs
above and this file, then `gofmt -l .`, `go build ./...` and `go test ./...`.
A blanket `sed` over the tree also rewrites text that is not an import path,
so read the diff.

## After the transfer

1. Check the rulesets survived:
   `gh api repos/tan-yong-sheng-org/stratum/rulesets`. Recreate them from
   the payloads above if they did not.
2. Add the `merge_queue` rule to the `require-test-on-develop` ruleset, not
   to a new ruleset and not to an organization level ruleset. The rule is
   not available on a ruleset created at the organization level, and the
   required check has to sit in the same ruleset as the queue:

```json
{
  "type": "merge_queue",
  "parameters": {
    "check_response_timeout_minutes": 30,
    "grouping_strategy": "ALLGREEN",
    "max_entries_to_build": 2,
    "max_entries_to_merge": 5,
    "merge_method": "SQUASH",
    "min_entries_to_merge": 1,
    "min_entries_to_merge_wait_minutes": 5
  }
}
```

   The settings: `SQUASH` matches the convention in
   `docs/process/worktrees.md` ("Every PR here merges with a **squash**").
   The history is mixed today, so the queue settles it one way: PRs 151,
   162 and 163 landed on `develop` as merge commits and PRs 172, 150, 135
   and 133 landed on `main` as merge commits, while PRs 147 and 173 landed
   as squash commits. `ALLGREEN` means every pull request in the group has
   to pass the required checks, not only the head of the group. Build
   concurrency of 2 keeps two CI runs in flight at once, about what this
   repo's CI costs. The queue stays scoped to `develop` on purpose: `main`
   is the release view, and the queue would change how its pull requests
   land.

   Updating a ruleset replaces its whole rule list, so send the required
   check and the pull request rule along with the queue rule.
3. Put a pull request in the queue and watch it: the `merge_group` run in
   `.github/workflows/ci.yml` is the check the queue waits on, so a missing
   `merge_group` run means the trigger is missing. A queue on a branch needs
   the trigger on that branch, so `main` needs it before a queue on `main`
   is enabled.
4. Expect the rebase step to disappear. A pull request no longer has to be
   up to date with `develop`; the queue builds the group commit itself.

## What to measure after

Baseline over the 19 pull requests opened on or after 2026-12-16 and
merged by 2026-12-24, taken from the GitHub API:

- CI on a pull request: 22 to 150 seconds for the `test` job, median 38
  seconds. `setup-go` restores the build cache, so the job is short.
- Open to merge: median 0.87 hours and max 55.6 hours. Twelve pull
  requests sat under 1.1 hours, two sat near 3 hours and five sat above
  18 hours.
- Base branch commits landing during the life of a pull request: mean 2.2,
  median 1, max 8. Four of the 19 saw none.
- Pull requests merged with a base branch that had moved under them: 7 of
  19. Five of the 13 that targeted `develop`, two of the 6 that targeted
  `main`.
- CI green to merge: median 2.1 hours and max 48 hours over the 6 pull
  requests whose head carried a `test` run. The gap is the wait for a
  merge, not the wait for CI.

The queue should shorten the green to merge gap and remove the rebase
step, not the CI time. Measure the same numbers over the next 19 merged
pull requests and compare.
