# Fly.io (Fly Machines) - competitive product research for UX redesign

Research date: 2026-12-23. Method: WebFetch of primary Fly docs, Fly changelog, Fly community forum (Discourse), GitHub, and WebSearch for Reddit (reddit.com is blocked to WebFetch, so Reddit is search-snippet only). No files were modified other than this report.

Evidence labels used below:
(i) opened and read the source
(ii) search snippet only, not opened
(iii) not found

Vote counts: the Fly community forum (Discourse) renders hearts and a "score", not upvote counts, and the fetches did not return per-post upvote counts. Where the forum shows hearts, I report them as "hearts" and mark vote counts "not visible". The one thread where a vote count was visible is noted explicitly.

---

## 1. The Fly dashboard top-level navigation

FINDING FIRST: I could NOT verify the authenticated dashboard navigation. Both https://fly.io/dashboard and https://fly.io/apps return the Fly sign-in page ("Welcome back", "Sign in with Google", "Sign in with GitHub", "Create an account"). There is no public, crawlable dashboard shell. Everything below is reconstructed only from Fly's own changelog and community announcements, and each label is tagged VERIFIED (from a Fly source that names it) or UNVERIFIED (inferred, not named by a Fly source).

VERIFIED dashboard product areas (changelog, "The dashboard is now easier to read, for you and your agent", https://fly.io/changelog/the-dashboard-is-now-easier-to-read-for-you-and-your-agent.md) (i):
- Apps
- Managed Postgres
- Tigris
- Upstash Redis
- tokens (i.e. a Tokens list at the account level)

VERIFIED org-level sections in that same changelog (i):
- Team
- Activity
- Tokens
- Settings

VERIFIED app-page tabs (community thread 26510, "Deployments and Releases are both activities now!", https://community.fly.io/t/deployments-and-releases-are-both-activities-now/26510) (i):
- Before: "Releases", "Deployments", "Configuration", "Settings"
- After: "Activities", "fly.toml", "Settings"
  (Releases + Deployments were consolidated into "Activities"; "Configuration" was renamed "fly.toml")

VERIFIED app-page areas named across Fly's own posts (i):
- Overview (app overview page: status, machines, regions, scale and networking - https://community.fly.io/t/scale-and-networking-in-app-overview-page/26511 and https://community.fly.io/t/scale-machines-via-dashboard-and-improved-app-machines-page/26553)
- Machines (per process group) - https://community.fly.io/t/scale-machines-via-dashboard-and-improved-app-machines-page/26553. Dashboard URL pattern confirmed by docs: https://fly.io/apps/testrun/machines/ (https://docs.fly.io/apps/info.md)
- Monitoring (2022 era; "Our 'Logs' tab became a 'Monitoring' tab" - https://community.fly.io/t/feature-improved-app-page/5213)
- Volumes ("Added volumes and secrets tabs with read-only data for now." - same thread)
- Secrets (same thread)
- Scale (2022 era tab; superseded by the Machines page scale flow)
- fly.toml (the app config file, edited in the dashboard)
- Settings (https://fly.io/changelog/dashboard-app-settings.md)

UNVERIFIED as dashboard labels (do not treat as confirmed): Billing, Certificates, Networking, Deployments, Releases, Machines at the top (non-app) level. These exist as CLI/docs concepts (fly certs, certificates resource, deploy strategies) but I did not find a Fly source naming them as dashboard nav items. The Billing page label in particular: UNVERIFIED.

VERIFIED fly.io marketing-site nav labels (not the dashboard) (i): "Documentation index", "Pricing, every region and plan", "Support", "Community", "Sign up". No "Dashboard" link appears on the marketing homepage.

CLI-side equivalents actually verified in docs (i), which is how Fly's own agent instructions navigate:
- fly apps (list, create, destroy, move, open, restart, releases, errors)
- fly machine (run, update, status, clone, stop, start, remove, list, suspend)
- fly volumes (create, list, destroy, snapshots create, snapshots list)
- fly secrets (set, list, stage, deploy, unset)
- fly deploy, fly releases, fly status, fly scale, fly launch, fly console
- fly deployments (list, show, logs, diagnose, retry, cancel, source)
- fly ssh (console, issue), fly proxy, fly wireguard
- fly setup agent
- fly platform regions, fly platform vm-sizes
- fly orgs list, fly mpg create, fly mpg attach, fly auth login, fly auth signup
- fly sprites (create, use, exec, console, url, checkpoint create, restore --yes <version>)
- fly ext sentry create

---

## 2. How Fly separates "install/deploy an app" from "configure an app"

### 2a. fly launch and fly deploy = app-wide config, generates fly.toml

Verbatim, https://docs.fly.io/apps/launch/ (i):
- "fly launch generates a Dockerfile for your app and writes it to your project directory", "usually along with a .dockerignore file."
- "A fly.toml file, created by fly launch or provided by you, for your app's Fly.io-specific configuration."
- "The actual Docker image build (or image pull) for a Fly App takes place during deployment."
- "Fly Launch bundles platform setup to help you configure and orchestrate your app as a unit."

fly launch flags, verbatim from https://docs.fly.io/flyctl/cmd/fly_launch (i):
- "--ha[=true|false]" - "Create spare machines that increases app availability (default true)"
- "--auto-stop string" - "What to do with the app's Machines after a period of inactivity: 'off', 'stop', or 'suspend' (default "stop")"
- "--attach[=true|false]" - "Attach this new application to the current application"
- "--build-only[=true|false]" - "Build but do not deploy"
- "--vm-memory string", "--vm-size string", "--name string", "--org string", "--region string", "--volume string", "--copy-config", "--dockerfile", "--build-arg", "--build-secret", "--build-target", "--buildpacks-*", "--now[=true|false]", "--yes"
- Decision-reducing default, verbatim: "An app with no volume or database runs on two Machines (--ha) that stop when idle (--auto-stop)."
- "If the app keeps data in memory or a local SQLite file, pass --ha=false --auto-stop=off for one Machine that stays on,"
- "or add a volume with --volume to keep the data across restarts."

IMPORTANT CORRECTION: `fly launch --nowait` DOES NOT EXIST in current Fly docs. I read the complete fly launch flag list at https://docs.fly.io/flyctl/cmd/fly_launch and there is no --nowait entry; the closest are --now (deploy immediately) and --no-deploy (skip deployment entirely). Do not design a UI around --nowait.

fly deploy, verbatim, https://docs.fly.io/apps/deploy/ (i):
- "builds your app and spins it up on one or more Fly Machines", applying local fly.toml settings.
- "builds, or gets, the Docker image for the app, and refreshes Machines with the latest changes."
- "Subsequent deployments update the app's Machines as a group"
- "Machines created through fly machine run are not automatically managed by Fly Launch." (this is the key app-wide vs machine-wide seam)
- Strategies: rolling (default) - "wait for each Machine to be successfully deployed before starting the update of the next one"; immediate - "bring all Machines down for update at once"; bluegreen - "boot a new Machine alongside each running Machine in the same region", then "migrate traffic to the new Machines only once all the new Machines pass health checks"; canary - "boot a single new Machine, verify its health, and then proceed with a rolling restart strategy".
- Smoke checks: "Smoke checks monitor Machines during deployment, for about 10 seconds after a Machine enters the started state"; if a Machine keeps restarting unsuccessfully, "the smoke check fails and the deployment is stopped."
- Release command runs "in a temporary VM - using the successfully built release - before that release is deployed." and "these temporary VMs do not have access to any volumes you may have mounted in your apps."

### 2b. Machines API and fly machine run / fly machine update = per-machine config

https://docs.fly.io/machines/api/machines-resource.md (i):
- "The only required parameter in the body is `image` in the `config` object."
- "`image`: string - Required. The container registry path to the image that defines this Machine"
- "`env`: {string:string} ({}) - An object filled with key/value pairs to be set as environment variables."
- "`guest`: Configure the resources allocated for this Machine." with cpu kind ("shared", "performance"), cpu count, and "Memory in megabytes as multiples of 256"
- "`auto_destroy`: bool (false) - If true, the Machine destroys itself once it's complete."
- cmd/entrypoint live under config.init.
- Lifecycle: "Stopping a started Machine will shut down the Machine, but not destroy it."

fly machine run, verbatim from https://docs.fly.io/flyctl/cmd/fly_machine_run (i):
- "fly machine run <image> [command] [flags]"; "ubuntu if you give no image" when no image is given.
- "--vm-memory string" (alias "--memory") - "Memory (in megabytes) to attribute to the VM"; no default is stated in the docs.
- "--vm-cpu-kind string" - "The kind of CPU to use ('shared' or 'performance')"; no default is stated in the docs.
- "--vm-cpus int", "--vm-size string" - "The VM size to set machines to. See "fly platform vm-sizes" for valid values"
- "--env stringArray" - "Set of environment variables in the form of NAME=VALUE pairs."
- "--volume strings" - "Volume to mount, in the form of <volume_id_or_name>:/path/inside/machine"
- "--rm[=true|false]" - "Automatically remove the Machine when it exits. Sets the restart policy to 'no' unless --restart is given."
- "--detach[=true|false]" - "Return immediately instead of monitoring deployment progress"
- "--restart string" - "Options include 'no', 'always', and 'on-failure'"; default is "'on-failure' (up to 10 retries, or 3 when --restart on-failure or --schedule is set)" and "'no' when --rm or --shell is passed".

fly machine update, verbatim from https://docs.fly.io/flyctl/cmd/fly_machine_update (i):
- "Settings you don't pass are kept, including the image" (unless you give --image, --dockerfile, or a --machine-config that sets one).
- "fly shows a diff of the config changes and asks you to confirm; if nothing would change, it exits with an error."
- "--yes applies the update without the diff, the prompt or that check, and is required without a terminal."
- "After the update, fly waits for the machine to settle and, if it started, for its health checks to pass" (skip with --skip-health-checks); "--skip-start applies the update without starting the machine."
- "--autostart[=true|false]" - "Automatically start a stopped Machine when a network request is received (default true)"
- "--autostop string[="stop"]" - "Automatically stop a Machine when there are no network requests for it." Options 'off', 'stop', 'suspend' (default "off")

### 2c. fly secrets set = runtime secrets, write-only

Verbatim, https://docs.fly.io/reference/secrets/ (i):
- "fly secrets set" updates each Machine, causing it to restart.
- "The list shows only the secret name; the value is not shown as it is a secret."
- "For security reasons, we do not allow read access to the plain-text values of secrets."
- "You can update a machine by triggering a new release with fly deploy."
- "The fly secrets deploy command will redeploy the current release with the staged secrets."

THE PRECEDENCE RULE, verbatim, https://docs.fly.io/reference/configuration/ (i):
- "Secrets take precedence over env variables with the same name."

Also verbatim from https://fly.io/agents.md (i), Fly's own agent instruction file:
- "Configuration the app needs at runtime goes in secrets, never in `fly.toml`"

And the fly.toml keys that carry app-wide behavior (i): [build] (builder / image / dockerfile), [deploy] (release_command, strategy = "bluegreen" | "rolling", max_unavailable), [mounts] (source, destination, processes, initial_size), [http_service] (internal_port, force_https, auto_stop_machines = "off"|"stop"|"suspend", auto_start_machines, min_machines_running), [http_service.concurrency] (type, soft_limit, hard_limit), kill_signal.

### 2d. "Fly Launch" the hosted flow vs the CLI

Verbatim, https://docs.fly.io/launch/create.md (i):
- The hosted flow is reached when the CLI framework scanner hands off to the web page: "The flyctl Django scanner has taken ownership of the launch."
- "You can tweak the basic settings on the Fly Launch web page and then run `fly deploy` to deploy the new app."
- "fly launch --no-deploy" is the CLI's way to skip deploying.
- Region example shown in the hosted flow: "Region:       Amsterdam, Netherlands (this is the fastest region for you)"

So the hosted Fly Launch is: scan project -> web page to tweak basic settings -> `fly deploy`. It is NOT a full browser-native deploy, and it is NOT the same thing as `fly launch --nowait --ha=false` (that flag combination does not exist as documented).

---

## 3. Operational status and failed installs

### 3a. Machine state machine (exact names)

Source: https://docs.fly.io/machines/machine-states.md (i). Persistent states:
- created - "Machine has been created but not yet started"
- started - "Running and network-accessible"
- stopped - "Exited, either on its own or explicitly stopped"
- suspended - "Suspended to disk; will attempt to resume on next start"
- archived - "Inactive; the next start may rebuild it on another host with a new private IP"
- failed - "Machine encountered an error and could not start successfully"

Transient states:
- creating - "Machine is being initialized"
- starting - "Transitioning from stopped or suspended to started"
- stopping - "Transitioning from started to stopped"
- restarting - "Machine is restarting"
- suspending - "Transitioning from started to suspended"
- destroying - "User asked for the Machine to be completely removed"
- launch_failed - "Machine failed to launch; will transition to destroyed"
- updating - "Machine is being updated to a new version"
- replacing - "User-initiated configuration change (image, VM size, etc.) in progress"

Terminal / version-scoped:
- destroyed - "No longer exists"
- replaced - "Machine version was replaced by a newer one"
- migrated - "Machine has been moved to a new host; previous version is no longer active"

Version semantics, verbatim (i):
- "Overall Machine state - represents the active version of the Machine."
- "Machine version state - represents the state of a specific version of a Machine."
- "If you query a Machine without specifying a version, the API returns the current active version's state."
- "Machines in `failed` may be recoverable."

Note the earlier docs page https://docs.fly.io/machines/overview.md only shows created / started / stopped in prose and does not identify a formal "destroyed" state on that page; the formal state list is the machine-states page above.

### 3b. How failed machine starts actually surface

Observed real error strings in the Fly community (i):
- "failed to launch VM: no capacity available in gru" (community.fly.io/t/app-machine-can-t-start-in-gru-no-capacity-available-in-gru/28882)
- "failed to create volume: no capacity available in gru" (same thread)
- "aborted: machine can't start at the moment" (same thread, from `fly machine start`)
- Dashboard-level: "Proxy not finding machines to route requests" (same thread)
- "machine can't start at the moment" (proxy error in the same thread)
- A machine that "starts, exits after ~3 seconds with exit_code=0, no logs" (same thread)
- Placement guidance, verbatim, https://docs.fly.io/machines/guides-examples/machine-placement/ (i): "If either of those regions is out of capacity, the entire scale operation fails." "Nothing gets placed. It's all or nothing." and "Right now, flexible placement doesn't apply to `scale`, `deploy`, or `launch`."

NO COMPLAINT FOUND for the exact string "could not find an available region". The phrasing Fly actually uses in these incidents is "no capacity available in <region>" and "machine can't start at the moment". Design your error copy around the latter two shapes.

### 3c. fly machine list output columns

Verbatim sample from https://docs.fly.io/apps/info.md (i):
- `fly machine list` header: "ID              NAME                    STATE   REGION  IMAGE  ...  PROCESS GROUP"
- `fly status` header: "ID              STATE   REGION  HEALTH CHECKS           IMAGE"
- `fly machine list` also shows "each machine's state, region, image, size, health checks, volume and process group."; "--quiet prints only machine IDs, and --json prints the full machine records."
- `fly status` shows "process group, ID, version, region, state, role, health checks and last update time".
- `fly machine status` (https://docs.fly.io/flyctl/cmd/fly_machine_status.md): "Show a Fly Machine's state, image, region, size, health checks and recent events, in any state." and "With `--json`, print the whole machine, including its state, config, checks and events, as JSON."

### 3d. Retry and rollback

Rollback: there is NO `fly rollback` command. Verbatim, https://docs.fly.io/blueprints/rollback-guide.md (i):
- "just tell Fly to redeploy a previous image."
- `fly releases --app myapp --image` then `fly deploy --image registry.fly.io/myapp:deployment-01HYYYYY` - "no rebuild, no code checkout, just telling Fly to boot the older VM image"
- "Fly isn't going to time-travel your data." (i.e. rollbacks do not revert data or config/secrets/fly.toml)
- Rollbacks redeploy globally by default and are rolling - "new machines come up before old ones shut down."
- "autoscaled machines from the bad release linger until scaled down."

Retry surfaces that exist (i):
- `fly deployments retry`, `fly deployments diagnose`, `fly deployments cancel`, `fly deployments logs`, `fly deployments show` (https://docs.fly.io/flyctl/cmd/fly_deployments_diagnose.md)
- `fly deployments diagnose` produces "a Markdown brief on a GitHub deployment" for "whoever has to fix the repository, a person or a coding agent", covering "the failed step, its errors and the end of its log, the files Fly.io generated, the repository settings, the last deployment that worked and what to do next." This is a very good pattern to copy: a single copyable artifact that a human OR an agent can act on.
- Per-machine retry: the default `--restart on-failure` gives "up to 10 retries" (or 3 when `--restart on-failure` or `--schedule` is set).
- Deploy-time gate: "Smoke checks monitor Machines during deployment, for about 10 seconds after a Machine enters the started state"; if the Machine keeps restarting, "the smoke check fails and the deployment is stopped."

### 3e. The UX of a Machine that will not start (as assembled from the above)

1. The machine lands in `failed` ("Machine encountered an error and could not start successfully") or `launch_failed` ("Machine failed to launch; will transition to destroyed").
2. `fly machine status <id>` is the diagnostic: it shows "state, image, region, size, health checks and recent events, in any state", and `--json` gives "the whole machine, including its state, config, checks and events".
3. `fly status` shows the machine's state, health checks and last update time, and flags which Machines "can update".
4. The deployment side stops at the smoke check with "an excerpt of the logs to help you diagnose" (https://docs.fly.io/apps/deploy/).
5. The user then either retries (machine restart policy up to 10 retries; `fly deployments retry`) or rolls back by redeploying the previous image.
6. `failed` machines are recoverable in principle ("Machines in `failed` may be recoverable"), but there is no explicit "repair this machine" affordance in the docs - the user is expected to update the config (image/env/resources) and start again.

Known gaps in that UX, from the community (i):
- The dashboard deploy button could fail with literally no cause: "Uh oh, deployment failed." with no logs, because the dashboard's internal `flyctl config show --local --config <path>` call failed. Fly staff (michaelp) reproduced it and shipped a fix: "We've released a change that brings the deployer errors up in the Launch UI." (community.fly.io/t/deploy-failing-with-no-logs/28064). Lesson: always surface the underlying command error, not a generic banner.
- During a region capacity outage, the dashboard shows "Proxy not finding machines to route requests" and restart is disabled, while `fly deploy` says "no capacity available in <region>" - two totally different messages for one cause.

---

## 4. How Fly reduces user decisions

- `fly launch` presets. One command picks: framework detection, Dockerfile generation, .dockerignore, fly.toml, app name, org, region, machine size, HA topology, auto-stop policy, and whether to deploy. From https://docs.fly.io/flyctl/cmd/fly_launch (i): "--ha[=true|false]" default true, "An app with no volume or database runs on two Machines (--ha) that stop when idle (--auto-stop)."; the memory/state warning "If the app keeps data in memory or a local SQLite file, pass --ha=false --auto-stop=off for one Machine that stays on"; and the volume alternative "or add a volume with --volume to keep the data across restarts." So Fly encodes a THREE-WAY decision (2 stateless machines that scale to zero / 1 always-on machine / 1 machine plus a volume) as one sentence of guidance.
- Default region picker. The hosted launch flow picks for you: "Region:       Amsterdam, Netherlands (this is the fastest region for you)" (i). The CLI has an analogous interactive picker; `fly platform regions` lists "the regions where Fly.io has datacenters, along with their region codes".
- Fast-launching Machines. Verbatim, https://docs.fly.io/machines/overview.md (i): "The big Fly Machine trick is: starting up super fast"; "Usually this takes well under a second." Cold start is "~2+ seconds for common apps" and resume from suspend is "a few hundred ms" (https://docs.fly.io/reference/suspend-resume.md). This is what makes "just start a fresh machine" a cheap default instead of a scary one.
- `fly machine update` default config. "Settings you don't pass are kept, including the image"; it shows a diff and asks to confirm; "if nothing would change, it exits with an error"; --yes skips the diff. So the tool refuses a no-op instead of restarting something for nothing.
- Templates. Fly's docs call the reusable guides "Blueprints" (https://docs.fly.io/blueprints/). These are documentation templates, NOT machine templates. I did not find a "machine template" object in the Machines API docs (i, searched the Machines API index, machines-resource, machine-states, and the doc indexes). See section 5 for the honest answer.
- Scale-to-zero defaults in fly.toml: `auto_start_machines` "The default if not set is `true`"; `min_machines_running` "The default if not set is `0`"; `auto_stop_machines` options are "off", "stop", or "suspend".
- CLI-friendly defaults for agents: https://fly.io/agents.md tells agents to use "fly launch --yes" to accept defaults, and "fly launch --now" to deploy immediately.

---

## 5. EPHEMERAL vs PERSISTENT (highest value section)

### 5a. The marketing line

Verbatim, https://docs.fly.io/machines/overview.md (i):
- "Provide ephemeral storage, a blank slate on every startup"
- "Attach a volume for persistent storage"

Verbatim, https://docs.fly.io/apps/overview.md (i):
- "A Fly App is an abstraction for a group of Fly Machines running your code on Fly.io."
- An App contains "app configuration", "provisioned resources", "Anycast IP addresses", "certificates", "custom domains", "secrets", and "Fly Volumes (optional)."

### 5b. What the ephemeral layer actually is

A Machine's rootfs is a read-only container image layer plus a writable layer. The writable layer is reset on stop. Verbatim, https://community.fly.io/t/a-new-way-to-rootfs/19196 (i) (Fly staff JP_Phillips describing the overlayfs rollout): the read-only image snapshot stays and the writable layer is reset on stop. When asked whether tools installed over SSH survive a restart, the answer was "yes, only the writable layer is reset, preserving prior behavior" - i.e. SSH-installed tools and files DO NOT survive.

### 5c. What survives a stop vs a destroy

STOP (machine -> `stopped`):
- Rootfs writable layer: LOST (reset on next start). Anything you installed or wrote is gone.
- Image layer, secrets, fly.toml, app config, IPs, certificates: SURVIVE.
- Attached volume: SURVIVE. Volumes are independent resources.
- Billing: compute stops, but "For stopped Machines we charge only for the root file system (rootfs) needed for each Machine." and "Each 1GB of rootfs for a Machine stopped for 30 days is $0.15" (https://docs.fly.io/about/pricing) (i). So a stopped machine is NOT free - it still costs rootfs storage.

DESTROY (machine -> `destroyed`):
- Machine and its rootfs: GONE.
- Attached volume: SURVIVES. Verbatim, https://docs.fly.io/volumes/volume-manage/ (i): "First, stop and destroy the Machine, then the unattached volume can be destroyed." Destroying the machine does not delete the volume; it becomes unattached and keeps billing ("You'll be charged for volumes that you create, whether they are attached to a Machine or not", "including when an attached Machine is stopped").
- Destroying the VOLUME is terminal: "When you destroy a volume, you permanently delete all its data. There is no undo."

Volume attach semantics, verbatim (i):
- "Fly Volumes are local persistent storage for Fly Machines." and "A Fly Volume is a slice of an NVMe drive on the same physical server as the Machine on which it's mounted."
- One volume per machine at a time (docs consistently model a single "ATTACHED VM"; the community confirms: "you can't have two volumes attached to the same machine at the same time" - see 5e).
- You cannot mount at root: "you can't mount a volume with a `destination-mount-path` of `/`, since `/` is used for the root file system."
- Attach flow: `fly machine clone <machine id> --region <code> --attach-volume <volume id>:<destination mount path>`.
- There is NO standalone detach command; you must stop and destroy the machine first.
- Volume pricing: "$0.15/GB per month of provisioned capacity", "Volume billing is pro-rated to the hour."

### 5d. Is there any snapshot / image / template concept?

IMAGE: yes, but it is a container image, not a machine state. `config.image` is "The container registry path to the image that defines this Machine" and "The only required parameter in the body is `image` in the `config` object." (i). Fly also has a private registry (registry.fly.io). Docs note "You can easily create and start a new Machine from the same image" but "it'll be slower than stopping and starting an existing Machine" (https://docs.fly.io/machines/overview.md).

VOLUME SNAPSHOT: yes, but it captures volume data only. Verbatim, https://docs.fly.io/volumes/snapshots/ (i):
- "A snapshot is a point-in-time copy of a volume's data." Taken daily by default, retained for five days.
- `fly volumes snapshots create <volume id>`, `fly volumes snapshots list <volume id>`; a snapshot moves from `waiting` to `running` to `created`.
- Restore creates a NEW volume: `fly volumes create <volume name> --snapshot-id <snapshot id> -s <volume size in GB>`, or `fly scale count --with-new-volumes --from-snapshot <snapshot id> 1`.
- Billing: "$0.08/GB per month", "First 10GB free each month", "Usage is calculated based on the total stored size of the snapshots, not the provisioned volume size."
- Daily snapshots can be disabled with --scheduled-snapshots=false.

SUSPEND / RESUME (the closest thing to a machine snapshot): yes, but it is internal and non-transferable. Verbatim, https://docs.fly.io/reference/suspend-resume.md (i):
- "When you start a suspended machine, Fly restores from this snapshot instead of cold booting."
- A Firecracker snapshot capturing "CPU registers, memory contents, open file handles."
- "Resume from suspend: a few hundred ms" vs "Cold start: ~2+ seconds for common apps".
- THE CRITICAL CONSTRAINT: "Snapshots are tied to the exact code and state of the machine they were taken from." and "If you deploy new code, the old snapshot can't be resumed safely and will be discarded."
- Requirements: no swap, no schedule, 2 GB memory or less.
- Enabled by `auto_stop_machines = "suspend"` in fly.toml.

CLONE: `fly machine clone` is a CONFIG clone, not a state clone. Verbatim, https://docs.fly.io/flyctl/cmd/fly_machine_clone.md (i): "Create a new Fly Machine in the same app with the same config and image as an existing one." and "a new empty volume is created for the clone" unless --from-snapshot is used. The clone does NOT share the original's volume; --attach-volume attaches a specific existing volume.

VERDICT, stated plainly:
- FLY HAS NO USER-FACING SAVED MACHINE SNAPSHOT that you can restore into a different machine, and no "machine template" object in the Machines API. I searched the Machines API index, the Machines resource page, the machine-states page, the flyctl command reference index and the doc indexes; no template/snapshot-object concept for Machines exists there. (I did not exhaustively grep the full 100KB+ OpenAPI JSON for the literal token "template", so treat this as "not found in the human-readable API docs", not as proof of absence in the spec.)
- The three things that do exist are: (1) a container image, (2) a volume snapshot, which captures volume DATA only and restores into a NEW volume, and (3) suspend/resume, which is an internal Firecracker snapshot bound to one exact machine and thrown away on the next deploy.
- The closest true analogue to "restore a saved machine" in Fly's current product line is NOT in Machines at all: it is Sprites 2, which has checkpoints and forking. Verbatim from https://fly.io/agents.md (i): "fly sprites checkpoint create" and "fly sprites restore --yes <version>"; and https://mcp.fly.io/guide.md lists Sprites tools including `fork_sprite` and checkpoints. If your tool needs a real snapshot concept, Fly's own answer has moved to a different product.
- User-facing consequence of the Machine model: you cannot "save this machine and restore it later". You can only save the IMAGE (the code), save the VOLUME DATA (a snapshot), and rely on suspend for in-place fast resume that dies on the next deploy.

---

## 6. THE LOCAL ACCESS STORY

### 6a. fly ssh console

Verbatim, https://docs.fly.io/flyctl/cmd/fly_ssh_console (i):
- "Open an interactive shell on one of the app's started Machines, or run a single command with `--command`."
- "A shell gets a pseudo-terminal, also when the command is just sh or bash" (otherwise you need --pty).
- "You connect as root unless you set `--user`."
- "With `--command`, fly exits with the command's exit status."
- "By default the first started Machine is used (filtered by `--region` or `--process-group` if set)." "Pick one with `--machine`, or choose from a list with `--select`."
- "On a Machine with several containers, the first is used unless you pass `--container` or `--select`."
- "A started Machine is still selected first, so the app needs one, and the container comes from that Machine." (i.e. it cannot reach a stopped machine)

Transport, verbatim, https://docs.fly.io/flyctl/cmd/fly_ssh (i): `fly ssh` reaches Machines "over SSH through a WireGuard tunnel" and may start the "Fly agent if needed". Documented subcommands: `fly ssh console` and `fly ssh issue` ("Issue a new SSH credential" for use with a personal SSH client).

CORRECTION: `fly ssh connect` is NOT in the current docs. The documented subcommands are `console` and `issue`. Do not model a "connect" verb on that assumption.

So: the console path does NOT require a separately installed SSH client (flyctl implements the SSH client itself); the WireGuard side needs the Fly agent / standalone binary. Using your own ssh binary requires `fly ssh issue` first.

### 6b. fly proxy (port forwarding)

Verbatim, https://docs.fly.io/flyctl/cmd/fly_proxy (i):
- "Forward a local port to a port in your Fly.io private network through a WireGuard tunnel"
- "keep forwarding until you stop the command."
- Syntax `fly proxy <local:remote> [remote_host] [flags]`, e.g. `fly proxy 5432`, `fly proxy 15432:5432`.
- Flags include -b/--bind-addr (default "127.0.0.1"), -s/--select, -q/--quiet ("Don't print progress indicators for WireGuard"), --watch-stdin ("Watches stdin and terminates once it gets closed").
- "Starts the Fly agent if it isn't running."

### 6c. fly wireguard

Verbatim, https://docs.fly.io/flyctl/cmd/fly_wireguard (i): "Manage the WireGuard peers that connect computers to an organization's private network." Subcommands: create, list, remove, reset, token-mode, websockets. So the local side is a WireGuard peer you manage with a standard WireGuard client plus Fly's own agent binary.

### 6d. fly console

Verbatim, https://docs.fly.io/flyctl/cmd/fly_console (i):
- "Open an interactive console session over SSH, running the command set by `console_command` in fly.toml" or the command passed with --command.
- "By default this creates a temporary Machine from the app's latest release image (or from `--image`)" and "The Machine is stopped and destroyed when the session ends."
- "The app must have been deployed at least once unless you pass `--image`."

NOTE: `fly console` is still SSH. It is NOT a browser terminal.

### 6e. THE BROWSER TERMINAL: it existed and it was removed

- Fly shipped a browser terminal at fly.io/terminal. Verbatim, https://community.fly.io/t/introducing-fly-io-terminal/10464 (i), announcement by Fly staff lubien, Jan 31 2023: a browser-based terminal with flyctl built on "machines magic", deploying a private terminal per user, which after "10 minutes of inactivity, it will automatically shut down" and "reset to a blank state", preinstalled with Elixir, PHP and Rails, with apt-get allowed.
- It was rough: "Finishing Checking if machine is reachable" spinner stuck (Alex21, Feb 25 2023; jayMcoder, Mar 3 2023); "Shut down for a few days due to abuse issues" (lubien, Feb 27 2023); dropping a file froze the shell (Jackenmen, Jun 20 2023); the shell opened in /app/bin instead of home; no command history, no text size setting (OldhamMade, used it from an iPad).
- It then disappeared. Verbatim, https://community.fly.io/t/cant-find-web-cli/17092 (i), Dec 2 2023: the user says "I used to access a browser-based terminal on Fly.io but now can't find it... has something changed? has the terminal been removed? is it permanent?" The ONLY reply is another user asking "I am also wondering where is it now?" There is NO Fly staff reply in that thread.
- I found no later announcement reintroducing a browser terminal. Treat "Fly has no browser-based terminal" as the current state of play.

### 6f. Fly's agent/MCP story (the modern local-access path)

`fly setup agent`, verbatim, https://docs.fly.io/flyctl/cmd/fly_setup_agent (i): "Detect the coding agents on this machine, install the Fly agent skills into each of them, and add the hosted Fly MCP server".
- Agents detected: "Claude Code, Codex, Cursor, OpenCode, GitHub Copilot, Factory Droid, Pi, Antigravity, Amp, Delta and Gemini CLI."
- MCP server: https://mcp.fly.io, config entry named "fly" that "stores only the URL" (no tokens in config files).
- Config files written: ~/.claude.json, ~/.cursor/mcp.json, ~/.codex/config.toml, ~/.config/opencode/opencode.json, ~/.copilot/mcp-config.json, ~/.factory/mcp.json, ~/.gemini/config/mcp_config.json, ~/.gemini/settings.json, ~/.config/amp/settings.json. Pi and the universal target get skills only.
- Skills land in ~/.agents/skills plus each agent's own skills directory.
- Flags: --force, --with-mcp, --skip-mcp, --skip-skills, --with-instructions, --agent, --json, --skip-login, --yes.

MCP capabilities, verbatim from https://mcp.fly.io/guide.md (i): "One MCP for all of Fly", letting AI clients "build, run, and manage your apps and Sprites". Tools cover apps and deployments (create/list/get/delete apps, read logs and releases, `deploy_app`, `launch_app`, `confirm_deployment`), Machines (~30 tools for lifecycle, config, memory, exec, leases, signals, health checks, metadata), Volumes (create, extend, snapshot, attach/detach), Secrets (list/set/update/delete; values are never returned), Postgres (cluster CRUD, backups, restore, databases, extensions, users, password rotation, slow query inspection, read-only SQL), Sprites (file_*, exec, services, checkpoints, network policies; `list_sprites`, `create_sprite`, `fork_sprite`, `destroy_sprite`), IP addresses, TLS certificates (read-only), credit balance, feedback.
- Auth: browser-based OAuth, "you do not need to paste an API token"; the consent screen scopes which organizations, apps and Sprites you can reach.
- The server also serves a skill named "fly" - "instructions that help your AI client pick the right Fly.io tools, check its work, and ask before risky changes."

### 6g. Real SSH complaints

1. fly ssh times out on port 22 while the tunnel and fly doctor are healthy - https://community.fly.io/t/fly-ssh-times-out-on-port-22-while-the-tunnel-and-fly-doctor-are-healthy/28661 (i). A healthy Machine in ams serving HTTP fine, `fly doctor` all green, `fly machine exec` over the Machines API works, but `fly ssh console` TCP-times-out to port 22 and no SSH version banner is ever sent. Workarounds tried: FLY_AGENT_WG_REGION, wireguard reset, agent restart, `flyctl ssh issue`, `flyctl proxy`. Fly support concluded "it does indeed appear to be the host" and offered a clone-the-machine-with-attached-volume dance as the workaround. Lesson: the local access path can break while every other control path still works, and the diagnostic advice is "recreate the machine".
2. SSH console closing shortly after connecting - https://community.fly.io/t/ssh-console-closing-shortly-after-connecting/24393 (i). "the connection completes but after a seemingly random duration the connection closes without explanation." Root cause found by the user: the app's start command was failing in a loop so the machine kept restarting; SSH only worked during the startup window. Fly staff guidance offered in-thread: `auto_stop_machines` means "only HTTP connections made through the Fly proxy count for purposes of waking up and keeping up the machine; the SSH connection doesn't count."
3. `fly ssh console -s` not showing VMs - https://community.fly.io/t/fly-ssh-console-s-not-showing-vms/7406 (ii, URL from search).
4. `fly ssh console -C "cmd"` fails - https://community.fly.io/t/fly-ssh-console-c-cmd-fails/11555 (ii, URL from search).
5. `fly ssh` fails with "tunnel unavailable" / "timed out" - https://community.fly.io/t/fly-ssh-fails-with-error-tunnel-unavailable-timed-out/28154 (ii, URL from search).
6. `fly ssh` hangs partway through output - https://community.fly.io/t/fly-ssh-hangs-partway-through-output/13516 (ii, URL from search).
7. UDP and SSH issues - https://community.fly.io/t/udp-and-ssh-issues/13227 (ii, URL from search).

---

## 7. COMMUNITY COMPLAINTS

### (a) Pricing surprises

a1. "Free tier is dead?" - https://community.fly.io/t/free-tier-is-dead/20651 (i). July 1 2024, "Simplified billing for new organizations" drained the previously-untouched trial credits, so users on near-idle shared-cpu-1x/256MB machines suddenly got invoices. bluekite: "got a $0.03 bill out of nowhere". hhj1989: "will leave if charges continue". ezbaze: inconsistent figures across dashboard pages and invoices ("$1.24 vs $3.76 vs $4.77"). Fly staff jfent confirmed the cause was "a bug around the Free Machines Allowance not applying correctly"; staff jphenow confirmed there was never a true free tier, only "a one-time $5 credit". Vote counts not visible.

a2. "Region-specific Machines pricing" (July 2024 billing change) - https://community.fly.io/t/region-specific-machines-pricing/20690 (i). Fly staff jfent: from July 1 2024 the flat global Machines price was replaced by per-region pricing; July invoices show only per-region line items and each month Aug-Nov moves 25% toward the final regional price. charsleysa showed a ~25% Sydney increase making Fly "pricier than AWS and GCP on-demand (33%/5% higher)" and far worse on 1- and 3-year commitments; also reported a pricing-page bug showing the same per-second price in iad and ams but different hourly/monthly rates (staff called it "a rounding issue"). zackify: built an app in Sao Paulo and worried about future hikes there. Vote counts not visible.

a3. "Unexpected and unexplained increase in costs" - https://community.fly.io/t/unexpected-and-unexplained-increase-in-costs/22890 (i). Dec 2 2024. jamasterflex's bill went from $14 to $24, "a 70% increase" with "Nothing has changed in my setup"; no prior notice; called it "THEFT". khuezy linked the region-pricing announcement and said Fly's billing system is "hot garbage". jamasterflex: "never received any direct communications... unforgivable." khuezy: "fly did a big oof by not communicating directly to customers via email." No Fly staff reply in thread. Vote counts not visible.

a4. "Outrageous pricing (bug?)" - https://community.fly.io/t/outrageous-pricing-bug/18619 (i). March 7 2024. juanca: two near-idle Rails PoCs; one was $0, the other "an astronomical $13.61" weekly bill on ~66 B/s in, ~75 B/s out, 242 MB of 1 GB memory. Root cause: "the default vm size is _not_ the free size" and "the default Postgres size _is_ the free size" (i.e. a default 40GB volume). Fix: "fly scale vm shared-cpu-1x". Staff andie: defaults are intended for production use and users can pick sizes in the launch UI. juanca called the defaults "predatory prices for new users". Vote counts not visible.

a5. "I got charged today for the Hobby plan and I'm confused as to why cause Fly.io didn't send any emails" - https://community.fly.io/t/i-got-charged-today-for-the-hobby-plan-and-im-confused-as-to-why-cause-fly-io-didnt-send-any-emails/17969 (i). Feb 1 2024. jgb-solutions billed $5.36 for a new org, no email notice; complained "Fly.io's communication channels should involve more than this forum and/or the docs"; also could not delete the org. tjex: the docs' "$5 sign-up credit... at no cost" wording implies a credit, not a debit. tj1: the pricing page is "super-duper confusing". Staff jfent/andie explained the change (effective Jan 25 2024) and admitted "there is no more free tier and the minimum cost is $5/month". Vote counts not visible.

a6. "We're making pricing simpler!" - https://community.fly.io/t/were-making-pricing-simpler/22168 (i). Oct 7 2024, by Julie. Launch/Scale plan groupings dropped for new customers; support unbundled at "$29/month for Standard, $199/month for Premium, or Enterprise starting at $2500" plus a "$99/month" Compliance package. Elder's complaint: unbundling support is "basically a price increase, not simplification". Staff kurt: "We're not raising your prices." Staff thomas: future price increases will be "openly and proudly" done. The post showed 1 vote (the only visible vote count in this research). Vote counts on replies not visible.

a7. Bandwidth / egress surprises. Multiple threads, URLs confirmed by search, bodies not opened (ii for all):
- "Unexpected usage of outbound bandwidth" - https://community.fly.io/t/unexpected-usage-of-outbound-bandwidth/17464 (a $224 bandwidth bill against a $5 prior month, no warning email, usage dashboard showing 0 or "no data available").
- "Surprisingly high outbound bandwidth charges since 8 Jan" - https://community.fly.io/t/suprisingly-high-outbound-bandwidth-charges-since-8-jan/17799 (210GB/month egress from a websocket dev server, 860GB projected; root cause: "enlarged metrics response due to bot scraping").
- "Unexpected High Outbound bandwidth NA/EU" - https://community.fly.io/t/unexpected-high-outbound-bandwidth-na-eu/25822 ($21.74 bill, 1TB egress from a local-only app; bot activity from LAX/DEN/DFW; advice to add rate limiting).
- "The price of bandwidth is still confusing" - https://community.fly.io/t/the-price-of-bandwidth-is-still-confusing/23399 and "Bandwidth pricing is confusing!" - https://community.fly.io/t/bandwidth-pricing-is-confusing/12021 and "Clarify data transfer pricing" - https://community.fly.io/t/clarify-data-transfer-pricing/20359. Staff kurt's model: "We bill 'per hop' now. Traffic in the same region is free. Hops to other regions are very cheap."
- "High internal bandwidth usage" - https://community.fly.io/t/high-internal-bandwidth-usage/3577 (834GB used, mostly app-to-Postgres internal traffic; Fly changed Postgres bandwidth accounting and refunded December invoices).
Official rate card (i): https://docs.fly.io/about/pricing - "Inbound data is free", "$0.02/GB in North America and Europe", "$0.04/GB in Asia Pacific, Oceania, and South America", "$0.12/GB in Africa and India".

a8. "charged for stopped machines" - NOT a discrete complaint thread. The documented behaviour is that a stopped machine still incurs rootfs cost ("For stopped Machines we charge only for the root file system (rootfs) needed for each Machine", "Each 1GB of rootfs for a Machine stopped for 30 days is $0.15") (i). The adjacent user complaint is a5/a1 (bills arriving for near-idle or stopped workloads). Mark as: NO COMPLAINT FOUND for a dedicated "charged for stopped machines" thread; the behaviour itself is documented.

a9. The customer-driven rate limit change: NO COMPLAINT FOUND. I searched for a 2024 rate-limit change announcement and customer complaints and found only two API rate-limit threads ("Understanding Fly.io API Rate/Hard Limits" https://community.fly.io/t/understanding-fly-io-api-rate-hard-limits/20636 and "Is it possible to bump Machines API rate limits?" https://community.fly.io/t/is-it-possible-to-bump-machines-api-rate-limits/21130), both (ii) search snippet only. There is no evidence of a "customer-driven rate limit change" event to design around.

a10. Lock-in / exit cost, third-party but specific and dated - https://dev.to/snapdeploy/leaving-flyio-after-the-free-tier-secrets-you-cannot-export-volumes-you-cannot-bring-3o13 (i; DEV Community, author SnapDeploy, published Dec 5 2026, updated Sep 30 2026). Title: "Leaving Fly.io after the free tier: secrets you cannot export, volumes you cannot bring". "Fly secrets are write-only." - the CLI reveals names and digests, not values. "Volumes $0.15 per GB-month of provisioned size", billed "whether or not the machine is running". New orgs get "2 hours of compute or 7 days". Smallest shared-CPU machine ~"$2.02 a month" always on; a dedicated IPv4 is $2/month; egress from "$0.02 per GB". Recommends migrating databases to managed DBs, moving uploads to object storage, and scaling to zero for a week before destroying.

### (b) Failed deploys with no clear error

b1. "Deploy failing with no logs" - https://community.fly.io/t/deploy-failing-with-no-logs/28064 (i). June 2026. The dashboard deploy button shows only "Uh oh, deployment failed." and never reaches the Build Image step, with no logs; the CLI deploy works. Staff replicated it ("dashboard deploys with a custom toml path fail silently") and shipped "We've released a change that brings the deployer errors up in the Launch UI." Strong signal: Fly has been shipping error-surfacing fixes into the Launch UI, i.e. "show the underlying command error" is a live, valued direction.

b2. "App machine can't start in gru: 'no capacity available in gru'" - https://community.fly.io/t/app-machine-can-t-start-in-gru-no-capacity-available-in-gru/28882 (i). Oct 20 2026. Production app down; site returns 502; dashboard says "Proxy not finding machines to route requests"; restart disabled; a machine plus a new volume were created without the user asking; the machine "starts, exits after ~3 seconds with exit_code=0, no logs"; `fly machine start` fails with "aborted: machine can't start at the moment"; `fly deploy` fails with "failed to launch VM: no capacity available in gru". Two other volumes sat in pending_destroy. No Fly staff reply in thread. Community reply noted "the dashboard can be inaccurate sometimes".

b3. "Capacity issues in Sydney region" - https://community.fly.io/t/capacity-issues-in-sydney-region/29288 (ii, URL from search).
b4. "Machine start error: Insufficient memory available to fulfill request in AMS region" - https://community.fly.io/t/machine-start-error-insufficient-memory-available-to-fulfill-request-in-ams-region/29000 (ii, URL from search).
b5. "no capacity available in sjc" - https://community.fly.io/t/no-capacity-available-in-sjc/25183 (ii, URL from search).
b6. "Apr 22, 2025 - failed to deploy. No capacity available in region bom (India)" - https://community.fly.io/t/apr-22-2025-failed-to-deploy-no-capacity-available-in-region-bom-india/24662 (ii, URL from search).
b7. "Deployment Error: no capacity available" - https://community.fly.io/t/deployment-error-no-capacity-available/16470 (ii, URL from search).
b8. Older but still representative, from "Machines first impressions" - https://community.fly.io/t/machines-first-impressions/5571 (i): `fly machine list` could show STALE state because of caching ("Always favor querying the ID directly"); machines could get stuck and require deleting and recreating the app; an exit-code-0 autostart did not update status or DNS.

### (c) Blue/green and rolling deploy confusion

c1. "Blue-green deployment always deploy instantly" - https://community.fly.io/t/blue-green-deployment-always-deploy-instantly/27642 (i). April 2026. taki: with `strategy = "bluegreen"`, green machines "always sees my green machines as passing health checks immediately" - even before the VMs start or the 10s grace period ends - so Fly "instantly stop[s] the blue machines and migrate[s] the green machines over", cutting traffic before green boots. `fly checks list` showed both checks as "warning" with "the machine hasn't started". Root cause turned out to be `processes = ['app']` inside `[http_service]`; removing it restored proper gating. Confirmed fixed by OP. Vote counts not visible.

c2. flyctl issue #4886 - https://github.com/superfly/flyctl/issues/4886 (i). "bluegreen deploy launches new fleet (and never destroys blue) when fly.toml lacks an explicit `[processes]` block". May 2 2026, stefanstoll. Each deploy doubles the fleet (2 machines -> 4), the LB splits traffic roughly 50/50 between old and new SHAs, and `fly deploy` still exits 0. Workaround: add `[processes]\n  app = ""`. Closed; contributor tomr-fly added a bluegreen safety check in PR #4982.

c3. "A new deployment strategy beyond bluegreen" - https://community.fly.io/t/a-new-deployment-strategy-beyond-bluegreen/28132 (ii, URL from search).
c4. "How do I eliminate the ~20s downtime when running flyctl deploy --strategy bluegreen?" - https://community.fly.io/t/how-do-i-eliminate-the-20s-downtime-when-running-flyctl-deploy-strategy-bluegreen/3053 (ii, URL from search).
c5. Fly's own docs note the trap - https://docs.fly.io/blueprints/rollback-guide.md (i): rollbacks redeploy globally by default and are rolling, "new machines come up before old ones shut down", and "autoscaled machines from the bad release linger until scaled down." Fly also lowered default max_unavailable from 0.33 to 0.05 after elevated 503s - https://fly.io/changelog/reducing-deploy-and-dashboard-failures (i).

### (d) Environment variable editing UX

d1. "Why is `fly secrets list` not showing the values?" - https://community.fly.io/t/why-is-fly-secrets-list-not-showing-the-values/7192 (i). Sept 2022, Yaeger: points out that anyone who can run `fly secrets list` can also `fly ssh console` and run `printenv`; posts a Python script to read values; asks "Would be nice if I could just use fly secrets for this." Staff thomas: "Our API doesn't have access to the contents of secrets" - sealed in a software HSM, only an authenticator tag stored - and "Our API can't recover secrets at all, because it doesn't store them." A deliberate architecture choice, not a UI limitation. Vote counts not visible.

d2. The precedence trap, documented but easy to miss - https://docs.fly.io/reference/configuration/ (i): "Secrets take precedence over env variables with the same name." So editing [env] in fly.toml while a same-named secret exists appears to do nothing.

d3. Secrets editing requires a redeploy - https://docs.fly.io/reference/secrets/ (i): "fly secrets set" updates each Machine and restarts it; "You can update a machine by triggering a new release with fly deploy"; "The fly secrets deploy command will redeploy the current release with the staged secrets."

d4. "fly secrets deploy sometimes fails or doesn't update after scaling machines" - https://community.fly.io/t/fly-secrets-deploy-sometimes-fails-or-doesn-t-update-after-scaling-machines/27294 (ii, URL from search).

d5. Fly's own guidance sidesteps the issue by policy - https://fly.io/agents.md (i): "Configuration the app needs at runtime goes in secrets, never in `fly.toml`". That is a rule users must internalize; the dashboard gives no equivalent of an [env] override banner.

d6. fly.toml-in-git vs dashboard: not found as a complaint thread (iii). Fly treats fly.toml as the source of truth and the dashboard exposes it as an editable tab named "fly.toml" (community 26510) plus a CLI round-trip ("fly config save -a APP_NAME" in https://fly.io/changelog/dashboard-app-settings.md). I found no community thread complaining about the two being out of sync. Say: NO COMPLAINT FOUND for "fly.toml in git vs dashboard" drift.

### (e) No real local terminal / browser access story

e1. The browser terminal was removed and nobody answered: "cant find web CLI" - https://community.fly.io/t/cant-find-web-cli/17092 (i). Dec 2 2023. OP: "has something changed? has the terminal been removed? is it permanent?" One reply from another user; NO Fly staff reply. Consensus: nobody could say where it went.

e2. The original announcement thread shows how fragile it was: https://community.fly.io/t/introducing-fly-io-terminal/10464 (i). "Finishing Checking if machine is reachable" spinner stuck; shut down "for a few days" for abuse; file upload froze the shell; shell opened in /app/bin rather than home; no command history.

e3. SSH-specific breakage is section 6g above (items 1-7). The strongest single data point is the ams host where SSH timed out while HTTP, `fly machine exec` and `fly doctor` were all healthy.

e4. "Cant find web CLI" plus the SSH failures together mean: Fly's local access story in 2026 is CLI + WireGuard + a hosted MCP server. There is NO browser terminal. Verified.

### (f) Dashboard IA confusion

f1. "Machines first impressions" - https://community.fly.io/t/machines-first-impressions/5571 (i). June 2022, pcmaster160: docs are confusing because Machines sit beside "apps"; he saw "2 kinds of apps" and was unclear where routing/config boundaries lay; fly.toml felt like it was mainly needed for the `app` field; he thought Volumes "just can't work" with Machines (staff admitted "Volumes work but aren't documented"); registry.fly.io was "almost undocumented"; Machines oddly promoted raw API calls over flyctl (staff: "flyctl will catch up soon"); staff warned "don't use the graphql API with machines for now". A later post in the same thread (Hypermind): "personally I despise any notion of machines." Staff kurt: "You don't need to worry about machines. We needed them for ourselves." This is the clearest statement of the Apps-vs-Machines IA split from a user's perspective.

f2. "Difference between Apps and Machines" - https://community.fly.io/t/difference-between-apps-and-machines/9390 (i). Dec 2022, snap0: could not tell how Apps and Machines differ, asked whether multiple apps can run on one machine and how to deploy "a bare machine with no app on it". Staff fideloper: "there's no offering at Fly where you get a full VM"; both Apps and Machines require a Dockerized app. Community summary: a Fly Machine is "a single VM instance, in one region, that can boot very quickly", a Fly App is "an abstraction on top of Fly Machines". Vote counts not visible.

f3. "New feature: improved dashboard page" - https://community.fly.io/t/new-feature-improved-dashboard-page/4985 (i). May 2022. Users complained the org scoping change made "Apps" and the Fly logo bounce users back to the personal account; an org dropdown rendered empty for single-org accounts; users asked for instance counts by app and region. Staff shipped an org breadcrumb. Structural complaint: no stable path from an app back to the org's app list.

f4. "Feature: Improved App Page" - https://community.fly.io/t/feature-improved-app-page/5213 (i). Staff: "Our overview tab shows a little bit more information"; "Our 'Logs' tab became a 'Monitoring' tab"; "Added volumes and secrets tabs with read-only data for now." The "read-only" caveat is itself an IA smell - the dashboard could not edit config.

f5. Fly's own consistency effort (2026) - https://fly.io/changelog/the-dashboard-is-now-easier-to-read-for-you-and-your-agent (i): "Apps, Managed Postgres, Tigris, Upstash Redis and tokens used to each have their own layout." Now they share "a header with the page title, and the create button always in the same corner", "the same row actions, in the same place", and empty lists carry "an action button, the CLI command and a link to the docs". Rationale: "An agent that has learned one list page now knows all of them. And so do you." That last line is the design principle worth stealing.

f6. Machines dashboard is developer-facing only. The 2025 scaling flow - https://community.fly.io/t/scale-machines-via-dashboard-and-improved-app-machines-page/26553 (i): scaling moved entirely into the UI as "machine size + count per region + memory MB" with a "Verify Changes" then "Confirm" two-step, "Only after hitting Confirm you will actually apply changes." But GPU machines and machines with volumes are explicitly out of scope - "CLI (fly machine clone) still recommended". So the dashboard has a known hole where the CLI is required.

f7. Fly vs Railway/Render confusion: NOT found as a Fly-community complaint thread (iii). I found comparison pages (https://fly.io/learn/fly-vs-railway, https://fly.io/learn/fly-vs-render) and third-party comparisons, but no Fly forum or Reddit thread (via search) that specifically says "Fly's IA is more confusing than Railway/Render". Say: NO COMPLAINT FOUND for "Fly IA confusing compared to Railway/Render" as a specific complaint; the underlying confusion is documented (f1, f2) but the comparison is not.

### (g) The "lost my trust" thread

g1. Reddit: "Fly.io lost my trust, what do you think about it?" - https://www.reddit.com/r/fly_io/comments/1ga932z/flyio_lost_my_trust_what_do_you_think_about_it/ (ii - search snippet only; WebFetch is blocked for reddit.com). The snippet establishes: post id 1ga932z, title verbatim as above, posted in r/fly_io, with visible engagement reported as 14 upvotes and 11 comments in the search result. The snippet body summary I could read says the OP was evaluating Fly.io and had lost trust; the snippet was truncated before the specific reasons, and I could NOT read the full post body or the top comments. Do not treat the reasons as verified from the thread.

g2. Fly forum equivalent, and the one I COULD read: "Lost trust in Fly.io - exteremely unreliable platform" - https://community.fly.io/t/lost-trust-in-fly-io-exteremely-unreliable-platform/28682 (i). Sept 22 2026, flyisdown. Ran an app on Fly for several years, chose it despite known reliability concerns, and regrets it: every downtime affecting paying customers traced to Fly, citing "network connectivity issues and emergency host maintenance with short notice." Criticises the founders for blog posts and new ventures (mentions an "agent platform") while service quality has not improved. Verdict: "I'd stay away if I were you from Fly." Only one reply (Hypermind, Sept 30 2026) recommending at least 2 instances in different regions because a single instance cannot deliver good uptime given "unpredictable network hiccups, routing troubles, power outages, platform updates". No pricing complaint, no support-response complaint, no Fly staff reply. Vote counts not visible. (Note the thread title has a typo - "exteremely" - reproduced verbatim.)

g3. Supporting reliability complaints (i):
- "Hardware failure in LHR two of my DBs down for 24 days as a result" - https://community.fly.io/t/hardware-failure-in-lhr-two-of-my-dbs-down-for-24-days-as-a-result/20029. May 24 2024, toni. Two DBs down 24 days after an LHR host failure; the notice appeared only as a login/banner message and arrived too late; volume snapshots could not be listed while the machine was down; the user deleted the faulty apps and worried that would block a later restore. Community reply: email notifications for host issues had only just been announced.
- "Fly.io site is currently inaccessible..." - https://community.fly.io/t/fly-io-site-is-currently-inaccessible/22791 (ii, URL from search).
- Reddit "Fly.io down / issues?" - https://www.reddit.com/r/webdev/comments/1k6iew9/flyio_down_issues/ (ii, URL from search).

g4. Support-channel complaint, from the Feb 2024 billing thread (i, thread 17969): "Fly.io's communication channels should involve more than this forum and/or the docs." Fly's default support path IS the forum; support plans ($29/mo Standard) were unbundled in Oct 2024 (thread 22168).

---

## 8. Interaction patterns worth adopting

Pattern 1 - "One sentence that encodes a three-way topology decision"
Fly's launch preset text: "An app with no volume or database runs on two Machines (--ha) that stop when idle (--auto-stop)." plus "If the app keeps data in memory or a local SQLite file, pass --ha=false --auto-stop=off for one Machine that stays on" plus "or add a volume with --volume to keep the data across restarts." (https://docs.fly.io/flyctl/cmd/fly_launch) (i).
Why it works: the platform knows the state-preservation consequence of each topology, so it can name the trade-off in the user's terms (data vs availability vs cost) instead of exposing knobs.
Mapping: for "machine" and "set", the set creator should get one sentence naming the topology options - e.g. ephemeral machine that dies with the session, machine plus a persistent disk, or a warm pool - with the cost and the data-retention consequence of each. Pure UI plus a small amount of copy.
Backend change: yes, but small - the set creation endpoint needs to accept a topology preset and materialise the right resources (Fly's equivalent is the launch preset logic).

Pattern 2 - "Diff, then confirm, then act" for every mutating operation
Fly's `fly machine update`: "fly shows a diff of the config changes and asks you to confirm; if nothing would change, it exits with an error", and "--yes applies the update without the diff, the prompt or that check, and is required without a terminal." The dashboard scale flow mirrors it: "Verify Changes" then "Confirm" - "Only after hitting Confirm you will actually apply changes." (https://docs.fly.io/flyctl/cmd/fly_machine_update, https://community.fly.io/t/scale-machines-via-dashboard-and-improved-app-machines-page/26553) (i).
Why it works: it kills the two worst outcomes - silently doing nothing and silently doing something irreversible - and it gives a scriptable escape hatch (--yes / non-TTY).
Mapping: any "update machine" / "install component" action should show a diff of the machine's effective config, refuse no-op changes, and support a non-interactive apply. Pure UI, assuming the backend already returns an effective-config diff.

Pattern 3 - "Make ephemerality explicit at the point of creation, and charge honestly for what survives"
Fly separates three lifecycles and says so: rootfs is "a blank slate on every startup" and is reset on stop (installed tools vanish); a Volume is a separate resource that survives both stop and destroy, and is billed whether attached or not ("including when an attached Machine is stopped"); a stopped Machine still costs rootfs ("Each 1GB of rootfs for a Machine stopped for 30 days is $0.15"). It also gives a no-cost escape hatch: `fly machine run --rm` "Automatically remove the Machine when it exits. Sets the restart policy to 'no' unless --restart is given." (https://docs.fly.io/machines/overview.md, https://docs.fly.io/about/pricing, https://docs.fly.io/flyctl/cmd/fly_machine_run) (i).
Why it works: the user can predict what survives before they create the thing, and "blank slate" is a feature (fast, clean, no state rot) rather than a trap - as long as the UI states it at creation.
Mapping: this is the model for "machine" and "snapshot". A machine must be created with an explicit persistence choice (ephemeral vs persistent disk), and the UI must say, in one line, what survives a stop and what survives a delete. Snapshot maps to the persistent-disk-snapshot pattern, NOT to the machine: Fly's own rule is that you can save VOLUME DATA and restore it into a NEW volume (fly volumes create --snapshot-id, fly scale count --with-new-volumes --from-snapshot), but you cannot save a machine's disk state and restore it into a new machine, and `fly machine clone` copies "the same config and image" with "a new empty volume" - it does not copy disk state. If your product wants a "snapshot" concept, the honest mapping is: snapshot = a saved persistent disk (or a saved component/environment definition), not a saved machine. Backend change: yes - you need volume/disk snapshot create, list, restore-into-new-resource, and explicit clone semantics that state "config copied, disk not copied".

Pattern 4 - "A local client link that is one command and one binary"
Fly's console path is `fly ssh console` over a WireGuard tunnel that the Fly agent manages; it implements the SSH client itself so you do NOT need a separate ssh binary; `fly proxy` does the same for local ports ("Forward a local port to a port in your Fly.io private network through a WireGuard tunnel"). Both "Start the Fly agent if it isn't running." The one thing Fly gets wrong is that the tunnel can break independently of the machine (the ams host where SSH timed out while HTTP and the Machines API were healthy), so the UI needs a clear "the tunnel is broken, the machine is fine" diagnostic. Fly also lost the browser-terminal path entirely (fly.io/terminal, announced Jan 2023, gone by Dec 2023 with the "cant find web CLI" thread unanswered) - so do not assume a web terminal is a solved problem for anyone.
Mapping: this IS your "client link". Design: one command (or one button) that opens a terminal or browser against a machine, with the client bundled rather than requiring a separate install, plus a local port-forward for the app's own ports. Critically, your UI must distinguish three failure domains: the machine is down, the link/tunnel is down, and the target service inside the machine is down - because Fly's community threads show these three getting conflated ("machine can't start at the moment" vs "tunnel unavailable" vs "connection closes without explanation"). Backend change: no for the link itself; yes for the machine API to expose the same events/status that `fly machine status` gives (state, health checks, recent events, JSON mode) so the link UI can tell the three domains apart.

Pattern 5 - "Make the machine surface agent-readable, and give failures a copyable brief"
Two Fly moves worth copying. (1) `fly machine status` shows "state, image, region, size, health checks and recent events, in any state", and `--json` prints "the whole machine, including its state, config, checks and events, as JSON". (2) `fly deployments diagnose` produces "a Markdown brief on a GitHub deployment" for "whoever has to fix the repository, a person or a coding agent", covering "the failed step, its errors and the end of its log, the files Fly.io generated, the repository settings, the last deployment that worked and what to do next." Fly's dashboard has been actively closing the "no error surfaced" gap: staff shipped "a change that brings the deployer errors up in the Launch UI" after a bug where the dashboard showed only "Uh oh, deployment failed." with no logs. Fly's dashboard consistency push ("An agent that has learned one list page now knows all of them. And so do you.") and its hosted MCP server at https://mcp.fly.io with ~30 Machines tools, a read-only cert tool, and a `fly` skill that instructs the client to "pick the right Fly.io tools, check its work, and ask before risky changes" show where Fly is heading.
Mapping: for "component" (an app/agent/tool installed onto a machine), the failure surface should be one copyable brief - failed step, its errors, the tail of its log, the last known good state, and what to do next - rather than a banner. Backend change: yes for the brief endpoint; pure UI for the JSON/Markdown toggle and copy button. Bonus, zero-cost: make the brief the same artifact a human reads and an agent reads.

Pattern 6 (bonus) - "Write the whole platform as an agent instruction file"
Fly ships https://fly.io/agents.md, a plain-Markdown instruction file an agent can read, plus `fly setup agent` which detects 11 coding agents, installs "the Fly agent skills into each of them", and adds the hosted MCP server "https://mcp.fly.io" with an entry that "stores only the URL". The file encodes the canonical workflow in a dozen lines (check `fly version`, `fly auth login`, `fly apps list` before creating another app, `fly launch --yes`, `fly deploy`, `fly status`/`fly logs`, `fly secrets set`, and the rule "Configuration the app needs at runtime goes in secrets, never in `fly.toml`"). Also note the human-in-the-loop pattern: browser authentication "Show that URL to the human and wait for them to approve".
Mapping: for "origin" (a hosting-provider plugin that creates machines) and "component" (an app/agent/tool installed onto a machine), ship an equivalent machine-readable instruction file and a single setup command that installs the skills and registers the MCP endpoint, so a client's AI can provision a machine and install a component without screen-scraping your UI. Backend change: no for the instruction file and skills; yes for the MCP surface and for the "wait for human approval" auth step.

---

## 9. URLs actually used

Docs (primary):
https://docs.fly.io/llms.txt - Fly doc index / agent instructions pointer
https://docs.fly.io/_llms/fly-docs.txt - full doc index
https://docs.fly.io/_llms/fly-docs/fly-docs.txt - doc catalog
https://docs.fly.io/_llms/fly-docs/fly-docs/reference.txt - flyctl reference index
https://docs.fly.io/machines/overview.md - Machines overview, ephemeral storage quote
https://docs.fly.io/machines/machine-states.md - Machine state list
https://docs.fly.io/machines/api/ - Machines API index
https://docs.fly.io/machines/api/machines-resource.md - Machine config, states, lifecycle
https://docs.fly.io/machines/guides-examples/machines-app-using-flyctl.md - fly m run/update/status
https://docs.fly.io/machines/guides-examples/machine-placement/ - region placement, all-or-nothing
https://docs.fly.io/apps/overview.md - what a Fly App is
https://docs.fly.io/apps/info.md - fly machine list / fly status column samples
https://docs.fly.io/apps/deploy/ - fly deploy, strategies, smoke checks
https://docs.fly.io/apps/launch/ - fly launch generated files
https://docs.fly.io/launch/ - Fly Launch overview
https://docs.fly.io/launch/create.md - hosted Fly Launch web flow
https://docs.fly.io/reference/configuration/ - fly.toml, secrets precedence
https://docs.fly.io/reference/secrets/ - secrets write-only, redeploy
https://docs.fly.io/reference/suspend-resume.md - Firecracker suspend/resume snapshot
https://docs.fly.io/about/pricing - pricing model, rootfs and egress
https://docs.fly.io/volumes/ - volume definition
https://docs.fly.io/volumes/volume-manage/ - attach/detach/destroy semantics
https://docs.fly.io/volumes/snapshots/ - volume snapshots
https://docs.fly.io/blueprints/rollback-guide.md - rollback via redeploy
https://docs.fly.io/model-context-protocol/setup-agent.md - fly setup agent
https://docs.fly.io/flyctl/cmd/fly_launch - fly launch flags
https://docs.fly.io/flyctl/cmd/fly_machine_run - fly machine run flags
https://docs.fly.io/flyctl/cmd/fly_machine_update - fly machine update semantics
https://docs.fly.io/flyctl/cmd/fly_machine_list - fly machine list
https://docs.fly.io/flyctl/cmd/fly_machine_status - fly machine status
https://docs.fly.io/flyctl/cmd/fly_machine_clone - fly machine clone
https://docs.fly.io/flyctl/cmd/fly_status - fly status columns
https://docs.fly.io/flyctl/cmd/fly_ssh - fly ssh subcommands
https://docs.fly.io/flyctl/cmd/fly_ssh_console - fly ssh console
https://docs.fly.io/flyctl/cmd/fly_proxy - fly proxy
https://docs.fly.io/flyctl/cmd/fly_wireguard - fly wireguard
https://docs.fly.io/flyctl/cmd/fly_console - fly console
https://docs.fly.io/flyctl/cmd/fly_setup_agent - fly setup agent flags
https://docs.fly.io/flyctl/cmd/fly_deployments_diagnose.md - deployments diagnose
https://docs.fly.io/flyctl/cmd/fly_apps_errors.md - fly apps errors
https://fly.io/agents.md - Fly agent instruction file
https://mcp.fly.io/guide.md - hosted Fly MCP server capabilities
https://fly.io/changelog.md - changelog index
https://fly.io/changelog/dashboard-app-settings.md - dashboard settings labels
https://fly.io/changelog/dashboard-app-launch-redesign.md - dashboard launch flow
https://fly.io/changelog/the-dashboard-is-now-easier-to-read-for-you-and-your-agent.md - dashboard list-page consistency
https://fly.io/changelog/reducing-deploy-and-dashboard-failures.md - deploy failure 503s, max_unavailable

Fly community forum (opened and read):
https://community.fly.io/t/machines-first-impressions/5571 - Apps vs Machines confusion, stale machine list
https://community.fly.io/t/machines-first-impressions/5571.json - Discourse JSON, scores/hearts
https://community.fly.io/t/ephemeral-fly-machine/6965 - no --rm equivalent, stopped vs destroyed
https://community.fly.io/t/a-new-way-to-rootfs/19196 - overlayfs, writable layer reset on stop
https://community.fly.io/t/automatically-delete-volume-when-machine-stops/22191 - manual volume lifecycle
https://community.fly.io/t/lost-trust-in-fly-io-exteremely-unreliable-platform/28682 - reliability trust loss
https://community.fly.io/t/region-specific-machines-pricing/20690 - July 2024 pricing change
https://community.fly.io/t/free-tier-is-dead/20651 - free allowance bug
https://community.fly.io/t/unexpected-and-unexplained-increase-in-costs/22890 - 70% bill increase, no notice
https://community.fly.io/t/were-making-pricing-simpler/22168 - Oct 2024 pricing simplification, support unbundled
https://community.fly.io/t/outrageous-pricing-bug/18619 - default VM/Postgres size bill
https://community.fly.io/t/i-got-charged-today-for-the-hobby-plan-and-im-confused-as-to-why-cause-fly-io-didnt-send-any-emails/17969 - $5 Hobby charge, no email
https://community.fly.io/t/hardware-failure-in-lhr-two-of-my-dbs-down-for-24-days-as-a-result/20029 - LHR hardware failure
https://community.fly.io/t/deploy-failing-with-no-logs/28064 - dashboard deploy with no error
https://community.fly.io/t/app-machine-can-t-start-in-gru-no-capacity-available-in-gru/28882 - capacity failure UX
https://community.fly.io/t/fly-ssh-times-out-on-port-22-while-the-tunnel-and-fly-doctor-are-healthy/28661 - SSH broken, machine healthy
https://community.fly.io/t/ssh-console-closing-shortly-after-connecting/24393 - SSH closes randomly
https://community.fly.io/t/introducing-fly-io-terminal/10464 - fly.io/terminal browser terminal
https://community.fly.io/t/cant-find-web-cli/17092 - web CLI removed, unanswered
https://community.fly.io/t/why-is-fly-secrets-list-not-showing-the-values/7192 - write-only secrets
https://community.fly.io/t/difference-between-apps-and-machines/9390 - Apps vs Machines
https://community.fly.io/t/new-feature-improved-dashboard-page/4985 - dashboard org scoping
https://community.fly.io/t/feature-improved-app-page/5213 - 2022 app page tabs
https://community.fly.io/t/deployments-and-releases-are-both-activities-now/26510 - Activities / fly.toml / Settings tabs
https://community.fly.io/t/scale-machines-via-dashboard-and-improved-app-machines-page/26553 - Machines page, Verify Changes / Confirm
https://community.fly.io/t/scale-and-networking-in-app-overview-page/26511 - Overview page
https://community.fly.io/t/blue-green-deployment-always-deploy-instantly/27642 - bluegreen health check gating
https://community.fly.io/t/fly-machine-snapshot-restore/8818 - snapshot/restore wishlist

Fly community forum (URL found via search, body not opened):
https://community.fly.io/t/capacity-issues-in-sydney-region/29288 - capacity complaint
https://community.fly.io/t/machine-start-error-insufficient-memory-available-to-fulfill-request-in-ams-region/29000 - capacity complaint
https://community.fly.io/t/no-capacity-available-in-sjc/25183 - capacity complaint
https://community.fly.io/t/apr-22-2025-failed-to-deploy-no-capacity-available-in-region-bom-india/24662 - capacity complaint
https://community.fly.io/t/deployment-error-no-capacity-available/16470 - capacity complaint
https://community.fly.io/t/unexpected-usage-of-outbound-bandwidth/17464 - egress bill surprise
https://community.fly.io/t/suprisingly-high-outbound-bandwidth-charges-since-8-jan/17799 - egress bill surprise
https://community.fly.io/t/unexpected-high-outbound-bandwidth-na-eu/25822 - egress bill surprise
https://community.fly.io/t/the-price-of-bandwidth-is-still-confusing/23399 - bandwidth pricing
https://community.fly.io/t/bandwidth-pricing-is-confusing/12021 - bandwidth pricing
https://community.fly.io/t/clarify-data-transfer-pricing/20359 - bandwidth pricing
https://community.fly.io/t/high-internal-bandwidth-usage/3577 - internal bandwidth, refund
https://community.fly.io/t/fly-secrets-deploy-sometimes-fails-or-doesn-t-update-after-scaling-machines/27294 - secrets deploy
https://community.fly.io/t/a-new-deployment-strategy-beyond-bluegreen/28132 - deploy strategy
https://community.fly.io/t/how-do-i-eliminate-the-20s-downtime-when-running-flyctl-deploy-strategy-bluegreen/3053 - bluegreen downtime
https://community.fly.io/t/understanding-fly-io-api-rate-hard-limits/20636 - API rate limits
https://community.fly.io/t/is-it-possible-to-bump-machines-api-rate-limits/21130 - API rate limits
https://community.fly.io/t/fly-ssh-console-s-not-showing-vms/7406 - ssh select
https://community.fly.io/t/fly-ssh-console-c-cmd-fails/11555 - ssh command
https://community.fly.io/t/fly-ssh-fails-with-error-tunnel-unavailable-timed-out/28154 - tunnel failure
https://community.fly.io/t/fly-ssh-hangs-partway-through-output/13516 - ssh hang
https://community.fly.io/t/udp-and-ssh-issues/13227 - ssh/udp
https://community.fly.io/t/fly-io-site-is-currently-inaccessible/22791 - outage

GitHub:
https://github.com/superfly/flyctl/issues/4886 - bluegreen never destroys blue

Reddit (blocked to WebFetch, search snippet only):
https://www.reddit.com/r/fly_io/comments/1ga932z/flyio_lost_my_trust_what_do_you_think_about_it/ - lost my trust thread
https://www.reddit.com/r/webdev/comments/1k6iew9/flyio_down_issues/ - outage

Other:
https://dev.to/snapdeploy/leaving-flyio-after-the-free-tier-secrets-you-cannot-export-volumes-you-cannot-bring-3o13 - leaving Fly.io, lock-in
https://fly.io/dashboard/ - sign-in page, nav not observable
https://fly.io/apps/ - sign-in page, nav not observable
https://fly.io/ - marketing nav labels
