# Verification: the `stratum web` surface: the live checks against a real machine

The live checks against a real machine: the session opened in the terminal is
live in the surface, the input from a client that does not hold the session is
refused, the holder's input lands, and one input per viewer lands on the live
machines. The rest of the run - where the branch sits against PR #184, how to
start the surface, the build checks, the browser check, the first-time-user
run, the evidence table and the done conditions - is in [web-ui.md](web-ui.md).

The surface was started on 127.0.0.1 against the real fleet in
`~/.config/stratum`. The input was sent through the surface's own HTTP API
(`POST /api/sessions/<id>/input` with the per-run token), which is the path
the browser takes, and the readback is the session's own event log.

## A session opened in the terminal is live in the surface

`stratum session open --host work1 --kind terminal --name cli-holder` gave
session `7077605db510`, held by "another client". Its event log holds exactly
one event, `{"seq":1,"type":"open"}`, so nothing else was written to it.

## Input from a client that does not hold the session is refused

Session `2a3ab98531a8` (laptop, terminal) was held by another client. A
non-holder `POST /api/sessions/2a3ab98531a8/input` was refused:

```
HTTP 409
{"error":"session 2a3ab98531a8 is held by another client: the input was ignored"}
```

The event log held `open` and `take` and nothing else, so the refused input
wrote no input event.

## Input from the holder lands

`POST /api/sessions/2a3ab98531a8/control` with `{"action":"take"}` returned
200 and the holder became "you". Then `POST /api/sessions/2a3ab98531a8/input`
with `{"args":["echo","holder-input-ran"]}` returned 200, the event log grew a
third event, `seq 3`, with `exit_code 0` and `stdout "holder-input-ran\n"`.

## One input per viewer, on live machines

Terminal, on the ephemeral machine `work4`, session `cbb64f437a4b`, event
seq 8:

```
{"type":"input","command":["bash","-lc","echo stratum-webui-live-terminal-3"],"exit_code":0,"stdout":"stratum-webui-live-terminal-3\n","truncated":false}
```

Browser, on `laptop`, session `0d5e87493a3d`, event seq 27, `open
https://example.com`:

```
exit 0, "Page: https://example.com / Snapshot: 1 nodes / @e8 [link] \"Learn more\""
```

The same session then took a click and a typed line, driven through the
surface:

```
fill 155 89 stratum-webui-live-browser-typed --settle
  -> Filled 32 chars / settled after 717ms: +1 -1 (~2 unchanged)
click 283 89 --settle
  -> Tapped (283, 89)
snapshot
  -> @e9 [heading] "stratum webui type check"
     @e10 [text-field] "stratum-webui-live-browser-typed" [editable]
     [text] "you typed: stratum-webui-live-browser-typed"
```

`GET /api/sessions/0d5e87493a3d/picture` answered 200 with a 1280x577 PNG,
16308 bytes. That frame is committed as
`docs/verification/shots/live-browser-click.png`.

Agent, on `laptop`, session `5ee0531ce901`, event seq 5: exit 0, and the
assistant's text was "stratum-webui-live-agent-ok", the answer to the prompt
"reply with exactly: stratum-webui-live-agent-ok". The run used the free
route `opencode-zen/iceman-free` and its usage block reads
`"cost":{"input":0,"output":0,"cacheRead":0,"cacheWrite":0,"total":0}`, so it
cost nothing.

The live session list read back as:

```
2a3ab98531a8 terminal laptop | holder: you            | state: open
7077605db510 terminal work1  | holder: another client | state: open
5ee0531ce901 agent    laptop | holder: you            | state: open
d324662a8494 agent    laptop | holder: free           | state: open
0d5e87493a3d browser  laptop | holder: you            | state: open
cbb64f437a4b terminal work4  | holder: you            | state: open
```

All six were the check's own sessions, and they were closed after that readback,
so `stratum session list` now shows all six as closed.
