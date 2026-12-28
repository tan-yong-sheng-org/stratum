# Ephemeral bash: a machine that deletes itself

Run a command on a machine that the vendor deletes when its time is up.
Nothing has to clean it up: the TTL is the teardown.

The machine is an owned sandbox with a TTL, per
[../design/proposals/ephemeral-bash.md](../design/proposals/ephemeral-bash.md).
The `sandscale` origin carries `ttl_seconds`; the vendor ends the sandbox
when the time is up and stratum never calls delete.

## 1. Declare the machine

```toml
[origins.work8]
type = "sandscale"
lifecycle = "owned"

[machines.goal-test-bash]
origin = "work8"
runtime = "bare"

[machines.goal-test-bash.origin_settings]
template = "builtin:base"
ttl_seconds = "120"
network = "none"
```

`ttl_seconds` is the setting the origin adapter reads; it has no default
in the config, so declare it. `network = "none"` keeps the sandbox off the
network.

## 2. Apply it

```
$ stratum apply --host goal-test-bash
[ok] created machine goal-test-bash on origin sandscale
[ok] machine goal-test-bash applied
```

## 3. The machine list right after the create

```
$ stratum inventory --json
{
  "verb": "inventory",
  "machines": [
    {
      "name": "goal-test-bash",
      "origin": "sandscale/work8",
      "runtime": "bare",
      "components": 0,
      "state": "ok",
      "remote": "running",
      ...
    }
  ],
  "summary": "1 machine(s), 1 present, 1 running."
}
```

## 4. The command's stdout on the ephemeral machine

```
$ stratum exec --host goal-test-bash --json -- echo bash-leg-ok
{
  "host": "goal-test-bash",
  "stdout": "bash-leg-ok\n",
  "stderr": "",
  "exit_code": 0,
  "timed_out": false,
  "truncated": false
}
```

## 5. A failing command's exit code on the same machine

```
$ stratum exec --host goal-test-bash --json -- sh -c 'exit 124'
{
  "host": "goal-test-bash",
  "stdout": "",
  "stderr": "",
  "exit_code": 124,
  "timed_out": false,
  "truncated": false
}
```

## 6. After the TTL, the machine is gone

Wait past the TTL (150s for a 120s TTL), then look at the list and try the
machine:

```
$ stratum inventory --json
{
  "verb": "inventory",
  "machines": [
    {
      "name": "goal-test-bash",
      "origin": "sandscale/work8",
      "state": "missing",
      "remote": "missing",
      ...
    }
  ],
  "summary": "1 machine(s), 1 missing.",
  "next": "stratum apply  (declared machines the provider does not have)",
  "problems": [
    "machine goal-test-bash is missing on origin work8"
  ]
}
stratum: inventory found 1 problem(s)

$ stratum exec --host goal-test-bash -- echo should-not-run
    [FAIL] no sandbox named 'goal-test-bash' in this account
```

The machine is gone from the list and the provider does not have it any
more. The vendor ends the sandbox; stratum never sends the delete.

## 7. The same thing through the MCP server

```
$ stratum mcp --host goal-test-bash
```

`exec_command` returns the same stdout, exit code and timeout fields the
CLI printed.

## What this page does not cover

- The InstaBox adapter's TTL. The shipped InstaBox origin does not
  implement `ttl_seconds`; only `sandscale` does. The proposal records
  the gap.
- A machine that outlives the session that made it. The TTL is the only
  teardown here.
- The cost of the sandbox beyond the free allowance. The run above stayed
  inside the free plan's limit and used no card.
