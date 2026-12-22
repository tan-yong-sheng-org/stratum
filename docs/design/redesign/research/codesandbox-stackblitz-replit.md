# Ephemeral sandbox UX research: CodeSandbox, StackBlitz, Replit

Scope for Stratum's UI redesign. All facts below are quoted from primary sources
(official docs, official docs source repos, official UI screenshots, official support sites).
Where the docs are silent the entry says "not documented".

---

## 1. CodeSandbox

Two distinct products exist and are documented separately:
Devboxes (run in a VM/microVM, "Previously known as Cloud Sandboxes") and
Sandboxes (browser resources). A third bucket, "Legacy Sandboxes", is deprecated
browser sandboxes. The docs nav (`learn/_meta.json`) lists:
"Repositories", "Devboxes", "AI", "Environment", "Integrations" | "Sandboxes",
"Legacy Sandboxes" | "Plans", "Credits & Usage", "Access" | "CodeSandbox CI",
"Discover Page".

### Creation form (exact)

There is NO form. The creation surface is a template browser modal titled
`Create Devbox` (screenshot: official docs asset `dashboard-devbox-modal.png`).

- Search field placeholder: `Search templates` (with a `/` shortcut badge)
- Sidebar entries, in order: `Featured templates`, `All templates`,
  `Workspace templates`, `Import template`, `Official templates`,
  `Frontend Frameworks`, `Backend Frameworks`, `Docker`, `Languages`
- Main pane sections: `Recently used`, `Popular` (and `Workspace templates`
  when that tab is selected)
- Each card shows template name + owner, e.g. `React` / `CodeSandbox`,
  `React (Vite + TS)` / `CodeSandbox`, `Vanilla` / `CodeSandbox`,
  `SQLite3 Sequelize Example ...` / `CodeSandbox`, `Next.js`, `Remix`,
  `Vue (Vite)`, `Angular`, `Docker`
- Footer: `There's even more` / `Browse more than 3 million community-made
  templates on our Discover page.`
- There is no primary submit button. "Templates are automatically forked when you
  select them, so you can edit and begin creating your own sandbox."
- Doc entry point: "open the `Create` Modal (https://codesandbox.io/d/)".

### Post-creation settings (Devbox Info pane, exact labels)

Official screenshot `devbox-info-pane.png` shows a tab named `Devbox Info` with:
`Title:`, `Description:`, `Privacy:` (dropdown showing `Public`),
a checkbox `Frozen (reload the page to take effect)`, a checkbox `Template`,
and `Icon`.

Doc instruction: "Click the chevron on the right side of your Devbox's name at the
top of the screen; click _Edit info_ and then change the drop-down next to
_Privacy_."

### Defaults (exact)

- Privacy: "For this reason, Devboxes are created as private by default." Browser
  Sandboxes: "By default, Sandboxes are created as public." Both defaults are
  overridable in the workspace portal `Permissions` tab.
- Template privacy: "Private and Unlisted Templates are only available for Pro
  subscribers."
- VM size: "By default, all Devboxes and repositories will run on Micro."
  Published tier table (columns exactly "VM size | Credits / hour | Cost / hour |
  CPU | RAM"): Nano 10 credits $0.18 2 cores 4 GB; Micro 20 credits $0.36 4 cores
  8 GB; Small 40 credits $0.72 8 cores 16 GB; Medium 80 credits $1.44 16 cores
  32 GB; Large 160 credits $2.88 32 cores 64 GB; XLarge 320 credits $5.76 64
  cores 128 GB. Workspace default is changed on the VM `settings` page
  (https://codesandbox.io/t/vm_settings). "Credits are priced at $0.018 each."
  Free plan gets 400 credits/month, Pro base 1000 credits/month.
- Credits apply to VMs only: "Sandboxes do not run on VMs, so any time spent on
  a Sandbox will not count toward your credit spend."
- SDK defaults (API surface only): privacy `public-hosts`; `hibernationTimeoutSeconds`
  example value `300`; `VMTier.Micro`.

### Primary button labels

`Create Devbox` (modal title, no submit button), `Import template` (sidebar tab),
`Make Devbox a Template` (dashboard right-click), `Deploy with Vercel` / `Deploy`
(legacy browser sandboxes only).

### Expiry / cleanup / auto-stop

- No TTL or "auto-stop" field exists in the UI - not documented.
- Manual stop is `Hibernate VM`: "Click the CodeSandbox icon at the top left.
  Click 'Hibernate VM'." Hibernating suspends the VM so credits stop accruing.
- SDK-only lifecycle: `hibernationTimeoutSeconds` (recommended `86400` with
  `automaticWakeupConfig` false), "Hibernated Sandboxes are stored on disk for
  up to 7 days", resume "typically within 0.5-2 seconds".
- Templates: "Once a Devbox is in a template state, it cannot be edited."

### What the UI never shows

No container ID, no VM name, no node, no internal IP, no CPU architecture. The
Devbox Info pane exposes only Title, Description, Privacy, Frozen, Template,
Icon. Capacity is expressed as a named tier, and the credits page does publish
CPU cores and RAM per tier, but never an instance identity, an address, or the
architecture. CPU and memory can be set arbitrarily through the SDK
(`VMTier.fromSpecs({ cpu: 4, memGiB: 8 })`), i.e. the console shows a menu of
sizes while the API allows anything.

### Stop / live state / shell

- Live state: no "RUNNING" badge is documented. Presence of a running VM is
  implied by the bottom `Tasks and Terminals` panel and by preview tasks.
- Shell location: "You can find all terminals listed at the right of the 'Tasks
  and Terminals' panel, shown at the bottom of the editor. When you click a listed
  terminal, it will automatically open the _TERMINAL_ tab at the bottom of the
  editor". Three kinds: native, task, shared. Shared terminals live in the
  `DevTools` panel.
- Restart label changes by context: "selecting `Restart Branch` in the main
  menu. If you are in a Devbox, the option will read `Restart Sandbox`."
- Live sharing: `Share` (top right of editor) -> `Go live` -> live session URL.
  Invite permissions are `Read-only` or `Editor`.

### Navigation / deploy

- Dashboard collections include `Templates`, `Drafts`, and the "Collections"
  model. Docs mention dragging a Devbox into `Templates`.
  Empty-state rule: "The Templates folder will only appear once you have
  created your first custom template."
- Deploy (legacy browser sandboxes only): "Note: Currently only available for
  Browser Sandboxes". Entry point: "click on the Deployment menu, which is the
  rocket icon in left-hand activity bar in the editor". Buttons:
  `Deploy with Vercel`, `Deploy` (Netlify). Vercel auth: Preferences menu ->
  `Integrations` tab -> log into Vercel.

### Auth / failure / onboarding

- Auth: CodeSandbox account plus a workspace; workspace admin grants AI and
  permissions via the workspace portal (`https://codesandbox.io/t/permissions`).
  GitHub connection is via the GitHub App integration. The SDK uses an API key:
  "create an API key at https://codesandbox.io/t/api ... Expose it as
  `CSB_API_KEY`".
- Failure text (exact): "The VM will become frozen if the workspace does not have
  enough available credits to run a VM." Causes: "you are on a Free workspace and
  have run out of credits"; "you are on a Pro workspace but your credit spend has
  hit the spending limit." The UI label is the `Frozen` checkbox in Devbox Info.
- Onboarding: default `Featured templates` tab, `Recently used` section, "More
  than 3 million community-made templates on our Discover page", and the
  `Import template` tab.
- AI: docs section `AI` contains only `Codeium` and `Getting Started`. "All
  CodeSandbox AI tools are available to Free and Pro users. To enable these
  features, admins need to grant permissions in the workspace settings." A
  newer standalone "CodeSandbox AI" agent product is not documented in the docs
  repo - not documented.

---

## 2. StackBlitz

StackBlitz runs the Node.js environment inside the browser tab, so there is no
remote machine to create. "There are two underlying compute environments that can
be used to power a StackBlitz project: EngineBlock or WebContainers." The docs
explicitly keep these out of the product UI: "The compute environments being
discussed on this page refer to the behind the scenes tech powering the project
and NOT the editor/visual user interface."

### Creation form (exact)

No form. The dashboard has a `New Project` button: "To see a list of available
project starters, click on the 'New Project' button: Next, you will see a modal
with the available project starters". Categories in that modal: `Popular`,
`Frontend`, `Fullstack`.

- Import from GitHub (URL-driven, no form): "adding the username and repository
  name to the URL like so: stackblitz.com/github/{GH_USERNAME}/{REPOSITORY_NAME}",
  optionally ".../github/{GH_USERNAME}/{REPOSITORY_NAME}/tree/{TAG|BRANCH|COMMIT}".
- Dashboard path: "click on the 'Open GitHub repository' button on your
  dashboard: Next, you will see a modal prompting you to provide a GitHub
  repository URL: After you provide the URL, click on the 'Open repository'
  button, which will redirect you to Codeflow IDE".
- Upload: "drag and drop any files or a folder you want to import".
- Preset domains: nextjs.new, vite.new, astro.new, nuxt.new, remix.new,
  react.new, node.new, sveltekit.new, qwik.new, storybook.new, workers.new/typescript
  and more (the ".new domains" list).
- Sidebar items on the dashboard: `Projects`, `Repositories`, `Collections`.

### Defaults / expiry / stop

- No TTL, no expiry, no auto-stop. The environment lives in the browser tab.
  "There's no greater buzzkill than having to fiddle with the deployment and
  build tools config before you can start coding." Nothing to clean up - not
  documented, and by construction there is no remote lifecycle.
- Stop: closing the tab or navigating away. No stop button is documented.

### What the UI never shows

No VM name, no node, no internal IP, no CPU/arch, and not even the name of the
compute environment (EngineBlock vs WebContainers) in the editor. The only
runtime-adjacent surface is `Ports in use` in the Activity Bar, and it is
labelled "Ports in use (WebContainers projects only)".

### Live state / shell

- Activity Bar views, exact: `Project`, `Search`, `Firebase` (EngineBlock
  projects only), `Ports in use` (WebContainers projects only), `Settings`.
- Preview: "It is like a mini browser inside your browser: it includes an
  address bar which displays the URL of your app, the actual app (rendered inside
  an iframe)". Buttons: `Open in New Window`, `Save`, `Fork`, `Share`, plus a
  `commit` button when the project is connected to GitHub.
- Terminal: a bottom `Terminal` panel - "the terminal is only available in the
  WebContainers projects. The Terminal allows you to run commands, such as ls,
  mkdir, npm start, node index.js".
- Console: "In the EngineBlock projects the Preview includes a Console. The
  Console outputs JavaScript errors and messages from console.log methods".

### Navigation / auth / failure

- Docs top nav: `Guides`, `Codeflow`, `API`, `WebContainers`, `Teams`,
  `Enterprise`; account actions `Sign in`, `Get started`.
- Auth: GitHub connection for import and for the commit button; an account is
  needed to save, fork and share to your dashboard.
- Failure text (exact): "Cannot load native addon because loading addons is
  disabled"; "npm install might now fail on your project with an error saying
  code ERESOLVE or Conflicting peer dependency"; "it is not possible to install
  your own Service Worker with WebContainer as our own Service Worker is used as
  a core component of the networking stack."
- Empty state: the `New Project` modal itself; plus "If you are not logged in,
  scroll down a bit to find a list of starter projects to choose from".

### bolt.new (StackBlitz's AI product)

Prompt-first, no form. The homepage is a prompt box: "Press Enter or click the
blue arrow icon to submit". Account entry: "Sign in or sign up (Google, GitHub,
or email: no credit card required)". Two agents: "the Standard agent is suited
to most development tasks and is available on all plans. The Max agent has
deeper reasoning for complex tasks and requires a paid plan." Optional
`Plan mode` ("Chat with Bolt to build a plan before Bolt starts generating
code"). Lifecycle stages, exact: `Design and plan` ->
`Start building: first prompt` -> `Iterate: more prompting` -> `Deploy`.
Token-based quota; `Bolt Cloud` handles hosting and publishing.

---

## 3. Replit

Terminology has shifted twice: "Repl" -> "Replit App" -> "Project". The docs
still use the word sandbox for the running dev machine: "a **sandbox** is a
running development machine created from it"; "Use **Preview** to try the app
running in your sandbox"; "Select **Files** in the sidebar to browse the
sandbox's filesystem".

### Creation form (exact)

There is no form. The Project Editor is prompt-first: a prompt box ("Type what
you want to build into the prompt box"), attachments (`Add attachment`,
`Start voice input`), a `Start` control, and a project-type carousel
("web app, mobile app, slides, design, and more") with `Previous` / `Next`.
"Replit handles the rest."

### Defaults

- Agent modes, exact: `Free Mode`, `Power Mode`, `Max Mode`. "Economy Mode is no
  longer available. Power Mode replaces it at the same price." In Power or Max,
  `Auto` lets Replit pick a model. "Start with Free Mode for no-cost work."
- Credit unit: monthly credits plus "one-time free Replit checkpoints".
  "Core subscribers: Monthly credits", "Pro subscribers: Tiered monthly credits
  with rollover for two months". Credits "cover Replit AI work and other Replit
  cloud services like published apps, storage, and databases".
- Deployment type default: "**Autoscale** is the default and recommended choice".

### Expiry / cleanup / auto-stop

- Publishing is called "Publishing": "The action of making your app live is
  called 'Publishing'."
- Autoscale: "Adds servers when busy, scales to zero when idle ... You pay while
  requests are being served."
- Reserved VM: "One dedicated server that never sleeps" (fixed monthly cost).
- Scheduled: "Runs a command on a schedule, then stops" (billed per run).
- Static: "Serves files from a cached cloud server, no backend".
- Dev sandbox idle shutdown in the editor: not documented.
- Preview URL is explicitly temporary: "The preview URL is private by default,
  temporary, and intended for development-it is not the link to distribute
  publicly." A banner points to publishing.

### What the UI never shows

No container ID, no VM name, no node, no internal IP, no CPU/arch. Infrastructure
is referred to only by cloud and region: "Replit's infrastructure is backed by
Google Cloud Platform (GCP). All published apps are hosted in the United States.
Enterprise customers can contact sales to request their published apps to be
hosted in the European Union instead." Sizing is expressed as deployment type,
not specs. Environment detail is limited to "the environment name, base image,
and configuration".

### Live state / shell / navigation

- Run state: "When your Replit App is running, the button label is replaced by
  **Stop**. Select the button to stop the app."
- Editor layout menu, exact values: `Chat`, `Editor`, `Focus`, plus toggles for
  `Tabs` and `Sidebar`.
- New-tab menu, exact: `Preview`, `Changes`, `Agents`, `Secrets`, `Activity`.
- Sidebar: `Details` and `Files`; a separate `Library` sidebar has a `Files`
  tab with `Search files` and a three-dot menu offering
  `Show hidden files` / `Hide hidden files`.
- Shell: "+ button in the tab bar. A New tab opens with the Tools & files menu.
  ... Enter `Shell` in Search tools. ... Shell opens in a new tab."
  Console: "View the terminal output after running your code".
- Top-level workspace sidebar (official screenshot caption): `New`, `Library`,
  `Routines`, `Integrations`, `Security`, `Customize`. Doc text: "Use the left
  sidebar to navigate your Workspace: select **New** to return home and start a
  chat, or open **Library** to view all of your Projects." Projects live inside
  `Library`, not as a top-level item.
- Config surface: `.replit` and `replit.nix` files, hidden by default.

### Auth / failure / onboarding

- Auth: Replit account + workspace; GitHub or GitLab connection for repos.
- Failure text (exact): a dropped database connection on a paused Autoscale
  deployment fails "with an error such as `terminating connection due to
  administrator command` (error code `57P01`)". This is a database idle-close
  error, not a sandbox-lifecycle error. No dev-sandbox shutdown error text is
  documented.
- Credit guardrail: "Replit lets you know before a request shifts from Free Mode
  to a mode that incurs usage costs."
- Publishing failure notice: a development preview banner stating the URL is
  temporary and linking to publishing for secure sharing.
- Empty state / onboarding: `Get started` journey, workspace onboarding
  checklist, the project-type carousel, and templates
  ("build-and-publish-from-template").

---

## 4. Cross-product read for Stratum

1. All three avoid a "create form" and use template-first or prompt-first
   creation. CodeSandbox's `Create Devbox` modal is a template browser with no
   submit button; Replit's editor has only a prompt box and a `Start` control.
2. Machine size is expressed as a human tier with a price attached
   (CodeSandbox `Micro` at 20 credits/hour; Replit `Autoscale`). CodeSandbox
   does publish cores and RAM per tier, but no product exposes an instance
   identity, an address, or an architecture. Infra identifiers never reach the
   console.
3. Lifecycle is communicated by money and by the live app, not by a countdown.
   CodeSandbox: credits/hour and a `Frozen` state. Replit: credits, and
   `scales to zero when idle` on the published app.
4. The shell lives in a named bottom panel (CodeSandbox `TERMINAL` tab,
   StackBlitz `Terminal`) or in a `Tools & files` search (Replit `Shell`).
5. Cleanup is explicit but sparse: CodeSandbox `Hibernate VM`, Replit
   `Publishing` types, StackBlitz nothing to clean up.

---

## 5. Sources actually fetched

- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/devboxes/your-first-sandbox.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/devboxes/overview.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/devboxes/templates.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/devboxes/terminal.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/devboxes/live-sessions.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/credit-usage/controlling-usage.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/credit-usage/credits.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/plans/pricing-faq.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/plans/subscriptions.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/sandboxes/drafts.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/sandboxes/templates.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/legacy-sandboxes/deployment.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/ai/getting-started.mdx
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/_meta.json
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/devboxes/_meta.json
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/repositories/_meta.json
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/images/dashboard-devbox-modal.png
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/images/devbox-info-pane.png
- https://raw.githubusercontent.com/codesandbox/docs/chore/sandbox-synced-templates/packages/projects-docs/pages/learn/images/devbox-template-modal.png
- https://raw.githubusercontent.com/codesandbox/docs/main/packages/projects-docs/pages/sdk/create.mdx
- https://raw.githubusercontent.com/codesandbox/docs/main/packages/projects-docs/pages/sdk/core-concepts.mdx
- https://raw.githubusercontent.com/codesandbox/docs/main/packages/projects-docs/pages/sdk/manage-sandboxes.mdx
- https://raw.githubusercontent.com/codesandbox/docs/main/packages/projects-docs/pages/sdk/specs.mdx
- https://raw.githubusercontent.com/codesandbox/docs/main/packages/projects-docs/pages/sdk/index.mdx
- https://developer.stackblitz.com/ (docs root, nav labels)
- https://developer.stackblitz.com/guides/user-guide/what-is-stackblitz
- https://developer.stackblitz.com/guides/user-guide/getting-started
- https://developer.stackblitz.com/guides/user-guide/starter-projects
- https://developer.stackblitz.com/guides/user-guide/available-environments
- https://developer.stackblitz.com/guides/user-guide/importing-projects
- https://developer.stackblitz.com/guides/user-guide/ide-whats-on-your-screen
- https://developer.stackblitz.com/platform/webcontainers/troubleshooting-webcontainers
- https://developer.stackblitz.com/sitemap.xml
- https://support.bolt.new/llms.txt
- https://support.bolt.new/building/start-project.md
- https://support.bolt.new/get-started/project-lifecycle.md
- https://support.bolt.new/get-started/quickstart.md
- https://docs.replit.com/llms.txt
- https://docs.replit.com/learn/projects-and-artifacts/project-editor.md
- https://docs.replit.com/learn/projects-and-artifacts/replit-deployments.md
- https://docs.replit.com/build/publish-your-app.md
- https://docs.replit.com/features/publishing/deployment-types.md
- https://docs.replit.com/features/project-setup/configuration.md
- https://docs.replit.com/features/editor/editor-and-tools.md
- https://docs.replit.com/features/workspace-tools/shell.md
- https://docs.replit.com/features/workspace-tools/console.md
- https://docs.replit.com/features/collaboration/workspaces.md
- https://docs.replit.com/build/code/navigate-your-workspace.md
- https://docs.replit.com/build/code/navigate-your-workspace.md
- https://docs.replit.com/chat/agent-modes.md
- https://docs.replit.com/home/understand-your-workspace.md
- https://docs.replit.com/home/projects.md
- https://docs.replit.com/billing/ai-billing.md
- https://docs.replit.com/billing/deployment-pricing.md

Attempted and blocked (Cloudflare 403 on every variant, incl. `www.`,
`.md`/`.mdx` suffixes, `sitemap.xml`, `llms.txt`, reader proxy, headless
Chrome): https://codesandbox.io/docs/learn/devboxes/templates
