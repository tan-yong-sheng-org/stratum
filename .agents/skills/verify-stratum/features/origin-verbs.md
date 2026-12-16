# Local origin verbs

The `local` origin is the operator's own machine, managed like any other
machine. It is a shell script (`config/origins/local/origin.sh`) whose
verbs the kit calls with a fixed contract: exit `0` ok, exit `1` "no"
(the `exists` verb only), exit `2` error or unknown. An unknown answer
must never look like a "no".

## Sub-features

- `exists` the operator's machine is always there.
- `list` the origin names the one machine.
- `info` the origin reports the host facts.
- `exec` the origin runs a command on the machine.
- `push` the origin copies a file into place.
- `pull` the origin copies a file out.
- `create-refused` creating a machine is refused with exit `2`.
- `delete-refused` deleting the operator's own machine is refused with
  exit `2`.
- `exec-empty` exec without a command is an error with exit `2`.

## How to get to it (user POV)

The user does not run these directly; the kit does, during an apply.
It invokes the verb each operation actually needs - `exists` to check a
machine, `exec` to run a command, `push` to copy files, `list` to read
a fleet - rather than every verb on every apply. The verbs that no
operation needs (`info`, and `pull` where the origin has one) are
driven here directly, because that is the only coverage they get.

- `bash config/origins/local/origin.sh exists <machine>`
- `bash config/origins/local/origin.sh list <machine>`
- `bash config/origins/local/origin.sh info <machine>`
- `bash config/origins/local/origin.sh exec <machine> -- <cmd...>`
- `bash config/origins/local/origin.sh push <machine> <local> <remote>`
- `bash config/origins/local/origin.sh pull <machine> <remote> <local>`

## Driving it with stratum

Preconditions:

- `scripts/harness.sh` has run. The origin script is at
  `$FIXTURE/origins/local/origin.sh`.

Recipe (`scripts/verify-origin-verbs.sh`):

- **Exists.** `bash "$ORIGIN" exists testbox`. Exit code `0`.
- **List.** `bash "$ORIGIN" list testbox`. Exit code `0`; stdout
  contains `testbox`.
- **Info.** `bash "$ORIGIN" info testbox`. Exit code `0`; stdout
  contains `type: local`.
- **Exec.** `bash "$ORIGIN" exec testbox -- echo hello-origin`. Exit code
  `0`; stdout contains `hello-origin`.
- **Push and pull.** `bash "$ORIGIN" push testbox "$RUN_DIR/payload.txt"
  "$RUN_DIR/pushed.txt"`, then `pull` it back. Both exit `0`, and both
  destination files contain `payload`.
- **Create refused.** `bash "$ORIGIN" create testbox`. Exit code `2`;
  stderr contains `cannot create machines`.
- **Delete refused.** `bash "$ORIGIN" delete testbox`. Exit code `2`;
  stderr contains `cannot delete a machine`.
- **Empty exec.** `bash "$ORIGIN" exec testbox --`. Exit code `2`; stderr
  contains `exec needs a command`.

## Gotchas

- The verb is the first argument; the machine name comes next and is
  accepted and ignored for the local origin.
- `exec` accepts a `--` separator: `exec <name> -- <argv...>`. It is
  optional here - `config/origins/local/origin.sh` shifts it off when
  present and runs the rest either way - but always passing it keeps a
  command whose first word is `--` unambiguous, and it is what the kit
  sends.
- The exit codes are the contract. `create` and `delete` fail with `2`,
  not `1`: `1` means "no" and is reserved for the `exists` verb.
