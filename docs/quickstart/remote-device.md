# Remote device: drive an Android machine

Drive a real Android device from stratum: screenshot, tap, swipe, type, and
read the screen back to prove the input landed.

The device is a machine on an origin. stratum installs the `agent-device`
component on it, and every action runs through `stratum exec`, so the
command that produced each line is in the transcript.

## What you need

- An origin account with a free slot. The run below used InstaBox, whose
  free tier allows one machine per account.
- The credential for that account in `auth.json`, under the origin
  instance's name. stratum reads it from there; it is never written into
  the config.
- The `android` template, which is what the free plan allows for a
  phone-shaped target.

## 1. Declare the machine

Add an origin and a machine to your fleet config:

```toml
[origins.work2]
type = "instabox"
lifecycle = "owned"

[machines.goal-test-android]
origin = "work2"
runtime = "bare"
components = ["agent-device"]

[machines.goal-test-android.origin_settings]
template = "android"
vcpus = "4"
mem_mib = "8192"
```

`lifecycle = "owned"` marks the machine as yours: stratum created it, and
`stratum delete` will remove it. An `adopted` machine is one stratum did
not create, and the delete verb refuses it.

## 2. Apply it

```
$ stratum apply --host goal-test-android
[ok] origin has machine goal-test-android
[skip] component agent-device unchanged since last apply
[ok] machine goal-test-android applied
```

## 3. Check the device is there

```
$ stratum exec --host goal-test-android -- agent-device devices
redroid14 x86 64 (android emulator target=mobile model="redroid14_x86_64" os=14) booted=true claimed by session "cwd:9d50ea5a9cf8b19d:default" in /data/home
```

## 4. Open an app

```
$ stratum exec --host goal-test-android -- agent-device open com.android.settings
Opened: com.android.settings
```

The app id has to be a launchable one. `agent-device apps --all` lists them.
A sub-activity is not launchable: `agent-device open
com.android.settings.intelligence` fails with `Failed to launch
com.android.settings.intelligence`, while `com.android.settings` opens.

Close a session that a previous run left open first, so the app starts
fresh:

```
$ stratum exec --host goal-test-android -- agent-device close
Closed: default
```

## 5. Read the screen and resolve a node

The accessibility tree comes back as JSON. Each node carries an
`identifier` (the Android resource id) and a `ref` (the handle the action
verbs take):

```
$ stratum exec --host goal-test-android -- agent-device snapshot --json > snap.json
$ jq -r '.data.nodes[] | select(.identifier=="android:id/search_src_text") | .ref' snap.json
e30
```

**Read the ref live, before every action.** The tree is re-issued on each
mutation, so a ref read earlier can already be stale; a stale ref fails
with `Unknown ref: e2`.

## 6. Tap, type, swipe

```
$ stratum exec --host goal-test-android -- agent-device click @e30
Tapped @e30 (376, 112)

$ stratum exec --host goal-test-android -- agent-device type "stratum device leg"
Typed 18 chars

$ stratum exec --host goal-test-android -- agent-device gesture pan 360 900 0 -500
Panned (360, 900) by (0, -500)
```

## 7. Prove the input landed

Take the screenshot and the screen dump after the input, not before:

```
$ stratum exec --host goal-test-android -- agent-device screenshot /tmp/device-leg.png
/tmp/device-leg.png (720x1280)

$ stratum exec --host goal-test-android -- agent-device snapshot
...
@e30 [text-field] "stratum device leg" [focused] [editable]
```

The same node, read out of the JSON tree, carries the value the typing
produced:

```
$ jq -c '.data.nodes[] | select(.identifier=="android:id/search_src_text") | {ref, label, value, focused}' snap.json
{"ref":"e30","label":"stratum device leg","value":"stratum device leg","focused":true}
```

## 8. Bring the screenshot back to your host

**The InstaBox exec transport returns stdout as text.** The vendor decodes
it as UTF-8, so every byte that is not valid UTF-8 comes back as U+FFFD
(EF BF BD). A PNG pulled back raw is corrupt and bigger than the original:
30720 bytes came back as 38674. Base64 it on the machine, where the
payload is ASCII:

```
$ stratum exec --host goal-test-android -- sh -c "base64 -w 0 /tmp/device-leg.png" > device-leg.b64
$ base64 -d < device-leg.b64 > device-leg.png
```

The checksum has to match the one on the machine:

```
$ stratum exec --host goal-test-android -- md5sum /tmp/device-leg.png
595a1f0a5a76ea94a98394124f82f2ec  /tmp/device-leg.png

$ md5sum device-leg.png
595a1f0a5a76ea94a98394124f82f2ec  device-leg.png
```

The local origin has no such limit: it runs here, so the file is already
on this host.

## 9. The same thing through the MCP server

The MCP server exposes the same machine over stdio, with `exec_command` in
place of `stratum exec`:

```
$ stratum mcp --host goal-test-android
```

The tool call `exec_command` with `{"host": "goal-test-android", "command":
"agent-device devices"}` returns the same line the CLI printed. The
server is scoped to the host it was started with: a call for any other
machine is refused with `machine "..." is outside this server's scope`.

## 10. Clean up

```
$ stratum delete --host goal-test-android --yes
[ok] machine goal-test-android deleted on origin work2
```

## What this page does not cover

- The `agent-device` install script's own branches. The component was
  already installed on the machine at the version agent-device 0.22.8
  wants, so the install step above was a no-op.
- A device that is not an Android emulator. The run above used the
  `android` template.
- Binary over the MCP server. The MCP server has the same text transport
  under it, so the same base64 step applies.
