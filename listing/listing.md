# Botsense — Shopify App Store listing copy

Working name "Botsense" (per brand/BRAND.md, founder-approved as final for this listing). Internal positioning: Free = label, Pro = prevent. Prevention starts in test mode. The public text below keeps price, plan and trial wording inside the pricing section only. Every field lists its character count next to Shopify's limit. The complete paste-ready pack is in `listing/SUBMISSION.md`.

Rules applied to every field: no price, trial or "free" wording outside the pricing section, no statistics, no superlatives, no competitor names, no Shopify trademark in the name or icon.

---

## App name

**Botsense**
*8 / 30 characters.* Must read `Botsense` in `shopify.app.toml` too. No "Shopify" in the name.

---

## App card subtitle / tagline

**Label bot orders. Prevent them when you are ready.**
*50 / 62 characters.*

---

## App introduction

**Labels bot orders and sign-ups. Holds or blocks proven bots when you choose.**
*76 / 100 characters.*

---

## App details

**Bots pretend to be shoppers. Botsense labels each visit, checkout, order and sign-up as human, suspect or bot, with a plain-English reason. You can then choose to hold fulfillment on proven bot orders and block proven bots at checkout. Prevention starts in test mode, so you see what it would have done first. If Botsense is offline, your store keeps selling as normal.**
*369 / 500 characters.*

---

## Detailed description

*1746 / 2,800 characters (minimum 100). Markdown as shown.*

```markdown
## Label the bots. Prevent them when you trust it.

Botsense reads signals already present in a visit, such as network timing, browser integrity and mouse or trackpad input, and labels every visit and checkout **human**, **suspect** or **bot**, with a plain-English reason. A single trait, such as a VPN, is not enough to call a visitor a bot.

## Labeling

- A dashboard showing how many visits and checkouts were human, suspect or bot, with a reason for every label
- Order and customer tags: Botsense adds **botsense:bot** or **botsense:suspect**, so you can filter, review or build your own Shopify Flow rules
- Labeling never holds, blocks or slows a shopper

## Prevention

- Holds fulfillment on orders proven to come from bots
- Blocks checkout only on hard proof of a bot, and only after you turn off the test option
- Keeps bot sign-ups out of your email sends with customer tags and segments

Prevention starts in **test mode**. It runs the same checks and shows what it would have held or blocked, without touching the order or the checkout. Turn test mode off when you trust what you see. Prevention can affect real orders once it is live, so review the test results first.

## Built to leave real shoppers alone

A visitor on a VPN, iCloud Private Relay, a privacy browser or assistive technology is not labeled a bot from one trait alone. Checkout never waits on Botsense. If the detection service is unreachable, your store works as if the app were not installed.

## Simple to run

Install from the Shopify App Store, then turn on the Botsense theme app embed in the theme editor. It is removed when you uninstall. We do not store customer email addresses, and visit data is deleted after 30 days. Botsense needs an online store.
```

---

## Feature list (each 80 characters or fewer)

- Labels every visit and checkout as human, suspect or bot *(56/80)*
- Tags orders and customers botsense:bot or botsense:suspect *(58/80)*
- Shows a plain-English reason for every label *(44/80)*
- Holds fulfillment on orders proven to come from bots *(52/80)*
- Test mode shows what prevention would do before it is live *(58/80)*
- Keeps checkout working if Botsense is offline *(45/80)*

---

## Search terms (max 5, complete words or phrases that reflect what the app does)

1. bot detection
2. fraud tags
3. fake orders
4. bot traffic
5. fake signups

---

## Category recommendation

- **Primary: Store management → Security → Fraud** — "Apps that detect, flag, or prevent fraudulent transactions." Botsense detects and flags bot activity, and can hold or block proven bots.
- **Secondary: Marketing and conversion → Marketing** (tag: Marketing – Other) — justified by the fake-signup tagging and the email-list tagging. Add it only if the submission form's description fits after the Security → Fraud fields are filled in.

---

## Pricing plan text (the only place price, plan and trial wording appears)

**Free: $0, no time limit**
Plan description: "Labels every visit, checkout, order and sign-up with a plain-English reason, tags them in Shopify admin and shows the dashboard. Never holds, blocks or slows a shopper."

**Pro: $29.00 per month (USD), 14-day free trial**
Plan description: "Everything in Free, plus holding fulfillment on bot orders, blocking proven bots at checkout once you turn off the test option, and keeping bot sign-ups out of your email sends."

Footnote: "Billed monthly through Shopify. Flat price, not metered by traffic. Cancel any time from your Shopify admin."

Plans run on Shopify App Pricing (hosted plan picker, see `collector/billing.go`). Set the 14-day trial on the Pro plan in the Partner Dashboard so the badge and the first charge match this copy.

---

## Privacy policy and support

- Privacy policy: `https://botsense.vercel.app/privacy-policy.html`
- Support page: `https://botsense.vercel.app/support`
- Support email: `support@getchatbait.com`

---

## App review instructions

See `listing/SUBMISSION.md`, section "Demo store and reviewer instructions". That text replaces the earlier draft.

---

## Things in the product that might fail review

1. The three mandatory compliance webhooks (`customers/data_request`, `customers/redact`, `shop/redact`) are registered in `shopify.app.toml` and handled in `collector/compliance.go`. Confirm they pass the Partner Dashboard automated check.
2. The listing name must read `Botsense` in `shopify.app.toml` as well (it currently reads `botsense`).
3. The retention statements (30 days, no customer emails stored) must match the live privacy policy and the retention code.
4. The theme app embed must be a true theme app extension (it is: `botsense/extensions/bs-probe`).
5. Pro plan: amounts, 14-day trial and cadence in the listing must match the plans configured in the Partner Dashboard (Shopify App Pricing).
6. Verify holds and checkout blocking on a test store before the reviewer does, and confirm test mode is the default state at install.
7. Do not add statistics, test results or page-speed claims to the listing or screenshots unless the owner can supply evidence on request.
