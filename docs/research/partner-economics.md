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

Sections 2 through 7 are the market: who pays whom in the compute, sandbox,
model and agent-vendor economies (2, 3), what a marketplace take rate looks
like (5), what the agent and MCP ecosystem's own money is (6), and how big the
population and revenue pool is (7). Section 8 is the synthesis and reads
against them.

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

---

## 2. Who pays whom in the compute and sandbox economy

All pages in this file were checked on 2026-12-21 unless the page states another date.

### 2.1 What exists, vendor by vendor

| Vendor | Programme found | What the referrer gets | Terms public |
|---|---|---|---|
| Railway | Open source partner programme, plus a separate affiliate programme | 15% of usage, +10% support bonus; 15% commission on referral revenue | Yes |
| Modal | Partner programme, four partner types | Not published | No |
| Daytona | Partner programme, plus Startup Grid | Credits go to the startup, not the referrer | No |
| Fly.io | No partner programme; user referral credit | $20 account credit to each side | Yes, referral only |
| Render | No partner programme found | n/a | n/a |
| Vercel | Solution partners and technology partners | Not published | No |
| Cloudflare | Channel partner programme | Discounts for the partner's own customers | Partial |
| Browserbase | No partner programme found | n/a | n/a |
| Coder | Technology, integrator and reseller partners | Not published | No |
| Anyscale | Partner application programme | Not published | No |
| Replicate | No partner programme found | n/a | n/a |
| E2B | No partner programme; new-user credit | $100 usage credit to the new user | Yes, credit only |

URLs checked for the "no partner programme found" rows: https://e2b.dev/partners and https://e2b.dev/affiliate
(both 404), https://render.com/partners (404), https://browserbase.com/partners (404),
https://replicate.com/partners (404), https://fly.io/partners and https://docs.fly.io/partner-program (404),
plus each vendor's home, pricing and docs pages. A missing page is weaker evidence than a page that says there
is no programme, so each is "no partner programme found", not "no partner programme exists".

### 2.2 Railway is the only compute vendor found that pays a referrer a percentage of usage

Two separate programmes. The template programme (https://docs.railway.com/templates/kickbacks) says templates
"Templates receive a 15% kickback of the usage costs incurred by users deploying your template" plus a
"Support Bonus: Additional 10% (25% total) when actively supporting users via your Template Queue". The
partner page (https://docs.railway.com/templates/partners) states "Base rate: 15% of usage from your
verified templates". Eligibility requires the template to be published to the marketplace and "Your project
must be open source or open-core". Payout is Railway Credits or cash withdrawal. The affiliate programme
(https://railway.com/affiliate-program) is separate: "Create content and share Railway with your network to
start earning 15% commission on referral revenue."

### 2.3 Partner programmes that exist but publish no money

| Vendor | Page | What it offers | Terms published |
|---|---|---|---|
| Modal | https://modal.com/partners | Integration, AI Model, Implementation and Education partner types | No; the only figure on the page is "$30 / month free compute" |
| Daytona | https://daytona.io/partner | Technology providers, system integrators, AI consultancies, foundation-model makers, LLM app developers | No rate published |
| Vercel | https://vercel.com/partners | Solution partners for "agencies, consultancies, and system integrators" plus technology partners | No financial terms; https://vercel.com/affiliates redirects to an authenticated login page, so an affiliate programme can be neither confirmed nor excluded |
| Cloudflare | https://cloudflare.com/partners | Channel programme: PowerUP, technology alliances, GSIs, service providers, Cloudflare@OCI | "exclusive PowerUP Partner discounts, and incentives" only, a discount on Cloudflare's own products rather than a payment to the partner. The Partner Program Overview PDF dated June 2020 lists 20% (Select), 30% (Advanced), 35-40% (Elite) and "Best-in-class revenue share models", but disclaims "This overview is provided for informational purposes only." It is also stale. |
| Coder | https://coder.com/partners | Technology Partners, System Integrators, Resellers | No rates |
| Anyscale | https://anyscale.com/partners/join | Three-step vetting including "Run a 2 hour practical assessment to demonstrate your technical execution capabilities." | No rates published |

### 2.4 The common shape is a credit to the referred party, not a payment to the referrer

- Fly.io, https://fly.io/changelog/give-20-get-20-with-referrals: each side gets "$20 in credit", credited
  once the other side pays a first invoice of "$5 or more"; "up to 5 referral credits a month"; the credit
  "lasts a year".
- E2B, https://e2b.dev/pricing: "One-time $100 in usage credits" for a new user on the Hobby plan.
- Modal, https://modal.com/startups: a one-time 1-year grant that "cannot be used to cover team or
  enterprise subscription fees"; amounts are not public.
- Daytona, https://daytona.io/startups: "Get up to $100k in Daytona credits for your startup" and "$10K
  straight away". The credit lands on the startup, not on whoever referred it.

---

## 3. Who pays whom in the model and agent-vendor economy

### 3.1 OpenAI Partner Network: funded co-sell and training, not a per-deal payout

- https://openai.com/business/partners/: "A global program for partners to build, sell, and deliver AI
  solutions with OpenAI." Enrolment is at https://partners.openai.com; the public locator is at
  https://openai.com/business/partners/locator/.
- https://openai.com/index/introducing-openai-partner-network/ (June 14, 2026): "We're investing $150
  million to support this ecosystem and help partners bring the benefits of AI to more organizations more
  quickly." and "We also aim to train and enable 300,000 certified consultants by the end of 2026." Tiers are
  Select, Advanced and Elite; specialisations include "Codex, cybersecurity, and agents".
- No rate, discount or revenue share is published. The proxy needed is the partner agreement a signed
  partner sees in https://partners.openai.com. No public affiliate page: https://openai.com/affiliate-program
  and https://openai.com/affiliates both return HTTP 404.

### 3.2 Anthropic Claude Partner Network: an explicit fund, plus a referral-credit track

- https://www.anthropic.com/news/claude-partner-network (published March 12, 2026): "We're committing an
  initial $100 million to support our partners with training courses, dedicated technical support, and joint
  market development", and "A significant proportion of our $100 million investment will go directly to our
  partners". "Membership is free of charge"; "Any organization that is bringing Claude to market is eligible
  to join."
- https://www.anthropic.com/news/services-track-partner-hub (published June 3, 2026) sets out three tiers,
  Select, Preferred and Global Premier, and says "more than 40,000 firms have applied to join and more than
  10,000 consultants have earned a Claude certification". The referral sentence is "Sending new business to
  Anthropic is rewarded on its own track, through referral credit and deal protection." The rate is not public.
- https://www.anthropic.com/legal/cpna (effective June 3, 2026) is the contract: Affiliate Participation
  (A.2), "All Program benefits and details thereof are set forth in the Partner Program Guide" (A.4), "any
  Program fees payable by you to participate in the Program ... will be set forth in the Partner Program Guide"
  (A.6), and benefits "not guaranteed". The named proxy for every number above is the Partner Program Guide,
  provided after acceptance.
- Resellers run on a separate track: https://claude.com/resources/articles/introducing-reseller-program
  (dated December 14, 2026) launches the programme in Japan and Korea with resellers including Classmethod,
  KDDI iret, NEC and Samsung SDS. "Resellers sell Claude to their customers and hold the commercial
  relationship"; "one contract and one invoice, in their local currency"; "Partners can resell Claude on
  Amazon Bedrock."

### 3.3 Credit grants are the most common form of money in this layer

- Together AI, https://together.ai/startup-accelerator, tiers by funding raised. Build: "Up to $5M raised",
  "Up to $15K in free platform credits", "3 hours of free forward-deployed engineering time". Scale: "$5M-$10M
  raised", "Up to $30K", 6 hours. Grow: "Over $10M raised", "Up to $50K", 10 hours. Credits cover
  "serverless inference, dedicated endpoints, fine-tuning and instant clusters", but "Credits do not apply to
  Reserved GPU Clusters." https://together.ai/partner returns 404; https://together.ai/partner/nvidia publishes no
  rate.
- Anthropic, https://claude.com/programs/startups: "Access discounts and credits worth up to $45,000 from
  companies building with Claude". The cohort is described as full.
- Groq: a partner programme is referenced in search results ("The Groq Partner Program is an exclusive
  opportunity for hand-selected scaling companies to get access to inference credits"), but every live path
  tried under https://groq.com (groq-partner-program, groq-for-startups, partner-opportunity, partners)
  redirects to the homepage or to https://groq.com/contact. Not verified from a primary source. The proxy
  needed is an Internet Archive capture or the terms attached to the application form.

### 3.4 Agent harness vendors publish listings, not revenue shares

- https://claude.com/partners/powered-by-claude is a directory of vendors building on Claude, including
  Cursor, Devin, Factory, CodeRabbit and Greptile. It publishes no payment and no rate. It is a listing.
- GitHub distributes third-party harnesses: https://github.com/features/copilot/plans lists "Access to 3rd
  party agents (Claude Code and Codex)" on Pro, and on Pro+ "Delegate tasks to third-party coding agents
  like Claude by Anthropic and OpenAI Codex (Preview)". No revenue share is published for that distribution.
- No public revenue-share number was found between any agent harness and its model or hosting vendor.

---

## 4. Sponsorship as a mechanism

Every rate below was read on 2026-12-21 from the primary source named in its row. Where a programme publishes no number, the row says "not public" and names the proxy that would settle it.

### What each programme actually pays

| Programme | What it pays | Published take rate | Primary source (checked 2026-12-21) |
|---|---|---|---|
| GitHub Sponsors | cash to a person or an organisation | "does not charge any fees for sponsorships from personal accounts"; "a fee of up to 6% for sponsorships from organization accounts" (3% card processing + 3% GitHub service processing) | https://docs.github.com/en/sponsors/receiving-sponsorships-through-github-sponsors/about-github-sponsors-for-open-source-contributors |
| Open Collective | cash to a Collective, plus expenses paid out by a fiscal host | 5% Crowdfunding Fee as the fixed alternative to tips; legacy "15% Revenue Share" on Host Fees | https://opencollective.com/pricing |
| Polar | cash via Merchant of Record, or in-kind usage credit | 5% + 50c (Starter Free) down to 3.4% + 30c (Scale), per transaction | https://polar.sh/docs/merchant-of-record/fees |
| thanks.dev | cash to the maintainer's own connected Stripe account | "We charge a 5% minimum fee at the time of donation", plus an optional tip | https://thanks.dev |
| Tidelift | "maintainer income" to an individual, company or nonprofit | not public | https://support.tidelift.com/for-maintainers/getting-started/how-we-pay-lifters/ |
| LFX Crowdfunding | cash held by the Linux Foundation for an initiative | "0% platform fees" | https://crowdfunding.linuxfoundation.org/docs/donations |
| Open Source Pledge | cash to maintainers and foundations | not applicable | https://opensourcepledge.com |
| JetBrains OSS Support | free All Products Pack licences for contributors, no money | not applicable | https://www.jetbrains.com/shop/eform/opensource |
| AWS Open Source Credits | AWS credits into the applicant's own AWS account, not cash | not applicable | AWS Open Source Credits Application Form (xlsx, official) |

### Mechanics

- GitHub Sponsors: one-time and monthly tiers, "up to 10 one-time sponsorship tiers and 10 monthly tiers", ceiling "US$12,000 per month", and once published "you cannot edit the price of that tier". Any personal account may sponsor; org owners and billing managers may sponsor for an organisation, optionally by invoice: "minimum amount for each invoice is 5,000 US dollars (USD)", "pay the invoice within 30 days", "A 3% GitHub service processing fee is subtracted from the invoice amount". No per-seat mechanic is documented.
- Open Collective: tiers are fixed or flexible amounts, one-time or recurring, with an "Available quantity" cap. No member-count or per-seat billing is documented. Fiscal hosts add their own fee on top of the platform fee: Open Source Collective 10%, Open Collective Europe 6%, Gift Collective 8%, All For Climate 3%, Social Change Nest 5% (https://documentation.opencollective.com/fiscal-hosts/fiscal-hosts, 2026-12-21).
- Polar: subscription tiers with a per-transaction percentage plus cents; usage-based pricing on meters; a benefit can be "Meter Credits", where "Credits are prepaid units on a meter" and "Usage draws the balance down before anything is billed" (https://polar.sh/docs/features/usage-based-billing/credits, 2026-12-21).
- thanks.dev: "Donations can range from $2 to $100,000 per month"; net amount is "(charge amount - payment processing fees) * (100% - tip%)"; payout goes to the maintainer's own connected Stripe account. (Source: the FAQ strings shipped in thanks.dev's own front-end bundle, read 2026-12-21.)
- Tidelift: the amount follows subscriber usage and package weight; "We send payments on the third business day of the next month"; the recipient must be an individual or an organisation, "for-profit" or "nonprofit", where "we have a signed agreement". Paid into a Hyperwallet virtual wallet.
- LFX Crowdfunding: tiers "Platinum", "Gold", "Silver", "Bronze" with a "Goal amount" and "Benefits", or "Open donations"; one-time or monthly ("Monthly donations are charged on the same date each month"); donor type Individual or Company; "All donations are made to the Linux Foundation" (https://crowdfunding.linuxfoundation.org/docs/initiatives/sponsorship-tiers, 2026-12-21).
- Corporate "sponsor the project" style: Open Source Pledge charges member companies ">$2000/year/employed dev, directly to Open Source maintainers & foundations", so the meter is employed developers, not licences. JetBrains grants licences, not money, for "the development of non-commercial open source projects". AWS grants credits, not money: "this credit sponsorship covers a one-year period", project-scoped, renewal required.

### Does anything pay for capacity rather than maintainer time

- Open Collective: yes, and it is the cleanest case. "You can invoice for work completed, or ask to be reimbursed for a purchase." and "Your expense will need to be approved by both the Collective and their Fiscal Host before it is paid." A fiscal host "is a legal company or individual who holds a Collective's funds in their bank account" (https://documentation.opencollective.com/expenses-and-getting-paid/expenses-and-getting-paid.md and https://documentation.opencollective.com/fiscal-hosts/fiscal-hosts, 2026-12-21). A Collective can therefore hold a budget and pay cloud invoices from it.
- LFX Crowdfunding: yes. "Reimbursements allow initiative owners and their designated beneficiaries to claim expenses against initiative funds", with "0% platform fees" (https://crowdfunding.linuxfoundation.org/docs/reimbursements, 2026-12-21).
- Polar: in kind only. A benefit can be "Meter Credits", so host capacity can be handed over as prepaid usage units instead of cash.
- AWS Open Source Credits: capacity, but as credits into the applicant's own AWS account, scoped to one project, valid 12 months, renewable by a new application. Vendor-locked and not cash.
- Everything else pays a person or a company: GitHub Sponsors, thanks.dev, Tidelift, Open Source Pledge and JetBrains move value to maintainer income, licences or donations. That is income, not a capacity budget.

### Verdict

Sponsorship fits a maintainer-income line, not a capacity line. At roughly USD 1 million a year, GitHub Sponsors, Polar, thanks.dev, Tidelift and Open Source Pledge would each have to be scaled well past any published evidence of their reach, and none of them pays a machine bill. The only two published mechanisms that can pay a budget are Open Collective expense reimbursement through a fiscal host and LFX Crowdfunding reimbursements, and both require a legal entity to hold the money, a per-expense approval path, and a host or platform fee. Credits programmes can absorb machine spend but only on one vendor's infrastructure, so a fleet spread across several cloud hosts cannot be funded this way. Sponsorship is credible as a signal and a small recurring income line, not as the mechanism that pays for hosts.

### Not confirmed from a primary source:

1. Tidelift's per-package amounts and whether it takes any platform fee: not public. Proxy: the signed lifter agreement.
2. Polar's "1% OSS Program" for automatic rewards to upstream contributors, shown as "(soon)": found only on Polar's own Open Collective profile (https://opencollective.com/polar-sh, 2026-12-21); polar.sh/docs/overview now returns 404 and the live docs index has no such page. Proxy: the Polar OSS programme launch announcement.
3. AWS Open Source Credits eligibility criteria and permitted-use list (compute, storage, database services, development tools, testing infrastructure): that wording appears only in an AWS blog post, which this section excludes as a source. Proxy: the AWS Promotional Credit Terms and Conditions linked from the official application form.
4. JetBrains' clause that OSS Support applicants may not offer paid sponsorship or take commercial funding: seen only in a search snippet. The form fetched at https://www.jetbrains.com/shop/eform/opensource (2026-12-21) contains only the non-commercial use confirmation. Proxy: the JetBrains OSS Support agreement, Version 5.0.
5. GitHub Sponsors' platform-wide minimum sponsorship amount and any per-seat mechanic: neither is published; the minimum is set by the sponsored account and the only published ceiling is "US$12,000 per month". Proxy: GitHub's sponsorship tier settings and the Sponsors programme terms.
6. Open Collective automatic per-seat billing for member seats: not documented on documentation.opencollective.com (checked 2026-12-21). Proxy: the fiscal host agreement and the platform's member seat billing rules.
7. Google Open Source Programs Office and CNCF funding amounts: no amounts published on their official pages (checked 2026-12-21). Proxy: a signed programme agreement or funding contract.
8. Any "sponsor this project" programme at E2B, Modal, Daytona, Railway or Render, and GitHub's own corporate sponsorship programme: no programme found on their official pages (checked 2026-12-21). The one cloud vendor with a published open source programme is Fly.io (https://docs.fly.io/about/open-source, 2026-12-21): it gives equity grants to open source authors whose projects it relies on, and "We sponsor the developers behind our favorite open source projects". No amounts are published.

---

## 5. Marketplace and take-rate mechanics

### 5.1 The three marketplaces that publish a supplier-side take

| Marketplace | Supplier-side fee | Key published detail | Source |
|---|---|---|---|
| AWS Marketplace | 3% SaaS and DaaS, 20% server (AMI, container, machine learning), 3% AWS Data Exchange, 15% RTB Fabric, 20% ECR Public | the 3% SaaS fee "also applies to Agentic Commerce products"; private offers step down by total contract value to 3% (under $1M), 2% ($1M to under $10M), 1.5% ($10M and above) and 1.5% on all renewals; "CPPO products have a 0.5% uplift on the listing fee"; professional services carry 0.5%, reduced to 0% in a qualifying multi-product solution set; "Regional listing fees are additive with the standard listing fee." | https://docs.aws.amazon.com/marketplace/latest/userguide/listing-fees.html |
| Microsoft Marketplace | 3% standard store service fee | "Microsoft charges a 3% standard store service fee when customers purchase your transact offer from Microsoft Marketplace."; the worked examples read "Microsoft pays you 97% of your license cost" and, for bring-your-own-licence, "Microsoft keeps 0% of your license cost"; "You can apply a 50% discount to your existing Marketplace transaction fee for private offer customer renewals." | https://learn.microsoft.com/en-us/partner-center/marketplace-offers/marketplace-commercial-transaction-capabilities-and-considerations |
| GitHub Marketplace | GitHub retains 5% | "GitHub will remit 95% of the sale price in USD without reduction for Taxes"; "The remaining 5% of the sales price will be allotted to and retained by GitHub"; remittance is monthly with "a minimum of 500 US dollars for the month"; the historical rate was "For transactions made before January 1, 2021, GitHub retains 25% of transaction income." | https://docs.github.com/en/apps/github-marketplace/selling-your-app-on-github-marketplace/receiving-payment-for-app-purchases |

### 5.2 The two marketplaces whose only fee is on the credit purchase

- Cloudflare AI Gateway, https://developers.cloudflare.com/ai-gateway/reference/pricing/index.md (last updated
  December 11, 2026): "A 5% fee is applied to all credits purchased through Unified Billing. For example, a
  $100 credit purchase will result in a $105 charge." and "Inference pricing from providers is passed through
  with no markup"; "AI Gateway's core features available today are offered for free". Enterprise pricing
  states "Cloudflare waives the 5% fee"
  (https://developers.cloudflare.com/ai-gateway/reference/pricing/enterprise/index.md). The fee is charged to
  the buyer of the credits, not taken from the model provider.
- Hugging Face Inference Providers, https://huggingface.co/docs/inference-providers/providers.md: "You pay
  that provider's price with no markup". https://huggingface.co/docs/inference-providers/routing.md: "Every
  request goes through the Hugging Face router, which handles authentication and billing."

### 5.3 Surfaces that publish no take rate at all

| Surface | Published take | Key published detail |
|---|---|---|
| Cloudflare Workers AI | none published | "Workers AI is included in both the Free and Paid Workers plans and is priced at $0.011 per 1,000 Neurons"; "Our free allocation allows anyone to use a total of 10,000 Neurons per day at no charge". No split with the model owner is published. There is no Cloudflare "AI Marketplace" product: https://developers.cloudflare.com/workers-ai/marketplace returns 404, which is a product that does not exist rather than an unpublished fee. |
| MCP Registry | none published | No fee, commission or revenue-share clause in the README, LICENSE, quickstart, FAQ, about page or terms of service (terms effective 2025-09-02). The registry "hosts metadata that points to those packages" and is "intended to be consumed primarily by downstream aggregators, such as MCP server marketplaces". Metadata is dedicated to the public domain under CC0 1.0; repository licence Apache-2.0; the registry is still in preview. |
| Docker Hub | none published | "The Docker Verified Publisher Program is a paid subscription program that provides high-quality images from commercial publishers verified by Docker". Starter $4,800 per year, Growth $15,000 per year: the publisher paying Docker for placement, the opposite direction. No usage revenue share is published; https://docs.docker.com/docker-hub/revenue-share/ returns 404. |
| Replicate | none published | "You only pay for what you use on Replicate." "Unlike official models, community models are maintained by their creators, not by Replicate" and are "Priced by hardware usage and runtime". Terms of service (last updated April 1, 2026) carry no commission clause. |

---

## 6. The agent and MCP ecosystem's own money

Two patterns run through this ecosystem: (a) the developer spends on a host or a model and a tool routes to
it, and (b) the developer buys an app, plugin or extension inside a marketplace.

### 6.1 The MCP registry and the MCP directories take nothing

The official registry publishes no fee, no take rate and no publisher payout. Publishing is free through the
`mcp-publisher` CLI, and namespace ownership is proved with "GitHub OAuth", "GitHub OIDC", "DNS verification"
or "HTTP verification" (https://github.com/modelcontextprotocol/registry,
https://registry.modelcontextprotocol.io). Its ecosystem-vision document says "The Official MCP registry
expects a lot of API requests from ETL jobs from these subregistries": a metaregistry pulling from
subregistries, not a market that earns a cut.

| Directory | Fee to publish | Key published detail |
|---|---|---|
| Smithery | paid layer retired Oct 31 2026 | "We're refunding every charge since August 5 and cancelling your subscription going forward"; what remains is "a public directory of MCP servers, now powered by Arcade.dev" |
| Glama | none published | the pricing page carries no MCP-server price, only "Native MCP support with access to 5,000+ servers." |
| PulseMCP | none; submissions paused | "New server submissions and listing changes are still paused while we rework how we ingest and manage listings." |
| mcp.so | none; advertising only | ad rates published on the page: 1,299 USD per month Platinum, 699 Gold, 399 Silver, 199 Category Detail Card |
| Composio | none; a seat subscription instead | "Free costs $0" with "10,000 tool calls / month"; "Standard costs $18 per seat per month"; extra calls "$0.005 per call" |

### 6.2 Agent marketplaces publish no take rate

| Marketplace | Take rate | Key published detail |
|---|---|---|
| OpenAI plugins | not public | the apps SDK docs redirect to https://developers.openai.com/plugins; that page says "Plugin developers are responsible for choosing how to monetize their experience" and recommends an external checkout where "Payment, billing, taxes, refunds, and compliance are handled entirely on your domain." Embedded checkout against the ChatGPT payment sheet is "limited to select marketplaces today". Neither that page nor https://developers.openai.com/commerce states a fee, so the proxy needed is the payment-sheet terms or a disclosed partnership contract. Separately, "Custom GPTs are retiring across all ChatGPT plans", with "Standard retirement is December 11, 2026 at 10 AM Pacific (18:00 UTC)" (https://help.openai.com/en/articles/8798878-sharing-and-publishing-gpts) |
| Anthropic software directory | not public | "Anyone on a paid Claude plan can submit, there's no partner program to apply to first, and Anthropic checks each submission before it's listed" (https://claude.com/docs/directory/publish); the terms grant "non-exclusive, royalty-free, worldwide licenses" and contain no fee or revenue-share clause (https://support.claude.com/en/articles/13145338-anthropic-software-directory-terms) |
| Anthropic Marketplace | not public | "Purchase Claude-powered software from our partners"; partner spend can "count toward your existing Anthropic commitment" (https://claude.com/marketplace) |

### 6.3 Plugin stores: one published commission, two published non-answers

| Store | Commission | Key published detail |
|---|---|---|
| JetBrains Marketplace | 15% | "The commission on each plugin purchase is set to 15%, and it is deducted from the sale price before money is transferred to the plugin developer"; "the commission rate can be changed with one-month notice, but it can never be more than 25%"; "We don't charge any additional fees pertaining to developing extensions or listing them on JetBrains Marketplace." Payouts "Up to 30 days after the end of the month", minimum $200 or EUR 200, "In USD or EUR, as determined by the vendor" (https://plugins.jetbrains.com/docs/marketplace/revenue-sharing-and-fees.html) |
| VS Code Marketplace | none published | no take rate on https://code.visualstudio.com/api/working-with-extensions/publishing-extension; sponsorship is opt-in: "You can opt in to sponsorship to give your users a way to support your work." (terms at https://cdn.vsassets.io/v/M190_20210811.1/_content/Microsoft-Visual-Studio-Marketplace-Terms-of-Use.pdf) |
| WordPress.org plugin directory | none published | "WordPress.org offers free hosting to anyone who wishes to develop a plugin in our directory" (https://developer.wordpress.org/plugins/wordpress-org/) |

### 6.4 BYOK versus hosted resale: the fee sits on the credit purchase

| Harness | Billing shape | Published detail |
|---|---|---|
| Cline | BYOK | "Use it the same way: select that provider and paste the key" (https://docs.cline.bot/joining-replit) |
| Continue | BYOK | "Most cloud providers require API keys that you'll need to configure" (https://docs.continue.dev/customize/model-providers/overview) |
| Goose | BYOK, or sign-in through Tetrate's agent router | "Enter your API key, or sign in when goose opens a browser window for providers that use a login"; new sign-ups get "$10 in free credits" (https://goose-docs.ai/docs/quickstart) |
| Roo Code, Aider | BYOK, no fee statement | neither publishes a fee |
| Cursor (now Grok Build) | seat subscription, third-party models billed separately | https://cursor.com says "Cursor is now Grok Build"; grok.com/pricing prices seats at Free $0, Plus $8/mo, Premium $30/mo, Super $100/mo and Ultra $200/mo; Premium, Super and Ultra each note "Third-party models in Grok Build are billed separately"; https://docs.grok.com/build documents no BYOK |

OpenRouter is the clearest hosted-resale example (https://openrouter.ai/pricing): "OpenRouter's fee is charged
when you buy credits, 5.5% on Standard and 8% on Business, never on individual requests", and "No. Inference is
billed at the provider's list price on every plan." The BYOK allowance is "$25,000 of list-price inference per
month through BYOK with no OpenRouter fee" on Standard and Business; above it the charge is "5% of what the
same request would cost at list price on OpenRouter"; routing through openrouter/auto "adds no fee; you pay the
rate of whichever model serves the request". The Free plan is listed as "N/A".

OpenCode publishes the same shape explicitly: "A processing fee of 4.6% + $0.31 is added to each credit
purchase to cover payment costs; we don't charge anything beyond that", and "Pass along price drops by selling
at cost, with markup only to cover processing fees" (https://opencode.ai/docs/zen/). Together AI and Fireworks
publish per-token prices and no platform fee; Fireworks shows a "Pay per token" label with "From $0.05 / 1M
input tokens" (https://www.together.ai/pricing, https://fireworks.ai/pricing).

### 6.5 Managed agent runtimes charge for runtime, not for a share

| Runtime | Published pricing | Notes |
|---|---|---|
| Anthropic Claude Managed Agents (beta, header managed-agents-2026-04-01) | session runtime "$0.08 USD per session-hour", measured over "`running` status duration"; "Runtime is measured to the millisecond and accrues only while the session's status is `running`"; "You are not separately billed for container hours on top of session runtime." Web search "$10 USD per 1,000 searches"; US-pinned inference "at 1.1x the standard rates" | the environment may be "an Anthropic-managed cloud sandbox, or a self-hosted sandbox on your own infrastructure"; MCP servers are a built-in tool ("MCP servers: Connect to external tool providers"), so a third party can attach. Self-hosted: "contact your Anthropic account team." (https://platform.claude.com/docs/en/managed-agents/overview, https://platform.claude.com/docs/en/about-claude/pricing) |
| OpenAI Agents API | container rates $0.03 for 1 GB, $0.12 for 4 GB, $0.48 for 16 GB and $1.92 for 64 GB, "per 20-minute session per container"; file search "$0.10 / GB per day" and "$2.50 / 1k calls"; web search "$10.00 / 1k calls" | "OpenAI runs a managed Codex harness"; "The Agents API runs the Codex harness and manages the underlying agent infrastructure"; "OpenAI hosted sandbox, self-hosted sandbox, or no sandbox". "Model usage is billed at the selected model's API rates"; there is no hosted-MCP row and no Agents API surcharge. An agent includes "The model, instructions, tools, and MCP servers available to the agent", so a third party can attach. |

### 6.6 What the ecosystem money adds up to

No official page checked publishes a revenue share between an agent harness and a model or hosting vendor. The
only published transaction fees among the pages checked are OpenRouter's credit-purchase fee (5.5% Standard,
8% Business) and JetBrains' 15% plugin commission; the closest thing to a disclosed partner money flow is
Anthropic's "count toward your existing Anthropic commitment" wording, which carries no rate. Pattern (a)
dominates: the money is in credit purchases, session hours and container minutes, and the take is small and
explicit (OpenRouter 5.5%/8% on credits, OpenCode 4.6% + $0.31 processing fee, Anthropic $0.08 per
session-hour, OpenAI container rates). Pattern (b) is thin and mostly unpriced: JetBrains is the only store
checked that publishes a commission, and the agent marketplaces and the MCP layer publish none at all.

---

## 7. Size evidence for a USD 1 million a year path

This section supplies market inputs only. The arithmetic that turns them into a target is section 8.6.

### 7.1 Weekly active developers on coding agents

| Figure | Value | Source and date |
|---|---|---|
| Codex weekly active users | more than 5 million, up more than 6x since the launch of the desktop app in February; knowledge workers now represent about 20 percent of users | https://openai.com/index/codex-for-knowledge-work (June 2, 2026) |
| Codex weekly developers | more than 3 million in early April, more than 4 million two weeks later | https://openai.com/index/scaling-codex-to-enterprises-worldwide (April 21, 2026) |
| GitHub Copilot users | 50 million | https://www.microsoft.com/en-us/investor/events/FY-2026/earnings-fy-2026-q4 (July 29, 2026) |
| GitHub users | 225 million | same |
| Microsoft 365 Copilot paid seats | over 30 million | same |
| Claude Code weekly active users | not published as an absolute; "The number of weekly active Claude Code users has also doubled since January 1." | https://www.anthropic.com/news/anthropic-raises-30-billion-series-g-funding-380-billion-post-money-valuation (published February 12, 2026) |

### 7.2 Published prices for the plans a developer can actually buy

| Plan | Price | Source |
|---|---|---|
| GitHub Copilot Free | "$0" | https://github.com/features/copilot/plans |
| GitHub Copilot Pro | "$10 per month", with "$15 monthly total credits for Pro" | same |
| GitHub Copilot Pro+ | "$39 USD per user / month", with "$70 monthly total credits for Pro+" | same |
| GitHub Copilot Max | "$100 USD per user / month", with "$200 monthly total credits for Max" | same |
| Claude Free | "$0" | https://claude.com/pricing |
| Claude Pro | "$17 Per month with annual subscription discount ($200 billed up front). $20 if billed monthly." | same |
| Claude Max | "$100 Per month", with "$100 a month in API credits to build on the Claude Platform" | same |
| Claude Ultra | "$200 Per month", with "$200 a month in API credits, up from $100 on Max" | same |

Host prices for the same workload are published per second or per hour rather than per month: Modal CPU
"$0.0000131 / core / sec" and memory "$0.00000222 / GiB / sec" (https://modal.com/pricing), Replicate CPU
"$0.0001/sec" up to "$0.001525" on H100/H200 (https://replicate.com/pricing), Browserbase "$0.12/browser hr,
billed per ms" on the Developer plan (https://browserbase.com/pricing).

### 7.3 Revenue at the top of the coding-agent layer

| Figure | Value | Source and date |
|---|---|---|
| Anthropic run-rate revenue | "Today, our run-rate revenue is $14 billion" | https://www.anthropic.com/news/anthropic-raises-30-billion-series-g-funding-380-billion-post-money-valuation (published February 12, 2026) |
| Claude Code run-rate revenue | "Today, Claude Code's run-rate revenue has grown to over $2.5 billion; this figure has more than doubled since the beginning of 2026." | same |
| Copilot revenue growth | "Copilot revenue accelerated over 60% quarter-over-quarter" | https://www.microsoft.com/en-us/investor/events/FY-2026/earnings-fy-2026-q4 (July 29, 2026) |
| E2B scale | "100K+ teams on E2B", "94 of the Fortune 100 signed up", "Apache-2.0 runtime", "SOC 2 Type II" | https://e2b.dev (checked 2026-12-21) |

E2B describes its own position as "The agent cloud": "E2B runs the isolated machine your agent works on. You
ship the agent. We run the infrastructure." (https://e2b.dev, checked 2026-12-21). Its page names "Claude
Code", "Codex" and "OpenAI Agents SDK" as harnesses it hosts, which is the clearest public statement that
coding agents are the workload the sandbox market is built around.

### 7.4 What the size evidence does not settle

1. How many developers run coding agents on cloud hosts specifically. No host publishes that number. Proxy
   needed: a host-side count of accounts whose workloads are coding agents.
2. Claude Code's absolute weekly active user count. Anthropic publishes the growth rate only. Proxy needed: a
   published absolute number, or a panel with a stated method.
3. Paid conversion for coding agents. Microsoft gives paid seats for Microsoft 365 Copilot, a different
   product, but none for GitHub Copilot. Proxy needed: a Copilot paid-seat disclosure on an earnings call.
4. Average revenue per developer for coding agents. Prices are published per plan; the plan mix is not. Proxy
   needed: a revenue-to-user ratio disclosed by a vendor.
5. Revenue share between an agent harness and its model or host vendor. No vendor publishes this. Proxy
   needed: a disclosed reseller or distribution agreement.
6. How much of a developer's agent spend is host capacity rather than model tokens. Not published by any
   vendor checked.

---

## 8. What the magpie model means for stratum

Written from sections 1 through 7 plus facts verified directly in the stratum repo.
This is input to the grilling ticket "The commercial mechanism", not a decision.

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
(`config/origins/instabox/`, `config/origins/altare/`, `config/origins/sandscale/`;
the other two shipped origins, `local` and `ssh`, are the operator's own machine
and a machine they already own), and the config contract calls the axis "origins"
precisely because the word "provider" is reserved for model vendors.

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

This is arithmetic, not evidence. It is here to size the mechanisms. Two of its
inputs are now real numbers from this document and two are still assumptions:
sections 7.1 to 7.3 give the population of developers on coding agents and the
published prices of both the agent plan a developer buys and the raw host seconds
that plan runs on. What is still unmeasured is the average host spend per
developer per month, and what stratum would take of it.

- $1M a year is about $83,000 a month.
- Via a flat fee to the user: $10 a month needs about 8,300 paying users; $83 a
  month needs about 1,000.
- Via a share of host spend, at the one published referrer rate in this market
  (Railway, 15% of the usage of a verified template, 25% with the support
  bonus): if a paying user spends $50 a month on hosts, stratum earns $7.50 a
  month at 15%, so about 11,100 paying users, or $12.50 a month at 25%, so about
  6,700. The rate is now a published number. The $50 a month of host spend is
  still an assumption.

Every route to $1M a year needs thousands of paying users, not hundreds. That is
the single most important number in this document: the business cannot start with
a handful of partners, and it cannot start with a self-serve tier either. It
starts with a sidecar that pays for the next 12 months of work while the usage
base grows.

### 8.7 The candidate mechanisms, and the objection that sinks each

**A. Paid listing slots for host vendors (magpie's mechanism, transplanted).**
Sinks because of 8.2: the impression is at a low-frequency, sticky, expensive-to-
reverse decision. It sinks harder on the evidence in sections 2.1 and 2.3: of the
twelve compute and sandbox vendors checked, most run no partner programme at all,
the ones that do run one publish no money, and the one that publishes money pays
for usage rather than for a slot. There is no market for a listing slot even at
the right decision point. Also sinks on neutrality: a tool that ranks hosts by who
pays them is not a neutral fleet manager, and the CLI-only peers show that
operators do not buy that.

**B. Sponsorship surface (logo list, README block, FUNDING.yml, GitHub Sponsors,
Open Collective).**
Sinks if there is no audience to show a sponsor, which is the current state of
the repo. Also carries a trust problem: a "sponsored by" block next to a tool
that recommends hosts implies the recommendation is for sale, and the mitigation
(correct origin choice is never sold) is a promise with no enforcement.
What section 4 does settle is the plumbing: the platforms are cheap and they pay
cash. GitHub Sponsors takes no fee on a personal account and up to 6% on an
organisation account, Open Collective takes a 5% crowdfunding fee, Polar takes
3.4% to 5% plus 30c to 50c, thanks.dev takes a 5% minimum, and LFX Crowdfunding
takes nothing at all. So B is the one mechanism that needs no vendor negotiation
to start. Its ceiling is the size of the audience, not the platform fee.

**C. Usage-linked referral on host vendor spend.**
This is the mechanism the new evidence changes, and it changes it by sharpening
the objection rather than removing it. The objection was vendor cooperation. The
evidence says cooperation is rarer than assumed and, where it exists, better
than assumed. Section 2.2: of twelve compute and sandbox vendors checked,
Railway is the only one whose live page publishes a payment to a referrer, and
it is not a slot or a flat fee but a share of usage - "Templates receive a 15%
kickback of the usage costs incurred by users deploying your template", plus a
"Support Bonus: Additional 10% (25% total) when actively supporting users via
your Template Queue", on a base rate of "15% of usage from your verified
templates", with the gate "Your project must be open source or open-core" and
payout as Railway Credits or cash. Elsewhere the money does not reach the
referrer at all: Fly.io gives $20 of credit to each side, E2B gives the new user
$100, and Daytona sends credits to the startup rather than to whoever referred
it. Section 2.3 finds six programmes that publish no money whatsoever, and
Cloudflare's one revenue-share-shaped number comes from a June 2020 overview PDF
that disclaims the figures as informational. What survives the evidence is a
narrower objection: there is exactly one vendor willing to play this way, and it
is not a vendor stratum ships an origin for.
Neutrality is not the problem here: a referral attached to the host the user
already chose is not a recommendation, it is a receipt, and the user is not being
steered. Its virtue is alignment: the money arrives when the user spends money
the user was already going to spend, so no fee is charged to the user and the
sponsor earns exactly when stratum creates a machine.

**D. Co-maintained origin plugins (the vendor contributes the adapter, stratum
hosts it, the vendor gets a maintained integration and a documented link).**
Sinks if the plugin becomes a thin advertisement for its own vendor. Its virtue is
that it costs the vendor almost nothing to accept: the value is a working
integration and a maintained code path, not a slot in a list. This is the
cheapest of the four to test, and it is closest to what already exists: three
vendor origin plugins are shipped today. Note what section 2.3 says about the
value: the vendor's own partner programmes already grant in-kind value of exactly
this kind - Cloudflare's channel programme offers "exclusive PowerUP Partner
discounts, and incentives", Modal's offers "$30 / month free compute" - and
publish no cash. If D is the mechanism, the money has to be negotiated from
scratch, because the vendors' existing programmes do not pay for it.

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
   answer is B plus D. This step is now half done and the half that is done
   changes the shape of the question. A vendor does publish a referrer payment:
   Railway, 15% of the usage of a verified template and 25% with the support
   bonus, open-source or open-core templates only, paid as Railway Credits or
   cash. What is still open is the half that matters for stratum. Railway is
   not a vendor stratum ships an origin for. The three it does ship - Altare,
   InstaBox and Sandscale - were not in the twelve vendors section 2 checked,
   and their partner pages have not been read. That check is the next one, and
   it is cheap.
3. Ship the cheapest observable version: a `docs/partners.md` and a README block
   listing origin plugins and who maintains them, with the sponsor's link. Zero
   code, zero vendor negotiation beyond a logo and a link.
4. Measure one number for 90 days: how many origin instances get created per
   vendor, and how many users arrive at a vendor's signup URL from stratum. That
   number is the go/no-go for C.

### 8.9 Still pending

Sections 2 through 7 have landed, and they close most of what this document used
to leave open. What they answer:

- do host vendors actually run affiliate programs, at what rate, and is the
  attribution workable from a CLI - answered for the market in section 2, and
  for stratum's own vendors in 8.8 step 2: one vendor publishes a
  usage-linked referrer payment, the rest publish nothing or pay the referred
  user instead of the referrer
- what sponsorship and funding programs already pay OSS maintainers, and on what
  terms - answered in section 4: the platforms take 0% to 6%, they pay cash to
  the maintainer, and they need an audience
- what the comparable marketplaces take, and whether any of them are profitable -
  half answered in section 5: AWS Marketplace takes 3% on SaaS and DaaS, 20%
  on a server, down to 1.5% on a private offer; Microsoft takes 3%; GitHub
  Marketplace retains 5%. Their profitability is not established anywhere in
  this document
- whether the agent and MCP ecosystem has a funding motion that fits stratum -
  answered in section 6: the registry and the directories take nothing, the
  agent marketplaces publish no take rate, the one plugin store that publishes
  a commission takes 15%, and the money in that layer is credit-shaped and
  fund-shaped rather than referral-shaped

What is still open, in the order it blocks things:

1. whether Altare, InstaBox and Sandscale - the three vendors stratum ships an
   origin for - run any partner, affiliate or referral programme, and what it
   pays. Not checked. This is the cheapest check left and it decides whether
   mechanism C has a vendor at all.
2. whether Railway's template marketplace accepts a template that provisions an
   agent machine, and whether a referral can be attributed from a CLI, given
   that Railway's flow is a template marketplace rather than a signup link.
3. average host spend per developer per month, which is the remaining
   placeholder in 8.6's arithmetic.
4. whether the marketplaces in section 5 are profitable, and what the individual
   developer pays for a hosted agent relative to the population in section 7.1.

### 8.10 Vocabulary note for the glossary

Four different things are in play and the repo must not let them collide:

- an **origin** is a plugin that says how a machine comes to exist
- an **origin vendor** is the company behind an origin plugin (Altare, InstaBox,
  Sandscale)
- a **partner** in the commercial sense is a counterparty to stratum, which may
  or may not be an origin vendor
- a **sponsor** is a party that funds maintenance in exchange for attribution,
  which is what section 4 measures

The vendor vocabulary does not line up with ours, and the collision is worth
naming before any of these words lands in a config key. Railway calls a
template author a "partner" and pays that partner a share of usage; GitHub
Sponsors calls a funder a "sponsor" and takes a fee on the money; Cloudflare
calls a reseller a "partner" and pays it a discount on its own products. Three
different relationships, one word.

If a commercial mechanism lands, it needs its own term. "Provider" is not
available; the config contract already reserves it for model vendors. Candidates
to put to the user: sponsor, host partner, affiliated origin. This is a
domain-modelling decision for the grilling ticket, not something to decide here.
