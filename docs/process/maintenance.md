# Repository maintenance

This repo merges machine-written code continuously. The gate below is what a
PR has to clear to land. Every defect that lands anyway gets one line in
[Lessons](#lessons) so the gate gets tightened instead of re-learned.

## Merge gate

Run all of it, cheapest first, and paste the output in the PR.

The server checks one of these too: the `test` check has to be green
before a pull request can merge into `develop` or `main`
(`docs/process/merge-queue.md`).

1. `gofmt -l . && go build ./... && go vet ./... && go test ./...` - clean
   on the branch, not on `main`. `gofmt -l` PRINTS the unformatted files and
   exits 0, so it does not stop the `&&` chain on its own: check that its
   output is empty before you read the rest of the line as a pass.
2. **Run the change, do not just compile it.** Name the exact command that
   exercised the new path. `go test ./...` passing is not evidence that a
   shell script, an origin verb or an apply step works.
3. **The test must fail without the change.** Revert the fix locally and
   watch the new test go red. A test that passes against the old code guards
   nothing (see lesson 7).
4. Shell changes: `bash -n` them, then drive the failure path by hand -
   missing value, empty value, non-JSON body, non-zero exit, unreadable
   file. Exit codes are the contract; an unknown answer must not look like
   a "no".
5. Security: no secret values (commit secret REFERENCES or source URIs only,
   never the value - `auth.json://`, `env://` and `file://` are all valid
   sources), no predictable temp paths (`mktemp`, not `/tmp/name`), no new
   `curl | sh` without an upstream reason recorded in the PR, no new private
   host or IP baked into a committed config.
6. Docs and ADRs the change invalidates are updated in the same PR. A doc
   that names a file must name a file that exists: `git ls-files` the path
   before you trust the sentence.

A partner address, a partner compatibility claim or a support boundary is
changed through the process in `docs/process/partners.md`. The merge gate
above does not cover those.

Items 2 and 3 apply to changes with executable behaviour. A PR that changes
only docs, comments or prose cannot exercise a new path, so it records "no
executable change" against items 2 and 3 instead of a regression test.

A PR with executable behaviour that cannot satisfy 2 or 3 is not ready,
however green its CI is.

## Lessons

One entry per defect that reached `main`, oldest first. Each says what
broke, where the evidence is, and the rule it adds to the gate.

### 1. `set -u` kills the script at the expansion, not at the unset (2026-12-06, `5a0aa3f`)

`GATEWAY_KEY` was unset before `provider set/add` consumed it, so the
install died on first real use on `dev-box` and nowhere else. The `unset`
itself succeeds; the shell fails when the now-unset variable is EXPANDED.
Rule: a `set -u` fix needs the real component run on a real host, not a
syntax check.

### 2. A runtime default change has to survive a real apply (2026-12-06, `b5294da`)

"Declare bare runtime on configure components" looked right in config
validation, then broke `dev-box` apply because configure components inherit
a machine runtime with no recipe of their own. It was reverted. Rule: a
change to runtime or skip resolution needs `stratum plan` and one real
apply on a host that has a runtime, before merge.

### 3. A value that looks like a flag is not a value (2026-12-07, `994eb49`)

`--allow-unlisted` consumed the next token unconditionally, so
`--allow-unlisted --dry-run` swallowed the flag as a machine name and turned
an intended dry run into a real apply. Rule: a flag that takes a value
refuses a missing, empty or flag-looking value. This is gate item 3 - the
regression test has to cover the flag-looking value, not just the missing
one.

### 4. One page of an API list is not the fleet (2026-12-07, `994eb49`)

The instabox `list` verb read page 1 and the create guard treated it as the
whole account, so a machine on page 2 was invisible and the guard let a
duplicate through. Rule: a list call that gates a decision must follow
`nextCursor` to the end, and the test must page more than once.

### 5. An unreadable answer must not read as "no" (2026-12-07, `994eb49`)

A 200 with a non-JSON body (proxy page, truncated body) exited 1 - the code
the script reserves for "no" - so a guard that could not see the fleet
answered "safe to create". Rule: exit codes carry meaning; unknown is its
own code, and the envelope contract is tested against the real script with a
shim, not a stub.

### 6. A temp file must not be predictable, and must die on every path (2026-12-07, `994eb49`)

The origin script left the API body in `/tmp` whenever `set -e` fired before
the cleanup. Rule: `mktemp` for anything written then moved, and the cleanup
runs before every exit.

### 7. A fixture with the wrong separator guards nothing (2026-12-09, `7d114b1`)

The tab-separated `ssh_config` fixture used tabs as indentation and spaces as
the keyword/value separator, so it passed against cut-on-space code that was
wrong. Fixed by making the separator a tab, which drops every directive under
the old code. Rule: gate item 3 - revert the fix and watch the test fail.

### 8. A defect class found once is swept everywhere (2026-12-12, PR #89)

`config/components/t3-mcp-endpoint/marker.py` wrote its ownership marker
through a predictable temp path (`entries.tsv.tmp`), so a planted symlink
redirected the write and
the `os.replace` outside the state directory. The same class had already
been fixed in `agent-context` (`write_atomic`/`save_receipt`), so the second
instance was a known pattern that nobody swept for. Rule: when a review
finds a defect class, grep the repo for the pattern in the same PR, and add
the planted-symlink regression test next to each hit. This is gate item 5.

### 9. A merged PR left a file gofmt reformats (2026-12-12, PR #81)

`internal/status/browser_sandbox_verify_test.go` merged with struct-literal
misalignment and a doc comment glued to the closing brace above it, so
gate item 1 (`gofmt -l .`) was not run before the merge. Rule: the format
check is part of the paste, not an afterthought; a dirty tree on `develop`
is a merge that skipped the gate.

### 10. A test in a file not named `_test.go` never runs (2026-12-14, PR #81)

The same file, `internal/status/browser_sandbox_verify_test.go`, declared
three `Test*` functions but carried no `_test.go` suffix, so the toolchain
compiled them as ordinary package code and the test binary never registered
them: `go test ./internal/status/` reported a pass while two of the three
behaviours it claims to guard were unexercised. Renamed to
`browser_sandbox_probe_test.go`, which makes both run. Rule: gate item 3
(the test must fail without the change) cannot be satisfied by a test the
runner does not collect, so name the file for the runner and check the
`=== RUN` line, not just `ok`.

## Contributor blocklist

Kept outside this repo, in `.pi/maintenance/blocklist.md` (gitignored).
Naming people in a public repository is a reputational act that outlives the
mistake, so the list stays local and only carries entries with merged
evidence: a merged PR that had to be reverted or re-fixed, with the commit
that proves it. One bad PR is noise; the list is for a repeat pattern.
