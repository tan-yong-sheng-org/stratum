# Gitpod / Ona - competitive product research

Scope: gitpod.io docs and product pages (now redirected to ona.com), the gitpod-io/gitpod
repository, Ona product stories and docs, plus community complaints from Hacker News, Reddit
and GitHub issues on gitpod-io/gitpod.

Method note: every gitpod.io URL in the original brief 308-redirects to the same path on
ona.com. https://www.gitpod.io/docs -> https://ona.com/docs, https://www.gitpod.io/ ->
https://ona.com/, https://www.gitpod.io/docs/flex/overview -> https://ona.com/docs/flex/overview
(that target returns HTTP 404), https://www.gitpod.io/blog/introducing-gitpod-flex-faq ->
https://ona.com/stories/introducing-gitpod-flex-faq (also HTTP 404). The classic product
documentation now lives under https://ona.com/docs/classic/... and the new product
documentation under https://ona.com/docs/ona/... . The original brief URL
https://www.gitpod.io/docs/environments/overview has no counterpart; the closest first-party
page is https://ona.com/docs/ona/environments/overview.

Fact correction, verified not guessed:
- Gitpod was NOT acquired by Ona. It was the same company renamed. "After 5+ years as Gitpod,
  the company re-founded as Ona" (https://ona.com/stories/gitpod-is-now-ona), announced
  September 2, 2025. The correct domain is ona.com, not ona.io.
- Ona itself is joining OpenAI. https://ona.com/ carries a June 11, 2026 announcement
  "Ona is joining OpenAI", and the Hacker News thread for it is
  https://news.ycombinator.com/item?id=48491821 (47 points, 7 comments).
- https://www.gitpod.io/docs redirected to https://ona.com/docs, so the "new Gitpod platform"
  and "Ona" are the same product. There is no separate "new Gitpod platform" that coexists
  with Ona.

Current state as of 2026-12-23:
- Gitpod Classic pay-as-you-go ended October 15, 2025. PAYG users "will not be able to login
  or start new environments after October 15th" (https://ona.com/stories/gitpod-classic-payg-sunset).
  Enterprise customers were exempt on custom timelines.
- Ona Cloud is being wound down October 31, 2026 (notice dated October 13, 2026,
  https://ona.com/stories/ona-core-shutdown). Existing subscribers can use it until that date,
  new signups "have already closed", all October payments and unused purchased credits are
  refunded, and environments do not transfer. The named successor is Codex Cloud.
- Consequence for a product designer: the hosted self-serve product is closed. The Ona quickstart
  states prerequisites are "an Ona account in an Enterprise org" and that "dashboard
  project/environment creation is unavailable for Free and Core orgs"
  (https://ona.com/docs/ona/quickstart). The surviving surface is Enterprise, self-hosted in the
  customer's own AWS or GCP account.
- The open source repository gitpod-io/gitpod is NOT archived. gh API on 2026-12-23:
  13,808 stars, 1,384 forks, 448 open issues, last push 2026-12-21. Its README says this
  version is no longer recommended and points at Ona.
- Everything below therefore distinguishes "Gitpod Classic" (the 2019-2025 hosted IDE, docs
  at ona.com/docs/classic) from "Ona" (the 2025+ agent platform, docs at ona.com/docs/ona).

--------------------------------------------------------------------------------
1. WHAT WORKS WELL
--------------------------------------------------------------------------------

Navigation structure
- Gitpod Classic collapsed its entire navigation to a single left-menu entry. Verified in
  source, not marketing: components/dashboard/src/menu/Menu.tsx defines
  `const leftMenu: Entry[] = [{ title: "Workspaces", link: "/workspaces", alternatives: ["/"] }]`.
  Everything else is under a user menu: "Account details", "Log Out", plus "Admin" for users
  with the ADMIN role
  (https://github.com/gitpod-io/gitpod/blob/main/components/dashboard/src/menu/Menu.tsx).
- The Classic dashboard therefore had exactly one list surface, "Workspaces", plus an
  "Archived Workspaces" subsection, and a workspace list that is searchable and sorted with
  "running workspaces first"
  (https://raw.githubusercontent.com/gitpod-io/gitpod-docs/master/src/60_Dashboard.md).
- The Classic workspace list row carried the context type inline: name, creation date, and
  "context type (repo, branch, commit, issue, or PR)". Same source.
- Ona went the other way and split the same screen into three switchable sidebar views.
  "The sidebar now lets you switch between three views." The default is "Project" ("By default
  you see the Project list you're used to today"), then "Recently active for a chronological
  view grouped and sorted by recent activity", then "Archived to view environments soon
  eligible for clean-up". "Your choice of Project or Recently active is remembered across
  sessions" (changelog entry May 13, 2026, https://ona.com/docs/changelog).
- Project and environment creation have one short path: click the sidebar item "Projects",
  then "New Project", then "Search for or browse" the repository, enter a "project name",
  select "at least one environment class", click "Create"; later open the project and click
  "Create Environment" (https://ona.com/docs/ona/create-first-project).

Terminology
- The Classic resource tier object was named "workspace class" and it was a first-class
  concept with a stated default: "The default workspace class is Standard (up to 4 cores, up
  to 8GB RAM, 30GB storage)". Each class had cores, RAM, storage and credits per hour, and
  "each one has different level of resources and a different billing tier"
  (https://ona.com/docs/classic/user/configure/workspaces/workspace-classes).
- Ona's equivalent is "environment class" and it is defined just as crisply: "Environment
  classes define computing resources (instance type, disk size) for development
  environments", with fields "Name", "Description", "Disk size", "Instance type"
  (https://ona.com/docs/ona/runners/aws/environment-classes.md).
- The naming between the two eras is genuinely confusing and worth copying the fix for, not
  the mistake: Ona's UI calls the things "sessions" (changelog "Search sessions from the
  sidebar", "Pin sessions in the sidebar", "Sort the sidebar your way") while the docs call
  them "environments" and the admin inventory page calls them environments again
  ("Archived sessions" in the user view, "Settings > Environments" for the inventory).

Install vs configure separation
- Gitpod Classic .gitpod.yml is a single file with a deliberate split between installing an
  app and configuring an app. Top-level keys are "image", "features", "customizations",
  "tasks", "ports", "prebuilds" (https://ona.com/docs/classic/user/references/gitpod-yml).
  Installing: "image" (default "gitpod/workspace-full"), "features", and "init"/"before" inside
  tasks. Configuring the IDE: "customizations" -> "vscode" -> "extensions" and "settings",
  plus a parallel "jetbrains" -> "plugins" tree and "jetbrains.[product].vmoptions".
- The same split survives in Ona but is now split across two files: devcontainer.json plus
  automations.yml, produced by `gitpod env migrate` and verified with
  `gitpod devcontainer rebuild` (https://ona.com/stories/migrating-from-classic-to-ona).
  Ona still reads "customizations.vscode.extensions" and "customizations.jetbrains.plugins"
  for IDE plugins (https://ona.com/docs/ona/editors/overview.md).
- Ports are modelled as first-class named objects with four independent axes, not a single
  number: "name", "description", "onOpen" ("notify", "open-preview", "open-browser",
  "ignore"), "port" (a single port or a range such as "3000-3100"), "visibility" ("private"
  or "public", default private), "protocol" ("http" or "https", default http)
  (https://ona.com/docs/classic/user/references/gitpod-yml).

Error handling and empty states
- Ona's shared-port surface has explicit, human error strings rather than generic failures:
  "Port Access Denied", "restricted by policy", "Retry". Access is a three-value model,
  "creator_only", "organization" or "everyone", defaulting to creator_only in VS Code and the
  CLI, and an organization policy can impose a lower ceiling
  (https://ona.com/docs/ona/integrations/ports.md).
- Ona's quickstart ships an escape hatch for a stuck start rather than an infinite spinner:
  if the environment stays "in a loading state for more than two minutes", check repo
  accessibility and "Settings > Git Authentications"
  (https://ona.com/docs/ona/quickstart).
- Destructive actions carry an explicit permanence statement: "Deleting an environment is
  permanent and removes all data." (https://ona.com/docs/ona/organizations/environment-inventory).
- Classic prebuild failures are diagnosable rather than opaque: a prebuild has its own status
  set ("Pending", "Starting", "Running", "Stopping", "Snapshotting", "Completed", "Failed",
  "Cancelling", "Cancelled", "Deleting", "Deleted"), a dedicated "prebuild logs" view, and
  "failed prebuild logs remain viewable for five days"
  (https://ona.com/docs/ona/projects/prebuilds.md).
- Ona's environments archive instead of delete: "Stopped environments are archived after the
  inactive period for your plan", "Only archived environments can be restored", "Unarchive"
  returns an environment to the main list (https://ona.com/docs/ona/environments/archive-auto-delete).

Operational status vocabulary
- Classic workspace lifecycle statuses are four and they are documented with colours: Starting
  (orange), Running (green), Stopping (orange), Stopped (red). A separate startup modal shows
  "Preparing", "Building", "Pending", "Creating", "Initializing"
  (https://ona.com/docs/classic/user/configure/workspaces/workspace-lifecycle).
- Ona environment lifecycle is stated as five stages: "Create" (start an environment from a
  project, choose a branch and environment class), "Provision" (Ona sets up compute, starts
  your Dev Container, and runs setup hooks), "Work", "Stop" (storage persists so you can
  resume later), "Archive" (after inactivity, Ona archives and can auto-delete)
  (https://ona.com/docs/ona/environments/overview).

--------------------------------------------------------------------------------
2. WHAT DOES NOT WORK WELL
--------------------------------------------------------------------------------

Each entry: the complaint in plain words, the flow or screen it is about, the URL, and the
consensus signal (upvotes, comments, state, maintainer response). GitHub issue metrics were
read with the GitHub API on 2026-12-23 and are exact at that timestamp.

A. Workspace start is a black box, no ETA, no phase detail
   Flow: workspace start / context loading.
   Complaint: there is almost nothing to look at while a workspace is being prepared, so the
   user cannot tell whether it will take 5 seconds or 30. The reporter asks for details per
   phase, e.g. "Acquiring Node" and "Pulling Docker Images", with ETA, average time for the
   task and "a count of MB downloaded out of total image MB".
   Evidence: https://github.com/gitpod-io/gitpod/issues/3738 - "Display ETA and details when
   starting a workspace", OPEN, 8 comments, 0 upvotes, labels "component: dashboard",
   "meta: never-stale", open since 2021-04-05.
   Consensus: the reporter comments "Currently, when waiting for workspace to start, Gitpod
   displays 3 bars, with 1 written status line above it. There's no way to know if it's going
   to take 5 seconds or 30." Maintainer svenefftinge: "Yes, showing an ETA would be great. We
   don't have that information ATM, unfortunately." Maintainer gtsiolis reframes it as
   perceived performance of the loading screen rather than ETA. Still open after 5 years.

B. The timeout screen is hostile and gives no next step
   Flow: workspace timeout / workspace stopped.
   Complaint: when a workspace times out, instead of seeing the editor the user gets an
   intimidating error screen, and nothing explains which timeout fired or how to extend it.
   Evidence: https://github.com/gitpod-io/gitpod/issues/7685 - "Add a friendly explanation to
   Timed Out workspaces", OPEN, 4 comments, 0 upvotes, labels "component: dashboard",
   "needs visual design", "team: webapp", "meta: never-stale", open since 2022-01-19.
   Consensus: a maintainer comment suggests explaining which timeout applied and how to
   extend it. Still open, still flagged as needing visual design.

C. You are billed for time you spend waiting for the workspace to load
   Flow: billing / credits.
   Complaint: plan hours are consumed by load time, not just by working. The reporter says
   "I have never experienced anything less than 50 seconds averaging 90-240 seconds. I haven't
   even been on a workspace for this block yet I'm down an hour and a half."
   Evidence: https://github.com/gitpod-io/gitpod/issues/10021 - "Billing Says 98.5 of 100 hours
   remaining: All of it spent waiting for Workspace to load!", CLOSED, 6 comments, 0 upvotes,
   label "type: bug", opened 2022-05-14, closed 2022-07-21. Low engagement, but it is a
   first-party, reproducible complaint about the billing model.

D. Workspaces stop while you are still working in them
   Flow: workspace lifecycle, unexpected stop.
   Complaint: the workspace stops mid-work; the dashboard still shows it as running, and after
   a refresh it shows "Stopping". When it comes back the files are not saved.
   Evidence: https://github.com/gitpod-io/gitpod/issues/9629 - "Workspace stopping while I'm
   working with it", CLOSED, 58 comments, 2 upvotes, the most discussed complaint in this set,
   opened 2022-04-28, closed 2024-05-22. A user comment: "each time this happens costs me
   something like 10 minutes to wait for the workspace to stop then bring it back up."

E. The desktop IDE client link drops the connection constantly
   Flow: client link / desktop IDE over SSH.
   Complaint: the VS Code remote connection is randomly dropped and has to be re-established
   manually, usually by going back through the browser. The reporter says "It's happening so
   much it's almost unbearable to use Gitpod through VSCode."
   Evidence: https://github.com/gitpod-io/gitpod/issues/20224 - "Gitpod with VSCode:
   Connection constantly terminating", CLOSED, 18 comments, 2 upvotes, opened 2024-09-16,
   closed 2025-01-13. Maintainer axonasif replies "if possible, you can use the web version
   of vscode while we sort this out" - that is, the documented workaround is to abandon the
   client link for the browser IDE.

F. A timeout can destroy hours of unsaved work with no warning
   Flow: workspace timeout, editor state.
   Complaint: changes are lost when the workspace times out.
   Evidence: https://github.com/gitpod-io/gitpod/issues/1270 - "Latest changes unsaved following
   Gitpod timeout (resulting in hours of work being lost)", CLOSED, 9 comments, 20 upvotes.
   This is the highest upvoted issue in this set and the clearest demand for an autosave or a
   pre-timeout warning.

G. The browser IDE broke on the new paid product
   Flow: IDE in browser, on the successor product (Flex).
   Complaint: VS Code in the browser stopped working through Gitpod Flex.
   Evidence: https://github.com/gitpod-io/gitpod/issues/20598 - "VS Code in browser through
   Gitpod Flex", CLOSED, 3 comments, 8 upvotes, opened 2025-02-12, closed 2025-07-31.

H. Opening a monorepo is slower than the competitor
   Flow: context loading / large repository.
   Complaint: opening a monorepo in Gitpod is very slow compared with GitHub Codespaces.
   Evidence: https://github.com/gitpod-io/gitpod/issues/12682 - "Performance of opening a
   monorepo is very slow vs GitHub Codespaces", CLOSED, 10 comments, 3 upvotes, label
   "aspect: performance", opened 2022-09-06, closed 2022-11-10.

I. The rebrand destroyed trust in the product's direction
   Flow: brand / navigation and onboarding in general.
   Complaint: the company rebranded to an agent platform with generic copy, and a separate
   product would have preserved the IDE users.
   Evidence: https://news.ycombinator.com/item?id=45102431 - "Gitpod is now Ona, moving beyond
   the IDE", September 2, 2025, 20 points, 4 comments. Comment: "Their copy sounds so generic
   like it was written by an LLM." Comment: "RIP to Gitpod ... Couldn't this have been a
   separate product?" Low engagement, but it is the founding-day reaction to the change of
   direction that a designer must plan around.

J. The product became unreachable and had no free tier left
   Flow: signup / billing.
   Complaint: signup closed and the free tier is gone.
   Evidence: https://news.ycombinator.com/item?id=50121725 - "Ona (Gitpod) signup is closed",
   2 points, 1 comment. The comment: "Gitpod/Ona doesn't offer free VMs (or anything else)
   anymore." First-party confirmation of the closure:
   https://ona.com/stories/gitpod-classic-payg-sunset and
   https://ona.com/stories/ona-core-shutdown.

K. Abandoning self-hosting while claiming open source
   Flow: hosting model / origin selection.
   Complaint: AGPL source without a supported self-hosting path is not really open source.
   Evidence: https://news.ycombinator.com/item?id=33907897 - "Ending support for self-hosted
   Gitpod and moving our source to AGPL", December 8, 2022, 102 points, 65 comments. This is
   the largest Gitpod complaint thread found. Comments: "Open source without self hosting
   capability is just crowdsourcing your engineering team." and "It's a full non-starter for us
   to run this on someone else's infrastructure." A counterpoint in the same thread notes the
   code stayed AGPL and only commercial support ended, which was answered with the point that
   undocumented self-hosting is impractical at that scale.

L. Cloud dev environments are expensive and fragile over the network
   Flow: IDE in browser / SSH in general, applies to Gitpod and Codespaces.
   Complaint: cloud compute is more expensive than local hardware, any network hop in the path
   is a serious impediment, and SSH degrades badly with packet loss.
   Evidence: https://news.ycombinator.com/item?id=37934488 - "Ask HN: Is anyone using cloud
   dev environments (e.g. Codespaces/Replit) at work?", 217 points, 236 comments. Comments:
   "The main downside is it's pretty expensive"; "anything that requires a network call
   somewhere in between a serious impediment"; "SSH falls apart with packet loss."; "First and
   foremost, the editor/systems were not open source."

M. Vendor concentration worry, from an ex-employee's post
   Flow: general product trust, not a specific screen.
   Caveat: this is an ex-employee blog post about company strategy, not a UX complaint, and
   the visible comments are mostly sympathetic. It is included because the sentiment is
   useful, not because it documents a UI problem. One comment: "The concept of Gitpod is
   absolutely great. But I still have concerns with it being one company that provides it."
   Evidence: https://www.reddit.com/r/programming/comments/xj3vl4/why_i_left_gitpod/ -
   "Why I left Gitpod", u/geoffreyhuntley, 48 upvotes, 16 comments, 4 years old. The source
   post is https://ghuntley.com/tea (September 20, 2022).

N. Environment packaging standards fragmentation
   Flow: project and environment configuration.
   Complaint: cloud dev IDEs use several competing packaging standards, and Gitpod did not
   support devcontainers at the time. (Ona has since moved to devcontainer.json, which is the
   fix, so treat this as a closed problem that shows the right shape of the answer.)
   Evidence: https://www.reddit.com/r/devops/comments/17wuvd6/what_are_the_downsides_or_problems_you_face/
   - "What are the downsides or problems you face within cloud developer environments", archived,
   3 years old. Comment: "The main issue I find with cloud dev IDEs is that there are multiple
   standards for packaging the environment. I think devcontainers will eventually emerge as the
   standard. But gitpod doesn't support them."
   Also https://www.reddit.com/r/vscode/comments/ox0am2/experiences_with_gitpodio/ -
   "Experiences with gitpod.io", archived, 5 years old, mostly positive; useful only as a
   contrast, the poster lists "No Root-Server maintenance required", "Ready to go environment
   from every computer in the world", "Configurable development environments" as the wins.

O. Aggregated complaint profile, not a primary source but a useful cross-check
   Flow: pricing, reliability, performance.
   "Expensive VM-hour charges" is the highest impact item, "VM-hour based pricing model means
   costs accumulate fast for active development"; also "Constant internet required - No offline
   fallback", "Slow workspace startups - Cold starts with complex configs cause variable startup
   times", "Slower than local development", and "Ona rebrand confusion" as a usability item.
   Evidence: https://www.tryorbye.com/products/gitpod/problems - overall score 58/100 over 10
   signals. Third-party aggregator, treat as a pointer rather than proof.

Things I could NOT verify, stated plainly
- "Stop All" does not appear in any Gitpod Classic or Ona doc I fetched. The closest verified
  controls are per-row start/stop in the workspace list, the "Stop" action in the environment
  inventory table, and `gp stop` / `gp tasks stop --all` in the CLI
  (https://ona.com/docs/classic/user/configure/workspaces/gitpod-cli).
- "Waiting for context" does not appear in any Gitpod or Ona doc I fetched. The only verified
  loading strings are "Checking" and "Parsing context ...", and those come from a third-party
  screenshot gallery, not from Gitpod: https://nicelydone.club/examples/screens/35d25f2a-d45a-452b-a1e1-4f832073fc69
- "Open in Desktop" is not Gitpod's wording. The verified Classic labels are "Open in VS Code"
  (command palette item), "Open Workspace" (workspace start page and dashboard), "Open"
  (dialog button), "New Workspace" (dashboard), "VS Code Desktop", "VS Code Browser", "JetBrains
  Gateway". Verified Ona labels are an "Open" button plus the connection modes "SSH via
  extension", "Browser", "Toolbox plugin", "SSH (manual)".
- Gitpod Flex is not verifiable from any live first-party page. Both
  https://ona.com/docs/flex/overview and https://ona.com/docs/flex/billing return HTTP 404,
  and the Flex FAQ story redirects to a 404. The only surviving trace is the Hacker News story
  "Gitpod Flex: Automating the software development lifecycle" (35 points, 0 comments) pointing
  at gitpod.io/blog/introducing-gitpod-flex. So the Flex versus Classic distinction is
  reported here from secondary search results only, and the live Flex docs are gone.

--------------------------------------------------------------------------------
3. WHICH INTERACTION PATTERNS ARE WORTH ADOPTING
--------------------------------------------------------------------------------

P1. One canonical list surface, one primary nav entry
   Classic put a single "Workspaces" entry in the left menu and made the dashboard the one
   place to see everything. Ona kept that instinct but layered views inside it.
   Adopt: a single "machines" list as the only top-level entry, with internal view switching
   rather than more top-level items.

P2. Explicit install versus configure split
   .gitpod.yml separated "features" (install an app) from "customizations" (configure the IDE:
   extensions and settings), and Ona kept customizations.vscode.extensions and
   customizations.jetbrains.plugins alongside devcontainer.json features.
   Adopt: two distinct concepts in the UI, never merged into one "apps" list, because the
   user asked different questions of each (does it exist on the machine, versus how is it
   configured).

P3. Named, bounded resource tiers with a visible default
   "The default workspace class is Standard", and a project can select between 1 and 30
   environment classes; the org can disable classes via policy.
   Adopt: named size presets, one obvious default, and a per-project allow-list that the org
   can narrow.

P4. Stop versus Archive versus Delete, with a reversible window
   Ona archives stopped environments after a configurable idle period, then auto-deletes after
   a second period, and only archived environments can be restored. "Deleting an environment is
   permanent and removes all data."
   Adopt: three distinct actions, a default retention window, and a restore path, instead of a
   single destructive delete.

P5. Named ports with independent visibility, protocol and open behaviour
   Each port carries name, description, port or range, visibility, protocol and onOpen, is
   editable in the editor (Make Public / Make Private), in the CLI (`gp ports visibility
   3000:public`, `gp ports protocol 3000:https`, `gp ports list`) and in a dedicated tab
   ("PORTS" in the browser IDE, "EXPOSED PORTS" in VS Code Desktop).
   Adopt: ports as named first-class objects rather than an anonymous number list.

P6. Shared ports with a real access model and real error copy
   Ona exposes ports through a gateway with automatic TLS, access levels creator_only,
   organization or everyone, policy ceilings, and the error strings "Port Access Denied",
   "restricted by policy", "Retry".
   Adopt: an explicit access level per share plus policy-aware denial copy.

P7. Prebuilds as first-class snapshot objects with their own status machine and retained logs
   Prebuild has eleven documented states, its own logs, a five-day retention for failed logs,
   and a "Rerun prebuild" control. Warm pools then keep instances preloaded from "the project's
   newest prebuild snapshot", with pool phases "Pending", "Ready", "Degraded", "Deleting",
   "Deleted".
   Adopt: snapshots as visible objects with a status list and inspectable logs, not an
   invisible optimisation.

P8. Managed SSH config with delimiters plus a one-click Open that degrades
   Gitpod writes `~/.ssh/code_gitpod.d/` and adds an Include line between the markers
   "## START GITPOD INTEGRATION" and "## END GITPOD INTEGRATION", so the user can edit their
   own config around it. The one-click path is "Open in VS Code" and "Open Workspace"; when
   the SSH path breaks the documented fallback is the browser IDE.
   Adopt: a copy-pasteable, clearly delimited local config fragment, and a graceful fallback
   when the preferred client link fails.

P9. A CLI that works both inside and outside the machine, with a whoami
   Classic shipped `gp` inside every workspace and explicitly said it was "not intended to be
   installed on your local or other machine". Ona's `ona` works in both places: `ona login`,
   `ona login --token`, `ona login --non-interactive`, `ona whoami`, and inside an environment
   authentication is automatic.
   Adopt: one binary, one auth, an explicit identity check, and no surprise that a command
   works only in one place.

P10. Sidebar views plus pinning that does not change lifecycle
   Project / Recently active / Archived views with a remembered choice, and pinned sessions
   that "stay at the top of both Project and Recently active views" while explicitly "does not
   change its environment retention or lifecycle policy".
   Adopt: personal ordering that is visually obvious and explicitly separated from policy.

P11. A short, honest on-ramp
   Projects > New Project > repository > project name > environment class > Create, then
   Create Environment, then open VS Code in the browser. Plus a load-state escape hatch: if
   the environment is still loading after two minutes, check repo access and
   "Settings > Git Authentications".
   Adopt: a wizard that produces a running machine in one screen, plus a documented stuck-state
   diagnostic instead of an infinite spinner.

P12. An inventory view that answers "what is running and who owns it"
   The Ona enterprise inventory page at "Settings > Environments" lists columns "Owner",
   "Project", "Runner", "Status", "Created" with statuses Running, stopped, archived and
   actions Stop and Delete.
   Adopt: an admin list that separates ownership, placement and state per row.

--------------------------------------------------------------------------------
4. HOW EACH PATTERN MAPS ONTO THE SIX CONCEPTS
--------------------------------------------------------------------------------

machine
- Gitpod equivalent: the Classic "workspace" and the Ona "environment" (plus the Ona UI word
  "session"). One running instance of a repo at a chosen class on a chosen runner.
- P1 maps here as the list subject. P3 (class) is how a machine is sized. P4 (stop/archive/
  delete) is its lifecycle. P11 is how one is created.
- Notes: Ona environments "are ephemeral, OS-isolated" and storage persists across stops of
  the same environment, while "Creating a new environment starts fresh from the project
  configuration and any available prebuild"
  (https://ona.com/docs/ona/environments/overview).

origin
- Gitpod equivalent: the Ona "runner". "Ona's infrastructure layer that provisions and
  manages environments and agents." Two providers only: AWS, where "runners run as ECS
  services in your AWS VPC; environments run as EC2 instances, deployed via CloudFormation",
  and GCP, where "runners deployed in your Google Cloud VPC; environments run as Compute
  Engine instances via Terraform modules". Both are Enterprise plan
  (https://ona.com/docs/ona/runners/overview).
- P3 maps here in two steps: the runner publishes environment classes, the project selects
  which classes its users may choose. The environment inventory's "Runner" column is the
  concrete instance of this.
- Important gap for the redesign: Classic self-serve users never chose a provider at all, and
  Ona makes origin selection an enterprise-only, bring-your-own-cloud concern. If "origin" is
  a first-class user-facing concept in the redesign, it is strictly more powerful than
  anything Gitpod shipped to individual users.

component
- Gitpod equivalent: devcontainer "features" (install an app), "customizations" (configure
  the IDE: extensions, settings, JetBrains plugins and vmoptions), and Ona adds org-level
  things that behave like components: MCP servers, model providers, skills, AGENTS.md, and the
  Codex agent itself.
- P2 maps here directly. In Ona the install side moved to devcontainer.json and the configure
  side stayed in customizations, so the split survived a platform rewrite.
- Ona also shows the mistake to avoid: the same file can carry install and configure keys
  (classic .gitpod.yml) but devcontainer.json also carries both, and the agent-side
  configuration (MCP, model provider, skills) lives in a third place. A redesign should keep
  install and configure separable in the UI even if the file format merges them.

set
- Gitpod equivalent: the "project" (a repository plus the allowed environment classes plus
  defaults), and secondarily the workspace class / environment class as the resource preset.
  Classic had the analogous repo-level object in .gitpod.yml plus the org-level
  "Organization-level workspace class policy" and repo-level classes to "limit available
  workspace classes for the repository".
- P3 maps here: a set is a repo plus a bounded list of presets its members may choose from.
- P1 also maps here in the sense that the project list is the second list surface, and Gitpod
  deliberately kept it out of the top-level nav in Classic.

client link
- Gitpod equivalent: the whole family. Classic: the `gp` CLI (workspace-only by design),
  `gp ssh`, the Gitpod Desktop extension (marketplace id `gitpod.gitpod-desktop`), the
  VS Code Browser terminal, the JetBrains Gateway and JetBrains Toolbox plugin, and the
  managed `~/.ssh/config` fragment with host `SSH: <workspaceid>.vss.gitpod.io`.
  Ona: the Ona extension (id `gitpod.gitpod-flex`, offering "One-click rebuild", "Port
  forwarding", "Automations management", "Browser handling"), `ona env ssh-config` producing
  host `<environment-id>.ona.environment`, the connection modes "SSH via extension",
  "Browser", "Toolbox plugin", "SSH (manual)", port sharing, the browser extension, the
  README button, and "Open from URL".
- P8 and P9 map here. This is the concept with the most distinct surfaces and the most
  distinct failure modes, which is exactly where Gitpod accumulated its complaints (issue
  #20224, the SSH and packet-loss comments on HN 37934488).

snapshot
- Gitpod equivalent: prebuilds (Ona: "a prepared environment snapshot", or "a prepared
  environment image and associated snapshot that accelerates creation"), warm pools
  (instances preloaded with the newest prebuild snapshot), persistent storage across stops,
  and the Classic `gp snapshot` command.
- P7 maps here directly, and P4 maps here as well, because archived-then-auto-deleted
  environments and retained snapshots are the same retention problem solved two ways.

--------------------------------------------------------------------------------
5. BACKEND OR PURE UI
--------------------------------------------------------------------------------

P1 One canonical list surface, one nav entry
   Pure UI. The list already has to be fetched and rendered; changing how many top-level items
   exist is navigation and routing only. No new backend capability.

P2 Explicit install versus configure split
   Pure UI, with one caveat. If the backend already returns the component list with an
   installed/configured distinction (devcontainer features vs customizations), the split is a
   rendering concern. Only if the backend currently flattens them into one list is a field
   addition needed, which is a payload change, not new capability.

P3 Named resource tiers with a default and an org allow-list
   Backend. Needs a class catalog owned by the platform, a per-project allow-list with a
   minimum of 1 and a maximum of 30, a default class, and org policy that can disable a class
   and then fall back to a smaller one. Gitpod needed an entire page of policy rules for this
   ("new workspaces will start with a smaller workspace class by default").

P4 Stop versus Archive versus Delete with a reversible window
   Backend. Needs a retention state machine on the machine entity: an idle timer that moves
   stopped machines to archived, a second timer that deletes them, a restore transition, and
   a per-plan default (Core 3 days after inactivity then 4 days after archival; Enterprise
   1 to 30 days then 1 to 4 weeks, or never) plus an org-level override range of 1 to 30 days.

P5 Named ports with visibility, protocol and onOpen
   Backend. Needs a port registry per machine, a tunnel or proxy in front of it, per-port
   access rules, and an editor-side tunnel client. Classic had to carry this in the workspace
   image itself; Ona moved it to a gateway with automatic TLS, which is the cleaner shape.

P6 Shared ports with an access model and real error copy
   Backend. Needs a gateway, a token or identity check per request, an organization policy
   ceiling, and the specific denial states "Port Access Denied", "restricted by policy" and
   "Retry" surfaced to the user. The copy is pure UI, the enforcement is not.

P7 Prebuilds and warm pools as first-class snapshot objects
   Backend. Needs a build orchestration entity with an eleven-state machine, log storage with a
   retention rule for failures, a snapshot store, and a pool controller with min and max sizes
   and five pool phases. The status chips are UI; the entity and its state machine are not.

P8 Managed SSH config with delimiters and a graceful fallback
   Backend. Needs to emit a valid host alias and a credential the editor will accept, and to
   keep it in sync with the machine's lifetime. The delimiter-markers design
   ("## START GITPOD INTEGRATION" / "## END GITPOD INTEGRATION") is pure UI or pure string
   generation, and is cheap.

P9 A CLI that works inside and outside the machine, with whoami
   Backend. Needs token issuance, token storage, host-scoped auto-auth inside the machine,
   and a `whoami` endpoint. The auto-auth-inside-machine trick is the interesting part: it
   means the machine knows who opened it, which is what lets the dashboard attribute actions
   to a person without a second login.

P10 Sidebar views plus pinning
   Mixed. The tab switch itself and the ordering are pure UI. Persisting the remembered view
   choice, the pinned set, and the "recently active" ordering needs a backend field per user
   plus a server-side sort. Gitpod explicitly separated this from policy: pinning "does not
   change its environment retention or lifecycle policy", so the pin flag and the retention
   timer must not be the same field.

P11 A short, honest on-ramp
   Mostly pure UI, one backend dependency. The wizard screens and the two-minute
   stuck-state diagnostic message are UI. The repository picker behind "Search for or browse"
   needs a search endpoint against the connected source control provider.

P12 An inventory view with owner, placement and state
   Backend, but read-only. It needs a query that joins machine, owner, set and origin, and
   exposes state per row plus the stop and delete actions. The table shape itself is UI.

--------------------------------------------------------------------------------
IA RAW MATERIAL
--------------------------------------------------------------------------------

ACTUAL TOP-LEVEL NAVIGATION ITEMS OF THE GITPOD WEB DASHBOARD

Gitpod Classic (the 2019-2025 hosted IDE). Verified from source, not marketing:
  Workspaces
    the only entry in the left menu, per components/dashboard/src/menu/Menu.tsx
    leftMenu = [{ title: "Workspaces", link: "/workspaces", alternatives: ["/"] }]
  User Menu (avatar, top right), per the same file and 60_Dashboard.md
    Account details
    Log Out
  Admin
    shown only for users with RoleOrPermission.ADMIN
  Archived Workspaces
    a subsection of the Workspaces list, not a top-level nav item
  Workspaces list row controls
    start, open, stop, and a lock icon that toggles sharing

Gitpod Classic did NOT have top-level items for projects, clusters, providers or settings.
Settings lived under Account details. This is the single most useful IA fact for the
redesign: Gitpod Classic's dashboard was one list and a user menu.

Ona, the successor product (app.ona.com). Verified from Ona docs:
  Projects
    confirmed as a sidebar item: "click the sidebar item Projects, then New Project"
    (https://ona.com/docs/ona/create-first-project)
  Automations
    confirmed as a left navigation label (https://ona.com/docs/ona/automations/overview)
  Insights
    confirmed as a left navigation label, with sections "Velocity", "AI Adoption",
    "Platform usage" (https://ona.com/docs/ona/organizations/insights)
  Settings
    confirmed via paths "Settings > Environments", "Organization Settings > Agents",
    "Settings > Organization > Policies", "User settings > Archived sessions"
  Manage
    confirmed as a navigation label on the Insights page
  Environments, and Agents
    appear as top-level left-nav items in a web-search summary of the Ona docs, but I did not
    find a first-party page that states them as top-level nav labels, so treat them as lower
    confidence. The environment list itself is definitely in the left side panel, which the
    docs describe as "running and stopped environments" you can "connect to any environment by
    switching to it" and delete through a "..." menu
    (https://ona.com/docs/workshops/lab-1-environments).
  Left side panel, three switchable views
    Project, Recently active, Archived (changelog, May 13 2026)
  Notable absence
    there is no top-level Clusters item any more. The 2025 "new Gitpod platform" beta had
    Clusters; in Ona that role is played by Runners, which are configured under
    Organization Settings rather than from the top nav.

PERSISTENT VS TEMPORARY (EPHEMERAL) SEPARATION

Classic workspace lifecycle (four statuses, with colours):
  Starting   (orange)
  Running    (green)
  Stopping   (orange)
  Stopped    (red)
  Startup modal phases: Preparing, Building, Pending, Creating, Initializing
  Deletion: soft delete, then deletion
  https://ona.com/docs/classic/user/configure/workspaces/workspace-lifecycle

Classic resource tiers (workspace classes) carry the persistent-vs-ephemeral knob indirectly,
  through size and credits per hour:
  Pay-as-you-go: Standard (up to 4 cores, up to 8GB RAM, 30GB storage, 10 credits per hour),
                  Large (up to 8 cores, up to 16GB RAM, 50GB storage, 20 credits per hour)
  Enterprise:     Small, Standard, Large, XLarge, 2XLarge, 3XLarge, 4XLarge, GPU
  Default:        Standard
  https://ona.com/docs/classic/user/configure/workspaces/workspace-classes

Classic prebuilds (the snapshot mechanism):
  "Prebuilds save time by executing init tasks defined in the .gitpod.yml ahead of time."
  Triggers: "Webhook-based" or "Activity-based"; "Commit interval", default 20; the page
  "/prebuilds" holds "a log of past prebuilds of your imported repositories", with repository
  and state filters; states include "Failed" and "Ready"; controls "Rerun prebuild" and
  "Start Debug Workspace"; the former detail-page "Create Workspace" button was removed.
  "When a workspace is started, Gitpod will search the last 100 ancestor commits" for a
  matching prebuild.
  https://ona.com/docs/classic/user/configure/repositories/prebuilds.md

Ona environment lifecycle (five named stages):
  Create    start an environment from a project, choose a branch and environment class
  Provision Ona sets up compute, starts your Dev Container, and runs setup hooks
  Work      you or an agent connect and start developing
  Stop      storage persists so you can resume later
  Archive   after inactivity, Ona archives and can auto-delete the environment
  https://ona.com/docs/ona/environments/overview

Ona retention windows:
  Core:       Archive after 3 days of inactivity, auto-delete 4 days after archival
  Enterprise: Archive after 3 days by default, configurable 1 to 30 days;
              auto-delete 1 to 4 weeks, or never
  Dropdown labels: After 1 day, After 2 days, After 3 days, After 4 days, After 5 days,
                   After 1 week, After 2 weeks, After 4 weeks, Never
  Archived items live in the "Archived sessions" view at "User settings > Archived sessions",
  with actions "Unarchive" and "Delete"
  CLI: `ona environment archive <id-or-name>`
  https://ona.com/docs/ona/environments/archive-auto-delete

Ona enterprise inventory (the temporary-vs-persistent admin view):
  "Settings > Environments"; columns "Owner", "Project", "Runner", "Status", "Created";
  statuses Running, stopped, archived; actions Stop and Delete;
  "Deleting an environment is permanent and removes all data."
  https://ona.com/docs/ona/organizations/environment-inventory.md

Flex versus Classic (as reported by secondary sources only; live Flex docs are 404):
  Flex was the early-access product line for enterprise customers with full desktop IDE
  support and per-hour billing, running alongside the Classic pay-as-you-go product.
  Two live Flex doc URLs both return HTTP 404 (ona.com/docs/flex/overview and
  ona.com/docs/flex/billing), and the Flex FAQ story URL redirects to a 404, so no
  first-party Flex page could be read.

INSTALL AN APP VERSUS CONFIGURE AN APP

Classic .gitpod.yml (https://ona.com/docs/classic/user/references/gitpod-yml):
  INSTALL
    image                      string or object, default "gitpod/workspace-full"
    image.file                 custom Dockerfile path
    image.context              Docker build context
    features                   devcontainer Features to install
    tasks[n].init              setup commands, commonly installing dependencies
    tasks[n].before            runs on every start, before the command
  CONFIGURE
    customizations.vscode.extensions
    customizations.vscode.settings
    jetbrains.plugins
    jetbrains.[product].plugins      products: intellij, goland, pycharm, phpstorm
    jetbrains.[product].vmoptions
    jetbrains.[product].prebuilds.version   stable, latest, both; default stable
  EXPOSE
    ports[n].name, ports[n].description, ports[n].port (or a range),
    ports[n].visibility (private default, public), ports[n].protocol (http default, https),
    ports[n].onOpen (notify default, open-preview, open-browser, ignore)
  SNAPSHOT
    prebuilds[n].name, prebuilds[n].tasks
  OTHER
    additionalRepositories, checkoutLocation (default "/workspace"), coreDump, env,
    gitConfig, and a "github" key that "no longer affects Gitpod behavior"

Ona (new platform):
  install side: devcontainer.json (and its features), plus automations.yml for background work
  configure side: customizations.vscode.extensions, customizations.jetbrains.plugins
  migration: `gitpod env migrate` writes .devcontainer/devcontainer.json and
             .gitpod/automations.yml; `gitpod devcontainer rebuild` verifies
  Ona can also generate devcontainer.json and .ona/config.yaml for you
  https://ona.com/docs/ona/projects/overview and
  https://ona.com/docs/ona/editors/overview.md

REMOTE TERMINAL AND REMOTE BROWSER, EXACT VOCABULARY

Classic:
  Terminal in the browser: the VS Code Browser integrated terminal
  Terminal on the laptop: `gp ssh`, which "emits a connection command that can be copied into
    a laptop terminal"; the account must have "uploaded a public key to Gitpod"
  Local SSH config: `~/.ssh/code_gitpod.d/` plus an Include line in `~/.ssh/config` between
    "## START GITPOD INTEGRATION" and "## END GITPOD INTEGRATION"; recommended host shown as
    "SSH: <workspaceid>.vss.gitpod.io"; if asked to pick the remote platform choose "Linux"
  Commands that reach the laptop: "gp ssh", "gp ports list", "gp url 3000",
    "gp open" (aliases "gp code" and "gp open"), "gp preview <url>", "gp preview <url> --external"
  Service URLs look like "3000-yourworkspace.ws-eu45.gitpod.io"
  Ports live in a "PORTS" tab in VS Code Browser and an "EXPOSED PORTS" tab in VS Code Desktop
  Forwarding: "ssh -L 3000:localhost:3000 <workspace-ssh-connection>"; reverse forwarding
    suffix "-N -R 5000:localhost:5000"; JetBrains says "8080 is forwarded locally and exposed"
  IDE handoff labels: "New Workspace" (dashboard), "Open in VS Code" (command palette),
    "Open Workspace" (start page and dashboard), "Open" (dialog button),
    "Gitpod Dashboard", "VS Code Browser", "VS Code Desktop", "Jupyter", "JetBrains Gateway",
    "Command Line (e.g. Vim) - Desktop", "Command Line (e.g. vim) - Browser"
  https://ona.com/docs/classic/user/configure/workspaces/gitpod-cli and
  https://ona.com/docs/classic/user/references/ides-and-editors/vscode.md

Ona:
  Editors: VS Code, VS Code Browser, Cursor, Windsurf, JetBrains, Zed
  Connection modes table: "SSH via extension", "Browser", "Toolbox plugin", "SSH (manual)"
  The dashboard label is "Open"; "Click the Open button" to connect
  SSH host: `<environment-id>.ona.environment`, produced by `ona env ssh-config`
  The VS Code family uses the "Ona extension" (id gitpod.gitpod-flex) offering "One-click
    rebuild", "Port forwarding", "Automations management", "Browser handling"
  JetBrains uses the "Ona plugin" via Toolbox, and JetBrains "is the only editor family that
    supports prebuild warmup"
  CLI: `ona environment list`, `ona environment create <repo-url>`,
    `ona environment port open|list|close`, `ona env ssh-config`, `ona prebuild`, `ona project`,
    `ona automation`-adjacent `ona webhook`, `ona user`, `ona group`, `ona config`, `ona login`,
    `ona whoami`, `ona version`
  Shared ports get "a URL with automatic TLS termination", "All shared URLs use HTTPS"
  https://ona.com/docs/ona/editors/overview.md and
  https://ona.com/docs/ona/integrations/cli.md

OPERATIONAL STATUS AND FAILED INSTALLS

Status vocabularies, side by side:
  Classic workspace: Starting, Running, Stopping, Stopped (orange, green, orange, red)
  Classic startup modal: Preparing, Building, Pending, Creating, Initializing
  Classic loading screen (third-party screenshot source): "Checking", "Parsing context ..."
  Ona environment: Running, stopped, archived (inventory table)
  Ona prebuild: Pending, Starting, Running, Stopping, Snapshotting, Completed, Failed,
                Cancelling, Cancelled, Deleting, Deleted
  Ona warm pool: Pending, Ready, Degraded, Deleting, Deleted
  Ona lifecycle stages: Create, Provision, Work, Stop, Archive

Where failures are shown and what the user gets:
  Prebuild failures: dedicated "prebuild logs", failures viewable for five days, plus a
    "Rerun prebuild" control
  Shared port denials: "Port Access Denied", "restricted by policy", "Retry"
  Stuck start: "if environment stays in a loading state for more than two minutes", check repo
    accessibility and "Settings > Git Authentications"
  Timeout: an error screen with no explanation. The open issue asking for a friendly
    explanation is still open (issue 7685, labels "needs visual design", "team: webapp")
  Start progress: no ETA, no per-phase detail. The open issue asking for it is still open
    (issue 3738, labels "component: dashboard", "meta: never-stale")
  Ona changelog shows the direction of travel: "Better error messages from Codex"
    (Aug 25, 2026), "Queue and steer Codex while it works" (Jul 31, 2026),
    "Automatically stop expired environments" Enterprise "Force-stop" (Nov 20, 2026),
    "Read-only billing and insights access" (Jun 1, 2026), "User budgets for AI usage"
    (Jun 10, 2026), "Maximum environment lifetime" (Mar 20, 2026),
    "Configure archive timing for environments" (Jun 5, 2026)
  https://ona.com/docs/changelog

--------------------------------------------------------------------------------
URLS ACTUALLY USED
--------------------------------------------------------------------------------

https://www.gitpod.io/docs - original brief URL, 308 redirect to ona.com/docs
https://www.gitpod.io/ - original brief URL, 308 redirect to ona.com
https://www.gitpod.io/docs/flex/overview - original brief URL, 308 redirect to a 404
https://www.gitpod.io/blog/introducing-gitpod-flex-faq - 308 redirect to a 404
https://ona.com/ - product homepage, "Ona is joining OpenAI" banner
https://ona.com/docs - documentation root, formerly gitpod.io/docs
https://ona.com/docs/llms.txt - full documentation index
https://ona.com/docs/changelog - product changelog, 2026 entries
https://ona.com/docs/changelog.md - same changelog, markdown form
https://ona.com/docs/ona/getting-started.md - product overview and onboarding cards
https://ona.com/docs/ona/quickstart.md - quickstart, prerequisites, load-state diagnostic
https://ona.com/docs/ona/create-first-project - Projects > New Project flow
https://ona.com/docs/ona/projects/overview.md - project settings tabs, environment classes
https://ona.com/docs/ona/projects/prebuilds.md - prebuild states, logs, retention
https://ona.com/docs/ona/projects/warm-pools.md - warm pool phases and settings labels
https://ona.com/docs/ona/environments - environment lifecycle stages
https://ona.com/docs/ona/environments/overview.md - lifecycle, editor access, persistence
https://ona.com/docs/ona/environments/archive-auto-delete.md - archive and auto-delete windows
https://ona.com/docs/ona/runners/overview.md - runner concept, AWS and GCP
https://ona.com/docs/ona/runners/aws/environment-classes.md - environment class fields and defaults
https://ona.com/docs/ona/editors/overview.md - IDE list, connection modes, extension id
https://ona.com/docs/ona/integrations/cli.md - ona CLI commands and auth
https://ona.com/docs/ona/integrations/ports.md - port sharing, access model, error copy
https://ona.com/docs/ona/automations/overview.md - Automations left nav label
https://ona.com/docs/ona/agents/overview.md - Agents, Organization Settings path
https://ona.com/docs/ona/organizations/overview.md - org resources
https://ona.com/docs/ona/organizations/insights - Insights left nav label and sections
https://ona.com/docs/ona/organizations/environment-inventory.md - Settings > Environments inventory
https://ona.com/docs/workshops/lab-1-environments - Ona dashboard, left side panel behaviour
https://ona.com/docs/classic/user/configure/overview.md - .gitpod.yml top-level keys
https://ona.com/docs/classic/user/references/gitpod-yml - full .gitpod.yml reference
https://ona.com/docs/classic/user/configure/workspaces.md - workspace launch and validation
https://ona.com/docs/classic/user/configure/workspaces/workspace-lifecycle - status labels
https://ona.com/docs/classic/user/configure/workspaces/workspace-classes - workspace classes
https://ona.com/docs/classic/user/configure/workspaces/gitpod-cli - gp CLI commands
https://ona.com/docs/classic/user/configure/workspaces/ports - ports vocabulary and tabs
https://ona.com/docs/classic/user/configure/repositories/prebuilds.md - Classic prebuilds
https://ona.com/docs/classic/user/references/ides-and-editors/overview.md - IDE connection methods
https://ona.com/docs/classic/user/references/ides-and-editors/vscode.md - VS Code Desktop flow
https://ona.com/docs/classic/payg/billing/overview.md - credits, billing page, update limit
https://ona.com/stories/gitpod-is-now-ona - September 2, 2025 rebrand announcement
https://ona.com/stories/gitpod-classic-payg-sunset - October 15, 2025 Classic PAYG end
https://ona.com/stories/migrating-from-classic-to-ona - migration and config split
https://ona.com/stories/ona-core-shutdown - October 31, 2026 Ona Cloud wind-down
https://github.com/gitpod-io/gitpod - repository README, stars, forks, status
https://github.com/gitpod-io/gitpod/blob/main/components/dashboard/src/menu/Menu.tsx - Classic left menu
https://raw.githubusercontent.com/gitpod-io/gitpod-docs/master/src/60_Dashboard.md - Classic dashboard
https://github.com/gitpod-io/gitpod/issues/3738 - open, no ETA on workspace start, 8 comments
https://github.com/gitpod-io/gitpod/issues/7685 - open, unfriendly timeout screen, 4 comments
https://github.com/gitpod-io/gitpod/issues/10021 - closed, billed for load time, 6 comments
https://github.com/gitpod-io/gitpod/issues/9629 - closed, workspace stops mid-work, 58 comments
https://github.com/gitpod-io/gitpod/issues/20224 - closed, VS Code connection drops, 18 comments
https://github.com/gitpod-io/gitpod/issues/1270 - closed, unsaved work lost on timeout, 20 upvotes
https://github.com/gitpod-io/gitpod/issues/20598 - closed, VS Code in browser on Flex, 8 upvotes
https://github.com/gitpod-io/gitpod/issues/12682 - closed, monorepo slower than Codespaces
https://github.com/gitpod-io/gitpod/issues/993 - closed, slow workspace start
https://github.com/gitpod-io/gitpod/issues/1081 - closed, workspaces take too long to start
https://github.com/gitpod-io/gitpod/issues/9789 - closed, skip prebuild loading
https://github.com/gitpod-io/gitpod/issues/12455 - closed, supervisor init hangs 20min
https://github.com/gitpod-io/gitpod/issues/7313 - closed, connection lost and workspace reload
https://github.com/gitpod-io/gitpod/issues/6761 - closed, websocket not working
https://news.ycombinator.com/item?id=45102431 - Gitpod is now Ona, 20 points, 4 comments
https://news.ycombinator.com/item?id=50121725 - Ona signup closed, 2 points, 1 comment
https://news.ycombinator.com/item?id=48491821 - OpenAI to acquire Ona, 47 points, 7 comments
https://news.ycombinator.com/item?id=33907897 - self-hosting ended, AGPL, 102 points, 65 comments
https://news.ycombinator.com/item?id=37934488 - cloud dev environments, 217 points, 236 comments
https://news.ycombinator.com/item?id=33569604 - Gitpod is in big trouble, 23 points, 12 comments
https://news.ycombinator.com/item?id=40242286 - So Long, Gitpod, 4 points, 4 comments
https://hn.algolia.com/api/v1/search?query=gitpod&tags=story&hitsPerPage=40 - HN story index
https://www.reddit.com/r/programming/comments/xj3vl4/why_i_left_gitpod/ - 48 upvotes, 16 comments
https://www.reddit.com/r/vscode/comments/ox0am2/experiences_with_gitpodio/ - archived, 5 years old
https://www.reddit.com/r/devops/comments/17wuvd6/what_are_the_downsides_or_problems_you_face/ - archived, 3 years old
https://ghuntley.com/tea - source post of "Why I left Gitpod"
https://www.tryorbye.com/products/gitpod/problems - third-party complaint aggregator, 58/100
https://nicelydone.club/examples/screens/35d25f2a-d45a-452b-a1e1-4f832073fc69 - loading screen strings

URLs that failed and are therefore not cited as evidence
https://ona.com/docs/flex/overview - HTTP 404
https://ona.com/docs/flex/billing - HTTP 404
https://ona.com/stories/introducing-gitpod-flex-faq - HTTP 404
https://ona.com/docs/classic/llms.txt - HTTP 404
https://ona.com/docs/classic/user/configure/prebuilds - HTTP 404
https://www.reddit.com/r/programming/comments/xj3vl4/why_i_left_gitpod/.json - served HTML, not JSON
