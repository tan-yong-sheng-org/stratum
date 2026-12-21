# The partner programmes of the shipped vendor origins

## How to read this

This note answers one question: do the three vendors stratum ships adapters for
(Altare, InstaBox, Sandscale) run any partner, affiliate, referral, reseller,
white-label or open-source programme that pays a third party, and can a
CLI-driven deployment be attributed to that programme?

It is a companion to `docs/research/partner-economics.md`, which swept twelve
hosts for the general partner economics. That file lives on a different branch
(`research/partner-economics`) and this note does not touch it. The overlap is
deliberate: this note takes the three shipped origins and reads their partner
pages properly, and answers the two questions that note left open.

Rules this note follows:

- Every claim comes from a primary page: the vendor's own site, docs, pricing,
  legal or terms pages. A 404, a client-rendered page with no readable body, or
  a search-result snippet is not a programme.
- Every URL that was checked is listed, with what it returned. A negative result
  is stated as a finding, not as an absence of a finding.
- Every number carries its URL and the date it was checked. All pages were
  checked on 2026-12-21.
- Facts are labelled **published** (the vendor says so on its own page) or
  **inferred** (derived, or read out of a bundle rather than a statement). An
  inference is never presented as a published fact.

Each vendor gets one of three verdicts:

- a programme exists and pays X on term Y;
- a programme exists and pays nothing (or nothing that can leave the vendor's
  own economy);
- no programme was found, and every URL checked is listed.

The third verdict means "no programme found on the primary pages checked", not
"no programme exists". No informal or unpublished arrangement is claimed.

## Findings at a glance

| Vendor | Programme? | What it pays | Attribution possible from a CLI? | Source |
| --- | --- | --- | --- | --- |
| Altare | Yes, but pays nothing in cash | 20 bolts to the referred user, 10 bolts to the referrer, claimable within 48 hours, capped at 5 referrals per 24 hours | No. No referral flag in the `altr` CLI; bolts have no cash value | https://altare.gg/en/help/billing/referrals |
| InstaBox | Yes | 15/20/25% tiered (Dub page says a flat 25%) of a referred customer's paid usage for 12 months, plus $20-$500 a month of compute credits to a human ambassador | No. Attribution is a click on a Dub link; the agent signup API takes no referral field | https://instabox.sh/blog/ambassador-program |
| Sandscale | No programme that pays a third party | Nothing to a referrer. The startup programme pays the applicant only | No. The signup form has no referral field, and stratum consumes an existing account | https://sandscale.dev/startups |
| Railway (not a stratum origin) | Yes | 15% base kickback of template usage, plus a 10% support bonus, so 25% | Yes for the template kickback, which is attributed by template and not by click. No for the separate affiliate programme, which is link and signup based | https://docs.railway.com/templates/kickbacks |

One line each:

- Altare runs a referral programme that pays platform credits ("bolts"), which
  its own terms say have no cash value and cannot be exchanged, sold or
  transferred outside your own Altare teams, so it cannot pay stratum.
- InstaBox runs the only cash-paying programme among the three, but it pays a
  human ambassador for a link that a person clicks, and nothing in its CLI or
  API accepts a referral or UTM parameter.
- Sandscale runs two programmes and neither pays a referrer.
- Railway's template kickback is the one mechanism in this note that a CLI
  could earn without a human clicking anything, but Railway is not one of the
  shipped origins.

## Altare

### Verdict

A programme exists and it pays nothing in cash. Altare's referral programme
pays "bolts", a virtual balance that the vendor's own terms say cannot be
converted to money.

### The programme

Published, from https://altare.gg/en/help/billing/referrals (checked
2026-12-21, page marked "Updated November 7, 2026"):

- "When you refer someone to Altare, the new user gets 20 bolts and you get
  10 bolts."
- "The referral has to be claimed within 48 hours of the new account being
  created."
- "Make sure your Discord account is linked."
- "Find your referral details in the Altare console and share them with your
  friend."
- "5 referrals per 24 hours."
- The page's own troubleshooting text says "You have referred 10 people in the
  last 24 hours", which contradicts the 5 per 24 hours limit. Both numbers
  are on the same page; the limit is recorded here as 5 per 24 hours and the
  inconsistency is listed under not confirmed.

Published, from https://docs.altare.gg/platform/bolts (checked 2026-12-21):

- "250 bolts are worth $1."
- "Bolts replaced credits in November 2026, at 3 credits to 1 bolt."
- "Referrals | 20 for the person you refer and 10 for you, up to 5 referrals in
  24 hours."

Published, from https://altare.gg/en/help/billing/earn-free-credits (checked
2026-12-21): the three ways to earn bolts are a daily reward, AFK earnings and
referrals; every one of them requires a linked Discord account.

### The payment, and who receives it

- Trigger: a paid conversion, in the sense that a new account must exist. It is
  not a deployment trigger and it is not a usage-threshold trigger. The
  account must be created and the referral claimed within 48 hours.
- Instrument: platform credit, not cash, not a discount, not a contract
  discount.
- Recipient: both parties, in different amounts. 20 bolts to the referred new
  user, 10 bolts to the referrer. The referrer's half is the one stratum
  would care about, and it is the smaller half.
- Rate: a fixed 10 bolts per referral, not a percentage of spend.
- Derived, not published: at the vendor's own published rate of 250 bolts to
  the dollar, the referrer's 10 bolts are worth $0.04 of Altare credit. The
  two published figures are 10 bolts per referral and 250 bolts to $1; the
  arithmetic is mine.
- The credited account is the referrer's Altare account, and the credit is
  spendable only on Altare's own upgrades and features.

### Eligibility and rules

Published, from https://altare.gg/en/terms (checked 2026-12-21), section 4
on Bolts:

- "Bolts... are a virtual balance used inside Altare to buy upgrades and
  features."
- "No cash value."
- "Bolts aren't money, have no cash value and aren't your property. They can't
  be exchanged for cash, refunded..., or sold, traded or given to anyone
  outside of your own Altare teams."

The same page's prohibited-use list bans:

- "using scripts, bots or automation to earn AFK bolts, daily rewards or
  referrals";
- "reselling, renting or giving away free resources or accounts";
- "creating or using alt accounts".

So a CLI that automates the referral flow is named explicitly as prohibited
use. A tool that merely prints a referral link for a human to click is not
covered by that wording, but no such rule is published either.

### Attribution from a CLI

Not supported by anything published.

- The `altr` CLI has no referral, affiliate, promo or UTM flag. The only
  `--ref` option is a git branch, tag or commit
  (https://docs.altare.gg/cli/reference, checked 2026-12-21; the example is
  `altr deploy my-bot --ref v1.2.0`).
- `altr login --no-browser` exists ("Sign in on a computer without a browser"),
  so a browser is not required to hold an Altare account. It is still required
  to claim a referral, because the claim is made in the console, which is a
  login-gated single-page app, and the referral link that carries the code is
  shown there.
- Inferred, not published: the referral link shape looks like
  `console.altare.gg/register?ref=CODE`, and the registration request body
  appears to carry a `referralCode` field. Both were read out of the console's
  JavaScript bundles, not out of any published page. The API endpoint
  `api/tenants/x/rewards/referral` returns 403 without a session.
- The stratum adapter for Altare (config/origins/altare/origin.sh) wraps
  `altr` and authenticates with `ALTARE_TOKEN` or `altr login`, and it manages
  only Altare's persistent `server` machine kind. It has no create-account or
  referral path at all.

Consequence for stratum: even if Altare's bolts had cash value, a stratum
deployment creates nothing that could be attributed, because the referral
programme pays on account creation and the CLI carries no referral parameter.

### URLs checked and what each returned

All checked 2026-12-21.

| URL | Result |
| --- | --- |
| https://altare.gg/en/help/billing/referrals | 200, readable body, the referral programme |
| https://docs.altare.gg/platform/bolts | 200, readable body, the bolt exchange rate |
| https://altare.gg/en/help/billing/earn-free-credits | 200, readable body, the three ways to earn bolts |
| https://altare.gg/en/terms | 200, readable body, the bolts section and the prohibited-use list |
| https://docs.altare.gg/cli/reference | 200, readable body, the `altr` command reference |
| https://altare.gg/en/cli | 200, readable body, the CLI landing page |
| A full sweep of the 333 English URLs in the site's sitemap | 200 each, no partner, affiliate, reseller or open-source programme page; the only referral pages are the two help pages above |
| About 20 guessed paths: /partners, /affiliate, /referral, /reseller, /credits, /promo, /open-source, /programs and similar | 404 each |
| The console (`console.altare.gg`) | A login-gated single-page app; no readable body without an account |
| `api/tenants/x/rewards/referral` | 403 without a session |
| https://altare.sh | Does not resolve |

### What a stratum user would spend at Altare

Published, from https://altare.gg/en/help/billing/earn-free-credits and the
pricing pages (checked 2026-12-21): Altare Business is $40 a month, Altare Plus
is $7.99 a month, and bolts are bought through Stripe in packs from $5 to
$2,000, at 250 bolts to the dollar.

## InstaBox

### Verdict

A programme exists and it pays real money: a share of a referred customer's
paid usage, for 12 months, plus monthly compute credits. It is the only
cash-paying programme among the three shipped origins.

### The programme

Published, from https://instabox.sh/blog/ambassador-program (raw markdown
source at https://instabox.sh/blog/ambassador-program.md, post dated
2026-12-18, checked 2026-12-21):

- Headline: "Get $20 to $500 in monthly compute credits and earn 15% to 25%
  on referrals for a year."
- "Build a project, teach a workshop or publish a guide with InstaBox. We'll
  help cover your compute costs."
- "Share your [Dub link](https://partners.dub.co/instabox). You earn on each
  customer's paid usage, including GPUs, for 12 months from their first
  purchase."
- The published rate table: under $500 of referred revenue pays 15%, $500 to
  under $2,500 pays 20%, $2,500 or more pays 25%. The table's own third
  column says "You earn per $100" is $15, $20 and $25 respectively.
- "Revenue adds up across all your referrals. Higher rates apply to future
  payments only. We review commissions during a 30-day hold."
- Eligibility: "If you build tools or teach developers, you're a good fit. A
  runnable project, tutorial, demo video, educational X thread or workshop
  recap counts. No follower minimum or sales target."
- "Everyone starts at Builder. Monthly totals include $20 in Pro credits.
  Your compute tier doesn't affect your referral rate."
- How to join: apply at https://partners.dub.co/instabox/apply, watch Dub
  Messages at https://partners.dub.co/messages/instabox for approval, then send
  a first contribution within 30 days in the private Discord room.
- "Disclose compute credits and referral earnings when posting."

The published credit tiers, from the same post: Builder $20 a month, eligible
on acceptance, 1 contribution per 30 days; Contributor $50, 1 active month, 1
contribution; Mentor $100, 3 active months, 2 contributions; Lead $200, 6
active months, 3 contributions; Fellow $500, 12 active months and an
invitation, 4 contributions.

### The two primary sources disagree, and both are live

Published, from https://partners.dub.co/instabox, the Dub-hosted programme
page (configuration dated 2026-12-20, checked 2026-12-21):

- "Get at least $100 a month in compute credits... can qualify for up to
  $1,000 a month after review."
- "Rewards Earn 25% per sale for 1 year."
- "Earn 25% of each eligible payment from customers you refer for their first
  12 months. The same rate applies from the first sale."
- "Builders start with one contribution a month... No social media posts
  required."
- "The program is non-exclusive."

The two sources do not reconcile, and neither page says the other is wrong.
Quote both. The blog gives a tiered 15/20/25% and $20 to $500 of credits; the
Dub page gives a flat 25% and "at least $100" rising to $1,000. The Dub page
also carries a page-level description of "earn 25% per sale for 1 year" and an
earnings calculator that shows 10 customer sales at 25%.

### The payment, and who receives it

- Trigger: paid conversion. A referred customer must become a paying customer,
  and the share runs "for 12 months from their first purchase" (blog) or
  "for their first 12 months" (Dub page). It is not a signup bonus, not a
  deployment trigger and not a usage threshold.
- Instrument: cash, paid out through Dub Partners, plus compute credits.
- Recipient: the human ambassador who holds the programme slot, which is a
  human applicant. Not a tool. The programme pays the account holder of the
  slot.
- Rate: 15%, 20% or 25% of referred revenue (blog), or a flat 25% (Dub page).
  Commissions are reviewed during a 30-day hold.
- Eligibility: acceptance into the programme, a human application and review in
  a private Discord room, and one contribution per 30 days to stay at the
  Builder tier. No follower minimum and no sales target. The programme is
  non-exclusive, and open to tool builders by its own text.

### Referral codes and UTM

None exist in anything published.

- The agent signup API takes no referral field. Published, from
  https://instabox.sh/docs/security/agent-sign-up.md (checked 2026-12-21):
  `POST /v1/auth/agent` takes `name`, `email`, `scopes` and `expiresInDays`
  and returns a claim token, a user code and a verification URI. There is no
  referral, promo, coupon or UTM parameter, and the code is valid 24 hours.
- A scan of the whole public API specification
  (https://api.instabox.sh/v1/openapi.json, 160 paths, checked 2026-12-21)
  found no referral, referrer, attribution, UTM, promo, coupon, discount,
  affiliate, partner or ambassador field anywhere. The one referral-shaped
  field in the entire API is `waitlist.referralUrl` on `GET /v1/me`, which
  the specification describes as "The account's place in the line invite codes
  go out from and its referral link". That is a queue-position mechanic on the
  waitlist, it pays nothing, and the page it points at,
  https://instabox.sh/docs/invites.md, returns 404.
- The only machine-readable codes in the API are organisation and workspace
  invite codes (`POST /v1/invites/redeem`,
  `POST /v1/org-invites/redeem`, `GET /v1/orgs/{id}/invite-code`,
  `POST /v1/orgs/{id}/invite-code/regenerate`). Those are team invitations,
  not partner attribution, and they pay nothing.
- The CLI reference (https://instabox.sh/docs/reference/cli.md, checked
  2026-12-21) documents `login [--provider github|google]` and
  `login --agent [--name N] [--scope S ...] [--expires-in-days N]
  [--no-wait]`, and no referral, promo, coupon, discount or affiliate option.
- The site's own documents corpus, https://instabox.sh/llms-full.txt (checked
  2026-12-21), contains zero occurrences of partner, affiliate, referral,
  reseller, white-label, ambassador, promo, discount, coupon or commission.
  The only referral words in it describe the waitlist invite gate.

### Attribution from a CLI

Not supported by anything published.

Published, from Dub's own documentation, which is the platform behind this
programme:

- https://dub.co/docs/concepts/attribution (checked 2026-12-21): "The click is
  appended to your destination URL as a `dub_id` query parameter"; the
  analytics script "detects the `dub_id` parameter and stores it as a
  first-party cookie"; the cookie lives 90 days.
- https://dub.co/docs/quickstart/server (checked 2026-12-21): the server
  detects the `dub_id` query parameter and stores it as a first-party cookie;
  lead conversions post a lead event and sale conversions post a sale event;
  "The lead event will serve as the source of truth for the customer's
  identity and which link they came from."
- http://dub.co/help/article/partner-link-settings (checked 2026-12-21): "Dub
  supports two referral link formats", a short link of the form
  `getacme.link/{partnerName}` and a query parameter of the form
  `acme.com?via={partnerName}` which "Appends the partner name as a query
  string on your destination URL". "Both formats work the same for
  attribution." "Query parameter links do not carry UTM parameters."

Inferred from those published mechanics, and labelled as such: Dub attribution
starts from a click, because every documented path is click, then `dub_id`,
then cookie, then lead, then sale, and Dub's direct sale path still needs a
click identifier that came from a click.

Published, from InstaBox's own docs, on what a CLI can do:

- Account creation requires a browser OAuth sign-in with GitHub or Google
  (https://instabox.sh/docs/reference/cli.md). The browser-free path,
  `instabox login --agent`, still needs a human: "The command prints a claim
  page and a code, then waits for the owner", and the owner approves at
  `https://dashboard.instabox.sh/claim?code=...`.
- The stratum adapter for InstaBox (config/origins/instabox/origin.sh) talks
  to the REST API directly for lifecycle verbs, authenticating with
  `INSTABOX_API_KEY` or `IB_API_KEY`. It drives an existing account. It
  creates no account and passes no referral value.

Consequence for stratum: a stratum-driven deployment cannot self-attribute.
The most a CLI can do is print the ambassador's Dub link and let the human
click it, after which the human completes browser OAuth and, if they subscribe
in that same browser session, the click cookie attributes the sale. InstaBox's
own signup path already requires the human, so the extra cost of a link is
small. A tool could still be an ambassador's subject matter: the programme
says "If you build tools or teach developers, you're a good fit", but the money
would accrue to that human, not to the tool.

### URLs checked and what each returned

All checked 2026-12-21.

| URL | Result |
| --- | --- |
| https://instabox.sh/blog/ambassador-program.md | 200, text/markdown, 3111 bytes, the full programme post |
| https://instabox.sh/blog/ambassador-program | 200, 6268 bytes, the body IS readable (the markdown twin rendered server-side); the markdown twin above was used as the quoted source |
| https://partners.dub.co/instabox | 200, client-rendered; the programme text was recovered from the embedded payload, including a 25% commission on a sale event with a 12 month maximum duration |
| https://partners.dub.co/instabox/apply | 200, client-rendered, the form fields and the FAQ answers were not readable |
| https://partners.dub.co/messages/instabox | The link the blog points at for approval messages |
| https://instabox.sh/docs/security/agent-sign-up.md | 200, text/markdown, the agent signup request body |
| https://instabox.sh/docs/reference/cli.md | 200, text/markdown, the CLI login options |
| https://instabox.sh/docs/invites.md | 404, 551 bytes of markdown; referenced by the API spec, not published |
| https://instabox.sh/pricing | 200, the pricing page |
| https://instabox.sh/pricing.md | 200, the docs pricing page (its own header names https://instabox.sh/docs/pricing.md) |
| https://instabox.sh/terms, https://instabox.sh/privacy, https://instabox.sh/subprocessors | 200 each; the policy text is inside the site bundle. Zero hits for affiliate, commission, reseller or ambassador |
| https://instabox.sh/terms.md, https://instabox.sh/privacy.md, https://instabox.sh/subprocessors.md | 404 each, 79 bytes |
| https://instabox.sh/sitemap.xml | 200, 40 or so URLs; the only programme URL is /blog/ambassador-program |
| https://instabox.sh/docs/sitemap.xml | 200, 141 URLs; no partner, affiliate, referral, ambassador or programme page |
| https://instabox.sh/robots.txt | 200, plain text, names the two sitemaps |
| https://instabox.sh/llms.txt | 200, site index, no programme keywords |
| https://instabox.sh/llms-full.txt | 200, the full docs corpus, zero programme keywords |
| https://instabox.sh/blog.md | 200, the blog index; one programme post |
| About 22 guessed paths: /partners, /partner, /affiliate, /affiliates, /referral, /referrals, /reseller, /terms-of-service, /legal, /enterprise, /credits, /promo, /promotion, /open-source, /programs and similar | 307 redirect to https://instabox.sh/ for each; a soft 404, not a hard 404 |
| https://docs.instabox.sh/ | 301 to https://instabox.sh/docs |
| https://api.instabox.sh/ | 302 to https://dashboard.instabox.sh/ |
| https://api.instabox.sh/v1 | 404, a JSON error body |
| https://api.instabox.sh/v1/openapi.json | 200, 517366 bytes, 160 paths, no referral parameter |
| https://dashboard.instabox.sh/signup and https://dashboard.instabox.sh/login | 200, single-page-app shells, no readable body |
| https://instabox.sh/?dub_id=TEST123 | 200, no Set-Cookie header, the parameter is not echoed |
| https://instabox.sh/assets/f34cb08fe0fb77b3/js/app.js and the dashboard bundle | 200, zero hits for dub_id, dub.co, d.sh, analytics.js or dub.track; the published subprocessor list names AWS, Anthropic, GitHub, Google Cloud, Google Workspace, Latitude.sh, Loops, PostHog, Revyl, Slack, Stripe, SwissGPU, Vercel and WorkOS, and no Dub |
| https://dub.co/instabox and https://dub.co/ref/instabox | 404 each |
| https://partners.dub.co/ | 302 to https://partners.dub.co/login |
| Wayback for instabox.sh/partners, /affiliate, /partner, /referrals, /promo and /credits | No archived snapshot for any of them; the homepage and /pricing are archived, the blog post is too new to be |
| https://instabox.sh/docs/use-cases/ade.md and the third-party app pages | 200 each, zero programme keywords; no "powered by" partner slot |

### What a stratum user would spend at InstaBox

Published, from https://instabox.sh/pricing (checked 2026-12-21): Free $0 a
month, Pro $20 a month plus usage, Builder $100 a month plus usage, Team $500 a
month plus usage, Enterprise custom with a 99.9% SLA, SSO, audit logs and a
dedicated pool or bring-your-own cloud. Each paid plan carries monthly free
credits equal to the plan price, and usage is charged on top for compute, GPU,
disk beyond plan and egress. Inferred: an agent machine is metered per hour
against the account's credit balance, so a developer running several agent
machines through stratum produces the usage that an affiliate percentage is
calculated on. That is the commercial reason the programme has a rate at all.

## Sandscale

### Verdict

No programme that pays a third party was found. Sandscale runs two programmes,
and both pay the applicant, not a referrer.

### What Sandscale publishes

Published, from https://sandscale.dev/startups (checked 2026-12-21): a
startup credit programme.

- "Monthly credits cover your Team subscription for 6 months, for the compute
  your agents use while you grow. A person on our team reviews every
  application."
- "6 months - Of Team free, for every member".
- "2,000 - Awake vCPU-hours per member, every month".
- SSO and roles are included, and the Team plan is $50 per member per month.
- To apply: sign up at cloud.sandscale.dev, then apply in the console Programs
  page with a company website. A person reviews every application.

Published, from https://sandscale.dev/open-source (checked 2026-12-21): "Open
source: coming soon... There is no program or application yet." The changelog
announced it on 2026-11-18, and a changelog correction dated 2026-12-21 says
"The open-source program is not open, and startup applications are reviewed by
a person". The Wayback snapshot of the page from 2026-11-20 shows the startup
programme used to be automatic and had switched to human review.

Neither programme names a referrer, publishes a referral code, or pays anyone
who sends a customer. The startup programme is a discount to the applicant.

Published, from https://sandscale.dev/legal/terms (checked 2026-12-21): the
service may not be "resell[ed]... without an agreement with us". Published,
from https://sandscale.dev/acceptable-use (checked 2026-12-21): "Don't resell
Sandscale capacity without an agreement with us." So a reseller arrangement is
possible in principle, but only by signed agreement, and none is published.

### Attribution from a CLI

Not possible, and the stratum adapter makes it moot.

- The signup form has no referral field. Published: the signup pages at
  https://cloud.sandscale.dev/auth/signup and
  https://auth.sandscale.dev/oauth2/signup expose only signup_step,
  client_id, redirect_uri, scope, state, code_challenge, code_challenge_method,
  nonce, organization, principal, intent, csrf_token and response_type, plus a
  region radio. There is no referral code and no UTM field.
- Sandscale's own site links carry `?ref=<page>.<slot>` parameters, for
  example `?ref=pricing.hero`. These are placement labels for Sandscale's own
  analytics, not a partner attribution mechanism. Inferred, from the fact that
  the same parameter shape appears on a page that is not a referral.
- Sandscale's public GitHub repository does use UTM on a signup link:
  https://raw.githubusercontent.com/sandscale/agent-quickstart/main/README.md
  line 22 links to
  `https://cloud.sandscale.dev/auth/signup?utm_source=github&utm_medium=readme&utm_campaign=agent-quickstart`
  (checked 2026-12-21). The form does not read these parameters, and there is
  no published programme to credit.
- The stratum adapter for Sandscale (config/origins/sandscale/origin.sh)
  authenticates with a `SANDSCALE_API_KEY` bearer token and calls
  https://api.sandscale.dev/api/v1. It consumes an existing account. It
  creates no account, so it triggers no signup event to attribute.

### URLs checked and what each returned

All checked 2026-12-21.

| URL | Result |
| --- | --- |
| https://sandscale.dev/startups | 200, readable body, the startup credit programme |
| https://sandscale.dev/open-source | 200, readable body, "coming soon", no programme |
| https://sandscale.dev/legal/terms | 200, readable body, the resale clause |
| https://sandscale.dev/acceptable-use | 200, readable body, the resale clause |
| https://sandscale.dev/pricing | 200, readable body, the plan prices |
| https://sandscale.dev/startups.md, https://sandscale.dev/open-source.md, https://sandscale.dev/pricing.md | 200, the raw markdown sources of the same pages |
| A sweep of the site's sitemap (413 URLs) | No partner, affiliate, referral or reseller page; the only programme pages are /startups and /open-source |
| https://sandscale.dev/llms.txt and https://sandscale.dev/llms-full.txt | 200, the site index and the full corpus; zero programme keywords |
| The docs sitemap at docs.sandscale.dev (87 URLs) | No programme page |
| All 341 blog posts | 200 each, zero occurrences of "partner" |
| About 20 guessed paths: /partners, /affiliate, /referral, /reseller, /programmes, /open-source-programme and similar | 404 each |
| Wayback CDX for the whole domain (239 URLs ever archived) | Only /startups and /open-source were ever archived; no partner, affiliate or referral page |
| 11 public Sandscale GitHub repositories | No partner programme; one uses UTM on its own signup link, as quoted above |
| https://cloud.sandscale.dev and https://auth.sandscale.dev | 303 to /signin for every path tried, so those pages prove nothing |
| https://cloud.sandscale.dev/auth/signup and https://auth.sandscale.dev/oauth2/signup | 200, readable form fields, no referral field |

### What a stratum user would spend at Sandscale

Published, from https://sandscale.dev/pricing (checked 2026-12-21): Free $0 a
month with 100 hours a month, Pro $25 a month ($20 a month on an annual
commit), Max $60 a month ($50 annual, limited places), Team $50 per member
per month with 2,000 hours per member, Business $80 per member per month,
Enterprise $120 per member per month for 5 or more members, and Enterprise
Dedicated on a yearly contract. Overage is $0.05 an hour, on or off. Hour
packs are marked "Coming soon: $10 per 500 hours".

## The Railway template marketplace

Railway is not one of the shipped origins. It is here because the twelve-vendor
sweep in `docs/research/partner-economics.md` named it as the one host with a
published template kickback, and because it is the only mechanism found in this
note that a CLI could earn without a human clicking anything.

### The template kickback

Published, from https://docs.railway.com/templates/kickbacks (checked
2026-12-21):

- The kickback is 15% of the usage cost a template's users incur, plus a 10%
  support bonus for an active Template Queue, so 25% in total.
- The worked example: "if a user pays $20 in platform fees, then incurs $200 of
  usage from your template, you are eligible for up to a $50 kickback (25% of
  $200 for an open source template with active support)".
- "Minimum Payout: $0.01".
- Earnings default to Railway Credits; cash withdrawals go through Stripe
  Connect in increments of $100 to $10,000, and are not supported in Brazil,
  China or Russia.

Published, from https://docs.railway.com/templates/partners (checked
2026-12-21): the Open Source and Technology Partners programme. "Your project
must be open source or open-core." Base 15% plus the 10% support bonus. A
technology partner earns a commission on every template that uses its
technology. Apply at https://railway.com/partners.

### Can a template be an agent machine rather than a web service

Yes. Published:

- https://docs.railway.com/templates/create (checked 2026-12-21): the source
  is "GitHub repo or Docker Image", and private repositories and private
  images are supported. "your template will not be available on the template
  marketplace, nor will it be eligible for a kickback, until you publish it."
- https://docs.railway.com/templates/best-practices (checked 2026-12-21): the
  health check "might not be needed for all software, such as Discord bots".
  A template therefore need not serve HTTP to be published.
- Railway itself sells agent infrastructure, so an agent machine is a
  first-class Railway product, not a workaround: the sandbox and agent pages
  (https://docs.railway.com/sandboxes, https://docs.railway.com/agents,
  https://docs.railway.com/cloud-agents, all checked 2026-12-21) describe
  isolated Linux VMs for coding agents and cloud agents.
- https://docs.railway.com/templates/publish-and-share (checked 2026-12-21):
  publishing terms require the work to be your own, tested and maintained, and
  the deploy button URL is
  `https://railway.com/new/template/ZweBXA?utm_medium=integration&utm_source=button&utm_campaign=generic`.
  The page then says "If you'd like to help us attribute traffic to your
  template, replace `utm_campaign=generic` in the URL with your template name."
  That UTM is traffic attribution to the template owner. It is not a referral
  programme and it is not a signup trigger.

### Can a referral be attributed from a CLI

For the template kickback, yes, and this is the important difference from the
other three vendors.

- The kickback is attributed by template, not by click. The owner of a
  published template earns on the usage of every project provisioned from it.
- Provisioning a template from a CLI is published:
  https://docs.railway.com/cli/deploy (checked 2026-12-21) documents
  `railway deploy - Provision a template into your Railway project`, with
  `-t, --template <CODE>`.
- So a CLI-driven deployment of a template can accrue a kickback to the
  template owner with no browser click and no referral code, because no click
  is involved in the attribution.
- https://docs.railway.com/cli/login (checked 2026-12-21): "if you don't have
  a Railway account yet, `railway login` creates one on the fly - there is no
  separate signup command." So the account creation step is not a referral
  trigger either.
- Eligibility, per the same pages: the template must be published to the
  marketplace, the project must abide by Fair Use and the Terms of Service,
  and the template must be original work.

### The separate affiliate programme

This one is link based and is not CLI-attributable.

Published, from https://docs.railway.com/community/affiliate-program (checked
2026-12-21): "Anyone that signs up from your link will receive $20 in
Railway credits, equivalent to a free month on the Pro tier." "Once the
signup becomes a Railway customer, you will receive 15% commission on the
first 12 months of invoices from the new customer moving forward." The steps
are: sign up, click the `Refer` button in the dashboard or the workspace
referrals page, copy the unique link, post about Railway including the link.
Cash withdrawals go through Stripe Connect from the Earnings page.

Published, from https://docs.railway.com/access/accounts (checked 2026-12-21),
section "Referrals": "Every account has an editable referral link." "Any user
who is referred gets $20 in Railway credits, equivalent to a free month on the
Pro tier. Upon every invoice a referral pays, the user who referred them
receives 15% commission on that revenue." The referrals page is
https://railway.com/account/referrals and the earnings page is
https://railway.com/account/earnings. The same page notes that users are
allowed one account per person, enforced through email, GitHub and payment
method verification.

Published, from https://railway.com/affiliate-program (checked 2026-12-21):
"Only signups through your link are credited to you." No referral code and no
UTM parameter is documented for this programme. It is a link, so the click has
to happen in a browser and the signup has to follow it.

Published, from https://railway.com/partners (checked 2026-12-21): "Earn real
revenue 25% commission on every deployment of your template", "15% base, +10%
with support".

### URLs checked and what each returned

All checked 2026-12-21. Railway's docs serve their own markdown source, so
each page was read at its `.md` URL.

| URL | Result |
| --- | --- |
| https://docs.railway.com/templates/kickbacks.md | 200, the kickback terms and the worked example |
| https://docs.railway.com/templates/partners.md | 200, the Open Source and Technology Partners programme |
| https://docs.railway.com/templates/create.md | 200, template sources and the publish condition |
| https://docs.railway.com/templates/publish-and-share.md | 200, publishing terms and the deploy button URL |
| https://docs.railway.com/templates/best-practices.md | 200, the optional health check |
| https://docs.railway.com/cli/deploy.md | 200, `railway deploy` and `--template` |
| https://docs.railway.com/cli/login.md | 200, account creation on the fly |
| https://docs.railway.com/community/affiliate-program.md | 200, the affiliate programme |
| https://docs.railway.com/access/accounts.md | 200, the referrals section |
| https://docs.railway.com/sandboxes.md, https://docs.railway.com/agents.md, https://docs.railway.com/cloud-agents.md | 200 each, Railway's own agent infrastructure |
| https://railway.com/partners | 200, the marketing page for the partner programme |
| https://railway.com/affiliate-program | 200, the marketing page for the affiliate programme |
| https://railway.com/templates | 302 to https://railway.com/deploy |
| https://docs.railway.com/templates/publishing.md, /publishing-terms.md, /faq.md, /creating.md, /cli/cli.json, /guides/cli.md | 404 each |

## Average host spend per developer per month

### Verdict

No host among the twelve publishes an average spend per developer per month.
Not one of them publishes an average of anything. The closest published proxy
is the entry plan fee, or the free tier's monthly allowance, per account.

### The closest published proxy

Each figure below is the vendor's own published price, checked 2026-12-21.

| Host | Published price | URL |
| --- | --- | --- |
| Railway | $5 a month and $20 a month plans, with $5 and $20 of usage credits | https://railway.com/pricing |
| Modal | Starter $0 a month plus $30 of compute a month; Team $250 a month plus compute; Enterprise custom | https://modal.com/pricing |
| Daytona | Pure hourly pricing, no monthly plan | https://www.daytona.io/pricing |
| Fly.io | No monthly fee on the Developer plan, with a $5 a month free allowance | https://fly.io/pricing and https://fly.io/docs/about/pricing/ |
| Render | Hobby $0 a month, Pro $25 a month, Scale $499 a month, Enterprise custom | https://render.com/pricing |
| Vercel | $20 Pro per user per month, with $20 of included usage credit | https://vercel.com/pricing |
| Cloudflare Workers | Paid plan, "for a minimum charge of $5 USD per month for an account", 10M requests included | https://developers.cloudflare.com/workers/platform/pricing/ |
| Browserbase | $0 a month, $20 a month then $0.12 a browser hour, $99 a month then $0.10 a browser hour | https://www.browserbase.com/pricing |
| Coder | Community free; Premium priced annually per user, no rate published; AI Premium custom | https://coder.com/pricing |
| Anyscale | "Only pay for what you use, no monthly fixed fees.", $100 signup credit, $500 of KubeRay credits | https://www.anyscale.com/pricing |
| Replicate | Per-run prices only, no monthly plan | https://replicate.com/pricing |
| E2B | Hobby free with a $100 one-time credit; Pro $150 a month; Enterprise custom from a $2,000 a month commit; concurrency add-ons $500 a month and $1,000 a month; SSO $300 a month | https://www.e2b.dev/pricing |

The closest published per-machine proxy is Fly.io's own worked examples: "a
Machine with 512MB costs $3.69 per month when running continuously", and a
1GB, 1 vCPU machine at $2.19 a month. Those are illustrative per-machine
figures, not an average across developers, and a machine is not a developer.

Render's pricing page returned HTTP 403 to a plain fetch and was read with a
rendering fetch instead.

### The bias of that proxy

State it plainly: this is a floor, and it is biased in four directions.

- It is a floor for paying accounts. The free tier is excluded, and the free
  tier is where a lot of agent sandbox traffic sits.
- It excludes usage on top of the plan. Every metered host bills compute,
  storage and egress above the fee, and a developer running several agent
  machines spends more than the entry plan says.
- It ignores committed-spend discounts, which several of these hosts sell and
  which pull real average spend above the list price.
- The twelve are not comparable. Some are flat-seat plans (Vercel, Coder),
  some are a flat fee plus metered usage (Railway, Modal, Render, Browserbase),
  and three are pure usage with no plan fee at all (Daytona, Anyscale,
  Replicate). A single average across those would be an average of nothing.

## Not confirmed from a primary source

Each item below is a gap, with what was tried.

- Whether InstaBox's server side captures a `dub_id` parameter or cookie and
  forwards it to Stripe or Dub. Tried: a keyword sweep of the homepage,
  /pricing, /docs, /contact, the site bundle and the dashboard bundle for
  dub_id, dub.co, d.sh, analytics.js and dub.track, which returned zero hits;
  a fetch of https://instabox.sh/?dub_id=TEST123, which returned 200 with no
  Set-Cookie header and no echo of the parameter; the same on /pricing and on
  the dashboard signup; and the published subprocessor list, which does not
  name Dub. An authenticated signup and a real checkout were not attempted.
- The exact tracked link an InstaBox ambassador receives, and whether Dub's
  query-parameter format `acme.com?via={partnerName}` is enabled for this
  programme. Tried: a keyword sweep of the whole Dub programme page and its
  embedded payload for linkStructure, "via", dub.sh, shortDomain, destination,
  partnerLink, referralLink and shareUrl, all zero hits;
  https://dub.co/instabox and https://dub.co/ref/instabox, both 404. The link
  appears to be issued after approval through Dub Messages.
- The Dub FAQ answers ("How do I get paid?", "How much can I earn?", "How does
  it work?") and the apply form fields. Tried: a rendering fetch of the
  programme page, which surfaced only the question headings; a raw extraction
  of the served HTML; and https://partners.dub.co/instabox/apply, which is
  fully client-rendered with no field labels in the served HTML. No
  headless-browser render was attempted.
- The Altare referral link shape and the `referralCode` field on the
  registration request. These were read out of JavaScript bundles, so they are
  inferred. Tried: the console's own API endpoint for rewards, which returns
  403 without a session, and every published page, none of which shows the
  link shape.
- Altare's own referral limit. The help page states "5 referrals per 24 hours"
  and, in its troubleshooting text, "You have referred 10 people in the last
  24 hours". Neither page is wrong about itself and the two cannot both be
  true.
- The InstaBox waitlist referral. The API spec points at
  https://instabox.sh/docs/invites.md, which returns 404, so the "Referrals"
  section it names is not published. Nothing observed suggests it pays
  anything; it moves queue position.
- Whether a CLI-driven tool satisfies InstaBox's "one contribution per 30
  days". No rule is published; it is reviewed by the InstaBox team in a
  private Discord room.
- The Sandscale startup programme's review criteria. The page says a person
  reviews every application and says nothing about how.
- Whether any informal, unpublished arrangement exists at any of the three
  vendors. Not searched for and not claimed. The findings above are about
  published programmes only.
- An average host spend per developer per month for the twelve hosts. No host
  publishes one. The proxy table above is the closest available and carries
  the bias described there.

## What this does not decide

This note records only what the vendors' own pages publish, and it does not
choose a mechanism. Which mechanism stratum should pursue, whether that is a
template kickback, a referral link, a credits exchange or something else, and
what stratum would accept in exchange, all belong to the ticket "The
commercial mechanism". The two facts a reader should carry out of this note are
these: only one of the three shipped origins pays a third party in cash
(InstaBox), and only one mechanism found anywhere here can be earned without a
human clicking a link (Railway's template kickback). Everything else in this
document is a constraint on that choice, not a recommendation.
