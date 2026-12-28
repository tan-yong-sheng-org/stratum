# Remote browser: drive a page on the machine

Drive a real browser on a machine: open a page, click, type, and read the
page's own text back to prove the click and the typing landed.

The browser runs on the machine, and stratum drives it through the
`agent-browser` component, which installs the `agent-device` CLI and its
web platform. The CLI is called with `--platform web`; calling
`agent-browser` directly is not the path.

Every action runs through `stratum exec`, so the command that produced each
line is in the transcript.

## 1. Declare the machine

The run below used the local origin: the operator's own host, reached
through the kit's `local` plugin. It needs no credential and no vendor
account.

```toml
[kit]
version = 1
default_runtime = "bare"

[origins.here]
type = "local"
lifecycle = "adopted"

[machines.verify-local]
origin = "here"
components = ["agent-browser"]
```

`lifecycle = "adopted"` means stratum did not create this machine and does
not destroy it: `stratum delete --host verify-local` refuses by design. The
component install still runs on it.

## 2. Apply it

```
$ stratum apply --host verify-local
[ok] origin has machine verify-local
[skip] component agent-browser unchanged since last apply
[ok] machine verify-local applied
```

## 3. Check the web backend

```
$ stratum exec --host verify-local -- agent-device web doctor
Web backend is healthy.
```

The `web` subcommand does not take `--platform`; the flag belongs to the
other commands.

## 4. Open a page

```
$ stratum exec --host verify-local -- agent-device open "$PAGE" --platform web
Opened: data:text/html,<html><body><h1 id=t>stratum-web-proof</h1>...
Snapshot: 3 nodes
@e1 [heading] "stratum-web-proof"
@e2 [text-field] "msg" [editable]
@e3 [button] "Go"
```

The page used here is a `data:` URL with one text field and one button
whose `onclick` rewrites the heading to `clicked:<field value>`, so the
heading after the click proves both the typing and the click from the
page's own text:

```
PAGE='data:text/html,<html><body><h1 id=t>stratum-web-proof</h1><label for=f>msg</label><input id=f type=text><button id=b onclick="document.getElementById(%27t%27).textContent=%27clicked:%27+document.getElementById(%27f%27).value">Go</button></body></html>'
```

## 5. Read the page's live refs

```
$ stratum exec --host verify-local -- agent-device snapshot --json --platform web > snap.json
$ jq -r '.data.nodes[] | "\(.ref) \(.kind) \(.label)"' snap.json
e1 heading stratum-web-proof
e2 text-field msg
e3 button Go
```

**Read the ref live, before every action.** The web backend issues a fresh
ref generation per page load, so a hardcoded ref goes stale.

**There is no `id` on a web node, and the selector forms do not work.** The
web accessibility tree carries no `id` field, and `id=`, `label=`, `role=`
and `text=` selectors all fail against it. The `@ref` from the live
snapshot is the working path.

## 6. Click the field and type into it

```
$ stratum exec --host verify-local -- agent-device click @e2 --platform web
Tapped @e2

$ stratum exec --host verify-local -- agent-device type "hello-from-stratum" --platform web
Typed 18 chars
```

## 7. Click the button

```
$ stratum exec --host verify-local -- agent-device click @e3 --platform web
Tapped @e3
```

## 8. Prove it landed, from the page's own text

```
$ stratum exec --host verify-local -- agent-device snapshot --platform web
Snapshot: 3 nodes
@e1 [heading] "clicked:hello-from-stratum"
@e2 [text-field] "hello-from-stratum" [editable]
@e3 [button] "Go"
```

The heading now holds `clicked:hello-from-stratum`, which is the button's
own `onclick` writing the field's value into the page. Nothing else could
have produced that string.

## 9. Screenshot

```
$ stratum exec --host verify-local -- agent-device screenshot /tmp/web-leg.png --platform web
/tmp/web-leg.png (1280x577)
```

On the local origin the file is already on this host, because the machine
is this host. On a remote origin, base64 the file on the machine before
pulling it back; the transport returns stdout as text and corrupts raw
bytes. See [remote-device.md](remote-device.md), step 8.

## 10. The same thing through the MCP server

```
$ stratum mcp --host verify-local
```

The `exec_command` tool takes the same command line the CLI took, and
returns the same stdout.

## What this page does not cover

- The `agent-browser` install script's own branches. The component was
  already installed at the version agent-device 0.22.8 wants, so the
  install step above was a no-op. The install's download branch on a
  machine with no browser at all is not covered here.
- A remote browser over a network. The run above used the local origin,
  so the browser and the driver were on the same host.
- A page behind a login. The page used here is a `data:` URL.
