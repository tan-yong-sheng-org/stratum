# DevPod (loft-sh/devpod) - competitive research for the Stratum UX redesign

Product: open-source CLI-first tool that creates reproducible developer environments
(containers, docker-compose, Kubernetes, SSH, cloud VMs) from a `devcontainer.json`.
Surfaces: CLI, DevPod Desktop app (GUI), VS Code / JetBrains / OpenVSCode IDE integration,
plus a separate VS Code extension.

Repo facts verified with `gh api` against `loft-sh/devpod` on 2026-12-23:
stars 15392, forks 591, watchers 39, open issues 36, license MPL-2.0.
Last commit merged to `main`: 2025-11-14 "Clarify SSH session requirement for port forwarding".
Latest release: v0.7.0-alpha.34, published 2025-06-23. No stable release since.
The Desktop app source is not in a public `loft-sh` repo; the GUI ships as release
assets in the same repo (AppImage, deb, dmg, msi, DevPod.desktop, metainfo.xml) and the
maintainer has stated the Linux GUI is migrating to Flatpak.

Evidence rules used here: first-party docs and repo source for what the product does;
community threads for what it is like to use. Reddit could not be fetched directly
(the fetch tool refuses reddit.com and reddit.com/r/... JSON returns HTTP 403 /
login redirect), so no Reddit body text is quoted. Reddit URLs that appeared verbatim
in search results are listed at the end but are marked as search-surfaced only.

---

## 1. WHAT WORKS WELL

### 1.1 Navigation structure

Two-level, small, and the level is chosen by object type, not by task.

  - Top-level docs nav (https://devpod.sh/docs):
    "What is DevPod?", "Getting Started", "Developing in a Workspace",
    "Managing your Machines", "Managing your Providers", "Architecture", "Tutorials",
    "Developing Providers", "Troubleshooting", "Other topics", "OSS Licenses",
    "Open Sourced by Loft".
  - The nav mirrors the object model: workspace / machine / provider are separate
    top-level sections, each with its own what-are / manage- pair
    (https://devpod.sh/docs/managing-machines/what-are-machines,
    https://devpod.sh/docs/managing-providers/what-are-providers,
    https://devpod.sh/docs/developing-in-workspaces/what-are-workspaces).
  - The CLI mirrors the same split: `devpod up|stop|delete|list|status|ssh` for
    workspaces, `devpod machine ...` for machines, `devpod provider ...` for providers,
    `devpod ide ...` for IDEs, `devpod context ...` for contexts
    (source: loft-sh/devpod `cmd/root.go`, `cmd/machine/`, `cmd/provider/`, `cmd/ide/`).
  - Desktop app has exactly two named views in the docs: 'Workspaces' and 'Providers'
    (https://devpod.sh/docs/developing-in-workspaces/create-a-workspace,
    https://devpod.sh/docs/managing-providers/add-provider).

### 1.2 Onboarding

  - Three-step quickstart: add a provider -> create a workspace -> IDE opens automatically.
    The CLI quickstart is literally three code blocks
    (https://devpod.sh/docs/quickstart/devpod-cli).
  - One onboarding failure is handled by the product, not the user: "If you haven't
    configured a provider yet, DevPod will automatically open the provider modal for you"
    (https://devpod.sh/docs/developing-in-workspaces/create-a-workspace).
  - Devcontainer-less projects are handled: "If DevPod can't find one, it will
    automatically try to guess the programming language of your project and provide
    a fitting template" (https://devpod.sh/docs/developing-in-workspaces/what-are-workspaces).
  - Source selection is a single field with four accepted shapes: git repo, local
    folder, container image, or an existing local container
    (`devpod up github.com/...`, `devpod up ./path`, `devpod up ghcr.io/...`,
    `devpod up my-workspace --source container:$CONTAINER_ID`)
    (https://devpod.sh/docs/developing-in-workspaces/create-a-workspace).

### 1.3 Terminology

  - One word per concept, and the words are domain nouns, not verbs:
    workspace, machine, provider, driver, source, IDE, agent, tunnel, feature.
  - "Provider" is defined in one sentence and never re-defined: "Providers are simple
    CLI programs that let DevPod create, manage and run the workspaces requested by
    the user" (https://devpod.sh/docs/managing-providers/what-are-providers).
  - Providers are split into two named kinds that map to a real technical difference:
    "machine providers" (create and manage a VM for the workspace) and
    "non-machine providers" ("the SSH, Kubernetes and Docker providers" that run the
    workspace container directly on the target)
    (https://devpod.sh/docs/managing-providers/what-are-providers).
  - The connection endpoint is a memorable, typed name: the workspace is reachable at
    the SSH host `WORKSPACE_NAME.devpod`
    (https://devpod.sh/docs/developing-in-workspaces/create-a-workspace,
    https://devpod.sh/docs/developing-in-workspaces/connect-to-a-workspace).

### 1.4 Error handling

  - `devpod delete --force` is an explicit escape hatch for the exact failure mode where
    the provider is unreachable: force "only removes the local DevPod workspace entry
    and ignores provider errors, so it may leave previously created resources behind"
    (https://devpod.sh/docs/developing-in-workspaces/delete-a-workspace).
    The Desktop app mirrors this with a "force" checkbox for failed deletions.
  - `devpod up --debug` is the documented escape hatch for a failed create, and the error
    line itself points at it: "Try enabling Debug mode under Settings to see a more
    verbose output" (loft-sh/devpod issue #1301).
  - `devpod logs` and `devpod logs-daemon` are first-class commands, not a hidden flag:
    "Prints the workspace logs on the machine" / "Prints the daemon logs on the machine"
    (loft-sh/devpod `cmd/logs.go`, `cmd/logs_daemon.go`).
  - `devpod troubleshoot [workspace]` prints a bundle: "Prints the workspaces
    troubleshooting information" (loft-sh/devpod `cmd/troubleshoot.go`).
  - `devpod status` has a timeout flag and a machine-readable mode:
    `--timeout 30s`, `--output json|plain`, `--container-status`
    (loft-sh/devpod `cmd/status.go`).

### 1.5 Empty states

  - The workspace list is a flat table with a stable column contract that names the
    relationships a user needs: `Name`, `Source`, `Machine`, `Provider`, `IDE`,
    `Last Used`, `Age`, `Pro` (loft-sh/devpod `cmd/list.go`).
  - Machine list has `NAME`, `PROVIDER`, `AGE`
    (https://devpod.sh/docs/managing-machines/manage-machines).
  - There is no zero-state text documented for an empty workspace list; the empty state
    is the "+ Create" button in the 'Workspaces' view title
    (https://devpod.sh/docs/getting-started/quickstart-vscode).

---

## 2. WHAT DOES NOT WORK WELL

Each entry: the complaint in ASCII, the URL, the consensus signal, and the exact step of
the flow it is about. "Open/closed" is the state at 2026-12-23.

### 2.1 The project is stalled; the community has forked it

  - Complaint: "the question was raised about whether DevPod was still being maintained,
    given the last activity was in April... their attention is focused on vcluster for now
    and the foreseeable future, and that's just how things goes in business... it is
    fairly safe to say they do not have plans at this moment to allocate resources to
    maintaining this project."
    Maintainer quoted in the same thread: "The team don't have the bandwidth right now
    to properly review and verify these changes. Because of that, we won't be able to
    merge this at the moment."
    URL: https://github.com/loft-sh/devpod/issues/1946
    Consensus: CLOSED, opened 2025-11-30, 26 comments, 70 total reactions. The author
    forked to https://github.com/skevetter/devpod and asked for co-maintainers.
    Step of flow: the whole product, but practically it shows up as "my PR is not
    reviewed and my bug is not fixed".
  - Predecessor thread: "Still Maintained?" by brunocascio, opened 2025-09-11.
    URL: https://github.com/loft-sh/devpod/issues/1915
    Consensus: CLOSED (auto-closed as stale 2026-09-02), 13 comments, 30 thumbs-up on
    the body. A commenter reports Slack saying DevPod's commercialisation is paused:
    "We're not abandoning the OSS project but the commercial route is on hold".
    The issue was repeatedly stale-flagged and the author kept replying "remove stale".
  - Third-party corroboration, in a competing product's tracker: "pretty stale, with no
    stable release in almost a year" (rfay, 2026-01-21), plus "devpod from the original
    maintainer is abandoned" (skevetter).
    URL: https://github.com/ddev/ddev/issues/7876
    Consensus: skevetter's comment carries 2 thumbs-up; rfay's follow-up with Coder
    migration carries 2 reactions.
  - Corroboration in the release feed: last merged commit 2025-11-14, latest release
    v0.7.0-alpha.34 published 2025-06-23, and the repo sits at 15.4k stars with 36 open
    issues and no stable release in about 18 months.
    Step of flow: n/a, this is a project-health signal.

### 2.2 `devpod up` silently changes file ownership on the host (data-destroying)

  - Complaint: with the docker provider on Linux (podman via `DOCKER_PATH=podman`), a
    workspace mounted from a local folder had its host file ownership rewritten to the
    container uid: "ls: cannot open directory ... Permission denied". "The permissions
    once modified by devpod then can only be fixed with `podman unshare chown -R 0:0`
    or by the root user. Discovering the `podman unshare` option is not easy, the user
    could easily believe their files are unrecoverable if they lack sudo access on the host."
    URL: https://github.com/loft-sh/devpod/issues/1879
    Consensus: OPEN, opened 2025-06-13, 14 comments, 7 total reactions. One of the highest
    engagement open issues in the tracker.
    Step of flow: `devpod up` against a local path, at the mount/UID-sync step, before
    the user ever sees the workspace.

### 2.3 `.devpodignore` is not honoured when uploading a local repo

  - Complaint: "Despite I have a .devpodignore file in my local repo, it seems like the
    .devpodignore file is not read during streaming upload, everything is still included,
    which includes a huge CMake build directory (of 30GB) and it eats up all the space,
    and I have no idea why." The reporter also points at a code path where the error case
    is not handled: "The case for `err != nil` is not handled and we should warn the user
    about it."
    URL: https://github.com/loft-sh/devpod/issues/1885
    Consensus: OPEN, opened 2025-06-26, 8 comments, 5 total reactions, labelled stale.
    Step of flow: `devpod up ./local-folder`, at the source-upload step.

### 2.4 Stop then start re-runs every Feature install

  - Complaint: "When, I stop the container using the 'Stop' button in the app, the
    devcontainer is lost somehow. So that the next time I start it again, all the
    features are re-evaluated and re-run." Expected: "I expect it to work like the vscode
    devcontainers plugin does. Once a devcontainer with features has been built, I do
    not want it to be re-built unless explicitly done otherwise." The user's own log
    shows the contradiction: "it says 'workspace already exists', yet it goes on to
    install the features again."
    URL: https://github.com/loft-sh/devpod/issues/904
    Consensus: CLOSED, opened 2024-02-16, 25 comments, 0 reactions. Maintainer
    pascalbreuninger could not reproduce at first ("this looks more like a docker
    configuration issue than DevPod to me"), then confirmed and fixed it: "I do see the
    problem with the docker-compose based container, will investigate!". The user then
    asked "Any ETA as to when it would be released."
    Step of flow: `devpod stop` -> `devpod up` cycle, at the image/feature install step.
    This is the single most important UX complaint in the tracker for a tool whose whole
    promise is "stopped environments resume with their state".

### 2.5 Port forwarding silently does nothing unless an SSH session is open

  - Complaint (docs, not a user): "DevPod relies on an active SSH session to perform
    port forwarding to the local host. When running DevPod without an IDE, such as
    `--ide none`, an active SSH session needs to be open using `devpod ssh {workspace}`"
    (https://devpod.sh/docs/troubleshooting/troubleshooting).
    The repo's last merged commit on 2025-11-14 is titled "Clarify SSH session
    requirement for port forwarding", i.e. the docs only got this clear 13 months ago.
    Step of flow: after connect, at the port-forwarding step; affects `devpod up --ide none`.
  - Related: the SSH provider "does not check host SSH keys" and assumes passwordless
    sudo on the remote machine (rcarmo, HN).
    URL: https://news.ycombinator.com/item?id=36407477
    Consensus: thread 665 points, 152 comments, 2023-06-20. Maintainers did not contest
    the point in the thread.

### 2.6 The Desktop app's own SSH implementation breaks TUI editors

  - Complaint: "DevPod brings its own SSH implementation that injects itself into your
    server and munges CRLF, making remote work fraught with difficulty except for basic
    command line applications. The only terminal that seems to work is the one built in
    to Visual Studio Code... JetBrains is second class... Vim and Emacs aren't even
    considered."
    URL: https://news.ycombinator.com/item?id=37936115
    Consensus: HN thread, 1 parent comment plus 2 replies visible in the subthread; the
    parent comment thread count was not visible in the fetched excerpt. No maintainer
    reply visible. A reply disclosed that the author co-founded daytona.io, so treat the
    thread as a competitor's complaint, not a neutral one.
    Step of flow: `devpod ssh` -> terminal, at the client-link step.
  - Corroborating first-party issue: "Neovim will behave weirdly with broken scrolling
    with split buffers... It seems that this issue is exclusive to DevPod due to the way
    it uses ProxyCommand when ssh-ing to the DevPod container."
    URL: https://github.com/loft-sh/devpod/issues/1187
    Consensus: CLOSED, opened 2024-07-24, 45 comments, 13 total reactions - the most
    discussed issue in the tracker.

### 2.7 Feature install fails on credential lookup with an unhelpful error

  - Complaint: with any custom feature or custom image, `devpod up` dies with
    "error getting credentials - err: exec: \"docker-credential-devpod\": executable file
    not found in $PATH" and "fatal run agent command: Process exited with status 1".
    The only hint is "Try enabling Debug mode under Settings to see a more verbose output".
    URL: https://github.com/loft-sh/devpod/issues/1301
    Consensus: CLOSED, opened 2024-10-05, 33 comments, 3 total reactions.
    Step of flow: `devpod up`, at the "fetch features" / image build step.

### 2.8 The Linux desktop app renders a blank window

  - Complaint: "AppImage execution opens a blank window since v0.5.22", with
    "Could not create default EGL display: EGL_BAD_PARAMETER. Aborting..." and the
    consequence "Existing workspaces are visible in context menu of system tray icon,
    but clicking them does nothing (containers don't start)."
    URL: https://github.com/loft-sh/devpod/issues/1767
    Consensus: OPEN, opened 2025-03-15, 8 comments, 5 total reactions. Maintainer
    replied "We are migrating to flatpak to resolve these issues with the desktop app
    on linux so it bundles all the UI dependencies" - that is, the fix is a platform
    migration, not a UI fix, and it has not shipped.
    Step of flow: app launch, before anything else.

### 2.9 "Client-only" is the wrong shape for some users, and there is no server mode

  - Complaint: "I'm likely not the target audience, but I personally see 'client-only' as
    a disadvantage since I need browser/iPad access without paying for Codespaces."
    URL: https://news.ycombinator.com/item?id=36407929 (surfaced verbatim in a search
    result; the parent thread is https://news.ycombinator.com/item?id=36407477,
    665 points / 152 comments).
    Maintainer response in the parent thread: a server-side option was planned (Terraform
    Cloud analogy), but another commenter asked "whether it'd stay open-source" - that
    concern was never resolved.
  - Also: "At the moment, DevPod doesn't officially support mobile platforms."
    URL: https://devpod.sh/docs/other-topics/mobile-support
    Step of flow: n/a - this is a scope gap.

### 2.10 Platform gaps generate the same complaints over and over

  - Complaint: "this is still early days it seems, as it doesn't run on my Mac (I opened
    an issue)"; "doesn't work with Colima/Podman"; "neither deb nor AppImage worked" on
    Ubuntu 20.04; "shever73 couldn't get a single instance working" on Mac Silicon + AWS.
    URL: https://news.ycombinator.com/item?id=36407477 (665 points, 152 comments).
    URL: https://news.ycombinator.com/item?id=36409498 ("this is still early days it seems,
    as it doesn't run on my Mac (I opened an issue)"; maintainer gentele replied "Thanks
    for opening an issue! We'll definitely look into that").
    URL: https://github.com/loft-sh/devpod/issues/448 "[Question] does devpod support
    rootless docker?" - CLOSED, 23 comments, 0 reactions.
    Step of flow: `devpod up` on a non-plain-docker host, at the container-engine step.

### 2.11 Kubernetes provider is the least reliable surface

  - Complaint (issue title): "Kubernetes no Auth Provider found for name \"oidc\""
    (https://github.com/loft-sh/devpod/issues/1857, CLOSED as stale, 0 comments).
  - "Kubernetes provider broken in 0.3.5" (https://github.com/loft-sh/devpod/issues/646,
    CLOSED).
  - "Problem running a docker-compose devcontainer"
    (https://github.com/loft-sh/devpod/issues/1584) and "can't start container with docker
    compose" (https://github.com/loft-sh/devpod/issues/1664), both open at time of check.
  - "GPU not Scheduled when deploying pods with Devpod"
    (https://reddit.com/r/kubernetes/comments/1ehe230/gpu_not_scheduled_when_deploying_pods_with_devpod)
    - Reddit URL surfaced verbatim in a search result; body not fetched (Reddit blocked).
  - Step of flow: `devpod up --provider kubernetes`, at the manifest apply / scheduling step.
  - Discussion "Issues with Kubernetes provider; rebuilds? commands?"
    (https://github.com/loft-sh/devpod/discussions/1703) - 0 comments.

### 2.12 "What is this and how is it different?" is an unanswered question

  - Complaint: "what are the situations one would use this?" (dirk_klement, Show HN) and
    repeated in the larger thread: users asked how DevPod differs from the VS Code
    devcontainer extension, from docker compose, and from Vagrant; one wrote "it works
    well with an existing `.devcontainer` setup but couldn't explain what DevPod does
    differently on performance vs. the VS Code extension."
    URL: https://news.ycombinator.com/item?id=35964590 (Show HN, 71 points, 31 comments).
    URL: https://news.ycombinator.com/item?id=36407477 (665 points, 152 comments).
    Step of flow: before the first command - onboarding / positioning.

### 2.13 Notable gap: no complaint found for some sub-questions

  - `devpod provider add` auth failure UX: I found issue #1857 (k8s OIDC auth provider) and
    #1301 (registry credential helper) but no dedicated "provider auth failed" UX thread.
    Report as not found rather than invent one.
  - Image pull failure as a distinct UX surface: I found #1206 "Can not pull
    docker.io/library/devcontainer:latest", #613 "ImagePullBackOff | Pod already exists |
    Can't pull image" and #501, but they are old (2023-2024) and closed; no recent
    high-signal thread. Not found for the current UX.
  - "Set" / named group of machines: DevPod has no equivalent object. There is no
    "workspace set" or preset concept; the nearest thing is a `devcontainer.json` plus a
    provider choice, plus `devpod provider use` as the global default provider. Nothing
    to complain about because the thing does not exist. Report as not found.
  - Reddit: could not fetch any Reddit thread body. Reddit URLs are listed at the end as
    search-surfaced only, with no comment content claimed.

---

## 3. WHICH INTERACTION PATTERNS ARE WORTH ADOPTING

  P1. Object-scoped command tree: workspace commands, machine commands, provider
      commands, IDE commands, context commands are separate namespaces, one verb per
      lifecycle action (create/list/status/start/stop/delete/ssh).
      Source: loft-sh/devpod `cmd/root.go`, `cmd/machine/`, `cmd/provider/`, `cmd/ide/`,
      `cmd/context/`.

  P2. A single "source" field at create time with four accepted shapes (git repo, local
      folder, container image, existing container) plus repo-state suffixes
      (`@main`, `@sha`, `@pull/108/head`).
      Source: https://devpod.sh/docs/developing-in-workspaces/create-a-workspace

  P3. Provider as an explicit, chosen-at-create-time, cannot-be-changed-later decision,
      with a provider picker modal that opens automatically when none is configured.
      Source: https://devpod.sh/docs/developing-in-workspaces/create-a-workspace

  P4. Named provider instances with per-instance options (`devpod provider add aws
      --name aws-gpu -o AWS_INSTANCE_TYPE=p3.8xlarge`), plus
      `devpod provider options` / `set-options` / `use` / `delete` / `update` /
      `list-available`.
      Source: https://devpod.sh/docs/managing-providers/add-provider

  P5. Machine provider vs non-machine provider split, made visible in the docs and used
      to explain different lifecycle behaviour (VM shutdown vs container stop).
      Source: https://devpod.sh/docs/managing-providers/what-are-providers,
      https://devpod.sh/docs/developing-in-workspaces/inactivity-timeout

  P6. Lifecycle ladder: stop preserves state, delete destroys it, delete --force
      removes only the local entry and is labelled with the risk that resources are
      left behind.
      Source: https://devpod.sh/docs/developing-in-workspaces/stop-a-workspace,
      https://devpod.sh/docs/developing-in-workspaces/delete-a-workspace

  P7. Auto-shutdown as a provider-level policy with a stated default
      ("All official DevPod providers offer this pre-configured to 5-10 minutes") and two
      different mechanisms (in-container agent for non-machine providers, VM daemon for
      machine providers).
      Source: https://devpod.sh/docs/developing-in-workspaces/inactivity-timeout

  P8. A stable list table that names the relationships (Name, Source, Machine, Provider,
      IDE, Last Used, Age, Pro) instead of a generic name-and-status table.
      Source: loft-sh/devpod `cmd/list.go`

  P9. A single memorable connection handle per environment: the SSH host
      `WORKSPACE_NAME.devpod`, plus "Any IDE supporting remote development over SSH can
      use that host" - IDE-agnostic by construction.
      Source: https://devpod.sh/docs/developing-in-workspaces/connect-to-a-workspace

  P10. IDE as a configurable target with options and a global default
      (`devpod ide list|options|set-options|use`, `--ide`, `--ide-option KEY=VALUE`),
      including a browser IDE (`--ide openvscode`) and `--ide none`.
      Source: https://devpod.sh/docs/developing-in-workspaces/connect-to-a-workspace

  P11. Configuration export/import as a first-class pair (`devpod export` /
      `devpod import` - "Exports a workspace configuration" / "Imports a workspace
      configuration"), so a working environment can be moved or re-created elsewhere.
      Source: loft-sh/devpod `cmd/export.go`, `cmd/import.go`

  P12. Prebuilt image as a "warm start" with a deterministic content hash tag
      (`devpod-HASH`), a registry to search, and a documented "skip if missing" fallback.
      Source: https://devpod.sh/docs/developing-in-workspaces/prebuild-a-workspace

  P13. Recoverability surfaces: `--force` on delete, `--debug` on up, `devpod logs`,
      `devpod logs-daemon`, `devpod troubleshoot`, `devpod status --timeout --output json`.
      Source: https://devpod.sh/docs/developing-in-workspaces/delete-a-workspace,
      loft-sh/devpod `cmd/logs.go`, `cmd/logs_daemon.go`, `cmd/troubleshoot.go`,
      `cmd/status.go`

  P14. Dotfiles as a first-class, per-workspace input (`--dotfiles`,
      `--dotfiles-script`, `--dotfiles-script-env`) rather than a manual step.
      Source: loft-sh/devpod `cmd/up.go`

  P15. Credentials forwarded rather than re-entered: git credentials and Docker
      credentials are synced to the target so private repos and private registries work
      without a second login.
      Source: https://github.com/loft-sh/devpod (README feature list),
      loft-sh/devpod `cmd/agent/git_credentials.go`, `cmd/agent/docker_credentials.go`

  P16. Install vs configure separation in the config file, which is exactly the
      "component = install, configure = apply" split: `features` (install something, with
      options) vs `customizations.vscode.extensions` / `customizations.vscode.settings`
      (configure something already present) vs lifecycle hooks (`onCreateCommand`,
      `updateContentCommand`, `postCreateCommand`, `postStartCommand`,
      `postAttachCommand`).
      Source: https://containers.dev/implementors/json_reference/,
      https://containers.dev/implementors/features/,
      https://devpod.sh/docs/developing-in-workspaces/devcontainer-json

  P17. Port forwarding as declarative config with per-port policy
      (`forwardPorts`, `portsAttributes` with `label`, `onAutoForward`, `protocol`,
      `requireLocalPort`, `elevateIfNeeded`).
      Source: https://containers.dev/implementors/json_reference/

Do NOT adopt: the global-default-provider model (`devpod provider use` sets one default
for everything), which fights the per-workspace "Provider ... Cannot be changed later"
rule; and a top-level command surface with 18+ verbs including hidden internals
(`export` is `Hidden: true` in `cmd/export.go`, `helper` is `Hidden: true`), which is
fine for a CLI but must not be copied into a GUI nav.

---

## 4. HOW EACH PATTERN MAPS ONTO THE SIX CONCEPTS

DevPod equivalents used below: workspace = machine, provider = origin, devcontainer
Feature / init script = component, devcontainer.json + provider choice + source repo =
set, SSH host / IDE launch / `devpod up` = client link, prebuilt image / built image =
snapshot.

### P1 object-scoped command tree
  - machine: `devpod up|stop|delete|list|status` -> machine list, per-machine actions.
  - origin: `devpod provider ...` -> origin list, per-origin add/configure/remove.
  - component: DevPod has NO dedicated object; components live inside the config file
    and are only visible as build output. Stratum needs a real component object.
  - set: `devpod context ...` is the nearest thing (a named context of workspaces).
  - client link: `devpod ssh`, `devpod ide ...`.
  - snapshot: `devpod build` + prebuild repository.
  - New backend capability: yes - the object tree must exist server-side; the CLI shape
    is only a naming convention.

### P2 single source field with four shapes
  - machine: the source determines where the machine's code comes from.
  - set: this is where "set" is really a workspace config; DevPod does not have a
    reusable, named, shareable set object - only a config file per repo.
  - origin: independent of source.
  - component: independent.
  - client link: independent.
  - snapshot: independent, but the source+config combination is what gets hashed into
    the prebuild tag, so source identity feeds snapshot identity.
  - New backend capability: yes - source resolution (repo/branch/commit/PR, local path,
    image, existing instance) must be resolved server-side, including the repo-state
    suffixes.

### P3 provider chosen at create time and immutable afterwards
  - origin: this IS the origin concept. DevPod's rule "Cannot be changed later" is a
    strong, user-legible constraint worth copying.
  - machine: the machine inherits the origin chosen at create.
  - set: a set could pin an origin per member.
  - component / client link / snapshot: independent of origin choice, but the origin
    determines which agent and which driver run, which determines the client-link
    mechanism and which snapshot format is valid.
  - New backend capability: yes - origin selection is persisted per machine and must be
    immutable after creation (or require an explicit rebuild).

### P4 named provider instances with per-instance options
  - origin: direct match, and the "instance of an origin with its own options" idea is
    richer than a flat origin list.
  - machine: a machine records which origin instance created it.
  - set: a set could reference a specific origin instance.
  - component: an option value (e.g. instance type) is per-origin-instance, not
    per-component.
  - client link / snapshot: independent.
  - New backend capability: yes - origins need instance identity and a typed option
    schema, plus secret-vs-plaintext option classification.

### P5 machine provider vs non-machine provider
  - origin: an origin type attribute that changes lifecycle semantics.
  - machine: the type decides whether "stop" means "stop the container" or "shut the VM
    down".
  - set: a set may mix both kinds.
  - component / client link / snapshot: the kind changes how components are installed
    (build on the VM vs build remotely) and how snapshots are produced.
  - New backend capability: yes - the origin type must be a first-class, queryable
    attribute that drives lifecycle behaviour, not a provider-specific implementation
    detail.

### P6 stop preserves / delete destroys / force leaves orphans
  - machine: direct match for the machine lifecycle; the important UX property is that
    the destructive action is separately named and separately confirmed.
  - set: a set-level "delete all" needs the same semantics; note DevPod has NO
    `--all` flag on delete or stop (verified in `cmd/delete.go` and `cmd/stop.go`:
    delete flags are `--ignore-not-found`, `--grace-period`, `--force`; stop has no
    flags), so Stratum would be adding a capability DevPod does not have.
  - component / client link / snapshot: snapshot deletion should inherit the same
    warning language ("may leave previously created resources behind").
  - New backend capability: yes - lifecycle state machine on the machine object, plus
    partial-failure accounting for `--force`.

### P7 auto-shutdown as a policy with a stated default
  - machine: the policy stops a machine that has been idle.
  - origin: DevPod configures the timeout per provider, not per workspace, so all
    machines on one origin share it. Stratum may want per-machine override.
  - set: a set could carry a policy.
  - component / client link / snapshot: a snapshot may be taken while the machine is
    asleep - the policy determines whether that is possible.
  - New backend capability: yes - idle detection and a scheduler that transitions
    machines, which is server-side work.

### P8 relationship-naming list table
  - machine: the primary table.
  - origin: the origin list shows the same column pattern.
  - component: a component table needs the machine it is installed on.
  - set: a set table needs its member count.
  - client link: a link column (which IDE is attached).
  - snapshot: a snapshot column (last image / prebuild hash).
  - New backend capability: mostly pure UI - but only if the list API already returns
    source, origin, machine and link for each row. DevPod's `devpod list` returns all of
    these, so the API shape is precedented.

### P9 single memorable connection handle
  - client link: this is the whole pattern - one typed handle per machine that any SSH
    client can use, so the "client link" is not tied to one tool.
  - machine: the handle is derived from the machine name.
  - origin / component / set: independent.
  - snapshot: independent.
  - New backend capability: no - pure UI plus the existing name field. The handle is a
    naming convention.

### P10 IDE as a configurable target with options
  - client link: this is the "which tool connects" axis of the client link. DevPod's
    model is one active link per workspace (`devpod ide use` sets a global default,
    `--ide` overrides per workspace, `--ide-option` carries versions).
  - machine / origin / component / set: independent.
  - snapshot: independent.
  - New backend capability: partly. Pure UI to list and pick; the backend needs to know
    the link kind so it can hand out the right connection material (SSH handle vs
    browser URL vs IDE-specific launch arguments).

### P11 configuration export/import
  - set: this is the closest DevPod comes to a portable "set". Export produces a
    re-creatable description of a workspace, not a live snapshot.
  - machine: the exported object describes a machine.
  - origin: the exported object records the origin and its options.
  - component: the exported object records the component list and their options.
  - client link: the exported object records the chosen IDE, not a live link.
  - snapshot: explicitly NOT a snapshot. Verified: `cmd/export.go` has
    `Short: "Exports a workspace configuration"` and is `Hidden: true`; it serialises
    the workspace config. It does not capture machine state.
  - New backend capability: yes - a serialisable, portable description of a machine
    (config + origin + components) that can be re-created elsewhere. This is the
    natural implementation of Stratum's "set" as a portable, named preset.

### P12 prebuilt image with a content hash
  - snapshot: this is DevPod's actual snapshot equivalent. The tag is `devpod-HASH`
    derived from the configuration hash; DevPod searches the registry for it and builds
    only if absent, and skips the repository entirely if the image or registry
    credentials are missing.
  - machine: a machine is created from a snapshot rather than from scratch.
  - origin: the prebuild is built with the current provider, and can be built by a
    dedicated prebuilding provider.
  - component: the snapshot's content hash must cover every component and its
    options, or the snapshot is wrong.
  - set: a set could pin a snapshot digest.
  - client link: independent.
  - New backend capability: yes - content hashing that includes origin + components +
    options, registry push/pull, and a documented "snapshot not found -> fall back to
    build" path.

### P13 recoverability surfaces
  - machine: `--force`, `--debug`, `logs`, `logs-daemon`, `troubleshoot`, `status`.
  - origin: `devpod provider options` / `set-options` to inspect what an origin was
    actually configured with.
  - component: failed component installs are NOT surfaced as a first-class object in
    DevPod - the nearest is build log streaming. Stratum needs a per-component status.
  - set: needs the same per-member status roll-up.
  - client link: `status` reports the connection.
  - snapshot: a failed snapshot build needs the same surfaces.
  - New backend capability: yes - component-level status and error objects, per-machine
    log capture, and a bundle export.

### P14 dotfiles as a first-class input
  - component: this is a component (personalisation) expressed as a per-workspace input
    rather than a component.
  - machine: applied at machine creation.
  - origin / set / client link / snapshot: a dotfiles change must invalidate the
    snapshot content hash, so it feeds P12.
  - New backend capability: yes - fetching and applying a dotfiles repo, plus hashing
    it into the snapshot key.

### P15 forwarded credentials
  - machine: credentials are scoped to the machine/session.
  - origin: credential handling is origin-specific (AWS creds vs a registry token) and
    DevPod has to teach each provider its own credential helper
    (`cmd/agent/docker_credentials.go`, `cmd/agent/git_credentials.go`).
  - component: a component can request a secret; the forwarding model decides how it
    gets there.
  - set: a set may declare which credentials its members need.
  - client link: credentials must not travel over the client link in clear.
  - snapshot: a snapshot must never bake credentials in.
  - New backend capability: yes, and it is the highest-risk area - credential
    forwarding is exactly where a UI-only redesign would be unsafe.

### P16 install vs configure separation
  - component: direct match. `features` with `id`, `version`, `options` = install an
    app. `customizations.vscode.extensions` / `customizations.vscode.settings` =
    configure an already-installed app. Lifecycle hooks = run something.
  - machine: components install onto a machine.
  - origin: components are installed through the origin's agent/driver.
  - set: a set declares the component list.
  - client link: the vscode customizations are, strictly, client-side configuration of
    the link - DevPod puts them in the same file as server-side installs. Stratum could
    separate them explicitly.
  - snapshot: only the install half (features) belongs in a snapshot.
  - New backend capability: yes - the backend must know which components are installed
    vs merely configured, because only the installed ones change the machine's image
    and therefore the snapshot hash.

### P17 declarative port forwarding with per-port policy
  - client link: this is the port-forwarding half of the client link.
  - machine: ports belong to the machine.
  - origin / component / set: a component can request a port; a set can declare
    per-member ports.
  - snapshot: forwarded ports are runtime, not build-time - they must not change the
    snapshot hash.
  - New backend capability: yes - port forwarding, `onAutoForward` policy, and the
    requirement that it works without an open SSH session (the DevPod failure mode in
    2.5).

---

## 5. BACKEND OR PURE UI

Per pattern, with the reason.

  P1  object-scoped command tree     -> BACKEND. The objects must exist and be
      queryable; the tree is only a naming convention. A UI can render a tree over
      existing entities, but only if the API returns each entity separately.

  P2  single source field            -> BACKEND. Source resolution, repo-state
      suffixes, image vs path vs existing instance - all resolved server-side.

  P3  origin chosen at create        -> BACKEND. The immutability rule is a stored
      constraint, not a UI rule.

  P4  named origin instances + opts  -> BACKEND. Needs instance identity, typed
      option schema, and secret classification.

  P5  origin kind (machine vs not)   -> BACKEND. It changes lifecycle semantics, so
      it must be queryable and behaviour-driving.

  P6  stop/delete/force ladder       -> BACKEND. A lifecycle state machine plus
      partial-failure accounting for `--force`.

  P7  idle auto-shutdown policy      -> BACKEND. Detection plus a scheduler that
      transitions machines.

  P8  relationship-naming table      -> PURE UI if the list endpoint already returns
      source, origin, machine and link per row (DevPod's `devpod list` does). Otherwise
      BACKEND to widen the payload.

  P9  one memorable handle           -> PURE UI. It is a naming convention over an
      existing machine name.

  P10 IDE target + options           -> MIXED. Pure UI to list/pick; the backend must
      know the link kind to issue the right connection material.

  P11 export/import of a config      -> BACKEND. Needs a serialisable portable
      description and a re-create path. This is the natural implementation of "set".

  P12 prebuilt image + content hash  -> BACKEND. Hashing that covers origin +
      components + options, registry push/pull, fallback-on-miss.

  P13 recoverability surfaces        -> BACKEND. Component-level status and error
      objects, log capture, bundle export.

  P14 dotfiles as an input           -> BACKEND. Fetch, apply, and hash into snapshot
      identity.

  P15 forwarded credentials          -> BACKEND (and the highest-risk item). Credential
      scoping, per-origin credential helpers, and never baking credentials into
      snapshots.

  P16 install vs configure split     -> BACKEND. Only installed components change the
      image and therefore the snapshot hash; the server must know which is which.

  P17 declarative port forwarding    -> BACKEND. Forwarding plus `onAutoForward`
      policy, and it must work with no open SSH session.

  Pure UI only, no backend at all: P8 (given an adequate list payload), P9.
  Pure UI with a small backend hook: P10.

---

## RAW MATERIAL: THE ACTUAL DEVPOD COMMAND SURFACE

Top-level commands, exactly as labelled in the source (loft-sh/devpod `cmd/root.go`,
`cmd/*.go`), with the `Short:` string verbatim:

  devpod up [flags] [workspace-path|workspace-name]        "Starts a new workspace"
  devpod delete [flags] [workspace-path|workspace-name]    "Deletes an existing workspace"
  devpod ssh [flags] [workspace-folder|workspace-name]     "Starts a new ssh session to a workspace"
  devpod stop [flags] [workspace-path|workspace-name]       "Stops an existing workspace"
  devpod list  (alias: ls)                                  "Lists existing workspaces"
  devpod status [flags] [workspace-path|workspace-name]     "Shows the status of a workspace"
  devpod build [flags] [workspace-path|workspace-name]      "Builds a workspace"
  devpod export [flags] [workspace-path|workspace-name]     "Exports a workspace configuration"   (Hidden: true)
  devpod import                                               "Imports a workspace configuration"
  devpod logs [flags] [workspace-path|workspace-name]       "Prints the workspace logs on the machine"
  devpod logs-daemon                                         "Prints the daemon logs on the machine"
  devpod version                                             "Prints the version"
  devpod upgrade                                              "Upgrade the DevPod CLI to the newest version"
  devpod troubleshoot [workspace-path|workspace-name]        "Prints the workspaces troubleshooting information"
  devpod ping [workspace-path|workspace-name]                "Pings the DevPod Pro workspace"
  devpod provider                                            "DevPod Provider commands"
  devpod machine                                             "DevPod Machine commands"
  devpod ide                                                 "DevPod IDE commands"
  devpod context                                             (context commands: list/create/delete/options/set-options/use)
  devpod use                                                 (set the provider to use)
  devpod agent                                               (hidden agent commands)
  devpod helper                                              "DevPod Utility Commands"  (Hidden: true)
  devpod pro                                                 (commercial/pro commands)

Sub-commands:

  devpod provider add [URL or path]                         "Adds a new provider to DevPod"
  devpod provider list                                      "List available providers"
  devpod provider list-available                            "List providers available for installation"
  devpod provider options [provider]                        "Show options of an existing provider"
  devpod provider set-options [provider]                    "Configure options of an existing provider"
  devpod provider use [name]                                "Configure an existing provider and set as default"
  devpod provider delete [name]                             "Deletes an existing provider"
  devpod provider update [name]                             "Updates an existing provider"

  devpod machine create [name]                              "Creates a new machine"
  devpod machine list                                       "Lists existing machines"
  devpod machine status [name]                              "Retrieves the status of an existing machine"
  devpod machine start [name]                               "Starts an existing machine"
  devpod machine stop [name]                                "Stops an existing machine"
  devpod machine delete [name]                              "Deletes an existing machine"
  devpod machine ssh [name]                                 "SSH into the machine"
  devpod machine inspect                                    "Inspects an existing machine"

  devpod ide list                                           "List available IDEs"
  devpod ide options [ide]                                  "List ide options"
  devpod ide set-options [ide]                              "Set ide options"
  devpod ide use [ide]                                      "Configure the default IDE to use (list available IDEs with 'devpod ide list')"

Corrections to the brief's assumed command list, verified against the source:
  - There is NO `devpod doctor`. The equivalent is `devpod troubleshoot`.
  - There is NO top-level `devpod ssh-server`. It is `devpod helper ssh-server`
    (hidden under a hidden `helper` group).
  - There is NO `devpod reset` command. Reset is `devpod up --reset` and, in the Desktop
    app, 'More Options' > 'Reset'.
  - There is NO `devpod delete --all`. `cmd/delete.go` flags are `--ignore-not-found`,
    `--grace-period`, `--force`. `cmd/stop.go` has no flags at all.

Notable `devpod up` flags (loft-sh/devpod `cmd/up.go`): `--provider`, `--ide`,
`--ide-option KEY=VALUE`, `--id`, `--source`, `--devcontainer-image`,
`--devcontainer-path`, `--provider-option KEY=VALUE`, `--recreate`, `--reset`,
`--dotfiles`, `--dotfiles-script`, `--dotfiles-script-env`, `--configure-ssh`,
`--ssh-config`, `--gpg-agent-forwarding`, `--prebuild-repository`, `--devpod-home`,
`--debug`.

### Desktop app screen structure (from the docs, not from source - the GUI source is not public)

  'Workspaces' view
    - '+ Create' / 'Create' button in the view title
    - per-workspace 'Open' button (resume / open in IDE)
    - per-workspace 'More Options' menu with: 'Rebuild', 'Reset', 'Stop', 'Delete'
    - Delete has a 'force' checkbox for failed deletions
  'Providers' view
    - 'Add' button -> `devpod provider add PROVIDER`; accepts a GitHub link, a URL to a
      provider.yaml, or a file path to a provider.yaml
    - provider modal auto-opens on first use when no provider is configured
  Create Workspace modal fields
    - source: git repository or local folder or container
    - Provider - "Cannot be changed later"
    - Default IDE - "Can be changed later"
    - Workspace Name - "Cannot be changed later"
    - Prebuild Repository
    - final action button labelled 'Create Workspace'
    - "Under the hood, the Desktop Application will call the CLI command `devpod up REPOSITORY`"

Sources: https://devpod.sh/docs/developing-in-workspaces/create-a-workspace,
https://devpod.sh/docs/developing-in-workspaces/stop-a-workspace,
https://devpod.sh/docs/developing-in-workspaces/delete-a-workspace,
https://devpod.sh/docs/getting-started/quickstart-vscode,
https://devpod.sh/docs/managing-providers/add-provider

---

## RAW MATERIAL: PERSISTENT VS TEMPORARY / EPHEMERAL

  - Lifecycle ladder:
    `devpod up` create/resume -> `devpod stop` pause -> `devpod up` resume (state kept)
    -> `devpod delete` destroy ("erase all state of an existing workspace and remove all
    traces of it within DevPod").
    Sources: https://devpod.sh/docs/developing-in-workspaces/stop-a-workspace,
    https://devpod.sh/docs/developing-in-workspaces/delete-a-workspace

  - Stop = "temporarily pause a container so that it doesn't consume any more computing
    resources such as CPU or memory". "Depending on the provider, DevPod either stops
    the container or shuts down the VM hosting it."
    Source: https://devpod.sh/docs/developing-in-workspaces/stop-a-workspace

  - Delete = removes the Docker container or the entire virtual machine, "it determines
    the appropriate action automatically". `--force` "only removes the local DevPod
    workspace entry and ignores provider errors, so it may leave previously created
    resources behind".
    Source: https://devpod.sh/docs/developing-in-workspaces/delete-a-workspace

  - Ephemeral by provider kind:
    Non-machine providers (docker, kubernetes, ssh) - DevPod runs an activity-tracking
    process inside the container and kills it (PID 1 terminates) to stop the container
    WITHOUT erasing state; it restarts on reconnect.
    Machine providers (AWS, Azure, GCP) - DevPod installs a daemon in the VM that tracks
    activity and then automatically shuts down or deletes the VM, "depending on which
    is cheaper".
    Source: https://devpod.sh/docs/developing-in-workspaces/inactivity-timeout

  - Auto-shutdown policy: "most providers are able to automatically shutdown unused
    workspaces", stopping rather than deleting "so state and data are preserved".
    Configured PER PROVIDER via the `INACTIVITY_TIMEOUT` option
    (`devpod provider set-options --set INACTIVITY_TIMEOUT=15m <provider>`).
    "All official DevPod providers offer this pre-configured to 5-10 minutes."
    There is no workspace-level inactivity setting in DevPod - all machines on one
    provider share the provider's timeout.
    Source: https://devpod.sh/docs/developing-in-workspaces/inactivity-timeout

  - Volume/state model:
    - docker provider: the workspace container and its volumes persist across stop/start.
    - docker-compose provider: same, driven by the compose file.
    - kubernetes provider: the workspace is a pod plus its volumes; the pod itself is
      recreated, the volumes persist. Issue #1942 "Bind mount mounted as root on
      Kubernetes" and #1879 are about UID semantics on bind mounts.
    - The known failure of the "state persists" promise is issue #904 (Features
      re-installed on every restart, see section 2.4).
    Sources: https://github.com/loft-sh/devpod/issues/904,
    https://github.com/loft-sh/devpod/issues/1942,
    https://github.com/loft-sh/devpod/issues/1879

---

## RAW MATERIAL: INSTALL AN APP VS CONFIGURE AN APP

DevPod inherits the devcontainer.json spec, and the separation lives in the file:

  INSTALL (changes the image, part of the build):
    "features": {
      "ghcr.io/devcontainers/features/node:1": {},
      "ghcr.io/devcontainers/features/java:1": { "version": "17", "installMaven": "false" }
    }
  CONFIGURE (no install, applied to the running environment / the client):
    "customizations": {
      "vscode": {
        "extensions": ["dbaeumer.vscode-eslint"],
        "settings": { "editor.formatOnSave": true }
      }
    }
  RUN (lifecycle hooks): onCreateCommand, updateContentCommand, postCreateCommand,
    postStartCommand, postAttachCommand - each accepts a string (run via /bin/sh), an
    array (exec directly, no shell) or an object (named commands for parallel exec).
  DEVPOD-SPECIFIC (not in the base spec):
    "customizations": { "devpod": { "prebuildRepository": "...", "featureDownloadHTTPHeaders": {...} } }

  Feature reference forms: OCI registry `<oci-registry>/<namespace>/<feature>[:<semantic-version>]`,
  HTTPS tarball `https://.../feature.tgz`, local folder `./myFeature`. `:latest` is
  appended when no version is given; local paths are relative to the folder containing
  devcontainer.json.
  Feature metadata fields: id, version, name (all required), options, installsAfter,
  mounts, privileged, capAdd, env, entrypoint. `options` values become all-caps
  environment variables. `installsAfter` is a soft ordering constraint.
  Feature install mechanics in DevPod: "parsing the devcontainer.json, extracting the
  'features' and appending them as build stages to the base Dockerfile. The container is
  then built, depending on the driver this could be docker, buildkit or kaniko".
  DevPod-specific devcontainer.json locations: ".devcontainer/devcontainer.json",
  ".devcontainer.json", "devcontainer.json" (and the user-level
  `devcontainer.user.json` file, which is what issue #1303 added).

  Sources: https://containers.dev/implementors/json_reference/,
  https://containers.dev/implementors/features/,
  https://devpod.sh/docs/developing-in-workspaces/devcontainer-json,
  loft-sh/devpod `docs/pages/how-it-works/building-workspaces.mdx`,
  https://github.com/loft-sh/devpod/issues/1303

---

## RAW MATERIAL: REMOTE TERMINAL AND REMOTE BROWSER ACCESS, EXACT VOCABULARY

  - The containerised dev environment is called a "workspace"; it lives on a "machine"
    created by a "provider"; a provider's implementation is a "driver"; the code is
    the "source"; the editor is the "IDE"; the DevPod process on the target is the
    "agent"; the secure link is the "tunnel"; the SSH endpoint is the "SSH server".
    Sources: https://devpod.sh/docs/how-it-works/overview,
    https://devpod.sh/docs/developing-in-workspaces/what-are-workspaces,
    https://devpod.sh/docs/managing-machines/what-are-machines,
    https://devpod.sh/docs/managing-providers/what-are-providers

  - Terminal:
    `devpod ssh [workspace-folder|workspace-name]` - "Starts a new ssh session to a
    workspace". Non-interactive: `devpod ssh my-workspace --command "echo Hello World"`.
    Plain SSH: DevPod writes an entry into ~/.ssh/config, so `ssh WORKSPACE_NAME.devpod`
    works, and "Any IDE supporting remote development over SSH can use that host".
    Fleet (desktop fleet manager) requires manually adding the SSH host
    `WORKSPACE_NAME.devpod`.
    Source: https://devpod.sh/docs/developing-in-workspaces/connect-to-a-workspace

  - IDE launch:
    `devpod up my-workspace --ide vscode` (needs the Remote SSH extension and the `code`
    CLI), `--ide openvscode` for VS Code in a browser, `--ide goland` for JetBrains,
    `--ide none` for no IDE. Per-IDE options: `--ide-option VERSION=v1.76.2`,
    `--ide-option VERSION=2022.3.3`.
    Global default: `devpod ide use vscode`; inspect with `devpod ide list` and
    `devpod ide options openvscode`.
    Source: https://devpod.sh/docs/developing-in-workspaces/connect-to-a-workspace

  - Port forwarding:
    devcontainer.json `forwardPorts` (array of numeric ports and `host:port` strings,
    default `[]`) and `portsAttributes` (object mapping a port, `host:port`, range or
    regex to `label`, `protocol`, `onAutoForward` (notify | openBrowser | openPreview |
    silent | ignore), `requireLocalPort`, `elevateIfNeeded`).
    DevPod-specific caveat: port forwarding relies on an active SSH session, so with
    `--ide none` you must keep `devpod ssh {workspace}` open.
    Sources: https://containers.dev/implementors/json_reference/,
    https://devpod.sh/docs/troubleshooting/troubleshooting

  - "Open Workspace" as a phrase: NOT used in the DevPod docs. The Desktop app uses
    the 'Open' button on a workspace row. The devcontainer spec itself uses
    "openVSCode" / "Open in VS Code" as the browser-IDE name.

  - Architecture chain, verbatim terms:
    Client/CLI -> Provider (wraps kubectl/docker/gcloud) -> Tunnel (AWS Instance
    Connect, Kubernetes control plane via kubectl) -> Agent (on machine and in
    container; port forwarding, credential forwarding, log streaming) -> SSH server
    ("using the STDIO of the secure tunnel") -> IDE.
    "Only one client version is installed, so no client/server version conflicts."
    Source: https://devpod.sh/docs/how-it-works/overview

---

## RAW MATERIAL: OPERATIONAL STATUS AND FAILED INSTALLS

  - Workspace status values (loft-sh/devpod `pkg/client/client.go`):
    StatusRunning  = "Running"
    StatusBusy     = "Busy"
    StatusStopped  = "Stopped"
    StatusNotFound = "NotFound"
    Machine status wording in the docs: "Machine '<name-of-machine>' is 'Running'" and
    "is 'Stopped, you can start it via 'devpod machine start <name-of-machine>'".
    Sources: loft-sh/devpod `pkg/client/client.go`,
    https://devpod.sh/docs/managing-machines/manage-machines

  - `devpod list` plain output columns (loft-sh/devpod `cmd/list.go`, `table.PrintTable`):
    Name | Source | Machine | Provider | IDE | Last Used | Age | Pro
    plus `--output json` and `--skip-pro`.
    `devpod machine list` columns: NAME | PROVIDER | AGE.
    Sources: loft-sh/devpod `cmd/list.go`,
    https://devpod.sh/docs/managing-machines/manage-machines

  - `devpod status` flags: `--container-status` (default true), `--output plain|json`,
    `--timeout 30s`. The timeout exists because status can be slow to retrieve.
    Source: loft-sh/devpod `cmd/status.go`

  - `devpod up` streaming logs: `devpod up` prints timestamped progress lines to
    stderr, e.g. "[23:21:50] info Creating devcontainer...",
    "[23:21:51] info devcontainer up: build image: get extended build info: fetch
    features: process feature ghcr.io/devcontainers/features/go:1: error getting
    credentials - err: exec: \"docker-credential-devpod\": executable file not found in
    $PATH", "[23:21:51] error Try enabling Debug mode under Settings to see a more
    verbose output", "[23:21:51] fatal run agent command: Process exited with status 1".
    Persisted logs afterwards: `devpod logs` ("Prints the workspace logs on the machine")
    and `devpod logs-daemon` ("Prints the daemon logs on the machine").
    Source: https://github.com/loft-sh/devpod/issues/1301, loft-sh/devpod `cmd/logs.go`,
    `cmd/logs_daemon.go`

  - Documented `devpod up` step sequence (the "phases" a UI would have to show):
    1 machine check ("DevPod checks if we need to create/start a machine")
    2 pull sources (fetch source code + devcontainer.json from git or local file)
    3 build workspace (agent builds the image via buildkit or kaniko)
    4 ssh to agent
    5 start devcontainer (agent runs `devpod agent workspace up` with the spec
      serialised as "workspace-info"; the agent drives the kube API server or the
      docker daemon)
    6 daemon + platform setup (activity daemon, optional pro platform access,
      optional credential pull)
    7 launch IDE
    Source: https://devpod.sh/docs/how-it-works/deploying-workspaces

  - Error surfaces by failure class:
    provider auth / registry credentials - a fatal "Process exited with status 1" with
      an inner "error getting credentials" line, no structured error object, no retry
      button. Issue #1301. Also #1857 (k8s OIDC), #447 (GCR push failed).
    image pull failure - appears as provider-level errors, e.g. "ImagePullBackOff |
    Pod already exists | Can't pull image" (#613), "Can not pull
    docker.io/library/devcontainer:latest" (#1206). Closed and old.
    image build failure - surfaces as the build log stream; a failing `postCreateCommand`
    leaves the workspace in a "broken" state with "no automatic retry or partial
    recovery" and logs not preserved (perun.au's operational write-up, third-party).
    agent failure - "Waiting for devpod agent to come up" (#1979, #1666), "fatal didn't
    receive a result back from agent" (#1235).
    source upload failure - `.devpodignore` not applied, upload continues anyway (#1885).

  - Rollback / retry: there is no rollback. The documented recovery is
    `devpod delete` then `devpod up` again, or `devpod up --recreate`
    ("If true will remove any existing containers and recreate them"), or
    `devpod up --reset`. In the Desktop app the equivalents are 'More Options' >
    'Rebuild' and 'More Options' > 'Reset'. `devpod delete --force` is the cleanup
    escape hatch when the provider is unreachable.
    Sources: loft-sh/devpod `cmd/up.go`, `cmd/delete.go`,
    https://devpod.sh/docs/developing-in-workspaces/create-a-workspace,
    https://devpod.sh/docs/developing-in-workspaces/delete-a-workspace

  - Third-party operational summary worth citing (blog, hands-on, not marketing):
    five failure patterns - provider auth token expiry leaving orphaned resources not
    visible in `devpod list`; `postCreateCommand` failure leaving a permanently
    "broken" workspace with no automatic retry and no preserved logs; Linux UID
    mismatch causing read-only mounts and "permission denied" saves; SSH tunnel
    instability after instance sleep; dotfiles clone failure silently skipping
    personalisation.
    URL: https://perun.au/insights/devpod-production

---

## URLS USED

First-party documentation:
  https://devpod.sh/docs
  https://devpod.sh/docs/developing-in-workspaces/what-are-workspaces
  https://devpod.sh/docs/developing-in-workspaces/create-a-workspace
  https://devpod.sh/docs/developing-in-workspaces/connect-to-a-workspace
  https://devpod.sh/docs/developing-in-workspaces/stop-a-workspace
  https://devpod.sh/docs/developing-in-workspaces/delete-a-workspace
  https://devpod.sh/docs/developing-in-workspaces/devcontainer-json
  https://devpod.sh/docs/developing-in-workspaces/prebuild-a-workspace
  https://devpod.sh/docs/developing-in-workspaces/inactivity-timeout
  https://devpod.sh/docs/managing-machines/what-are-machines
  https://devpod.sh/docs/managing-machines/manage-machines
  https://devpod.sh/docs/managing-providers/what-are-providers
  https://devpod.sh/docs/managing-providers/add-provider
  https://devpod.sh/docs/how-it-works/overview
  https://devpod.sh/docs/how-it-works/deploying-workspaces
  https://devpod.sh/docs/getting-started/install
  https://devpod.sh/docs/quickstart/devpod-cli
  https://devpod.sh/docs/getting-started/quickstart-vscode
  https://devpod.sh/docs/troubleshooting/
  https://devpod.sh/docs/troubleshooting/troubleshooting
  https://devpod.sh/docs/other-topics/mobile-support
  https://devpod.sh/docs/other-topics/telemetry

Repo and source (verified with gh api against loft-sh/devpod):
  https://github.com/loft-sh/devpod
  https://github.com/loft-sh/devpod/blob/main/cmd/root.go
  https://github.com/loft-sh/devpod/blob/main/cmd/up.go
  https://github.com/loft-sh/devpod/blob/main/cmd/delete.go
  https://github.com/loft-sh/devpod/blob/main/cmd/stop.go
  https://github.com/loft-sh/devpod/blob/main/cmd/list.go
  https://github.com/loft-sh/devpod/blob/main/cmd/status.go
  https://github.com/loft-sh/devpod/blob/main/cmd/export.go
  https://github.com/loft-sh/devpod/blob/main/cmd/logs.go
  https://github.com/loft-sh/devpod/blob/main/cmd/logs_daemon.go
  https://github.com/loft-sh/devpod/blob/main/cmd/troubleshoot.go
  https://github.com/loft-sh/devpod/blob/main/pkg/client/client.go
  https://github.com/loft-sh/devpod/blob/main/docs/pages/how-it-works/building-workspaces.mdx
  https://github.com/loft-sh/devpod/discussions
  https://github.com/loft-sh/devpod/discussions/1703

Dev Container spec:
  https://containers.dev/implementors/features/
  https://containers.dev/implementors/json_reference/

First-party issues (all opened against loft-sh/devpod):
  https://github.com/loft-sh/devpod/issues/1915   (Still Maintained? - closed, 13c, 30 thumbs)
  https://github.com/loft-sh/devpod/issues/1946   (Community Devpod - closed, 26c, 70 reactions)
  https://github.com/loft-sh/devpod/issues/1879   (host file ownership changed - open, 14c, 7 reactions)
  https://github.com/loft-sh/devpod/issues/1885   (.devpodignore ignored - open, 8c, 5 reactions)
  https://github.com/loft-sh/devpod/issues/904    (Features re-run on every restart - closed, 25c)
  https://github.com/loft-sh/devpod/issues/1187   (Neovim TUI broken by ProxyCommand - closed, 45c, 13 reactions)
  https://github.com/loft-sh/devpod/issues/1301   (docker-credential-devpod not found - closed, 33c)
  https://github.com/loft-sh/devpod/issues/1767   (AppImage blank window - open, 8c, 5 reactions)
  https://github.com/loft-sh/devpod/issues/1925   (re-initialise container on first stop/up cycle)
  https://github.com/loft-sh/devpod/issues/448    (rootless docker support - closed, 23c)
  https://github.com/loft-sh/devpod/issues/613    (ImagePullBackOff / can't pull image - closed)
  https://github.com/loft-sh/devpod/issues/1206   (can't pull devcontainer:latest - closed)
  https://github.com/loft-sh/devpod/issues/501    (can't pull dev_containers_feature_content_source - closed)
  https://github.com/loft-sh/devpod/issues/646    (Kubernetes provider broken in 0.3.5 - closed)
  https://github.com/loft-sh/devpod/issues/1584   (docker-compose devcontainer problem)
  https://github.com/loft-sh/devpod/issues/1664   (can't start container with docker compose)
  https://github.com/loft-sh/devpod/issues/1857   (Kubernetes no Auth Provider "oidc" - closed stale)
  https://github.com/loft-sh/devpod/issues/1850   (CrashLoop: sleep not found - closed)
  https://github.com/loft-sh/devpod/issues/1666   (Waiting for devpod agent to come up - closed)
  https://github.com/loft-sh/devpod/issues/1979   (build hangs: Waiting for devpod agent to come up)
  https://github.com/loft-sh/devpod/issues/1235   ("fatal didn't receive a result back from agent")
  https://github.com/loft-sh/devpod/issues/447    (Private registry GCR - failed to push - closed)
  https://github.com/loft-sh/devpod/issues/1942   (Bind mount mounted as root on Kubernetes - PR)
  https://github.com/loft-sh/devpod/issues/1303   (devcontainer.user.json support - closed, 33c)

Third-party issue:
  https://github.com/ddev/ddev/issues/7876   (DevPod cited as "pretty stale, with no stable release in almost a year")

Hacker News:
  https://news.ycombinator.com/item?id=35964590   (Show HN - 71 points, 31 comments)
  https://news.ycombinator.com/item?id=36409498   ("still early days ... doesn't run on my Mac")
  https://news.ycombinator.com/item?id=36407477   (665 points, 152 comments)
  https://news.ycombinator.com/item?id=36407929   ("client-only as a disadvantage")
  https://news.ycombinator.com/item?id=37936115   ("I hate it..." - SSH/CRLF, TUI editors)

Third-party write-up:
  https://perun.au/insights/devpod-production   (five failure patterns in production)

Reddit - surfaced in search results only, bodies NOT fetched (Reddit blocked by the fetch
tool; reddit JSON returns 403 and old.reddit redirects to login). No comment content is
claimed from these:
  https://www.reddit.com/r/programming/comments/13jdgqs/devpod_github_codespaces_but_opensource/
  https://www.reddit.com/r/devops/comments/13j9oaq/introducing_devpod_codespaces_but_open_source/
  https://www.reddit.com/r/docker/comments/13j9lkc/introducing_devpod/
  https://www.reddit.com/r/devops/comments/1d7csns/devpod_vs_vscode_devcontainer_extension/
  https://www.reddit.com/r/devops/comments/14eyrqk/devpod_like_codespaces_but_opensource/
  https://www.reddit.com/r/vscode/comments/13j990x/introducing_devpod_new_open_source_project_to/
  https://reddit.com/r/kubernetes/comments/1ehe230/gpu_not_scheduled_when_deploying_pods_with_devpod
