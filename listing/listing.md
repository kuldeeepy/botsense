# Botsense — Shopify App Store listing copy

Working name "Botsense" (per brand/BRAND.md, founder-approved as final for this listing). All copy below is written to Shopify's current App Store listing rules (fetched 21 Oct 2026 from shopify.dev — sources at the bottom). Every field lists its character count next to Shopify's limit.

Only the product facts given in the brief are claimed anywhere below. Nothing about pricing appears outside the Pricing section, no competitor names appear anywhere, and no superlative ("best", "only", "first") or unverifiable stat appears outside our own measured test results, which Shopify's rules permit as first-party claims.

---

## App name

**Botsense**
*8 / 30 characters.*
Leads with the brand name itself, no "Shopify" in the name (not permitted except for an official compatibility statement elsewhere in the listing, not the name).

---

## App card subtitle / tagline

**Tags the bots. Never touches your shoppers.**
*43 / 62 characters.*
No stats, no keywords, no personal/merchant info — matches the rule that the subtitle must stay a concise phrase, not a data point.

---

## App introduction ("app details" headline)

**Labels every visit and checkout human, suspect, or bot. Tags orders so you decide what happens next.**
*100 / 100 characters.*

---

## App details

**Bots pretend to be shoppers. Botsense spots them and puts a label on every visit and checkout: real shopper, not sure, or bot. Real customers are never blocked or slowed. Turn on tags and flagged orders and customers get botsense:bot or botsense:suspect, so you can hold an order, keep a fake sign-up out of your emails, or check it yourself. The dashboard explains every label in plain English. If Botsense is ever offline, your store keeps selling as normal.**
*493 / 500 characters.*

---

## Detailed description

*1,814 / 2,800 characters (minimum 100). Markdown as shown — Shopify's listing editor supports it.*

```markdown
## See who's really shopping, without blocking anyone

Bot blockers that guess from IP address, country, or VPN status catch real shoppers in the same net as bots. Merchants report blockers denying access to their own paying customers, and bots still getting through by skipping the storefront and hitting the cart and checkout directly.

Botsense works differently. It never blocks, slows, or challenges a visitor. It reads signals already present in a visit, such as network timing, browser integrity, and mouse or trackpad input, and gives every visit and checkout a label: **human**, **suspect**, or **bot**. You decide what to do with that label. Botsense never decides for you.

## What you get

- An embedded dashboard showing how many visits and checkouts were human, suspect, or bot, with a plain-English reason for every label
- Order and customer tagging: turn it on and Botsense adds **botsense:bot** or **botsense:suspect**, so you can hold fulfilment, exclude a contact from your marketing list, or review by hand
- No blocking, ever. A real shopper is never stopped at checkout because of a label

## Built to never cost you a sale

A visitor on a VPN, iCloud Private Relay, a privacy browser, or assistive technology is not labelled a bot from one trait alone. In our tests, Botsense caught 4 of 4 AI shopping agents and the common bot tools, and we measured no change to page speed with the app on or off. If the Botsense detection service is ever unreachable, your store keeps working exactly as if the app weren't installed, because checkout never waits on us.

## Simple to run

Botsense installs as a theme app embed with a single toggle, and it's removed cleanly if you uninstall. We don't store customer email addresses, and IP data is deleted after 30 days. It works on every Shopify plan.
```

---

## Key benefits (3, the maximum the listing form supports — title ≤ 30 chars, description ≤ 140 chars)

1. **Never blocks a sale** *(19/30)*
   Botsense only labels and tags. A real shopper is never blocked, slowed, or challenged at checkout. *(98/140)*

2. **A reason for every label** *(24/30)*
   Each visit's label comes with a plain-English reason in the dashboard, so you know why it was flagged. *(102/140)*

3. **You decide what happens** *(23/30)*
   Tag orders and sign-ups bot or suspect, then hold fulfilment or clean your list yourself. *(89/140)*

---

## Feature list (each ≤ 80 characters, scannable, tied to a benefit not a mechanism)

- Labels every visit and checkout human, suspect, or bot *(54)*
- Tags orders and customers botsense:bot or botsense:suspect *(58)*
- Dashboard shows counts and a plain-English reason for each *(58)*
- Protects VPN, Private Relay, and privacy-browser users from false flags *(71)*
- Protects assistive-tech users from being flagged as a bot *(57)*
- Keeps working normally if the detection service goes offline *(60)*
- No measured change to page speed in our tests *(45)*
- Caught 4 of 4 AI shopping agents and common bot tools in testing *(64)*
- One toggle, removed cleanly if you uninstall *(44)*
- No customer email storage, IP data deleted after 30 days *(56)*
- Works on every Shopify plan *(27)*

(Shopify's form caps the number of feature bullets shown; if it accepts fewer than 11, keep the first 6 — they cover "what it does," "never blocks," "fails open," and "works everywhere," in that order of priority.)

---

## Search terms / keywords (max 5, Shopify's rule: complete words/phrases that reflect the app's actual function, no keyword stuffing)

1. bot detection
2. fraud tags
3. fake orders
4. bot traffic
5. fake signups

---

## Category recommendation

Checked against the current category tree at shopify.dev/docs/apps/launch/app-store-review/app-listing-categories (fetched 21 Oct 2026).

- **Primary: Store management → Security → Fraud** — "Apps that detect, flag, or prevent fraudulent transactions." This is the closest exact match: Botsense detects and flags, it just doesn't block.
- **Secondary: Marketing and conversion → Marketing** (tag: Marketing – Other) — justified by the fake-signup tagging that protects a merchant's email list and Klaviyo tier, a function this category is meant to cover.

Shopify requires a primary tag and allows an optional secondary tag when the primary doesn't fully describe the app's function — add the secondary only if the submission form's description of "Marketing – Other" fits after you've filled in the structured feature fields for Security → Fraud; don't add it just to appear in more searches.

---

## Pricing plan text

Shopify displays plans automatically in price order and renders free-trial days as a badge pulled from the actual billing configuration (`AppSubscription`/`AppPurchaseOneTime` trial_days) — "early access" is **not** a native Shopify trial state. Treat "early access" as plan-name/description copy only, and if an actual free trial is wanted, configure real `trialDays` in the Billing API to match whatever the text promises; don't let the copy say something the billing config doesn't back up — mismatched pricing text vs. actual charge behavior is a listing rejection reason (see Risks below).

**Free — $0/mo**
Plan name: `Free (early access)`
Plan description: "Full bot and suspect detection, plus the dashboard with counts and reasons for every visit and checkout."

**Pro — $29/mo**
Plan name: `Pro (early access)`
Plan description: "Everything in Free, plus automatic botsense:bot and botsense:suspect tagging on orders and customers."

Footnote text (shown once, below both plans, not inside either plan's pricing block — Shopify's pricing section allows this): "Flat monthly price, never metered by traffic volume. Early access pricing — subject to change."

---

## Privacy policy & support URLs (placeholders — replace before submission)

- Privacy policy: `https://botsense.app/privacy-policy`
- Support: `https://botsense.app/support` (Shopify prefers a dedicated support page over a mailto link or a doc; replace `mailto:support@botsense.app` used on the current landing page with a real page before submission)

---

## App review instructions (for Shopify's reviewers)

```
1. Install the app on the test store provided below.

2. Turn on the app embed:
   - Open the Botsense app from the Shopify admin.
   - Click the "Turn on in theme" button — this opens a deep link straight to
     the theme editor's app embeds panel with Botsense pre-selected.
   - Toggle Botsense on, then click Save in the theme editor.

3. See a verdict:
   - Open the storefront in a new tab and browse a couple of product pages.
   - Add an item to cart and start checkout (you do not need to complete
     payment — Botsense labels visits and checkouts, not completed orders).
   - Return to the Botsense dashboard in the Shopify admin and refresh —
     the visit/checkout count and the live verdict list update within a
     few seconds and will show a "human" label with a plain-English reason
     (for example, "real pointer motion" or "checkout, protocol clean").

4. See a tag (Pro plan only):
   - With order/customer tagging turned on in Settings, any checkout or
     sign-up Botsense scores as suspect or bot is tagged botsense:suspect
     or botsense:bot on the resulting order or customer record in Shopify
     admin → Orders / Customers.
   - On the Free plan, tagging is off; the dashboard still shows the
     verdict and reason, it just doesn't write a Shopify tag.

5. Nothing to "break": Botsense never blocks, redirects, or adds a
   challenge to checkout. There is no block screen or CAPTCHA to trigger —
   every visit and checkout completes exactly as it would with the app
   not installed. The only thing to verify is that a label and reason
   appear in the dashboard, and that a tag appears on the order/customer
   record when tagging is on.

6. Uninstall check: uninstalling removes the app embed and its toggle
   from the theme editor; no leftover script tags or embeds remain.

Test store: [INSERT test store URL + staff login or collaborator code]
```

---

## Things in the product that might fail review — flag before submitting

1. **Mandatory GDPR compliance webhooks are required even though Botsense stores minimal data.** Shopify requires every App Store app to implement `customers/data_request`, `customers/redact`, and `shop/redact`, registered via `shopify.app.toml` (not the Admin API), regardless of how little personal data is actually collected. Confirm these are wired up before submitting.
   `https://shopify.dev/docs/apps/build/compliance/privacy-law-compliance`

2. **Performance claim needs the same evidence Shopify's own check uses.** The "no change to page speed in our tests" claim should be backed by a weighted Lighthouse comparison (Home 17% / Product 40% / Collection 43%) with the app on vs. off, not just a single-page measurement, because Shopify's own automated review runs that exact weighting and can reject an app that drops the score by more than 10 points even if the merchant-facing claim is accurate elsewhere.
   `https://shopify.dev/docs/apps/launch/app-requirements-checklist`

3. **The "no customer emails stored, IP deleted after 30 days" claim must match the live privacy policy and actual data retention code exactly**, not just the marketing copy — reviewers (and later, a merchant's own audit) will check the privacy policy URL against what the app actually does.
   `https://shopify.dev/docs/apps/launch/shopify-app-store/app-store-requirements`

4. **"Theme app embed, one toggle, removed cleanly on uninstall" must be a true Theme App Extension**, not a manual snippet or an edit the merchant has to make to theme code — Shopify's best practices explicitly require theme app extensions for exactly this kind of injection and checks that no manual code change is needed.
   `https://shopify.dev/docs/apps/launch/shopify-app-store/best-practices`

5. **Pricing copy vs. billing config mismatch risk**: calling both plans "early access" is marketing language, not a real Shopify trial state. If a free trial is implied anywhere in the listing or in-app copy, the Billing API subscription must carry matching `trialDays`, and the amounts/cadence shown in the listing's Pricing section must exactly match what `AppSubscription` actually charges — a mismatch here is a common rejection reason.
   `https://shopify.dev/docs/apps/launch/shopify-app-store/app-store-requirements`

6. **The "4 of 4 AI shopping agents and the common bot tools" claim is a first-party stat**, which Shopify's rules allow (unlike unverifiable third-party stats), but reviewers may still ask for the test methodology — have the bench-test write-up ready to hand over if asked, rather than only the headline number.
   `https://shopify.dev/docs/apps/launch/shopify-app-store/app-store-requirements`
