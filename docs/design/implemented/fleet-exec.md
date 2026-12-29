# What is implemented: drift, credentials and `stratum exec`

Code drift, the origin credential check, and `stratum exec` - one command
on one machine. The apply story these belong to is in
[fleet.md](fleet.md).

## Code drift: the kit ships newer code than the host runs (2026-12-09)

Issue #36. The config hash answers "what was this component told to do".
It says nothing about "what does the kit's own code do", and those are
different questions. A kit release that fixes a component's `install.sh`
changes no config, so before this every host read "unchanged", `apply`
skipped the component, and the fix reached nobody until somebody noticed.

- `internal/config/codehash.go`: `ComponentCodeHashes` digests the
  component's code, split by the command that runs it: `Install` for
  `stratum apply`, `Update` for `stratum update`. Each digest covers the
  declared version, the install version, the DECLARED script path (the
  name the manifest gives - that is the file the kit runs), and the
  helper files in that script's own directory, so a manifest naming
  `scripts/setup.sh` also covers `scripts/lib.sh`. The other command's
  script is left out: the kit pushes the whole component directory on
  every run, so a change to it cannot leave a stale copy, and hashing it
  here would make `apply` re-run the install for a fix that lives in
  `update.sh`. An absent script is hashed as absent, so removing one is a
  change. The digest is empty when the component's version is unknown or a
  file cannot be read: empty means "unknown", and unknown is never
  "unchanged".
- `internal/lockfile/lockfile.go`: the record carries
  `install_code_hash` and `update_code_hash` alongside `config_hash`.
- `internal/apply/skip.go`: a component is skipped only when the config
  hash AND the install code hash both match. A missing code hash on
  either side means the component re-applies, so a fleet recorded before
  this change re-applies once and then skips again. A changed UPDATE
  digest does not make `apply` re-run the install.
- `internal/apply/update.go`: a successful `stratum update` records the
  update digest it ran, so the host stops being reported as behind the
  kit. It leaves the install digest alone: an update does not re-install.
  An update the probe gate SKIPPED records nothing, because no update
  code ran.
- `internal/apply/machine.go`: `apply` records the install digest it ran
  and carries the PRIOR update digest over. It did not run the update
  script, so recording the current update digest would claim the host
  runs update code it never ran, and an update that is still owed would
  look done.
- `internal/apply/component.go`: every file of a component is pushed,
  including the ones in subdirectories. A manifest may name a script in a
  subdirectory, and that script runs from the component directory on the
  host, so its subdirectory has to exist there too.
- `internal/status/drift.go`: a new `behind` drift kind. The config
  matches but the kit's code does not, so the host is behind the kit.
  The detail names the verb that carries the change: `stratum apply` for
  a changed install script, `stratum update` for a changed update
  script, and both when both scripts changed. An empty digest on either
  side is not a finding - unknown is not proof of a difference.
- `internal/status/status.go`: `doctor` gained a `kit version` check
  that reports the machines running older code. It is drift, not
  failure: the host is not broken, it is behind, and `doctor` still
  exits zero. A lockfile that cannot be read fails the check rather than
  being treated as no lockfile, and a later drift finding does not
  downgrade that failure - a fleet it could not read must not exit
  zero. Only the components the machine's config still asks for are
  checked.

Verified: unit tests cover the digest's stability and sensitivity, the
helper files beside a script in a subdirectory, the declared version in
both digests, the skip rule with matching, changed
and unknown digests, the `behind` finding with each verb and with both,
the summary count, the doctor check, the unreadable-lockfile path and
its interaction with a later drift finding, the update recording, and
the skipped update. Each new test fails against the pre-change code.

---

## Origin credential check (2026-12-20)

An origin instance's credential lives in `auth.json` and can expire or be
revoked while the config stays exactly the same. Nothing in the kit
noticed: `apply` preflight checks that a credential is PRESENT, never
that it still works, and it stays offline on purpose.

The check lives in the plugin, because the plugin is the only thing that
knows the vendor. A plugin MAY declare the optional `auth-check` verb;
the kit then runs it once per origin instance that carries a credential:

    origins/<plugin>/origin.sh auth-check <instance>

with the same environment the kit already builds for the instance
(`<TYPE>_<KEY>` from `auth.json`, `STRATUM_ORIGIN_<KEY>` from the
instance settings). The exit code is the whole contract:

| exit | meaning | doctor |
|------|---------|--------|
| 0 | the vendor accepted the credential | ok |
| 1 | the vendor rejected it (expired, revoked, wrong scope) | FAIL |
| other | the plugin could not tell (API down, body unreadable) | ok, as a detail |

The distinction between 1 and "other" is the point: a vendor that cannot
be reached must not look like an expired key. The check runs on the
machine that holds `auth.json`, not on the fleet - the credential is a
local secret, and the point is to find out before an apply needs it.

- `internal/status/auth_check.go`: `doctorAuthCheck` runs the verb for
  every declared origin instance whose plugin declares the verb and whose
  credential exists. It reads the plugin's output as a detail line and
  redacts every credential value out of it first: a doctor output ends up
  in a terminal, a CI log or a bug report. The redaction covers every
  value the runner handed to the adapter, not only the declared
  credential, because the runner passes the whole `auth.json` entry for
  the instance. The counts are kept apart - an inconclusive check is
  never counted as an accepted credential.
- `config/schema/origin.schema.json`: `auth-check` joins the canonical
  verb enum.
- `config/origins/instabox/`: the plugin declares the verb and answers it
  with `GET /me`, the cheapest authenticated endpoint the API exposes. A
  200 that carries no account is not proof the key works, so it counts as
  "could not tell" rather than accepted. The body is parsed and only
  top-level account fields count, so an error envelope with a nested `id`
  cannot pass for an account. The Authorization header travels on curl's
  standard input, never in curl's command line and never in a file: a
  credential in argv is readable by every other process on the machine,
  and a file would survive a timeout that kills the script. The
  header-from-stdin form of `-H` needs curl 7.55.0 (2017), so the plugin
  checks the curl version before it sends anything and reports "could not
  tell" on an older curl rather than a false rejection.

The check is skipped, not failed, for an origin whose plugin does not
declare the verb, and for an instance with no credential - there is
nothing to ask the vendor about. Such an instance is still named in the
details, so the gap is never silent: `apply` preflight is what stops a
deploy when a credential is missing outright.

## `stratum exec`: one command on one machine (2026-12-22)

`stratum exec [dir] --host NAME [--cwd DIR] [--timeout SECONDS] -- COMMAND
[ARG...]` runs one command on one machine through the origin's `exec` verb
and hands back what the command produced: the remote stdout on stdout, the
remote stderr on stderr, and the remote exit code as the exit code.

The shape is the origin contract the kit already had. The origin receives
`exec <machine> -- <argv>` in its own argv shape (see `remoteexec.Argv`),
so an origin that can run a command needs no new plugin surface. A
machine whose origin does not declare the `exec` verb is refused with the
origin's name in the message, rather than failing inside the adapter.

What the CLI guarantees:

- stdout and stderr stay apart, each capped at 64 KiB. A stream over the
  cap keeps its first 64 KiB and carries one
  `[stratum: output truncated at 65536 bytes]` marker on that same stream.
- A timeout is its own outcome: exit 124, one
  `stratum: remote command timed out after <limit>` line on stderr, where
  `<limit>` is the `--timeout` value, and the output produced before the
  cut is kept. Exit 124 is unambiguous: a remote command that exits 124
  itself passes 124 on and gets no such line.
- On the API-backed origins (instabox, sandscale) the cut is still made by
  stratum, and those adapters print only once their request returns, so
  output they had not returned yet is lost when the cut fires. The
  `--timeout` value is forwarded to the adapter as
  `STRATUM_ORIGIN_EXEC_TIMEOUT` so the adapter's own default (600s) never
  cuts a command the caller allowed to run longer; with no `--timeout`,
  the adapter's default applies. When the adapter's own cut fires, it
  prints its own timeout marker on stderr and exits with the status the
  API returned, so the caller sees an ordinary remote status rather than
  stratum's timeout outcome. Telling an adapter-side timeout from a
  remote command that failed needs a status channel the origin contract
  does not have yet.
- A remote command that fails is silent about it. The exit code is the
  answer and stratum adds no line of its own. A local error (no such
  machine, a missing `--host`, an origin without the verb) exits 1 with
  the usual `stratum: ...` line. So does a remote command that ended
  without an exit status at all (killed by a signal, or the origin lost
  it): stratum exits 1 with `stratum: remote command on NAME ended
  without an exit status` rather than passing a negative code on.
- An origin adapter that fails itself (an API error, a cooldown, a parser
  error) exits with its own status (1, 2 or 3) and prints its own
  `[FAIL] ...` line on stderr. That status arrives as the exit code like a
  remote status; stratum does not reinterpret it, so an adapter failure and
  a remote command that exited 1 or 2 look the same to the caller. The
  adapter's line is what tells them apart.
- Each word is quoted twice, once per shell. The caller's own shell splits
  the command line first, so an unquoted space or semicolon is already gone
  by the time stratum sees it: quote for your own shell as usual. Stratum
  then quotes every word it received again for the remote shell, so a word
  with a space or a semicolon in it stays one word there.
- The loader environment (`LD_*`, `GLIBC_TUNABLES`) is stripped before the
  origin adapter is spawned, because the loader acts before any script
  could clear them. A command that needs one sets it itself (`env
  LD_LIBRARY_PATH=... prog`), and it reaches the remote command.
- The shell startup variables (`BASH_ENV`, `ENV`) are stripped as well, and
  after the adapter's own settings are added, because a non-interactive
  bash sources the file they name before the script's first line. A
  startup file that reached the launch environment would run there, ahead
  of the adapter.
- The command's input is forwarded when the origin can carry it. An origin
  declares the `exec-stdin` capability in its manifest; the `local` and
  `ssh` origins declare it, because `ssh` hands stdin to the remote
  command unless it is told not to. The `ssh` adapter pins
  `StdinNull=no` on its own command line, so a user ssh config that asks
  for the null device cannot turn the forwarding off. The pin is only passed
  to a client that knows the option: `StdinNull` arrived in OpenSSH 8.7, and
  an older client refuses a command line it cannot parse. An older client
  cannot carry `StdinNull` in its own config either, so it gets the input
  without the pin rather than a failed exec. When the caller
  gives a command some input and the origin does not declare the
  capability, stratum refuses before the command runs and names the origin
  and the machine: the bytes would be dropped and the operator would never
  know.
- The input is handed over as a file, not a reader. os/exec connects a
  file to the child's descriptor directly, while any other reader is
  copied by a goroutine that the wait blocks on until the reader reaches
  its end. A reader that never ends would leave the command waiting
  forever after it has already exited, so the contract takes a file.
- The CLI forwards its own stdin only when there is input to forward: a
  pipe, a socket, or a file with content. A terminal (where the operator
  types), `/dev/null`, an empty file and a file already read to its end
  carry none, so nothing is forwarded and an origin that cannot carry
  input is not asked to. Every character device is left out, including a
  data device such as `/dev/zero`: it has no end, so a command that
  reads its input to the end would wait for one that never comes. A
  command that reads its input to the end waits for the end of the pipe,
  the way `ssh host cat` does: a stream that stays open keeps the command
  waiting until the stream closes or the timeout fires.
- Whether a file still has something to read is decided by the file, not
  by its size: a procfs file such as `/proc/cpuinfo` reports a size of
  zero and still reads as text. One byte is read and the position is put
  back, so the remote command reads the file from where the operator
  left it. An input that cannot be classified is handed over rather than
  dropped on a guess: the origin decides whether it can carry it.
- The MCP path is unchanged: it passes no input, so a plugin that read the
  kit's stdin would not eat the JSON-RPC session.

Files: `cmd/stratum/exec.go` (the flags, the exit codes and the rule for
what stdin is forwarded),
`internal/apply/exec.go` (the origin call, the caps, the timeout and the
`exec-stdin` check),
`internal/apply/origin.go` (`runCaptureSplitTo`, the shared runner that
splits the two streams), `cmd/stratum/main.go` (the verb, the usage line
and the `exitStatus` type that carries a code out of the CLI).

Verified: unit tests cover the flag parsing, the stream split, the exit
codes (including a command with no exit status), the timeout, the
per-stream caps, the refusals, the rule for what stdin is forwarded (a
pipe, a socket and a file with content carry the input; `/dev/null`, an
empty file, a file already read to its end and a procfs file whose size
lies are each covered) and the `exec-stdin` refusal.
`.agents/skills/verify-stratum/scripts/verify-exec.sh` drives the built
binary against the local origin and the ssh origin in the harness fixture
and checks the whole contract end to end (45 checks, including a
byte-for-byte check of the truncated stream, a control proving that check
can fail, a line piped into the CLI coming back out of the remote command
over the local origin, the same line reaching a remote command over
ssh while a user ssh config asks for the null device, and the same line
reaching a remote command over an ssh client too old to know the option
the adapter pins).
