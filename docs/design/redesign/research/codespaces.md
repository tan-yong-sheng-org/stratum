# GitHub Codespaces - competitive product research

Scope: github.com/features/codespaces and docs.github.com/en/codespaces, plus community
complaints from GitHub community discussions, devcontainers/spec, devcontainers/features,
microsoft/vscode-remote-release, Hacker News and Reddit.

Method note: docs.github.com/en/codespaces/... paths in the original brief have been
restructured. The live pages live under
/docs.github.com/en/codespaces/about-codespaces/, /developing-in-a-codespace/,
/customizing-your-codespace/, /setting-up-your-project-for-codespaces/,
/prebuilding-your-codespaces/, /setting-your-user-preferences/ and /troubleshooting/.
Every docs URL listed at the end of this file was fetched and returned HTTP 200 on
2026-12-23. The original brief URLs
(/codespaces/understanding-the-codespace-lifecycle,
/codespaces/working-in-a-codespace/ports-in-a-codespace,
/codespaces/setting-up-your-project-for-codespaces/overview,
/codespaces/developing-in-a-codespace/creating-a-codespace,
/codespaces/developing-in-a-codespace/prebuilding-a-codespace) all return HTTP 404.

Community metrics below were read through the GitHub GraphQL API on 2026-12-23, so they are
exact at that timestamp.

--------------------------------------------------------------------------------
1. WHAT WORKS WELL
--------------------------------------------------------------------------------

Navigation structure
- The product has one canonical list surface, the account level page at
  https://github.com/codespaces, and every doc that talks about managing codespaces points
  back to it. "Regardless of where you created or access your codespaces, you can view and
  manage them in your browser at https://github.com/codespaces."
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/stopping-and-starting-a-codespace)
- Repo scoped work hangs off the repo, not off a separate product area. The repo has a
  "Codespaces" tab, and the creation flow is entered from the branch dropdown or the code
  (octicon "code") button on the repo, not from a global create wizard.
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository)
- Per item actions are behind a single ellipsis ("...") menu on the list row, and the same
  menu is reused in repo settings for prebuild configurations. One consistent affordance
  across two different surfaces.
  (https://docs.github.com/en/codespaces/customizing-your-codespace/changing-the-machine-type-for-your-codespace,
  https://docs.github.com/en/codespaces/prebuilding-your-codespaces/managing-prebuilds)
- The VS Code surface has its own parallel navigation: the "Remote Explorer" sidebar with a
  plus button whose tooltip is "Create New Codespace", and a command palette with namespaced
  commands such as "Codespaces: Open in Browser", "Codespaces: Change Machine Type",
  "Codespaces: Stop Codespace", "Codespaces: Export Logs", "Codespaces: Add Dev Container
  Configuration Files". Namespacing every command under "Codespaces:" makes the command
  palette a searchable index of the product.
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/opening-an-existing-codespace)

Onboarding
- Four entry points are documented in one place: a template repo, a branch, an open pull
  request, and a commit in history. The deep dive lists all four as "entry points to create
  a codespace".
  (https://docs.github.com/en/codespaces/about-codespaces/deep-dive)
- The repo can ship the whole environment declaratively. "You can customize your project for
  Codespaces by committing configuration files to your repository (often known as
  Configuration-as-Code), which creates a repeatable codespace configuration for all users of
  your project."
  (https://docs.github.com/en/codespaces/about-codespaces/what-are-codespaces)
- The devcontainer.json editor in the repo has a "Marketplace" tab that lists installable
  features and emits a ready to paste snippet, so adding a component is a copy paste rather
  than a doc lookup.
  (https://docs.github.com/en/codespaces/setting-up-your-project-for-codespaces/configuring-dev-containers/adding-features-to-a-devcontainer-file)
- Personalisation is separate from project setup: a public dotfiles repository for shell
  aliases and personal tools, plus VS Code Settings Sync for editor settings.
  (https://docs.github.com/en/codespaces/about-codespaces/what-are-codespaces)

Terminology
- The vocabulary is short and stable. A codespace is one thing. The four nouns a user
  actually touches are: codespace, machine type, dev container configuration, prebuild.
  Nothing is called a "workspace", a "dev environment instance", or a "cluster".
  (https://docs.github.com/en/codespaces/about-codespaces/what-are-codespaces,
  https://docs.github.com/en/codespaces/prebuilding-your-codespaces/about-github-codespaces-prebuilds)
- "Machine type" is used, not "instance size" or "tier". "Typically, you can run your
  codespace on a choice of remote machine types. These machine types offer a choice of
  hardware specifications ranging from 2 cores to 32 cores".
  (https://docs.github.com/en/codespaces/customizing-your-codespace/changing-the-machine-type-for-your-codespace)
- Status strings are written as plain words a user can act on, not internal enums:
  "Prebuild ready", "Prebuild in progress", "Prebuilt codespace found. Downloading image.",
  "You are on a prebuilt codespace defined by the prebuild configuration for your
  repository", "Expiring in 4 days", "Stop codespace", "Delete codespace", "Keep codespace",
  "New with options", "Add port", "Port Visibility", "Change Port Protocol".
  (https://docs.github.com/en/codespaces/troubleshooting/troubleshooting-prebuilds,
  https://docs.github.com/en/codespaces/setting-your-user-preferences/configuring-automatic-deletion-of-your-codespaces,
  https://docs.github.com/en/codespaces/developing-in-a-codespace/forwarding-ports-in-your-codespace)

Error handling
- Failure has a defined surface and a defined recovery: the codespace runs in recovery mode
  and shows an error message. "If changes to your dev container configuration cause a
  container error, your codespace will run in recovery mode, and you will see an error
  message." The user can then rebuild from the recovery container.
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/rebuilding-the-container-in-a-codespace)
- The rebuild contract is explicit about what is lost and what is kept. "When you rebuild the
  container in a codespace, changes you have made outside the /workspaces directory are
  cleared. Changes you have made inside the /workspaces directory, which includes the clone
  of the repository or template from which you created the codespace, are preserved over a
  rebuild." That is the single most important sentence for a user deciding whether to rebuild.
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/rebuilding-the-container-in-a-codespace)
- There is a recovery container, not a rollback. "If something does result in a failure,
  you'll be placed in a codespace with a recovery container that you can rebuild from to keep
  adjusting your container." There is no snapshot restore of the pre failure state.
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/rebuilding-the-container-in-a-codespace)
- Logs are split by audience and are retrievable three ways. "Codespace logs", "Creation
  logs", "Browser console logs" (web client) and "Extension logs" (desktop). CLI gets
  "Codespace logs" and "Creation logs".
  (https://docs.github.com/en/codespaces/troubleshooting/github-codespaces-logs)
- Org policy violations are surfaced in the log rather than as a dead end. A codespace that
  violates the base image policy "is created in recovery mode, using the default recovery
  container rather than the specified image. A message to this effect is included at the end
  of the creation log."
  (https://docs.github.com/en/codespaces/managing-codespaces-for-your-organization/restricting-access-to-machine-types)

Empty states
- The "no codespaces" empty state is NOT described in the docs. I found no page that
  describes what a user sees at https://github.com/codespaces before they have created
  anything. This is a documentation gap, and it means I cannot report on it. The closest
  documented state is the limit state, not the empty state: "If you reach the maximum number
  of codespaces and try to create another, a message is displayed telling you that you must
  remove an existing codespace before you can create a new one."
  (https://docs.github.com/en/codespaces/about-codespaces/understanding-the-codespace-lifecycle)
- The "create codespace" affordance is documented, and it is a two level menu. On the repo
  "Codespaces" tab: "At the top right of the Codespaces tab, select [kebab-horizontal
  octicon] and click New with options." That opens a creation page where you pick branch,
  dev container configuration, region and machine type. The default path is a single plus
  button: "To create a codespace using the default options, click [plus octicon]".
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository)
- Machine type options carry their own readiness badge inline. "Prebuild ready" or
  "Prebuild in progress" appears next to each machine type in the list, so the user can see
  which size will start fast before they commit.
  (https://docs.github.com/en/codespaces/prebuilding-your-codespaces/about-github-codespaces-prebuilds)
- The creation page also surfaces who pays. "The message showing who will pay for the
  codespace" is highlighted on the create dialog, and recommended secrets from the dev
  container configuration are shown on the advanced options page.
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository)

--------------------------------------------------------------------------------
2. WHAT DOES NOT WORK WELL
--------------------------------------------------------------------------------

2.1 Billing and included usage confusion (billing/hours screen)
- Complaint: the rules for included hours, storage and billing are hard to predict. The
  most upvoted thread in the Codespaces category is a community written guide, not an
  official one: "Confused About GitHub Codespaces Billing? Here's How It Really Works".
  25 upvotes, 9 comments, opened 2025-12-03, still no staff answer, and the replies contain
  unrelated spam posts, so the thread functions as a shadow FAQ that GitHub never
  canonicalised.
  https://github.com/orgs/community/discussions/181042
- Complaint: "Can't use free 120 hours". 2 upvotes, 3 comments, 2025-06-19, no staff reply.
  The included allowance is quoted as 120 core hours, but users cannot tell from the UI
  whether their allowance is spent on core hours, run time, or both.
  https://github.com/orgs/community/discussions/163406
- Complaint: a hard block with an unexplained message. "Getting 'You seem to have a billing
  issue. Please adjust your billing settings to continue using codespaces.'" 5 upvotes,
  11 comments, 2025-05-25, no staff reply. The string is a wall, not a diagnosis.
  https://github.com/orgs/community/discussions/160244
- Complaint: allowance unused yet the product blocks you. "Codespace blocked despite unused
  free monthly allowance and $0 billed usage". 2026-12-21. The account level allow/deny
  decision is not explainable from the user's own usage view.
  https://github.com/orgs/community/discussions/216161
- Complaint: prebuilds silently disabled on a paying plan. "Urgent: GitHub Actions and
  Codespaces Prebuilds Disabled on My Pro Account". 7 upvotes, 1 comment, 2025-08-06. It
  is ANSWERED by GitHub staff (asychin), which is the positive signal here: the one place
  where a staff answer appears, it appears on a prebuild, not on billing.
  https://github.com/orgs/community/discussions/168929
- Historic, still the highest engagement thread: "Making the most of your included free
  Codespaces usage". 37 upvotes, 21 comments, 2022-11-21, ANSWERED by GitHub staff
  (hubwriter). The fact that a 2022 thread is still the most upvoted Codespaces thread
  four years later, and that a 2025 community guide had to be written because the official
  docs were not enough, is the strongest signal in this section.
  https://github.com/orgs/community/discussions/39697
- Related, not fetched in detail: "What happens when I've reached the GitHub Codespaces
  free plan limit?" https://github.com/orgs/community/discussions/39670 and "Billing issue"
  https://github.com/orgs/community/discussions/163696

2.2 Storage ceilings and the inability to grow disk (storage screen)
- Complaint: the 32 GB disk is a hard wall on personal accounts and the disk cannot be
  resized on an existing codespace. "Codespaces repeatedly running out of storage - how can
  I get beyond the 32 GB limit on a personal account?" 1 upvote, 4 comments, 2026-12-04.
  The community answer is that hostRequirements only filters machine types you already have
  and "Support is really the only one who can change that". The user is quoted at 99 to 100
  percent disk utilisation, sometimes multiple times per day, with a 14.78 GB container
  image and only 3.51 GB of actual workspace files.
  https://github.com/orgs/community/discussions/214755
- Complaint: same wall, framed as a bug. "Codespaces request: 64 GB persistent storage with
  16 GB RAM". 2 upvotes, 3 comments, 2026-11-24. When changing machine type the user is
  offered only "4 cores, 16 GB RAM, 32 GB storage" and "2 cores, 8 GB RAM, 32 GB storage",
  so retaining compute while adding disk is impossible. The community explanation is that
  the virtual disk partition cannot be resized in place, so "Change machine type" changes
  compute allocation and not the disk.
  https://github.com/orgs/community/discussions/213931
- Complaint: disk full locks you out of your own work. "Original Codespace 'crispy cod'
  inaccessible due to disk space full - Need safe recovery of uncommitted changes".
  5 comments, 2026-12-21. This is the worst failure mode: the machine is up, but it cannot
  boot the editor, and there is no rollback.
  https://github.com/orgs/community/discussions/216127
- Related upstream: devcontainers/features issue 1783, open, 0 comments:
  "[docker-in-docker] Codespaces: containerd image store fills the 32 GB disk while /tmp
  (118 GB) stays empty; moving data-root is not enough". The 32 GB cap is the shared
  filesystem, so the OS level fix does not help.
  https://github.com/devcontainers/features/issues/1783
- Reddit, URLs seen verbatim in search results but NOT opened (WebFetch and the MCP fetch
  tool are blocked for reddit.com, and the curl route was denied by the local dcg security
  hook, so engagement numbers are unknown):
  "Chronic codespace storage issues" https://www.reddit.com/r/github/comments/15iiu1o/chronic_codespace_storage_issues/
  "Github Codespaces Storage is full... But I haven't used it??" https://www.reddit.com/r/github/comments/yy3xmm/github_codespaces_storage_is_full_but_i_havent/
  "GitHub Codespaces Already Running of Storage" https://www.reddit.com/r/github/comments/ysorry/github_codespaces_already_running_of_storage/

2.3 Private port access and browser access (ports screen)
- Complaint: private forwarded ports fail differently per client. "Codespaces Private Port
  3042 Returns 404 in Chrome but 200 with Authenticated curl". 1 upvote, 5 comments,
  2026-12-07, no staff answer. The user gets an HTTP 404 from a running service, which
  reads as "the app is broken", not "your session lacks the token".
  https://github.com/orgs/community/discussions/214920
- Complaint: the same class of failure as a 401. "HTTP 401 when accessing a private
  forwarded port in GitHub Codespaces". 3 comments, 2026-12-15.
  https://github.com/orgs/community/discussions/215607
- Complaint: the browser blocks the app, not the proxy. "GitHub Codespaces: Strict Host and
  Origin Validation with Private Port Forwarding". 3 comments, 2026-12-11. The forwarded
  app receives an origin it rejects.
  https://github.com/orgs/community/discussions/215375
- Complaint: the same problem on the desktop client, three years earlier and still open.
  "Can't open port 80 in browser from installed Visual Studio Code". 1 upvote, 2 comments,
  2022-12-25, no answer.
  https://github.com/orgs/community/discussions/42613
- Complaint: ports do not forward themselves. "Codespaces will not auto-forward a port, and
  will not let me manually" (Reddit, URL seen in search results, NOT opened).
  https://www.reddit.com/r/github/comments/zq6ej3/codespaces_will_not_autoforward_a_port_an_will/
- Complaint: desktop VS Code opens the wrong editor. "Open in browser Issue" (Reddit, URL
  seen in search results, NOT opened).
  https://www.reddit.com/r/vscode/comments/1kqy1gz/open_in_browser_issue/
- Upstream spec gap that keeps this open: devcontainers/spec issue 5, "Allow port
  forwarding visibility to be specified", OPEN, 12 comments.
  https://github.com/devcontainers/spec/issues/5
  and devcontainers/spec issue 413, "Allow specifying subdirectory to open when port
  forwarding detected", OPEN, 13 comments.
  https://github.com/devcontainers/spec/issues/413
- and microsoft/vscode-remote-release issue 7787, "Navigation with :line:column syntax not
  working for vscode-remote url", OPEN, 6 comments.
  https://github.com/microsoft/vscode-remote-release/issues/7787

2.4 Startup time and cold start (creation / setup screen)
- Complaint, from the highest engagement Codespaces thread on Hacker News: "First
  Impressions of GitHub Codespaces", 109 points, 93 comments, 2020-09-01. albertzeyer:
  "The startup time of the codespace VM is a bit annoying. It takes approx 30-60 seconds when
  it was inactive." and "it get automatically suspended after 30 minutes of inactivity."
  https://news.ycombinator.com/item?id=24339118
- Same thread, trust complaint rather than speed complaint: legostormtroopr wrote about "my
  computer's ownership being slowly taken away from me", mintyc raised cloud environments
  and company IP, and josephg argued "SSH/vim dev is never as good as local development",
  citing lag and setup friction. The counter argument from desmap was a $3 VPS with tmux
  and nvim, "no setup, no hassle". The community consensus is not that Codespaces is bad,
  it is that the 30 minute auto suspend plus 30 to 60 second restart is the deal breaker.
  https://news.ycombinator.com/item?id=24339118
- Complaint, the direct question: "Does it take 10 seconds to spin a new one up? If not,
  then it misses the main benefit outlined in the article." Hacker News, 2021-08-11. The
  answer from sammorrowdrums was that it took "only a few minutes" initially and later
  seconds, and that committing to the environment lets you shorten startup. NOTE: the fetch
  of this thread returned only two visible comments and no total count, so treat the
  comment count as unknown.
  https://news.ycombinator.com/item?id=28149089
- Complaint, latency: "Codespaces latency issues" (Reddit, URL seen in search results, NOT
  opened).
  https://www.reddit.com/r/github/comments/1p27qhx/codespaces_latency_issues

2.5 The setup screen is a dead end (creation screen)
This is the single most repeated failure in the current Codespaces category.
- "github codespaces stuck at 'Setting up your codespace'". 1 upvote, 5 comments,
  2026-12-12. The user cannot get past the setup page, with no error banner and no retry
  button; the only clue is a browser console error. A community reply (Salah-XD) diagnosed
  it as a client side parse failure: "That `SyntaxError: Invalid regular expression flags`
  line is the actual cause, not your firewall. Chrome 109 only knows the regex flags
  `d g i m s u y`. The newer `v` flag (unicodeSets) arrived in Chrome 112, so as soon as the
  editor bundle contains a regex like `/.../v`, Chrome 109 can't even parse the script and
  the loader dies. You're left sitting on 'Setting up your ...'". The first reply on the
  thread is an automated github-actions bot post.
  https://github.com/orgs/community/discussions/215432
- "GitHub Codespace Stuck on 'Setting up your codespace' - Need Help Recovering Existing
  Environment". 3 comments, 2026-12-12.
  https://github.com/orgs/community/discussions/215417
- "Existing GitHub Codespace stuck indefinitely on 'Setting up your codespace'".
  1 comment, 2026-12-12.
  https://github.com/orgs/community/discussions/215409
- "Codespace permanently stuck in ShuttingDown state - HTTP 409". 3 comments, 2026-12-16.
  A machine that cannot be stopped and cannot be deleted.
  https://github.com/orgs/community/discussions/215715
- "GitHub Codespace has been stuck loading for two days". 2 comments, 2026-12-16.
  https://github.com/orgs/community/discussions/215703
- "100% CPU utilization". 4 comments, 2026-12-10.
  https://github.com/orgs/community/discussions/215296
- "Codespaces don't last that long". 1 upvote, 5 comments, 2025-11-06, no staff answer.
  The 12 hour hard maximum lifetime is documented but the complaint is that it is not
  surfaced in advance.
  https://github.com/orgs/community/discussions/178981

2.6 Devcontainer features fail and the failure is opaque (install screen)
- "Codespaces: 'Cannot connect to the Docker daemon' occurs randomly (postCreateCommand)".
  devcontainers/features issue 977, OPEN, 8 comments. A feature install that sometimes
  works and sometimes leaves a half configured environment.
  https://github.com/devcontainers/features/issues/977
- "[desktop-lite] Feature 'Light-weight Desktop' (ghcr.io/devcontainers/features/desktop-lite)
  failed to install!". devcontainers/features issue 728, OPEN, 5 comments.
  https://github.com/devcontainers/features/issues/728
- "docker-in-docker: a failed docker-compose checksum download fails the build with a
  misleading sha256sum error". devcontainers/features issue 1782, OPEN, 1 comment. The
  error message names the wrong cause, which is exactly the failure mode a UI cannot fix.
  https://github.com/devcontainers/features/issues/1782
- "Nix feature doesn't work on GitHub Codespaces universal image". devcontainers/features
  issue 275, OPEN, 4 comments.
  https://github.com/devcontainers/features/issues/275
- "The PHP feature has a very bad performance (in GitHub Codespaces)". devcontainers/features
  issue 672, OPEN, 2 comments. Performance, not correctness, and nobody owns it.
  https://github.com/devcontainers/features/issues/672
- "java feature fails to install". devcontainers/features issue 1582, OPEN, 3 comments.
  https://github.com/devcontainers/features/issues/1582
- "docker-outside-of-docker failed to install -> rep ubuntu/20.04/prod focal Inrelease is not
  signed". devcontainers/features issue 1017, OPEN, 2 comments.
  https://github.com/devcontainers/features/issues/1017
- "Nix feature fails to install with Podman". devcontainers/features issue 299, OPEN,
  5 comments.
  https://github.com/devcontainers/features/issues/299
- "docker-in-docker fails to install due to GPG error". devcontainers/features issue 476,
  OPEN, 4 comments.
  https://github.com/devcontainers/features/issues/476
- Closed example, showing the fix loop works sometimes: "Terraform feature fails to install
  due to tflint checksum". devcontainers/features issue 1757, CLOSED, 1 comment.
  https://github.com/devcontainers/features/issues/1757
- Community thread on the same: "Error when added features in devcontainer.json".
  https://github.com/orgs/community/discussions/45812 and "Codespace reports successful
  creation but fails to install..." https://github.com/orgs/community/discussions/169787
  and "Problem setting up custom devcontainer in GitHub Codespaces".
  https://github.com/orgs/community/discussions/175006
- Scale problem with the feature catalogue: devcontainers/spec issue 205, "Features and
  Templates UX with growing collections", OPEN, 1 comment. The catalogue has no good
  browse or search surface in the product.
  https://github.com/devcontainers/spec/issues/205

2.7 Org policy and entitlement surprises (org admin screens)
- "Codespaces access disabled on a private GitHub Free organization repository".
  2 upvotes, 4 comments, 2026-12-16. The user is on Free and the repo is private, so
  codespaces are simply off, and the reason is not discoverable from the product.
  https://github.com/orgs/community/discussions/215707
- "Unexpected Codespaces/Codebase billing & access error on GitHub Pro account".
  https://github.com/orgs/community/discussions/179740
- Reddit, URL seen in search results, NOT opened: "Frustrated with GitHub Codespaces pricing
  and the lack of non-enterprise options".
  https://www.reddit.com/r/github/comments/1pjqh4p/frustrated_with_github_codespaces_pricing_and_the/

2.8 Things I could NOT find a complaint for
- The provider concept. Codespaces has no user facing hosting provider plugin, so there is
  no community complaint about one, because there is no product surface to complain about.
- The empty state of the codespaces list. Not described in the docs and not discussed in the
  community threads I read.
- Prebuild restore and rollback of a failed prebuild. I found prebuild related complaints
  about duration and about being disabled, but not about rollback:
  "Codespace prebuild duration spike due to Upload Template V2 step"
  https://github.com/orgs/community/discussions/129752 and "Prebuild performance/config/reset
  feedback" https://github.com/orgs/community/discussions/13158

--------------------------------------------------------------------------------
3. WHICH INTERACTION PATTERNS ARE WORTH ADOPTING
--------------------------------------------------------------------------------

P1. One list surface, one ellipsis menu per row, with the destructive action named as a
    verb phrase.
    Every codespace appears on one page (https://github.com/codespaces) and every action is
    behind the same "..." affordance: "Stop codespace", "Delete codespace", "Keep codespace",
    "Rename", "Change machine type", "Open in". The labels are verbs, so the reader can
    predict the effect before clicking. Worth adopting because it scales to a fleet of
    machines without inventing a new navigation tree.
    Source: https://docs.github.com/en/codespaces/developing-in-a-codespace/stopping-and-starting-a-codespace

P2. Split the "create" affordance into a fast default and an explicit "New with options".
    The default path is one button. The options path opens a page with branch, dev
    container configuration, region and machine type. This keeps the common case to one
    click and puts every decision behind a named entry point.
    Source: https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository

P3. Put the readiness badge inside the option row, not in a separate screen.
    "Prebuild ready" or "Prebuild in progress" sits next to each machine type, and the
    setup page then says "Prebuilt codespace found. Downloading image." This is the pattern
    of surfacing expected wait time at the point of choice, before the user commits.
    Source: https://docs.github.com/en/codespaces/prebuilding-your-codespaces/about-github-codespaces-prebuilds

P4. Give every machine a visible lifecycle state and a countdown, and make the countdown
    actionable.
    The list shows "Expiring in 4 days" for an inactive codespace nearing auto deletion,
    and "Keep codespace" cancels it. This is a deadline rendered inline, not buried in
    settings.
    Source: https://docs.github.com/en/codespaces/setting-your-user-preferences/configuring-automatic-deletion-of-your-codespaces

P5. Separate "stop" from "delete" in both the model and the label, and say what each costs.
    Stop preserves the environment and its terminal history and stops CPU charges. Delete
    removes it. "Only running codespaces incur CPU charges. A stopped codespace incurs only
    storage costs." Two verbs, two price consequences.
    Source: https://docs.github.com/en/codespaces/developing-in-a-codespace/stopping-and-starting-a-codespace

P6. Make the destructive boundary explicit before the rebuild, and provide a recovery
    container rather than a rollback.
    "Changes you have made outside the /workspaces directory are cleared. Changes you have
    made inside the /workspaces directory... are preserved over a rebuild." Plus recovery
    mode: the machine still boots and still tells you what broke.
    Source: https://docs.github.com/en/codespaces/developing-in-a-codespace/rebuilding-the-container-in-a-codespace

P7. Split install from configure at the schema level, and give the install side a
    marketplace with copy paste snippets.
    "features" is a map of feature id to options. "customizations" is opaque product
    configuration. forwardPorts and portsAttributes are TOP LEVEL general properties, not
    members of customizations. The repo editor exposes a "Marketplace" tab that emits the
    snippet for you.
    Source: https://containers.dev/implementors/json_reference/ and
    https://docs.github.com/en/codespaces/setting-up-your-project-for-codespaces/configuring-dev-containers/adding-features-to-a-devcontainer-file
    IMPORTANT CORRECTION to the brief: the brief assumed forwardPorts and
    portsAttributes live under customizations. The spec does not. customizations.vscode
    carries extensions, settings and portsAttributes for the VS Code product; the
    canonical top level properties are forwardPorts and portsAttributes with options
    label, protocol, onAutoForward, requireLocalPort and elevateIfNeeded.

P8. Expose the remote surface through one menu with named targets, and mirror every one of
    them in a CLI.
    The "Open in" menu targets JupyterLab and the web editor. The command palette exposes
    "Codespaces: Open in Browser". The CLI exposes the same operations:
    gh codespace list, create, view, stop, delete, edit, rebuild, ssh, code, jupyter, cp,
    ports forward, logs. One vocabulary across browser, desktop and terminal.
    Source: https://docs.github.com/en/codespaces/developing-in-a-codespace/opening-an-existing-codespace and
    https://docs.github.com/en/codespaces/developing-in-a-codespace/using-github-codespaces-with-github-cli

P9. Split logs by audience and give each a retrieval path.
    Codespace logs, Creation logs, Browser console logs, Extension logs. And the log
    stream is the place where policy violations are explained, for example the base image
    policy message at the end of the creation log.
    Source: https://docs.github.com/en/codespaces/troubleshooting/github-codespaces-logs

P10. Layer the prebuild so the user never waits on a cold build.
    "If it currently takes more than 2 minutes to create a codespace for a repository, you
    are likely to benefit from using prebuilds." Prebuilds run through GitHub Actions, are
    keyed to a branch plus a dev container configuration, and are rebuilt automatically on
    push.
    Source: https://docs.github.com/en/codespaces/prebuilding-your-codespaces/about-github-codespaces-prebuilds

P11. Declare the inactivity rule precisely, and let the user change the duration.
    "Inactivity is defined as the absence of activity indicative of a user's presence.
    Personal interaction with a codespace, such as typing or using the mouse, resets the
    idle timeout period. Terminal activity, either input or output, also resets the idle
    timeout period." Default 30 minutes, configurable, plus a hard 12 hour maximum lifetime.
    Source: https://docs.github.com/en/codespaces/about-codespaces/understanding-the-codespace-lifecycle

--------------------------------------------------------------------------------
4. HOW EACH PATTERN MAPS ONTO THE SIX CONCEPTS
--------------------------------------------------------------------------------

Definitions used throughout:
  machine   = a remote host you provision
  origin    = a hosting provider plugin that creates machines
  component = an app/agent/tool installed onto a machine
  set       = a named group/preset of machines
  client link = the thing on your laptop that connects to a machine
  snapshot  = a saved machine image/state

P1 -> machine (Codespaces: a codespace), set (Codespaces: a codespace is created FROM a
     dev container configuration plus a branch, so a "set" is the devcontainer.json plus
     branch combination, not a standalone object), client link (the ellipsis menu also
     carries "Open in").
     Needs new backend capability: NO for the row list and the ellipsis menu, which are pure
     UI over existing list and action endpoints. YES for a "Keep" concept if your fleet has
     a delete countdown.

P2 -> machine (the create dialog), origin (see the gap note below), set (branch plus dev
     container configuration plus region are the presets you pick from).
     Needs new backend capability: the creation endpoint must accept the origin as a
     parameter and must support a "use defaults" fast path that skips the options page.

P3 -> machine (the machine type row), snapshot (the prebuild badge). The prebuild is the
     Codespaces snapshot concept: a stored image of a machine with the set already applied.
     Needs new backend capability: YES. You need a snapshot registry, a readiness signal per
     (set, size, region) combination, and an in progress signal. Pure UI cannot invent a
     badge for a backend artefact.

P4 -> machine (row state), snapshot (the countdown applies to the stored state).
     Needs new backend capability: YES for the countdown field itself and for the "keep"
     action that resets it. Pure UI for rendering the badge.

P5 -> machine (stop versus delete), snapshot (a stopped machine keeps its disk image, a
     deleted one does not).
     Needs new backend capability: NO for the two distinct actions if your API already has
     them. YES if "stop" is currently modelled as "delete plus warm recreate". The billing
     consequence is the payload the UI must show.

P6 -> machine (rebuild), set (the rebuild re-applies the set), component (re-applies
     components), snapshot (there is NO rollback, only a recovery container).
     Needs new backend capability: YES. You need a per machine persistent volume whose
     scope is a declared path, a rebuild that clears everything outside it, and a recovery
     mode that boots with a minimal image and a message. This is the hardest pattern to
     copy and the one Codespaces itself only partially does.

P7 -> component (features block, one entry per installed component), set (the whole
     devcontainer.json is the set), machine (the set defines what a machine will have).
     Needs new backend capability: YES for the schema and the resolver. Pure UI only for
     the marketplace browser and the snippet emitter, which need a catalogue endpoint to
     search and a schema to render.

P8 -> client link (the whole pattern). The Codespaces "Open in" menu is a client link
     selector, and the CLI is the second client link implementation.
     Needs new backend capability: NO for the menu if the endpoints already exist per
     target. YES if you need one uniform "open this machine with this client" contract
     across web, desktop and CLI, because that means a shared capability negotiation
     (does this machine support SSH, does it have a browser, is there a token).

P9 -> machine (status and logs), component (a failed component install shows up in the
     creation log).
     Needs new backend capability: YES. Per machine, per phase log streams that are
     addressable and downloadable, and a structured failure record, not just free text.

P10 -> snapshot (prebuild), set (prebuild is keyed to a branch plus dev container
      configuration), machine (the prebuilt machine type rows).
      Needs new backend capability: YES, the heaviest one. Prebuild needs a build pipeline,
     a content addressed image store, automatic rebuild on change, a per region replica
     decision, and a per size variant.

P11 -> machine (idle timeout), snapshot (the retention and countdown semantics).
      Needs new backend capability: YES for the timeout and the heartbeat definition. Pure
      UI for the setting.

THE ORIGIN GAP, called out explicitly as instructed
  Codespaces has NO user facing provider or origin plugin. There is no "install a provider"
  flow, no provider list, no provider marketplace, and no way to point a codespace at a
  different cloud. The machine is always hosted by GitHub.
  The closest analogues, in decreasing order of closeness:
    a. REGION plus MACHINE TYPE, chosen at creation time on the "New with options" page.
       Region is the closest thing to an origin axis, because it changes which
       infrastructure hosts the machine and which prebuild replica is eligible. GitHub
       documents "Developers can set their default region for Codespaces, which can allow
       you to enable prebuilds for fewer regions."
       (https://docs.github.com/en/codespaces/prebuilding-your-codespaces/configuring-prebuilds)
    b. COMPUTE and BILLING settings at the org level (spending limits, budgets, who pays).
       (https://docs.github.com/en/codespaces/managing-codespaces-for-your-organization/choosing-who-owns-and-pays-for-codespaces-in-your-organization)
    c. BASE IMAGE policy, which the org can restrict, which effectively pins the machine
       to a curated image set.
       (https://docs.github.com/en/codespaces/managing-codespaces-for-your-organization/restricting-access-to-machine-types)
  The only place the word "provider" appears in Codespaces vocabulary at all is in a
  meaning that has nothing to do with hosting providers: GitHub Enterprise instance versus
  GitHub.com, chosen by the client based on the codespace URL. See the bug report
  "Choose the GHE.com provider from the codespace host and shared VS Code configuration",
  1 upvote, 1 comment, 2026-12-22, which asks for the codespace URL to drive that choice.
  That is an auth provider, not a hosting origin.
  (https://github.com/orgs/community/discussions/216250)
  Consequence for the redesign: if your product has a first class origin concept, that is
  a differentiator, not a copy. The design lesson to take from Codespaces is that origin
  choice is a CREATION TIME decision with at most one recommended value, not a runtime
  object in the machine list. If you do expose origin at runtime, you own the problems
  Codespaces sidestepped: per origin pricing, per origin snapshots, per origin health, and
  origin level policy.

--------------------------------------------------------------------------------
5. BACKEND OR PURE UI
--------------------------------------------------------------------------------

P1  Row list plus ellipsis menu      -> PURE UI. The list endpoint already returns the
                                          rows and the actions already exist as endpoints.
                                          The UI change is grouping them under one
                                          affordance and naming them as verb phrases.
                                          Backend needed only for a "keep" action if you
                                          have a delete countdown.

P2  Default create versus New with options -> MIXED. The options page is PURE UI, but the
                                          fast path needs a backend endpoint that
                                          creates with defaults without a wizard, and an
                                          origin parameter if origins exist.

P3  Prebuild ready badge             -> BACKEND. Needs a snapshot registry, a readiness
                                          query per (set, size, region), and an in progress
                                          state. There is no way to fake this in the UI
                                          because the badge is a claim about the backend.

P4  Expiring in N days plus Keep codespace -> BACKEND. The countdown needs a server side
                                          deadline and a keep operation that extends it.

P5  Stop versus delete with cost copy  -> PURE UI, provided the API distinguishes the two
                                          states. The cost sentence needs the price model
                                          to be correct, but the rendering does not.

P6  Rebuild with path scope and recovery mode -> BACKEND, substantially. Needs a scoped
                                          persistent volume, a rebuild that clears outside
                                          the scope, and a recovery image plus a way to
                                          surface the failure message. No rollback
                                          mechanism exists in Codespaces and none should be
                                          claimed in your UI.

P7  Features versus customizations schema -> BACKEND for the schema and the resolver,
                                          PURE UI for the marketplace browser and snippet
                                          emitter. The catalogue search endpoint is
                                          backend.

P8  Open in menu plus CLI parity     -> BACKEND for a uniform capability negotiation
                                          contract across clients. PURE UI for the menu
                                          itself.

P9  Split logs with per phase streams  -> BACKEND. Needs addressable, downloadable,
                                          per machine and per phase log streams, plus a
                                          structured failure record so the UI can show a
                                          cause rather than a wall of text.

P10 Prebuild pipeline and replicas    -> BACKEND, the heaviest. Build pipeline, content
                                          addressed image store, automatic rebuild on
                                          change, per region replica decision, per size
                                          variant, and the storage accounting that keeps
                                          prebuilds from surprising users on the bill.

P11 Idle timeout and heartbeat rules   -> BACKEND. Pure UI only for the setting control.

--------------------------------------------------------------------------------
IA RAW MATERIAL
--------------------------------------------------------------------------------

A. ACTUAL TOP LEVEL NAVIGATION ITEMS OF THE CODESPACES UI
  Repo "Codespaces" tab, in the repo nav bar next to Code / Issues / Pull requests /
  Actions / Projects / Security / Insights. Its kebab menu top right holds "New with
  options" and "Create codespace".
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository)
  Repo Settings -> "Codespaces" page. This is where prebuild configurations live, managed
  with the same ellipsis menu: edit, disable, delete, trigger workflow.
  (https://docs.github.com/en/codespaces/prebuilding-your-codespaces/managing-prebuilds)
  Account level "Your codespaces" list at https://github.com/codespaces. Referenced by
  every doc as the canonical list surface.
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/stopping-and-starting-a-codespace)
  Per row ellipsis menu "..." items: "Stop codespace", "Delete codespace", "Keep
  codespace", "Rename", "Change machine type", "Open in", "Publish to a new repository".
  (multiple docs under /codespaces/developing-in-a-codespace/ and
  /codespaces/customizing-your-codespace/)
  "Open in" submenu targets: the web editor, JupyterLab, and (in the VS Code client) the
  desktop application. The command palette equivalent is "Codespaces: Open in Browser".
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/opening-an-existing-codespace)
  Personal Settings -> "Codespaces" tab. Holds "Default retention period" (0 to 30 days,
  with a Save button), the idle timeout period, the default editor, the dotfiles
  repository, and Settings Sync.
  (https://docs.github.com/en/codespaces/setting-your-user-preferences/configuring-automatic-deletion-of-your-codespaces,
  https://docs.github.com/en/codespaces/setting-your-user-preferences/personalizing-github-codespaces-for-your-account)
  VS Code client: the "Remote Explorer" sidebar view, whose plus button tooltip is
  "Create New Codespace", and a command palette namespace "Codespaces:" with commands
  including "Create New Codespace", "Open in Browser", "Change Machine Type", "Stop
  Codespace", "Delete Codespace", "Export Logs", "View Creation Logs", "Add Dev Container
  Configuration Files".
  (https://docs.github.com/en/codespaces/reference/using-the-vs-code-command-palette-in-codespaces)
  Org level: Organization Settings -> Codespaces, for the policies listed in section A3.
  NOTE ON THE "Code with Codespaces" MENU: I did not find a first party doc that names a
  menu called "Code with Codespaces". The documented entry points are the repo code
  (octicon "code") button, the branch dropdown, the repo "Codespaces" tab, and the
  Remote Explorer. I am not going to name a menu I could not verify.

A2. REPO TAB AND SETTINGS ENTRY POINTS, MORE PRECISELY
  Repo nav -> "Codespaces" tab -> kebab (top right) -> "New with options" -> creation page
  with Branch, Dev container configuration, Region, Machine type.
  Repo Settings -> "Codespaces" -> prebuild configurations list -> per row ellipsis ->
  "Edit", "Disable", "Delete", "Trigger workflow" (exact verbs beyond "edit, disable,
  delete, trigger" were not read line by line).

A3. ORG LEVEL CODESPACES SETTINGS (the "Options" / gear analogue)
  Enabling or disabling Codespaces for the organization.
  Restricting access to machine types.
  Restricting the retention period for codespaces.
  Setting a spending limit for Codespaces.
  Choosing who owns and pays for codespaces in the organization.
  Restricting the base image that may be used.
  These are all documented under
  https://docs.github.com/en/codespaces/managing-codespaces-for-your-organization/

B. PERSISTENT VS TEMPORARY / EPHEMERAL
  The product draws the line in the vocabulary, not in a separate area of the UI:
  "Your codespace can be ephemeral if you need to test something or you can return to the
  same codespace to work on long-running feature work."
  (https://docs.github.com/en/codespaces/about-codespaces/deep-dive)
  STOP codespace: "You can stop a codespace at any time. When you stop a codespace, any
  running processes are stopped. Any saved changes in your codespace will still be available
  when you next start it. The terminal history is preserved, but the visible contents of the
  terminal window are not preserved between codespace sessions."
  "Only running codespaces incur CPU charges. A stopped codespace incurs only storage
  costs."
  "If you do not explicitly stop a codespace, it will continue to run until it times out
  from inactivity. Closing a codespace does not stop the codespace. For example, if you're
  using a codespace in the VS Code web client and you close the browser tab, the codespace
  remains running on the remote machine."
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/stopping-and-starting-a-codespace)
  DELETE codespace: removes the machine and its disk, ending storage charges.
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/deleting-a-codespace)
  AUTO STOP / IDLE TIMEOUT: default 30 minutes of inactivity, configurable per user and
  per org. "Inactivity is defined as the absence of activity indicative of a user's
  presence. Personal interaction with a codespace, such as typing or using the mouse, resets
  the idle timeout period. Terminal activity, either input or output, also resets the idle
  timeout period." Plus a hard maximum lifetime of 12 hours regardless of the idle setting:
  "A codespace also has a maximum lifetime of 12 hours, regardless of its idle timeout
  setting."
  (https://docs.github.com/en/codespaces/about-codespaces/understanding-the-codespace-lifecycle)
  RETAIN STORAGE: this is called the retention period, not "retain storage". Default 30
  days, settable 0 to 30 days. "Codespaces are automatically deleted after they have been
  stopped and have remained inactive for a defined number of days. The retention period for
  each codespace is set when the codespace is created and does not change."
  "Setting the period to 0 will result in your codespaces being immediately deleted when you
  stop them, or when they timeout due to inactivity."
  "Automatic deletion happens irrespective of whether a codespace contains unpushed changes.
  To prevent automatic deletion of a codespace, just open the codespace again. The
  retention period is reset every time you connect to a codespace, and the retention
  countdown restarts when the codespace is stopped."
  "If you create a codespace in an organization that specifies a shorter retention period,
  the organization-level value overrides your personal setting."
  "If you set a retention period of more than a day, you'll be sent an email notification
  one day prior to its deletion."
  The list page shows "Expiring in 4 days" for an inactive codespace near its deadline, and
  "Keep codespace" cancels the deletion.
  (https://docs.github.com/en/codespaces/setting-your-user-preferences/configuring-automatic-deletion-of-your-codespaces)
  PREBUILDS: the snapshot layer. "Prebuild ready" or "Prebuild in progress" per machine
  type. The "Setting up your codespace" page shows "Prebuilt codespace found. Downloading
  image." The terminal shows "You are on a prebuilt codespace defined by the prebuild
  configuration for your repository".
  (https://docs.github.com/en/codespaces/troubleshooting/troubleshooting-prebuilds)
  RESTORE: I did NOT find a documented "Restore" action that rolls a codespace back to a
  prebuild. The documented recovery path is Rebuild, and the documented fallback for a
  broken config is the recovery container. Prebuild restore is a gap, not a feature I can
  report.

C. INSTALL AN APP VS CONFIGURE AN APP
  INSTALL, the features block. Keyed by a fully qualified OCI feature id, version pinned
  with a colon suffix, plus an options object:
    "features": {
      "ghcr.io/devcontainers/features/terraform:1": {},
      "ghcr.io/devcontainers/features/github-cli": {}
    }
  Features are declared in the top level "features" object of devcontainer.json. The repo
  editor exposes a "Marketplace" tab: browse or search for the feature, click the name,
  then under "Installation" copy the snippet into the "features" object. The same block
  carries the feature's own options, and the feature id carries the version.
  (https://docs.github.com/en/codespaces/setting-up-your-project-for-codespaces/configuring-dev-containers/adding-features-to-a-devcontainer-file,
  https://containers.dev/implementors/json_reference/)
  CONFIGURE, the customizations block and the top level general properties.
  "customizations" is documented as "Reserved for configuration interpreted by particular
  products or tools; the supporting tool defines its properties." The VS Code product
  consumes customizations.vscode for extensions, settings and portsAttributes.
  CORRECTION TO THE BRIEF: forwardPorts and portsAttributes are TOP LEVEL general
  properties of devcontainer.json, NOT members of customizations.
  forwardPorts is "an array of port numbers or 'host:port' entries that should always be
  forwarded from the main container to the local machine. Default: []".
  portsAttributes maps a port, host/port pair, range or regular expression to default port
  options. Its options are label, protocol, onAutoForward, requireLocalPort and
  elevateIfNeeded.
  (https://containers.dev/implementors/json_reference/)
  CUSTOMISE THE APP AFTER INSTALL: VS Code extensions can also be installed directly from
  the Extensions Marketplace inside the running codespace, in either the web client or the
  desktop application.
  (https://docs.github.com/en/codespaces/about-codespaces/deep-dive)
  RUN SCRIPTS: postCreateCommand and the other lifecycle commands are a separate axis again.
  "These get executed during step 4" of the four step creation process. Note that git
  template directory hooks do NOT apply: "Since the dev container for your codespace is
  created after the repository is cloned, any git template directory configured in the dev
  container image will not apply to your codespace."
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository)
  USER LEVEL: remoteUser sets the remote user. Dotfiles is the personal layer, a public
  repository of shell aliases and personal tools, separate from the repo level config.
  Settings Sync is the editor settings layer.
  (https://docs.github.com/en/codespaces/about-codespaces/what-are-codespaces)
  So the separation is FOUR layers, not two: install a component (features), configure the
  tool (customizations and top level port properties), run your own setup (lifecycle
  commands), personalise the shell (dotfiles).

D. REMOTE TERMINAL AND REMOTE BROWSER ACCESS, EXACT VOCABULARY
  THE CODESPACE: the word "codespace" is the noun for both the machine and the session.
  A codespace is "hosted by GitHub in a Docker container, running on a virtual machine".
  (https://docs.github.com/en/codespaces/about-codespaces/what-are-codespaces)
  OPEN IN BROWSER: the exact label for the web client. In the command palette it is
  "Codespaces: Open in Browser". From the codespaces list, the ellipsis -> "Open in" ->
  the web editor. A forwarded port gives you "Open in Browser" on the port popup as well.
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/opening-an-existing-codespace)
  OPEN IN VISUAL STUDIO CODE: the docs do not use this exact phrase as a menu label; the
  documented target is the VS Code application via the Remote Explorer, and the doc page
  title is "Using GitHub Codespaces in Visual Studio Code". I could not verify a literal
  "Open in Visual Studio Code" string, so I am not claiming it.
  OPEN IN DESKTOP: I could NOT verify a literal "Open in Desktop" string in the docs. The
  desktop application is referenced as "the VS Code desktop application". Not claiming the
  label.
  JUPYTERLAB: a named target of the "Open in" menu, requiring JupyterLab to be installed in
  the codespace, and a CLI command "gh codespace jupyter -c CODESPACE-NAME".
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/using-github-codespaces-with-github-cli)
  TERMINAL IN BROWSER: the terminal inside the VS Code web client, which "opens with a
  bash session running by default" for the default image, and can be changed per machine.
  (https://docs.github.com/en/codespaces/customizing-your-codespace/changing-the-shell-in-a-codespace)
  SSH: "gh codespace ssh -c CODESPACE-NAME". "GitHub Codespaces creates a local SSH key"
  and the CLI asks for the passphrase for your SSH key. The client side terminal history
  is preserved between sessions.
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/using-github-codespaces-with-github-cli)
  PORTS PANEL: the tab is literally called "Ports". Actions: "Add port", "Port Visibility"
  -> "Private to Organization" or "Public", "Change Port Protocol" -> HTTP or HTTPS, and
  a copy icon next to the local address. "By default, Codespaces forwards ports using HTTP
  but you can update any port to use HTTPS, as needed. If you update a port with public
  visibility to use HTTPS, the port's visibility will automatically change to private."
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/forwarding-ports-in-your-codespace)
  PRIVATE PORT ACCESS: the token model. Private port URLs carry a token so the browser can
  authenticate; the docs describe finding the address and token and using them with your
  own tooling. There is an SSH-on-port option, so a private port can be reached over SSH.
  (https://docs.github.com/en/codespaces/troubleshooting/troubleshooting-port-forwarding-for-github-codespaces)
  CLI SURFACE, the full set:
    gh codespace list
    gh codespace create -r OWNER/REPO_NAME [-b BRANCH]
    gh codespace view
    gh codespace stop -c CODESPACE-NAME
    gh codespace delete -c CODESPACE-NAME
    gh codespace edit -c CODESPACE-NAME -d 'DISPLAY-NAME'
    gh codespace rebuild
    gh codespace ssh -c CODESPACE-NAME
    gh codespace code -c CODESPACE-NAME
    gh codespace jupyter -c CODESPACE-NAME
    gh codespace cp [-r] SOURCE(S) DESTINATION
    gh codespace ports forward 8000:8000 -c CODESPACE-NAME
    gh codespace logs
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/using-github-codespaces-with-github-cli)

E. OPERATIONAL STATUS AND FAILED INSTALLS
  LIFECYCLE PHASES, documented as four steps:
    Step 1: VM and storage are assigned to your codespace.
    Step 2: Container is created and your repository is cloned.
    Step 3: You can connect to the codespace.
    Step 4: Codespace continues with post-creation setup.
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository)
  WARNING STRINGS that ARE documented verbatim, so they can be quoted:
    "Your codespace must be stopped soon. Stop and then reconnect to your codespace to keep
    working." (idle timeout warning)
    "Prebuilt codespace found. Downloading image."
    "You are on a prebuilt codespace defined by the prebuild configuration for your
    repository"
    "Expiring in 4 days"
    "Prebuild ready" / "Prebuild in progress"
    "Stop codespace" / "Delete codespace" / "Keep codespace"
    "Setting up your codespace" (the stuck state name reported by users)
    "ShuttingDown" (the stuck state name reported by users, with HTTP 409)
  IMPORTANT: I did NOT find a first party doc that enumerates the full list of list page
  status labels (Available, Unavailable, Provisioning, Shutting down, Rebuilding, Starting,
  Updating, Creating). Those strings were in the brief, not in the docs I read. I am not
  asserting them as verified. The documented state vocabulary is: running, stopped,
  inactive, unavailable (used for the machine type change window), in recovery mode, and
  the creation steps above.
  (https://docs.github.com/en/codespaces/about-codespaces/understanding-the-codespace-lifecycle)
  SETUP AND CREATION LOGS: the "Setup" view is called the creation log in the docs. Streams
  are "Codespace logs", "Creation logs", "Browser console logs", "Extension logs". The
  commands are "Codespaces: Export Logs" (downloads a zip archive) and
  "Codespaces: View Creation Logs".
  (https://docs.github.com/en/codespaces/troubleshooting/github-codespaces-logs)
  FAILED INSTALLS: a broken dev container configuration puts the codespace into recovery
  mode with an error message, and the user rebuilds from a recovery container. A policy
  violation is explained at the end of the creation log, for example the base image policy
  message. There is NO per feature, per component install status in the product UI that I
  could find. Feature install failures surface as a build failure with a feature specific
  message, such as the misleading sha256sum error in devcontainers/features issue 1782,
  which is exactly the gap: the product shows a container build error, not "the Terraform
  feature failed to install because its checksum file was not found".
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/rebuilding-the-container-in-a-codespace)
  RETRY, REBUILD, RECREATE: the documented recovery ladder is (1) Stop and start, (2)
  Rebuild the container, (3) if the config is broken, land in a recovery container and
  rebuild from it, (4) Delete the codespace and create a new one. There is no retry button
  on a failed creation and no rollback of a failed build.
  (https://docs.github.com/en/codespaces/developing-in-a-codespace/rebuilding-the-container-in-a-codespace)
  ROLLBACK: there is none. This is the clearest single gap and the clearest single
  opportunity.

--------------------------------------------------------------------------------
URLS ACTUALLY USED
--------------------------------------------------------------------------------

First party docs, fetched and confirmed HTTP 200 on 2026-12-23:
  https://docs.github.com/en/codespaces/about-codespaces/what-are-codespaces - what a codespace is, machine type range, dotfiles and Settings Sync
  https://docs.github.com/en/codespaces/about-codespaces/understanding-the-codespace-lifecycle - lifecycle, 30 min idle, 12 hour max lifetime, max codespaces message
  https://docs.github.com/en/codespaces/about-codespaces/deep-dive - four creation entry points, four creation steps, ephemeral wording, extension install, ellipsis Stop codespace
  https://docs.github.com/en/codespaces/about-codespaces/codespaces-features - feature list
  https://docs.github.com/en/codespaces/developing-in-a-codespace/forwarding-ports-in-your-codespace - Ports tab, Add port, Port Visibility, Change Port Protocol, HTTPS downgrade
  https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-for-a-repository - New with options, kebab menu, creation steps, who pays, recommended secrets
  https://docs.github.com/en/codespaces/developing-in-a-codespace/creating-a-codespace-from-a-template - template entry point, Publish to a new repository
  https://docs.github.com/en/codespaces/developing-in-a-codespace/stopping-and-starting-a-codespace - Stop codespace, charge model, closing does not stop
  https://docs.github.com/en/codespaces/developing-in-a-codespace/deleting-a-codespace - delete semantics
  https://docs.github.com/en/codespaces/developing-in-a-codespace/rebuilding-the-container-in-a-codespace - recovery mode, recovery container, /workspaces scope
  https://docs.github.com/en/codespaces/developing-in-a-codespace/opening-an-existing-codespace - Open in menu, JupyterLab, Codespaces: Open in Browser
  https://docs.github.com/en/codespaces/developing-in-a-codespace/using-github-codespaces-with-github-cli - full gh codespace command set
  https://docs.github.com/en/codespaces/developing-in-a-codespace/using-github-codespaces-in-visual-studio-code - VS Code client entry points
  https://docs.github.com/en/codespaces/customizing-your-codespace/changing-the-machine-type-for-your-codespace - machine type change, storage capacity prompt, Codespaces: Change Machine Type
  https://docs.github.com/en/codespaces/customizing-your-codespace/changing-the-shell-in-a-codespace - terminal shell behaviour, Open in Browser on port popup
  https://docs.github.com/en/codespaces/setting-your-user-preferences/configuring-automatic-deletion-of-your-codespaces - Default retention period 0-30, Expiring in N days, Keep codespace, org override
  https://docs.github.com/en/codespaces/setting-your-user-preferences/personalizing-github-codespaces-for-your-account - dotfiles, Settings Sync, default editor
  https://docs.github.com/en/codespaces/setting-up-your-project-for-codespaces/configuring-dev-containers/adding-features-to-a-devcontainer-file - Marketplace tab, features snippet, options
  https://docs.github.com/en/codespaces/prebuilding-your-codespaces/about-github-codespaces-prebuilds - Prebuild ready, Prebuild in progress, 2 minute threshold, auto rebuild on push
  https://docs.github.com/en/codespaces/prebuilding-your-codespaces/configuring-prebuilds - prebuild config, 32 GB rule, default region
  https://docs.github.com/en/codespaces/prebuilding-your-codespaces/managing-prebuilds - repo Settings Codespaces page, ellipsis menu on prebuild rows
  https://docs.github.com/en/codespaces/troubleshooting/github-codespaces-logs - log stream split, Export Logs, View Creation Logs
  https://docs.github.com/en/codespaces/troubleshooting/troubleshooting-prebuilds - Prebuilt codespace found, prebuild terminal message
  https://docs.github.com/en/codespaces/troubleshooting/troubleshooting-included-usage - included usage and storage
  https://docs.github.com/en/codespaces/troubleshooting/troubleshooting-port-forwarding-for-github-codespaces - private port access, token, SSH on port
  https://docs.github.com/en/codespaces/troubleshooting/troubleshooting-creation-and-deletion-of-codespaces - creation and deletion troubleshooting
  https://docs.github.com/en/codespaces/managing-codespaces-for-your-organization/restricting-access-to-machine-types - machine type policy, base image policy, recovery mode message in creation log
  https://docs.github.com/en/codespaces/managing-codespaces-for-your-organization/choosing-who-owns-and-pays-for-codespaces-in-your-organization - who pays
  https://docs.github.com/en/codespaces/reference/using-the-vs-code-command-palette-in-codespaces - Codespaces: command palette namespace
  https://docs.github.com/en/billing/concepts/product-billing/github-codespaces - billing model
  https://containers.dev/implementors/json_reference/ - features vs customizations, forwardPorts and portsAttributes as top level properties
  https://code.visualstudio.com/docs/devcontainers/containers - dev container concept
  https://github.com/features/codespaces - marketing vocabulary, 60 hours free, 120 core hours, 15 GB storage, 2 to 32 cores, Isolated Environments / Access Control / Cost Control

GitHub community discussions, metrics read through GraphQL on 2026-12-23:
  https://github.com/orgs/community/discussions/181042 - billing confusion guide, 25 up, 9 comments, no staff answer
  https://github.com/orgs/community/discussions/39697 - making the most of included free usage, 37 up, 21 comments, answered by GitHub staff
  https://github.com/orgs/community/discussions/163406 - can't use free 120 hours, 2 up, 3 comments
  https://github.com/orgs/community/discussions/160244 - "You seem to have a billing issue", 5 up, 11 comments
  https://github.com/orgs/community/discussions/168929 - Actions and prebuilds disabled on Pro, 7 up, 1 comment, answered by GitHub staff
  https://github.com/orgs/community/discussions/178981 - codespaces don't last that long, 1 up, 5 comments
  https://github.com/orgs/community/discussions/207609 - storage usage and free limits
  https://github.com/orgs/community/discussions/39670 - what happens at the free plan limit
  https://github.com/orgs/community/discussions/42613 - can't open port 80 in browser from installed VS Code, 1 up, 2 comments
  https://github.com/orgs/community/discussions/163696 - billing issue
  https://github.com/orgs/community/discussions/129752 - prebuild duration spike
  https://github.com/orgs/community/discussions/13158 - prebuild performance/config/reset feedback
  https://github.com/orgs/community/discussions/45812 - error when adding features in devcontainer.json
  https://github.com/orgs/community/discussions/169787 - reports successful creation but fails to install
  https://github.com/orgs/community/discussions/175006 - problem setting up custom devcontainer
  https://github.com/orgs/community/discussions/179740 - unexpected billing and access error on Pro
  https://github.com/orgs/community/discussions/214755 - repeatedly out of storage past 32 GB, 1 up, 4 comments
  https://github.com/orgs/community/discussions/213931 - request 64 GB persistent storage, 2 up, 3 comments
  https://github.com/orgs/community/discussions/214920 - private port 404 in Chrome but 200 with curl, 1 up, 5 comments
  https://github.com/orgs/community/discussions/215375 - strict host and origin validation with private port forwarding
  https://github.com/orgs/community/discussions/215432 - stuck at "Setting up your codespace", 1 up, 5 comments
  https://github.com/orgs/community/discussions/215417 - stuck at "Setting up your codespace", need help recovering
  https://github.com/orgs/community/discussions/215409 - stuck indefinitely on "Setting up your codespace"
  https://github.com/orgs/community/discussions/215607 - HTTP 401 on a private forwarded port
  https://github.com/orgs/community/discussions/215703 - stuck loading for two days
  https://github.com/orgs/community/discussions/215715 - permanently stuck in ShuttingDown, HTTP 409
  https://github.com/orgs/community/discussions/215296 - 100% CPU utilization
  https://github.com/orgs/community/discussions/215707 - codespaces disabled on a private Free org repo, 2 up, 4 comments
  https://github.com/orgs/community/discussions/215991 - request to restore a deleted codespace
  https://github.com/orgs/community/discussions/216127 - disk full, need recovery of uncommitted changes
  https://github.com/orgs/community/discussions/216161 - blocked despite unused allowance
  https://github.com/orgs/community/discussions/216250 - GHE.com provider vs codespace host, the only "provider" usage found
  https://github.com/orgs/community/discussions/categories/codespaces - the Codespaces category index used for the recent thread sweep

devcontainers and VS Code remote issue trackers, metrics read via gh search issues on 2026-12-23:
  https://github.com/devcontainers/features/issues/977 - cannot connect to Docker daemon randomly, open, 8 comments
  https://github.com/devcontainers/features/issues/728 - desktop-lite feature failed to install, open, 5 comments
  https://github.com/devcontainers/features/issues/1783 - containerd image store fills the 32 GB disk, open
  https://github.com/devcontainers/features/issues/1782 - misleading sha256sum error on failed checksum download, open
  https://github.com/devcontainers/features/issues/275 - Nix feature on universal image, open, 4 comments
  https://github.com/devcontainers/features/issues/672 - PHP feature bad performance in Codespaces, open, 2 comments
  https://github.com/devcontainers/features/issues/1582 - java feature fails to install, open, 3 comments
  https://github.com/devcontainers/features/issues/1017 - docker-outside-of-docker fails to install, open, 2 comments
  https://github.com/devcontainers/features/issues/299 - Nix feature fails with Podman, open, 5 comments
  https://github.com/devcontainers/features/issues/476 - docker-in-docker fails to install, GPG error, open, 4 comments
  https://github.com/devcontainers/features/issues/1757 - Terraform feature fails to install, closed, 1 comment
  https://github.com/devcontainers/features/issues/617 - Python feature fails when version already installed
  https://github.com/devcontainers/features/issues/523 - kubectl-helm-minikube feature fails in codespaces
  https://github.com/devcontainers/features/issues/1403 - JupyterLab feature fails on externally managed environment
  https://github.com/devcontainers/images/issues/1797 - apt-get update fails due to missing NO_PUBKEY
  https://github.com/devcontainers/features - the feature catalogue repository
  https://github.com/devcontainers/spec - the dev container spec repository
  https://github.com/devcontainers/spec/issues/5 - allow port forwarding visibility to be specified, open, 12 comments
  https://github.com/devcontainers/spec/issues/202 - define preferred editor for codespaces, open
  https://github.com/devcontainers/spec/issues/205 - features and templates UX with growing collections, open
  https://github.com/devcontainers/spec/issues/262 - should the namespace of customizations be more standardized, open
  https://github.com/devcontainers/spec/issues/335 - predefined variables for the user home directory, open, 21 comments
  https://github.com/devcontainers/spec/issues/410 - improved multi repo experience, open
  https://github.com/devcontainers/spec/issues/413 - specify subdirectory to open when port forwarding detected, open, 13 comments
  https://github.com/microsoft/vscode-remote-release/issues/11048 - can't open github codespace in vscode, open, 5 comments
  https://github.com/microsoft/vscode-remote-release/issues/11898 - remote-containers extension fails to register commands, open, 2 comments
  https://github.com/microsoft/vscode-remote-release/issues/7787 - vscode-remote url line:column navigation broken, open, 6 comments

Hacker News, fetched successfully with points and comment counts:
  https://news.ycombinator.com/item?id=24339118 - First Impressions of GitHub Codespaces, 109 points, 93 comments, 2020-09-01, startup and trust complaints
  https://news.ycombinator.com/item?id=28149089 - does it take 10 seconds to spin a new one up, partial fetch, 2 comments visible, total count unknown

Reddit, URL appeared verbatim in a WebSearch result but the page COULD NOT be opened
(WebFetch refuses reddit.com, the MCP web fetch tool returns an empty page, and the curl
route was denied by the local dcg security hook). Engagement numbers below are UNKNOWN and
only the search result titles are reported:
  https://www.reddit.com/r/github/comments/15iiu1o/chronic_codespace_storage_issues/ - Chronic codespace storage issues
  https://www.reddit.com/r/github/comments/1pjqh4p/frustrated_with_github_codespaces_pricing_and_the/ - Frustrated with GitHub Codespaces pricing and the lack of non-enterprise options
  https://www.reddit.com/r/github/comments/yy3xmm/github_codespaces_storage_is_full_but_i_havent/ - Github Codespaces Storage is full... But I haven't used it??
  https://www.reddit.com/r/github/comments/142qnes/how_are_you_billed_for_codespaces/ - How are you billed for codespaces?
  https://www.reddit.com/r/github/comments/1p27qhx/codespaces_latency_issues - Codespaces latency issues
  https://www.reddit.com/r/github/comments/ysorry/github_codespaces_already_running_of_storage/ - GitHub Codespaces Already Running of Storage
  https://www.reddit.com/r/github/comments/zq6ej3/codespaces_will_not_autoforward_a_port_an_will/ - Codespaces will not auto-forward a port, and will not let me manually
  https://www.reddit.com/r/vscode/comments/1kqy1gz/open_in_browser_issue/ - Open in browser Issue

EVIDENCE LIMITS, stated plainly
  1. The "no codespaces" empty state is not described in any first party doc I read, so
     nothing is claimed about it.
  2. The full list of codespace list status labels was not found in the docs. The brief's
     list (Available, Unavailable, Provisioning, Shutting down, Rebuilding, Starting,
     Updating, Creating) is NOT verified and is not asserted. Only "ShuttingDown" and
     "Setting up your codespace" are confirmed, and both come from user bug reports.
  3. A menu called "Code with Codespaces" was not found in the docs. Not asserted.
  4. The literal strings "Open in Visual Studio Code" and "Open in Desktop" were not found
     in the docs. Not asserted.
  5. All Reddit threads are cited from search result titles only. Reddit blocked every
     fetch route available to me.
  6. The docs cited are the live rendered pages; the raw markdown was read from the
     github/docs repository (content/codespaces/...) to extract exact UI strings, and the
     live URLs were confirmed to return HTTP 200.
