# Merge queue

GitHub gives merge queues only to public repositories owned by an
organization, and `stratum` lives in a personal account. This file records
what is in place now, what the move to `tan-yong-sheng-org` costs, and the
steps to run after the transfer.

## In place now

- `.github/workflows/ci.yml` also triggers on `merge_group`. The trigger is
  inert until a queue exists; it is there so the queue has a check to wait
  on the day it is enabled.
- Two repository level rulesets require the `test` check to pass before
  anything merges into `develop` or `main`. Rulesets are server side
  settings and are not committed to this repo; the payloads are recorded
  below so they can be recreated after a transfer.

The rulesets close a real gap. Pull requests 149, 151 and 162 merged on
2026-12-23 with no CI run at all: `ci.yml` had only just landed on
`develop` that day, and nothing required it.

The check name is the job id `test` in `.github/workflows/ci.yml`. Renaming
that job renames the check, and the rulesets have to be updated with the
new name in the same change.

The required check is deliberately not strict. A strict check also demands
that the branch is up to date before merging, and the base branch takes
about 2.8 commits during the life of a pull request here, so strict mode
means a rebase on nearly every merge. The merge queue gives the same
guarantee without the rebase, so strict mode belongs with the queue.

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
    }
  ]
}
```

For `main`: the same payload with `"name": "require-test-on-main"` and
`"include": ["refs/heads/main"]`.

Apply one with:

```
gh api --method POST repos/tan-yong-sheng/stratum/rulesets --input ruleset.json
```

`integration_id` 15368 is the GitHub Actions app, so only a run of this
repo's own workflow can satisfy the check.

What the rulesets do not do, on purpose:

- No linear history. The history holds merge commits, and the rule would
  reject them.
- No "require a pull request before merging". The process already asks for
  pull requests (see `worktrees.md`), and the rule also blocks direct
  pushes.
- No bypass actors. The owner can edit or delete a ruleset when a check
  fails to report; a standing bypass is one line more when it is wanted.

## The move to tan-yong-sheng-org

The transfer is a later step on purpose: the merge queue is worth little
without the CI trigger that this change adds, and a transfer is a settings
change with code attached.

What the transfer does:

- The repository moves to `tan-yong-sheng-org/stratum`. Old links keep
  working, GitHub redirects them.
- The organization's default repository permissions apply from then on.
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
the 195 import paths keep compiling. Renaming the module to match the
organization is a separate mechanical change if it is wanted: one `sed`
over the `.go` files, the three docs above, and `go mod tidy`.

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

   The settings: `SQUASH` matches the convention in `worktrees.md` ("every
   PR here merges with a squash"). `ALLGREEN` means every pull request in
   the group has to pass the required checks, not only the head of the
   group. Build concurrency of 2 keeps two CI runs in flight at once,
   about what this repo's CI costs. The queue stays scoped to `develop` on
   purpose: `main` is the release view, its pull requests merge with merge
   commits today, and the queue would change that.
3. Put a pull request in the queue and watch it: the `merge_group` run in
   `.github/workflows/ci.yml` is the check the queue waits on, so a missing
   `merge_group` run means the trigger is missing.
4. Expect the rebase step to disappear. A pull request no longer has to be
   up to date with `develop`; the queue builds the group commit itself.

## What to measure after

Baseline over the 18 pull requests merged between 2026-12-16 and
2026-12-24:

- CI on a pull request: 140 to 180 seconds.
- Open to merge: median 0.85 hours, mean 6.64 hours, max 41.77 hours.
- Base branch commits landing during the life of a pull request: mean 2.83,
  median 2, and no pull request was unaffected.
- CI green to merge: median 48 minutes.

The queue should shorten the green to merge gap and remove the rebase
step, not the CI time. Measure the same four numbers over the next 18
merged pull requests and compare.
