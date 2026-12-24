# Merge queue

GitHub gives merge queues only to public repositories owned by an
organization. `stratum` moved to `tan-yong-sheng-org` on 2026-12-24, so the
feature is available. This file records what is in place now, what the move
cost, and the steps that are left.

## In place now

- `.github/workflows/ci.yml` also triggers on `merge_group`. The trigger is
  inert until a queue exists, so the `merge_group` path stays unverified
  until the queue is enabled; it is there so the queue has a check to wait
  on the day it is enabled. The trigger reaches `develop` when this pull
  request merges, and `main` gets it when `develop` is promoted.
- The merge gate is live: two repository level rulesets, one for `develop`
  and one for `main`. Each requires the `test` check to pass before any
  pull request merges into that branch, and requires every change to
  arrive as a pull request. Rulesets are server side settings and are not
  committed to this repo, so the payloads are recorded below, to be
  recreated if they are lost. Read them back with
  `gh api repos/tan-yong-sheng-org/stratum/rulesets`.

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
gh api --method POST repos/tan-yong-sheng-org/stratum/rulesets \
  --input ruleset.json
```

As of 2026-12-24 the two rulesets are live: `require-test-on-develop` is
ruleset 30411638 and `require-test-on-main` is 30411642, both with
`enforcement: active`. The API fills in what the payload leaves out: all
three merge methods stay allowed, and no reviewer is required. Both rulesets
and their ids survived the transfer to the organization unchanged.

`integration_id` 15368 is the GitHub Actions app, so the check has to come
from a workflow run rather than from a status posted by a script. It does
not pin the check to this file: a pull request that edits `ci.yml` changes
what `test` runs. Until the workflow file is protected, that is a hole in
the gate.

### Turning the queue on

The queue is a third rule on the ruleset, not a separate ruleset: a
repository level ruleset carries it, and the required check has to sit in
the same ruleset as the queue. Updating a ruleset replaces its whole rule
list, so the payload below repeats the two rules above and adds the queue
rule:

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
  "bypass_actors": [],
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
    },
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
  ]
}
```

Apply it with:

```
gh api --method PUT repos/tan-yong-sheng-org/stratum/rulesets/30411638 \
  --input ruleset.json
```

The settings, and why:

- `merge_method: SQUASH`. Every pull request here merges with a squash, per
  `docs/process/worktrees.md` ("Every PR here merges with a squash"), so the
  queue merges the way the manual merges do. The history is mixed today:
  PRs 151, 162 and 163 landed on `develop` as merge commits and PRs 172,
  150, 135 and 133 landed on `main` as merge commits, while PRs 147 and 173
  landed as squash commits. The queue settles it one way.
- `grouping_strategy: ALLGREEN`. Every pull request in the group has to
  pass the required checks, not only the head of the group.
- `max_entries_to_build: 2` and `max_entries_to_merge: 5`. The queue holds
  two branches under test and merges up to five at a time, about what this
  repo's CI costs.
- `min_entries_to_merge: 1` and `min_entries_to_merge_wait_minutes: 5`. One
  entry is enough to start, and GitHub waits the five minutes before it
  merges a queued branch on its own. The wait keeps a lone pull request
  from merging the moment its check turns green, which is the rebase gap
  the queue is meant to close.
- `check_response_timeout_minutes: 30`. The `test` job runs in under three
  minutes, so half an hour is a ceiling, not a budget.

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

The move happened on 2026-12-24, after the CI trigger was in place. The
repository is now `tan-yong-sheng-org/stratum`: public, default branch
`main`. The old location redirects, so `gh api repos/tan-yong-sheng/stratum`
answers with the new full name.

What was checked after the move:

- The repository, its branches, its open pull requests, its Actions history
  and both rulesets came across. The rulesets kept their ids, 30411638 and
  30411642, and both are still `active`.
- Before the move the repository had no Actions secrets, no webhooks and no
  environments, and one collaborator: the owner, who is an admin of the
  organization. The organization has one member, so no access widened.
- The old location keeps working for as long as the personal namespace is
  not reused.

What it costs in this repo:

- The Go module path is `github.com/tan-yong-sheng/stratum` (`go.mod`
  line 1). It appears 195 times across 126 `.go` files.
- The same path is written down in `AGENTS.md` line 4, `README.md` line 88
  and `docs/design/implemented/build-version.md` line 21, the last one in
  the `-ldflags "-X ..."` build command.
- Every clone still points at the old URL and needs its remote repointed:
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

## What is left

1. Merge the pull request that adds the `merge_group` trigger to
   `.github/workflows/ci.yml`. A queue on a branch needs the trigger on that
   branch, so the trigger has to reach `develop` before a queue can run
   there, and `main` needs it before a queue on `main` is enabled.
2. Add the `merge_queue` rule to the `require-test-on-develop` ruleset, as
   in "Turning the queue on" above. The rule is not available on a ruleset
   created at the organization level, and the required check has to sit in
   the same ruleset as the queue. The queue stays scoped to `develop` on
   purpose: `main` is the release view, and a queue there would change how
   its pull requests land.
3. Put a pull request in the queue and watch it: the `merge_group` run in
   `.github/workflows/ci.yml` is the check the queue waits on, so a missing
   `merge_group` run means the trigger is missing.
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
