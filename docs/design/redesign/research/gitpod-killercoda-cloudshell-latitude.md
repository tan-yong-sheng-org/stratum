# Ephemeral sandbox UX research: Gitpod/Ona, Killercoda, Google Cloud Shell, DevPod, Latitude

Method: every quote below is verbatim from a primary source (official docs, official CLI reference, official GitHub doc source). Where a product does not publish a label, this file says "not documented" rather than guessing. Scope note: gitpod.io/docs now resolves to the "Gitpod Classic" docs hosted at ona.com; the current Ona product docs live at ona.com/docs. ASCII only.

## 1. Gitpod / Ona

Two distinct products share one URL space. Gitpod Classic is the legacy product (workspaces, prebuilds); Ona is the current product (projects, environments).

Creation form (current Ona product), step 1 project: "In the dashboard sidebar, select "Projects"", then "New Project", then the "repository selector", then the "project name" field, then at least one option under "environment classes" ("A project may contain up to 30 classes"), then "Create". Step 2: "Create Environment". There is no "New Workspace" form in the current product. (https://ona.com/docs/ona/create-first-project.md)

Project field labels: "Context URL" / "Repository Clone URL", "Dev Container path" (placeholder "Path to devcontainer configuration file"), "Tasks and services configuration path" ("Optional custom path to the tasks and services configuration file"), "Repository branch" (default: "Default branch checked out"). (https://ona.com/docs/ona/projects/overview.md)

Expiry / cleanup, four separate knobs:
- Auto-stop is a user preference, not a creation-form field. Account settings -> Preferences -> "Default auto-stop timeout", options "30 minutes", "1 hour", "3 hours", "8 hours", "Never"; unset default is a "30-minute auto-stop timeout". Organization cap is the "maximum auto-stop timeout" with values "30 minutes", "1 hour", "3 hours", "8 hours", "No max timeout". CLI: "--inactivity-timeout", and "0s" "requests that auto-stop is disabled". (https://ona.com/docs/ona/organizations/policies/environment-timeout.md)
- Hard cap: policy label "Maximum lifetime", values "1 hour, 8 hours, 1 day, 3 days, 1 week, 2 weeks, 1 month, or no maximum.", toggles "Strict enforcement" (default "Off") and "Force-stop" ("off by default"). "Ona checks for expired environments on an hourly schedule." Audit reason string: "requested environment stop: maximum lifetime exceeded". (https://ona.com/docs/ona/organizations/policies/environment-lifetime.md)
- Archive: policy "Archive inactive environments", values "1 day", "2 days", "3 days", "5 days", "1 week", "2 weeks", "4 weeks", "30 days"; Core is "Fixed at 3 days"; Enterprise is "3 days by default; configurable from 1-30 days". Auto-delete choices: "After 1 day", "After 2 days", "After 3 days", "After 4 days", "After 5 days", "After 1 week", "After 2 weeks", "After 4 weeks", "Never". (https://ona.com/docs/ona/organizations/policies/archive-timing.md and https://ona.com/docs/ona/environments/archive-auto-delete.md)
- Lifecycle verbs are published verbatim: "Create: start an environment from a project - choose a branch and environment class." / "Provision: Ona sets up compute, starts your Dev Container, and runs setup hooks." / "Work: you or an agent connect and start developing." / "Stop: storage persists so you can resume later." / "Archive: after inactivity, Ona archives and can auto-delete the environment." (https://ona.com/docs/ona/environments/overview.md)

Ephemeral vs persistent: the current product is persistent until timeout, not ephemeral on close. The word "ephemeral" survives only in the legacy text: "opening a new workspace is effortless-allowing you to fully embrace ephemeral development environments." (https://ona.com/docs/classic/user/configure/workspaces.md)

Prebuild wording: "Prebuilds reduce environment startup times by pre-executing Dev Container lifecycle commands and tasks." "When you create an environment, Ona uses a prebuild if one is available." Matching rules: "Matches your environment class (CPU, memory, storage)" and "Uses the most recent successful prebuild." Labels: "Prebuilds", "Prebuild tasks", "Prebuild executor", "Configure prebuilds for your project", "View and manage prebuilds". (https://ona.com/docs/ona/projects/prebuilds.md)
Legacy FAQ, question verbatim: "Where has the `Create Workspace` button gone?" Answer verbatim: "The `Create Workspace` from prebuild button has been removed from prebuild detail pages." Also on that page: "Start Debug Workspace", "Rerun prebuild". (https://ona.com/docs/classic/user/configure/repositories/prebuilds.md)

Editors: exact names "VS Code", "VS Code Browser", "Cursor", "Windsurf", "JetBrains", "Zed"; connection types "SSH via extension", "Browser", "Toolbox plugin", "SSH (manual)". "Most editors support one-click open from the dashboard." "Click the Open button and you're connected." Default editor: not documented. Manual path: "Run `ona env ssh-config` to set up your local SSH configuration", then "connect using the environment's SSH host (`<environment-id>.ona.environment`)". (https://ona.com/docs/ona/editors/overview.md)

What the UI never shows: no container ID, no node, no internal IP, no CPU/arch detail. The only machine facts surfaced are the environment class (CPU/memory/storage) used to pick a prebuild.
How a sandbox is stopped: auto-stop timeout or maximum lifetime policy; manual stop exists but the label is not documented.
How the user knows it is live: the dashboard environment list and the editor "Open" button; no status badge documented.
Nav: sidebar item "Projects" is documented; the full dashboard sidebar is not documented.
Connection/authorization: Enterprise organization membership with project-creation permission, at least one runner, and a GitHub or GitLab repository URL. Source-control integrations listed as GitHub, GitLab, Bitbucket Cloud, Azure DevOps (https://ona.com/docs/llms.txt).
Failure text: only the audit reason quoted above; quota, image pull, and region errors are not documented.
Empty state / presets: environment classes per project (up to 30) plus prebuilds are the presets. Where a shell appears: not documented on the fetched pages (the editor is the surface).

## 2. Killercoda

What the user creates: a "scenario" (authored from a GitHub repo) or a "Playground" (empty base). Top-nav labels: "Playgrounds", "CKA Certification", "CKAD Certification", "CKS Certification", "CKNE Certification", "CNPE Certification", "ICA Certification", "LFCS Certification", "Examples", "Popular". Footer: "About", "Explore", "Creators", "Students", "Contribute", "FAQ", "Pricing", "Teams", "Support". (https://killercoda.com/)
Playground definition, verbatim: "Playgrounds have no tasks or questions and can be used to work on things from scratch." (https://killercoda.com/playgrounds)
Expiry, verbatim (FAQ question "How does the hourly access limit work?"): "If you open any scenario then you can use it for one hour max, after which the environment of the scenario is deleted." "Then you can reload your browser tab to get a new environment which you can use for one hour." "This one hour limit is raised to four hours with a paid membership." (https://killercoda.com/faq)
Cleanup, verbatim (FAQ question "How secure are Killercoda environments?"): "All environments are ephemeral, isolated from each other, and deleted once the browser tab is closed." Same page.
Tier differences, verbatim: FREE allows all scenarios "as much as you want (excluding Courses)"; PLUS gives "Use scenarios for up to 4 hours instead of just one", "Open up to 3 scenarios at the same time", "Open CKS and Playgrounds in the Remote Desktop", "Faster load times and skip queues"; COURSE adds "Access the Scenario Courses: CKA, CKAD, CNPE and CKNE." (https://killercoda.com/faq)
Scenario authoring, verbatim: "Add a Github repository to your Killercoda profile", "Every push into the repository and specified branch will update the Killercoda scenarios", "Write for example JSON, Markdown and Bash." Scenario file "index.json" fields: "title", "backend", "imageid", "interface", "layout", "steps", "details", "intro", "finish", "verify", "assets". Verification: "Verification scripts validate whether a user has completed a step correctly." "When the user clicks the CHECK button, the script runs automatically." "It passes if it exits with code 0." Sharing control: "Share with my AI agent". (https://killercoda.com/creators)
Primary button label that starts a scenario or playground: not captured (site is a JS app; no static source available).
What the UI never shows: no container ID, no machine type, no region, no IP, no node.
How a sandbox is stopped: automatic on browser tab close, plus a hard 1-hour (4-hour paid) cap. No manual stop button documented.
How the user knows it is live: the running scenario page itself, with the terminal and its "CHECK" button. No status badge documented.
Connection/authorization: account plus membership tier (FREE / PLUS / COURSE); creators link a GitHub repository. No API key documented.
Failure text: not documented.

## 3. Google Cloud Shell

Activation CTA, verbatim: "Activate Cloud Shell" appears "at the top of the Google Cloud console"; the editor is opened with "Open Editor", the shell with "Open terminal"; URLs "ide.cloud.google.com" and "shell.cloud.google.com". (https://docs.cloud.google.com/shell/docs/using-cloud-shell.md.txt and https://docs.cloud.google.com/shell/docs/launching-cloud-shell-editor.md.txt)
Fixed lifetime, verbatim: "Cloud Shell provisions an ephemeral Compute Engine virtual machine running Debian-based Linux". "Cloud Shell provisions 5 GB of free persistent disk storage" mounted as your `$HOME` directory on the virtual machine instance, and it "does not time out on inactivity". "after an hour of inactivity, your session terminates and its VM is discarded". (https://docs.cloud.google.com/shell/docs/how-cloud-shell-works.md.txt)
Limits, verbatim: "Cloud Shell sessions are capped at 12 hours, after which sessions automatically terminate." "Non-interactive sessions are ended automatically after 40 minutes." "terminates if your session is inactive for 40 minutes". "The default weekly Cloud Shell quota is 50 hours. This quota resets every 7 days." "if you don't access Cloud Shell for 120 days, Cloud Shell automatically deletes your `$HOME` directory". "After the instance is terminated, any modifications that you made outside your `$HOME` directory are lost." (https://docs.cloud.google.com/shell/docs/limitations)
Where the shell appears: the Cloud Shell Editor. Tab label "Terminal", action "Terminal" > "New Terminal"; "The editor opens above the Cloud Shell terminal window."; the activity bar toggles "the editor and the Cloud Shell window"; "Cloud Shell uses `tmux`" so the session persists across browser tab sessions. (https://docs.cloud.google.com/shell/docs/editor-overview.md.txt and https://docs.cloud.google.com/shell/docs/configuring-cloud-shell.md.txt)
Machine types: not documented on the pages fetched (e2-micro and e2-standard did not appear).
CLI, verbatim: "gcloud cloud-shell", subcommands "get-mount-command" (deprecated), "scp", "ssh"; syntax "gcloud cloud-shell [COMMAND] [GCLOUD_WIDE_FLAG ...]". (https://docs.cloud.google.com/sdk/gcloud/reference/cloud-shell)
What the UI never shows: no VM name, no instance ID, no node, no internal IP, no CPU/arch. The 5 GB quota is the only machine fact shown.
How a sandbox is stopped: fully automatic. No user-facing stop button.
How the user knows it is live: the console Cloud Shell panel and the editor tab. No status badge.
Connection/authorization: Google Cloud account; the gcloud CLI uses ambient gcloud credentials.
Failure text: not documented.

## 4. DevPod

Create command, verbatim: "devpod up github.com/microsoft/vscode-remote-try-node". Sources: "A workspace can be created from a git repository, a local path or a docker container (e.g. `golang:latest`)." (https://devpod.sh/docs/developing-in-workspaces/create-a-workspace)
Desktop app, verbatim: "Enter the git repository you want to work on or select a local folder." The button is "Create Workspace" and it "call the CLI command `devpod up REPOSITORY`"; a setting reads "The ide to open after successfully creating this workspace. Can be changed later." (same page)
IDE flags, verbatim: "--ide openvscode", "--ide vscode", "--ide none"; "If you have selected an IDE it should popup automatically. If not, you can connect to the workspace manually:" (https://devpod.sh/docs/getting-started/quickstart-devpod-cli)
Connection, verbatim: "Upon successful creation, DevPod will make the development container available through the ssh host `WORKSPACE_NAME.devpod`." and "ssh MY_WORKSPACE_NAME.devpod". (both pages)
Template / stack concept, verbatim: "A workspace is defined through a `devcontainer.json`. If DevPod can't find one, it will automatically try to guess the programming language of your project and provide a fitting template." A "Stacks" concept is not documented on the pages fetched; the only "stack" string on the provider page is the STACKIT provider link. (https://devpod.sh/docs/managing-providers/add-provider)
Rebuild / reset, verbatim: "devpod up my-workspace --recreate" keeps only project path and mounted volumes, "All other changes made in the container will be lost."; "--reset" gives "When recreating a workspace, no changes will be preserved!" (same page)
Stop / delete, verbatim: "devpod machine list"; "devpod machine status <name-of-machine>"; "devpod machine ssh <name-of-machine>" ("This will open a full ssh session to the machine."); "devpod machine stop <name-of-machine>"; "devpod machine delete <name-of-machine>" with the warning "this is non-reversible, all the workspace containers, and data will be lost after deletion." (https://devpod.sh/docs/managing-machines/manage-machines)
Providers, verbatim: "devpod provider add docker", the "--name" flag for "multiple providers of the same type with different options", and "You can also specify the URL to the `provider.yaml` file". (https://devpod.sh/docs/managing-providers/add-provider)
Docs nav labels: "What is DevPod?", "Getting Started", "Developing in a Workspace", "Managing your Machines", "Managing your Providers", "Architecture", "Tutorials", "Developing Providers", "Troubleshooting", "Other topics", "OSS Licenses", "Open Sourced by Loft". (https://devpod.sh/docs/)
Expiry: none. No TTL, no auto-stop, no countdown anywhere in the CLI reference or docs pages fetched. DevPod is the persistent end of this spectrum: stop and delete are explicit commands.
What the UI never shows: no CPU/arch by default (it is provider-defined), but the SSH host name embeds the workspace name, and the desktop app lists provider and machine state.
Connection/authorization: "devpod provider add <provider>" with provider credentials in the environment or a provider.yaml, plus git auth for the repository.
Failure text: not documented.
Redirect note: devpod.io redirects to unibtc.me/docs, which redirects to github.com/uniibu; the canonical docs are devpod.sh.

## 5. Latitude

Product identity: latitude.so/docs returns 404. The product is latitude.sh (bare metal, cloud VMs, and a sandbox API).

Sandbox create, API only (no published form): "POST https://api.latitude.sh/sandboxes" with a Bearer token; required attribute "project_id" ("ID of the project that owns the sandbox"); optional "name" ("Generated when omitted"), "image" ("Container image to run. Defaults to the Latitude sandbox image when omitted"), "environment" ("Environment variables set in the sandbox"); type "sandboxes"; status "Lifecycle phase reported by the sandbox runtime (e.g. provisioning, ready, error, deleting, unknown)". There is no TTL or lifetime field, and no expiry is documented. (https://www.latitude.sh/docs/api-reference/create-sandbox.md)
VM create flow, verbatim: "Log in to the dashboard, select a project, navigate to Virtual machines in the sidebar and click Create instance." Then choose a configuration and location, an OS from "the available distributions and versions", "hourly or monthly" billing, deploy "1-5" instances, "All instances deploy in parallel." Names are "auto-generated based on your plan and location (e.g., `cpu-vm-ash-1`)". (https://www.latitude.sh/docs/vms/virtual-machines.md)
Stop vs delete, verbatim: "Shutting down a virtual machine does not pause billing. To avoid charges, you have to delete the instance instead." Delete flow: "Click Actions > Delete and confirm the deletion." No ephemeral behaviour is documented.
Connection, verbatim: "Use the username, password, and public IP provided to connect via SSH." "The default SSH port is 22." "Root access is disabled, so log in with the provided username and use sudo to switch to root if needed." SFTP: not documented.
Dashboard nav, verbatim: "Search", "Projects", "Activity", "Usage & billing", "Settings", "Support", "Documentation", "Changelog"; inside a project: "Compute", "Network", "Storage", "Interconnection"; command menu "Search across projects, servers, and settings from one place." ("Command+K"); topbar "Team switcher", "Feedback", "Notifications", "Add"; add menu "Create Metal", "Create GPU", "Add SSH Key", "Invite member". (https://www.latitude.sh/docs/dashboard/overview.md)
What the UI never shows: no container ID and no node. This is the one product in the set that deliberately surfaces low-level facts: public IP, username, generated password, SSH port, and plan vCPU/RAM/disk.
How the user knows it is live: instance status, project resource counts, and "the spend and days left in the current billing cycle".
Failure text: the sandbox status value "error" is the only published failure signal.

## 6. GitHub Codespaces (cross-check, for parity)

Creation fields, verbatim: "Repository", "Branch", "Dev container configuration", "Machine type", "Region"; buttons "Create codespace", "New with options", "Open in a codespace"; template gallery button "Use this template". (https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository)
Machine type default: "By default the machine type with the lowest valid resources is used when you create a codespace." Range "from 2 cores, 8 GB RAM, and 32 GB storage, up to 32 cores, 128 GB RAM, and 128 GB storage"; menu "Change machine type", confirm "Update codespace".
Idle timeout: setting "Default idle timeout"; "By default this period is 30 minutes"; "The time must be between 5 minutes and 240 minutes (4 hours)."; "Regardless of your idle timeout setting, a codespace has a maximum lifetime of 12 hours." (raw source: github/docs content/codespaces/setting-your-user-preferences/setting-your-timeout-period-for-github-codespaces.md)
Retention: "Default retention period"; "By default, inactive codespaces are deleted after 30 days"; the list shows "Expiring in 4 days"; action "Keep codespace"; tooltip "Expires 1 month (43,200 minutes) after shutdown." (raw source: github/docs content/codespaces/setting-your-user-preferences/configuring-automatic-deletion-of-your-codespaces.md)
Region: "Set automatically" or "Set manually"; "By default, your region is set automatically, based on your location." (raw source: github/docs content/codespaces/setting-your-user-preferences/setting-your-default-region-for-github-codespaces.md)
Stop vs delete: row menu item "Stop codespace", VS Code command "Codespaces: Stop Codespace", connect command "Codespaces: Connect to Codespace"; delete action "Delete"; "If you have unsaved changes, you'll be prompted to confirm deletion."
Nav: "Your codespaces" at github.com/codespaces, reached through the global nav item "Codespaces".
Sibling files codespaces.md and devpod.md in this folder carry the deep dives.

## Design takeaways for Stratum

- Expiry is expressed as a settings-level policy in every product except Killercoda, which hard-codes it. None of the six expose a TTL field on the creation form.
- The strongest "ephemeral" promise in the set is Killercoda's one-liner: "All environments are ephemeral, isolated from each other, and deleted once the browser tab is closed." Gitpod Classic is the only product whose docs use the word "ephemeral" for its creation flow.
- Nobody shows container IDs, node names, or internal IPs. Latitude is the outlier that shows public IP, credentials, and plan specs.
- Only DevPod exposes stop and delete as explicit named commands; everywhere else stop is a timeout and delete is a retention policy.

## URLs actually fetched

- https://ona.com/docs/llms.txt - Ona docs index, page titles
- https://ona.com/docs/ona/getting-started.md - Ona entry point
- https://ona.com/docs/ona/create-first-project.md - New Project, Create Environment
- https://ona.com/docs/ona/projects/overview.md - Project field labels
- https://ona.com/docs/ona/projects/prebuilds.md - Prebuild wording, matching rules
- https://ona.com/docs/ona/environments/overview.md - Lifecycle verbs
- https://ona.com/docs/ona/environments/archive-auto-delete.md - Archive and auto-delete options
- https://ona.com/docs/ona/editors/overview.md - Editor names, SSH host format
- https://ona.com/docs/ona/organizations/policies/environment-timeout.md - Auto-stop timeout values
- https://ona.com/docs/ona/organizations/policies/environment-lifetime.md - Maximum lifetime values
- https://ona.com/docs/ona/organizations/policies/archive-timing.md - Archive inactive environments values
- https://ona.com/docs/ona/organizations/policies/environment-creation.md - Only admins can start from scratch
- https://ona.com/docs/classic/user/configure/workspaces.md - Legacy ephemeral wording, gp init
- https://ona.com/docs/classic/user/configure/repositories/prebuilds.md - Create Workspace button FAQ
- https://killercoda.com/ - Top nav labels
- https://killercoda.com/playgrounds - Playground definition
- https://killercoda.com/faq - One-hour limit, ephemeral on tab close
- https://killercoda.com/creators - Scenario authoring, index.json fields
- https://docs.cloud.google.com/shell/docs - Cloud Shell docs index
- https://docs.cloud.google.com/shell/docs/how-cloud-shell-works.md.txt - Ephemeral VM, 5 GB
- https://docs.cloud.google.com/shell/docs/limitations - 12-hour cap, 40-minute inactivity
- https://docs.cloud.google.com/shell/docs/using-cloud-shell.md.txt - Activate Cloud Shell button
- https://docs.cloud.google.com/shell/docs/launching-cloud-shell-editor.md.txt - Open Editor, Open terminal
- https://docs.cloud.google.com/shell/docs/editor-overview.md.txt - Terminal tab placement
- https://docs.cloud.google.com/shell/docs/configuring-cloud-shell.md.txt - tmux persistence
- https://docs.cloud.google.com/sdk/gcloud/reference/cloud-shell - gcloud cloud-shell subcommands
- https://devpod.sh/docs/ - Docs sidebar labels
- https://devpod.sh/docs/developing-in-workspaces/create-a-workspace - devpod up, desktop app
- https://devpod.sh/docs/getting-started/quickstart-devpod-cli - IDE flags, ssh host
- https://devpod.sh/docs/managing-machines/manage-machines - machine stop, delete, ssh
- https://devpod.sh/docs/managing-providers/add-provider - provider add, provider.yaml
- https://www.latitude.sh/docs/llms.txt - Latitude docs index
- https://www.latitude.sh/docs/api-reference/create-sandbox.md - Sandbox create fields, status values
- https://www.latitude.sh/docs/vms/virtual-machines.md - Create instance flow, billing
- https://www.latitude.sh/docs/dashboard/overview.md - Dashboard nav labels
- https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository - Create codespace form
- https://docs.github.com/en/codespaces/customizing-your-codespace/changing-the-machine-type-for-your-codespace - Machine type default
- https://docs.github.com/en/codespaces/about-codespaces/understanding-the-codespace-lifecycle - Lifecycle, 12 hours, 30 days
- raw.githubusercontent.com/github/docs/main/content/codespaces/setting-your-user-preferences/setting-your-timeout-period-for-github-codespaces.md - Default idle timeout
- raw.githubusercontent.com/github/docs/main/content/codespaces/setting-your-user-preferences/configuring-automatic-deletion-of-your-codespaces.md - Default retention period
- raw.githubusercontent.com/github/docs/main/content/codespaces/setting-your-user-preferences/setting-your-default-region-for-github-codespaces.md - Set automatically, Set manually
- raw.githubusercontent.com/github/docs/main/content/codespaces/developing-in-a-codespace/stopping-and-starting-a-codespace.md - Stop codespace menu
- raw.githubusercontent.com/github/docs/main/content/codespaces/developing-in-a-codespace/deleting-a-codespace.md - Delete confirmation
- raw.githubusercontent.com/github/docs/main/content/codespaces/developing-in-a-codespace/creating-a-codespace-from-a-template.md - Use this template
- raw.githubusercontent.com/github/docs/main/content/codespaces/about-codespaces/what-are-codespaces.md - Machine type range
- raw.githubusercontent.com/github/docs/main/data/reusables/codespaces/navigate-to-codespaces-page.md - Your codespaces page
- raw.githubusercontent.com/github/docs/main/data/reusables/codespaces/you-can-see-all-your-codespaces.md - Codespaces nav item
- raw.githubusercontent.com/github/docs/main/data/reusables/codespaces/use-this-template.md - Open in a codespace
- raw.githubusercontent.com/github/docs/main/data/reusables/codespaces/permanent-codespace-names.md - codespace URL naming
- https://gitpod.io/docs/configure/workspaces - Gitpod Classic workspaces page
- https://gitpod.io/docs/dashboard - Gitpod Classic dashboard page
- https://gitpod.io/new - Gitpod New Workspace page
- https://gitpod.io/docs/faq - Gitpod FAQ page
