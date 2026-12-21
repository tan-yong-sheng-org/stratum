# Partner, sponsorship and revenue-share economics

Research for the wayfinder ticket "Research: partner, sponsorship and revenue-share
economics" on the map "Map: stratum positioning and wedge".

## Question

For an open-source stratum sold to individual developers and small teams that run
coding agents on cloud hosts: which partner, sponsorship, marketplace or
revenue-share mechanism actually fits, what does it charge, and what would sink it?

## How to read this

Every number carries a URL and the date it was read. Where a figure is not
public, this document says "not public" rather than estimating. Quotes are exact.
The date of the pass is 2026-12-21.

---

## 1. The reference model: how magpie makes money

Primary sources: the repo `yetone/magpie`, its site `https://usemagpie.ai`, the
sibling repo `yetone/magpie-releases`, and `magpie-community/plugins`.

### What magpie is

A free, MIT-licensed local desktop/CLI gateway that pools every AI subscription a
developer already pays for and exposes them to any coding agent. From `README.md`
(lines 7-9):

> ### All your plans, one pool. Any agent.
> **Claude Code on your ChatGPT Pro. Codex on your Claude Max. Claude Desktop on your GLM Coding Plan.**
> Add every plan you pay for once, and every agent can use all of them.
> No plan stays locked to the agent you bought it for, and when one runs out, the next takes over.

It is a Go program shipped as a macOS/Windows/Linux app, a terminal-only CLI, a
Docker image (`ghcr.io/yetone/magpie`) and a Termux build. It registers itself with
agents (Claude Code, Codex, Gemini CLI, OpenCode, Cursor CLI, Copilot CLI, Crush
and roughly twenty more, per `site/public/docs/start.html`), routes requests to
whichever upstream account or plan has quota left, and reports tokens, cost, quota,
sessions and bills locally. It runs on the user's own machine and holds the user's
own provider keys. There is no magpie-hosted relay in the product.

### Every monetization mechanism found

**(a) Paid in-app "Partners" seats - the core mechanism.** Two placements, both
sold:

- Provider seats, in the "Add provider" sheet.
  `internal/provider/partners.go`: "Partners are services that pay to be listed first
  in the add sheet, under a heading of their own that says so." Same wording in
  `site/partners.js`: "The add sheet's Partners: the services that pay to be listed
  first in magpie's 'Add provider' sheet, under a heading that says they sponsor
  magpie." And `internal/gui/tests/partners.test.cjs`: "the services that pay to be
  listed, first and under a heading that says so."
- Plugin seats, at the top of the Plugins page's Discover.
  `internal/gui/assets/pluginpartners.js`: "Partners: the sponsors whose product is a
  plugin, first in Discover".

Seat terms are time-boxed and capped. `site/partners.js`: "from, until RFC 3339
times bounding when it is listed (the paid term)". `internal/provider/partners.go`:
"MaxPartners is the most partners listed, of the add sheet's and of the Plugins
page's each" (`MaxPartners = 12`). Live term examples: `apikeyfan` from 2026-10-24
until 2027-01-24; `wandapi` from 2026-10-25 until 2026-12-25; `kimi` from 2026-10-23
with no `until`.

The seats are metered, and the meter is the seller's return on spend.
`internal/provider/partner_events.go`: "A partner pays to be listed, so how often it
is seen and picked is counted for it: per day (UTC), per partner, how many times the
add sheet showed it, its row was opened, its key page was opened, and a provider was
added from it." Count kinds: `PartnerShown`, `PartnerOpened`, `PartnerKeys`,
`PartnerAdded`; daily caps `partnerCaps` (shown/opened/keys 20/day, added 5/day).

The roster is fetched at runtime (`internal/provider/partners.go`:
`PartnersURL = "https://usemagpie.ai/api/partners"`), so it changes without an app
release. The seat is labelled as paid: `internal/tui/pages.go` renders a partner's
note as `"partner (sponsor)"`; `internal/provider/partners.go`: `KindPartner Kind =
"partner"`.

**(b) Site "Sponsored by" cards and the README "Sponsors" row.**
`site/sponsors.js`: "The sponsors' own links on usemagpie.ai's 'Sponsored by' and in
the READMEs' Sponsors row. Neither page links a sponsor directly: each goes to
usemagpie.ai/go/<id>/<where>, which counts the click and sends the browser here
(worker.js), so a sponsor's clicks can be told per place." A link stays after its
seat ends (`homeEnded`).

**(c) Click counting and referral tagging on outbound links.** `site/worker.js`
routes: "/go/<id>/keys[/<region>], /go/<id>/site[/<region>] a partner's key page or
website, counted" and "/go/<id>/home, /go/<id>/readme a sponsor's link from the home
page or the READMEs (sponsors.js), counted". Analytics events `magpie partner go` and
`magpie sponsor go`. `site/worker.js` `goTarget`: "It says it came from magpie, as
ref=magpie, unless the address names a ref of its own (a referral code)." The
sponsor URLs themselves carry affiliate and referral parameters (`?aff=YETONE`,
`?aff=magpie`, `/ref/Gs54HwyB`, `/invite/MAGPIE`, `?promo=MAGPIE3`, `?aff=MAGPIE&utm=soft`,
`/r/magpierepo`, `?utm_medium=sponsorship`). This is consistent with affiliate
commission paid to magpie on signups; no commission rate or revenue-share term is
stated anywhere public, so the rate is **not public**.

**(d) "Become a sponsor" - the inbound sales channel.** A plain mailto, not a form
and not a rate card: `site/public/index.html` has
`mailto:<maintainer address>?subject=Sponsoring%20magpie`; the same link sits in the
app's Add sheet (`internal/gui/providers.go`) and the Plugins page
(`internal/gui/assets/pluginpartners.js`). `internal/gui/sponsor_mail_test.go` pins
that one mailto and blocks any other address. Seat pricing is **not public**.

### Mechanisms NOT found

- No ads: zero ad markup in `site/public/index.html`.
- No donations: repo search for "donate" hits only a wordlist file.
- No referral program for magpie's own users where a user refers another user and
  earns something. The only referral hits are upstream vendors' own codes.
- No support contracts, no consulting, no paid support tiers.
- No marketplace listing fees: the plugin market (`magpie-community/plugins`) is
  free and community-run; `site/public/docs/plugins.html` "Publishing and listing"
  describes npm publishing only, no listing fee.
- No ad-based or data-monetized play.

### License and proprietary parts

`LICENSE`: "MIT License / Copyright (c) 2026 yetone". The site is open source in the
same repo (`site/`, a Cloudflare Worker with `site/wrangler.jsonc`). The site's own
structured data asserts free: `"isAccessibleForFree":true,"offers":{"@type":"Offer","price":"0","priceCurrency":"USD"}`. No proprietary or paid code, no closed-source component, no feature gating, no licence keys. Binaries are public and free in
`yetone/magpie-releases`, installable via `https://usemagpie.ai/install.sh`, Homebrew,
Scoop, Docker. The only non-MIT surface is operational: Cloudflare (Workers + D1 + R2)
and PostHog analytics.

### Named sponsors and partners

Descriptions below are the sponsor's own tagline as magpie publishes it. No amounts
contributed are published.

Site "Sponsored by" cards:

| Name | magpie's published description | Link target |
| :-- | :-- | :-- |
| YYLX.IO AI Router | "One API gateway for Claude and GPT, tuned for Claude Code." | `app.yylx.io/register?aff=YETONE` |
| APINEBULA | "One API for Claude, GPT, Gemini and models worldwide. From 6% of list price, with invoices, company payments and contracts." | `apinebula.cc/ref/Gs54HwyB` |
| AIGoCode | "A subscription-based AI coding platform, not just pay-per-token. One account, one monthly plan for Claude Code, Codex and Gemini... Subscribe via this link to get an extra 10% credits!" | `aigocode.net/invite/MAGPIE` |
| Ccode-AI | "Ccode-AI is one platform to reach and route AI models. Issues 6% VAT special invoices for companies, and signs contracts with entities in mainland China and abroad." | `ccodes.dev` |
| ModelGo | "An enterprise-grade AI API platform. Access leading models like Claude, GPT, Gemini, and DeepSeek with a single API key. Sign up to get 40% off DeepSeek V4.1 Flash and up to $25 in bonus credits when you top up." | `modelgo.ai` with `utm_medium=sponsorship` |

README "Sponsors" row: WandAPI, AIGoCode, ModelGo, Ccode-AI, plus Kimi ("Thanks to
Kimi for supporting magpie and the open source community").

In-app partner seats (roster served at `https://usemagpie.ai/api/partners`):

| id | name | magpie's published tagline (en) | term |
| :-- | :-- | :-- | :-- |
| kimi | Kimi Code | "One plan, one K3 quota for every agent" | from 2026-10-23, open-ended |
| apikeyfan | APIKEY.FAN | "Enterprise AI relay to the top models" | 2026-10-24 to 2027-01-24 |
| wandapi | WandAPI | "Enterprise AI gateway to global models" | 2026-10-25 to 2026-12-25 |
| corecode | CoreCode | "High caching full-strength Claude. Get $3 free" | 2026-10-26 to 2026-12-26 |
| sidrune | Sidrune AI | "Claude at 85% off" | 2026-10-26 to 2026-12-26 |
| fastai | FastAIToken | "Claude, GPT, DeepSeek from 6% of list" | 2026-10-26 to 2026-12-26 |
| gray | Gray (plugin `@gray-ai/magpie`) | "Lower-cost frontier models, verifiable privacy" | 2026-12-18 to 2027-03-19 |
| simular | box by Simular (plugin `@simular-ai/tools-simular-box`) | "Give your agents a computer" | 2026-12-18 to 2027-01-19 |

Every description above is the sponsor's own marketing copy, not a statement of what
any of them pays magpie.

### Pricing page

magpie has no public pricing page. Checked on 2026-12-21:
`https://usemagpie.ai/pricing`, `/prices`, `/plans`, `/sponsor`, `/sponsors`,
`/partner`, `/partners`, `/enterprise`, `/contact`, `/about` all return HTTP 404.
The sitemap contains only the five locale home pages plus the docs tree.

### Distribution and audience

Free and self-serve, no account or key needed to start: install script, GitHub
Releases via `yetone/magpie-releases`, Homebrew tap, Scoop, Docker, Termux. Audience
is individual developers, in practice China-first and English-second: the site ships
in `en`, `zh`, `zh-tw`, `ja`, `de`; sponsors are overwhelmingly China-market API
relays. Team features exist but are self-hosted and free, not a paid tier:
"Share on local network" with per-client gateway keys and daily/weekly/monthly token
and cost limits; "Remote magpie"; Docker with the web UI; WebDAV/S3/encrypted
GitHub-repo sync. None of these is sold.

### Verdict

magpie monetizes by selling time-boxed, capped sponsor and partner listing slots to
AI API relay and gateway vendors - one seat in the app's "Add provider" sheet under
a heading that says they sponsor magpie, one seat at the top of the Plugins page's
Discover - and by running tracked sponsor cards on its site and README whose
outbound links carry affiliate and referral parameters. It measures each seat's
impressions, opens and signups so the buyer can see what the placement returns. It
has no paid product tier, no pricing page, no ads, no donations, no proprietary
code and no support contracts: the app, the CLI, the Docker image and the website
are all MIT and free, and the only entry point for a would-be sponsor is a mailto to
the maintainer whose seat price and terms are not published.

Caveats: seat prices, commission rates and revenue-share terms are not public
anywhere found. The `aff=`/`ref=`/`invite=`/`promo=` parameters on outbound links are
consistent with affiliate commission but no source states the rate, so treat them as
indicators, not proof. Several seat `until` dates fall within days of the pass, so
the roster changes frequently.

---

## 8. What the magpie model means for stratum (working synthesis)

Written from section 1 plus facts verified directly in the stratum repo. Sections 2
through 7 are still landing and may refine this. This is input to the grilling
ticket "The commercial mechanism", not a decision.

### 8.1 stratum is not licensed today

Checked on `origin/develop` and on the main checkout on 2026-12-21:

- no `LICENSE`, `LICENSE.md`, `COPYING` or equivalent at the repository root
- `README.md` mentions no license, sponsor, funding, donation or commercial term
- there is no `.github/` directory at all, so no `FUNDING.yml`

So the repo is source-available, not open source. Every partner conversation starts
from that gap: a vendor that sponsors work, or a company that depends on stratum,
needs a stated license and a trademark policy before anyone signs anything. This is
a prerequisite, not a detail. It also means "open source" is currently a claim in
the roadmap rather than a fact in the repo.

### 8.2 Why magpie's exact mechanism does not transplant

magpie's partner sells a model key. The user chooses a key repeatedly, on every
session, in a picker: the "Add provider" sheet is literally a key picker, and the
site and README carry "Sponsored by" cards next to that choice. The decision point
is high frequency and comparison-driven, so impressions there are worth buying.

stratum's commercial counterpart is the host vendor, and the decision point is
different in kind. An origin is an instance named in `config/config.toml`, pinned
for months, and every machine created through it inherits that choice. A user who
has machines running on InstaBox does not re-shop the host vendor; re-shopping
costs a migration. So a paid listing slot at that decision point has close to
worthless impressions.

The same shape appears in the repo: the vendor origin plugins are already there
(`config/origins/instabox/`, `config/origins/altare/`), and the config contract
calls the axis "origins" precisely because the word "provider" is reserved for
model vendors.

### 8.3 Where a referral can actually ride, if it is the right mechanism

The kit never calls a vendor API directly. It runs
`origins/<plugin>/origin.sh <verb> [args...]` and the adapter translates canonical
verbs into whatever the vendor ships (`config/origins/instabox/origin.toml`, the
"origin" and not "provider" comment). Two consequences:

- a vendor-tagged referral can live entirely in the origin plugin, where the
  vendor's own signup URL and tracking parameters already belong. No new plugin
  axis, no vendor API knowledge in the Go code.
- if it is ever to be first class in the kit, it is one new optional key on
  `origin.toml`. Today `config/schema/origin.schema.json` sets
  `additionalProperties: false` at the top level and `OriginPlugin` in
  `internal/config/plugins.go` has no such field, so the change is one schema
  property, one struct field, one plumbing point. Small, but not free.

### 8.4 Greenfield

`git grep -iE "partner|sponsor|marketplace|affiliate|monetiz|revenue"` over the
tracked files, excluding `docs/research/`, returns zero hits. There is no existing
commercial vocabulary to reuse or to conflict with, which is good news for
cleanliness and bad news for discoverability: nothing signals that stratum is a
project anyone would want to sponsor.

### 8.5 The hosted-control-plane route is closed

From the peer landscape research (`research/web-ui-peers`): Gitpod renamed to Ona
and Ona Cloud shut down on 2026-10-31. The CLI-only successes are the large ones:
Terraform, Pulumi, kubectl (Kubernetes Dashboard is deprecated and unmaintained),
nushell, rclone. A paid hosted stratum would contradict "open source" and would
walk straight into the failure mode that just took down the closest analogue.

### 8.6 The arithmetic for $1M a year

This is arithmetic, not evidence. It is here to size the mechanisms, and every
figure in it is a placeholder for a real number the economics sections must supply.

- $1M a year is about $83,000 a month.
- Via a flat fee to the user: $10 a month needs about 8,300 paying users; $83 a
  month needs about 1,000.
- Via a share of host spend: if a paying user spends $50 a month on hosts and
  stratum takes 20% of that, stratum earns $10 per paying user per month, so again
  about 8,300 paying users.

Every route to $1M a year needs thousands of paying users, not hundreds. That is
the single most important number in this document: the business cannot start with
a handful of partners, and it cannot start with a self-serve tier either. It
starts with a sidecar that pays for the next 12 months of work while the usage
base grows.

### 8.7 The candidate mechanisms, and the objection that sinks each

**A. Paid listing slots for host vendors (magpie's mechanism, transplanted).**
Sinks because of 8.2: the impression is at a low-frequency, sticky, expensive-to-
reverse decision. Also sinks on neutrality: a tool that ranks hosts by who pays
them is not a neutral fleet manager, and the CLI-only peers show that operators do
not buy that.

**B. Sponsorship surface (logo list, README block, FUNDING.yml, GitHub Sponsors,
Open Collective).**
Sinks if there is no audience to show a sponsor, which is the current state of
the repo. Also carries a trust problem: a "sponsored by" block next to a tool
that recommends hosts implies the recommendation is for sale, and the mitigation
(correct origin choice is never sold) is a promise with no enforcement.

**C. Usage-linked referral on host vendor spend.**
Sinks on vendor cooperation: the take rates are low, capped, and the majors
already run their own affiliate programs. Sinks on neutrality, the same way as A,
unless the referral is attached to the user's own choice rather than to stratum's
recommendation. Its virtue is alignment: the money arrives when the user spends
money the user was already going to spend, so no fee is charged to the user and
the sponsor earns exactly when stratum creates a machine.

**D. Co-maintained origin plugins (the vendor contributes the adapter, stratum
hosts it, the vendor gets a maintained integration and a documented link).**
Sinks if the plugin becomes a thin advertisement for its own vendor. Its virtue is
that it costs the vendor almost nothing to accept: the value is a working
integration and a maintained code path, not a slot in a list. This is the
cheapest of the four to test, and it is closest to what already exists: two
vendor origin plugins are shipped today.

**E. Hosted paid control plane.**
Out. See 8.5, and it contradicts the open-source constraint the user set.

**F. Selling model routing (a magpie-shaped product: pick the model key).**
This is the one place where magpie's exact model would transplant, because the
decision point and the sponsor class match. It is a different product from
stratum, though: stratum's job is hosts, not keys. Worth a separate look only if
stratum decides to own model routing, which no current ticket asks for.

### 8.8 The smallest test

1. Pick a license and write it, plus a short trademark policy. Unblocks every
   partner conversation. Cost: a day.
2. Do not write Go yet. Before any code, confirm from a first-party source that
   one named origin vendor runs a public affiliate or referral program, what the
   rate is, and how it is attributed. If none does, mechanism C is dead and the
   answer is B plus D.
3. Ship the cheapest observable version: a `docs/partners.md` and a README block
   listing origin plugins and who maintains them, with the sponsor's link. Zero
   code, zero vendor negotiation beyond a logo and a link.
4. Measure one number for 90 days: how many origin instances get created per
   vendor, and how many users arrive at a vendor's signup URL from stratum. That
   number is the go/no-go for C.

### 8.9 Still pending

Sections 2 through 7 (partner revenue models, sandbox vendor partner terms,
sponsorship model evidence, marketplace take rates, agent and MCP ecosystem money)
are still being gathered. The load-bearing open questions for the commercial
decision are:

- do host vendors actually run affiliate programs, at what rate, and is the
  attribution workable from a CLI
- what sponsorship and funding programs already pay OSS maintainers, and on what
  terms
- what the comparable marketplaces take, and whether any of them are profitable
- whether the agent and MCP ecosystem has a funding motion that fits stratum

### 8.10 Vocabulary note for the glossary

Three different things are in play and the repo must not let them collide:

- an **origin** is a plugin that says how a machine comes to exist
- an **origin vendor** is the company behind an origin plugin (InstaBox, Altare)
- a **partner** in the commercial sense is a counterparty to stratum, which may
  or may not be an origin vendor

If a commercial mechanism lands, it needs its own term. "Provider" is not
available; the config contract already reserves it for model vendors. Candidates
to put to the user: sponsor, host partner, affiliated origin. This is a
domain-modelling decision for the grilling ticket, not something to decide here.

---

<!-- sections 2 through 7 land here as the remaining research agents report -->
