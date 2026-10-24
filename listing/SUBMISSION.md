# Botsense: Shopify App Store submission pack

One section per Partner Dashboard step. Text in code blocks is the exact text to paste. Character counts are checked against Shopify's limits (listing text also lives in `listing/listing.md`). Prepared October 24, 2026.

Rules applied: price, plan and trial wording appears only in section 6. No statistics, superlatives, competitor names, reviews or outcome guarantees anywhere else.

---

## 1. App name

```
Botsense
```

8 / 30 characters. The name in `botsense/shopify.app.toml` currently says `name = "botsense"` and must read `name = "Botsense"` so the app config and the listing are identical. After changing it, run `shopify app deploy`. Check that the app handle (used by the Shopify App Pricing URL, `BS_APP_HANDLE` in `collector/billing.go`) still matches after the rename.

## 2. Tagline, introduction, details

Tagline (app card subtitle, limit 62):
```
Label bot orders. Prevent them when you are ready.
```
50 / 62

Introduction (limit 100):
```
Labels bot orders and sign-ups. Holds or blocks proven bots when you choose.
```
76 / 100

App details (limit 500):
```
Bots pretend to be shoppers. Botsense labels each visit, checkout, order and sign-up as human, suspect or bot, with a plain-English reason. You can then choose to hold fulfillment on proven bot orders and block proven bots at checkout. Prevention starts in test mode, so you see what it would have done first. If Botsense is offline, your store keeps selling as normal.
```
369 / 500

## 3. Description and features

Description: paste the Markdown block under "Detailed description" in `listing/listing.md` (1746 characters).

Features (each limit 80):
- `Labels every visit and checkout as human, suspect or bot` (56)
- `Tags orders and customers botsense:bot or botsense:suspect` (58)
- `Shows a plain-English reason for every label` (44)
- `Holds fulfillment on orders proven to come from bots` (52)
- `Test mode shows what prevention would do before it is live` (58)
- `Keeps checkout working if Botsense is offline` (45)

Integrations (up to 6): none. Leave empty.

## 4. Categories and search terms

- Primary: Store management, Security, Fraud.
- Secondary (only if the form allows it and the description still fits): Marketing and conversion, Marketing.

Search terms (up to 5):
```
bot detection
fraud tags
fake orders
bot traffic
fake signups
```

## 5. Support and legal

- Support email: `support@getchatbait.com`
- Support URL: `https://botsense.vercel.app/support` (needs the rewrite in `site/vercel.json`; deploy `site/` and confirm the URL opens before submitting)
- Privacy policy URL: `https://botsense.vercel.app/privacy-policy.html`
- Help documentation: `https://botsense.vercel.app/support` (Shopify-specific setup, protection levels, release a held order)
- Sales channel requirement: Merchant must have an online store (the app adds a theme app embed).
- Geography and plan requirements: none. Available in all countries. Shopify Payments is not required. Do not state any plan restriction.
- App icon: `brand/app-icon-1200.png` (1200 x 1200, no text).

## 6. Pricing (the only place price and trial wording appears)

Pricing runs on Shopify App Pricing (hosted plan picker). Create both plans in the Partner Dashboard.

Plan 1: Free
```
Free
Price: $0, no time limit
Description: Labels every visit, checkout, order and sign-up with a plain-English reason, tags them in your Shopify admin and shows the dashboard. Never holds, blocks or slows a shopper.
```

Plan 2: Pro
```
Pro
Price: $29.00 USD per month, billed through Shopify
Free trial: 14 days
Description: Everything in Free, plus holding fulfillment on bot orders, blocking proven bots at checkout once you turn off the test option, and keeping bot sign-ups out of your email sends.
```

Charge details to show: billed every 30 days through your Shopify invoice after the 14-day trial, flat price, not metered by traffic, no setup fee, no hidden charges, cancel any time by changing plan or uninstalling.

## 7. Demo store and reviewer instructions

Demo store URL: `https://chatbait-dev.myshopify.com`
Storefront password: `<STOREFRONT PASSWORD>` (owner: fill in before submitting)

Reviewer instructions (paste):
```
No credentials are needed for Botsense. Install it from the Shopify App Store link in the Partner Dashboard; sign-in and billing go through Shopify.

Demo store: https://chatbait-dev.myshopify.com (storefront password: <STOREFRONT PASSWORD>).

1. Install the app and approve the permissions.
2. Turn on the app embed: in the Shopify admin open Online Store, Themes, Customize, then App embeds. Switch Botsense on and click Save. (The Botsense app home also has a button that opens this screen.)
3. Open Botsense from Apps in the admin. The app home shows how many visits, checkouts, orders and sign-ups were labeled human, suspect or bot, a list of recent items that need attention, and a plain-English reason for each label. A new store shows an empty state until traffic arrives. Browse the storefront and start a checkout (no payment needed) to see activity appear.
4. Protection levels: on the app home open the protection card. Label only is the default and never changes an order or checkout. Hold bot orders and Also block at checkout are Pro features. Choosing one starts with Test first switched on: Botsense records what it would have held or blocked and changes nothing. Reviewers are not expected to produce a bot visit; the app home explains how a labeled item looks.
5. Tags: when tagging is on, items labeled suspect or bot get the tag botsense:suspect or botsense:bot on the order or customer (Orders and Customers in the admin).
6. If a real order is ever held, open it, go to the fulfillment section and choose Release hold.
7. Uninstall from Settings, Apps. The embed is removed. Data is kept 30 days, then deleted.

Help: https://botsense.vercel.app/support. Contact: support@getchatbait.com (reply within one business day).
```

## 8. Protected customer data

Botsense does not store customer names, email addresses, phone numbers, addresses or payment details. It reads orders and customers only to label them and to apply tags or holds in the Shopify admin. Request protected customer data access in the Partner Dashboard (App, API access, Protected customer data) and answer as below.

| Data | Purpose | Minimisation | Retention |
|---|---|---|---|
| Order IDs and order names | Match a verdict to an order; tag it; hold fulfillment when Pro is live | Only the ID and name are kept; no line items, totals or contact details | Verdict and action records 30 days |
| Customer IDs and customer tags (from orders/customers webhooks) | Tag a sign-up botsense:bot or botsense:suspect | Only the ID is kept; names and emails are not read into storage | 30 days; tags stay in Shopify until the merchant removes them |
| IP address | Network signal for telling real devices from automated clients | Used for scoring only; never shown to other merchants or joined to an email | Deleted after 30 days |
| User agent | Detect headless or automated clients | Stored with the visit record only | 30 days |
| Browser ID (random, set by the embed) | Link a visitor's page sessions to one verdict | Random value, no link to identity | 30 days |
| Checkout and cart tokens | Match a checkout to the visit that started it | Token only; no cart contents or payment data | 30 days; blocked-session list in the shop's own metafield at most 6 hours |

Mandatory compliance webhooks, all registered in `shopify.app.toml` and handled in `collector/compliance.go` (HMAC verified):
- `customers/data_request`: answers that Botsense holds no name, email or address, and lists the IP address, user agent, random browser id, device and behaviour signals and verdict records kept for 30 days.
- `customers/redact`: deletes the listed orders' verdict records and the related browsing sessions (same IP, user agent and browser id).
- `shop/redact`: deletes every record held for the shop, including its entry in the shop list.

Security: access tokens are encrypted at rest (AES-GCM), data is served over HTTPS, and only the installing merchant can see their own store's data (see the privacy policy). Fail open: if Botsense is unreachable, checkout continues.

## 9. Scopes and reasons

From `botsense/shopify.app.toml`:

| Scope | Reason |
|---|---|
| `read_orders` | Read new orders (orders/create) to score them and match them to the visit |
| `write_orders` | Add the botsense:bot or botsense:suspect tag to an order |
| `read_customers` | Read new sign-ups (customers/create) to label them |
| `write_customers` | Add the botsense tag to a customer so merchants can exclude them from emails |
| `read_validations` | Check whether the checkout validation (bs-validate) exists |
| `write_validations` | Create or remove the bs-validate checkout validation used for optional checkout blocking (Pro) |
| `read_merchant_managed_fulfillment_orders` | Find the fulfillment orders of a proven bot order |
| `write_merchant_managed_fulfillment_orders` | Place a fulfillment hold (Pro, after test mode) and let the merchant release it |

## 10. Emergency developer contact (owner action)

In the Partner Dashboard, Settings, set an emergency developer contact (name, email and phone) that is monitored and kept current. Shopify uses it for urgent incidents.

## 11. Screenshots plan

Capture six unique 1600 x 900 desktop screenshots of the redesigned app home and settings inside the Shopify admin (app UI only: no browser window, no desktop background, no prices, statistics-as-claims, reviews or customer data; use the demo store with fake data and no real emails or IPs).

| # | Screen | Caption | Alt text |
|---|---|---|---|
| 1 | Overview | See every visit, checkout and sign-up labeled | Botsense app home showing the overview with labeled visits, checkouts and sign-ups |
| 2 | Needs-attention list | Review what needs a second look | Botsense list of recent items that need attention, each with a plain-English reason |
| 3 | Protection card | Choose how Botsense responds | Botsense protection card with Label only, Hold bot orders and Also block at checkout options |
| 4 | Test-first explanation | Test first shows what would happen | Botsense Test first option explained, with a list of orders it would have held without changing them |
| 5 | Bot traffic section | Understand where bot traffic comes from | Botsense bot traffic section listing labeled visits with reasons |
| 6 | How-to accordion | Set up in three steps | Botsense how-to accordion with setup steps, including turning on the app embed |

Feature media (1600 x 900 image, or the 2 to 3 minute video below): use the overview shot with the app name only. Alt text: "Botsense app home labeling store visits and orders". No pricing or statistics on it.

## 12. Screencast script

Length: about 2 minutes 40 seconds, English, screen recording of the demo store admin at 1600 x 900, voice-over, no music needed. Use fake data only.

| Time | Click or action | Say |
|---|---|---|
| 0:00 | Shopify admin home of the demo store | "This is Botsense. It labels visits, checkouts, orders and sign-ups as human, suspect or bot, and can hold or block proven bots." |
| 0:15 | Apps, Shopify App Store, search Botsense, click Add app, then Install | "Install it from the Shopify App Store and approve the permissions." |
| 0:35 | Sales channels, Online Store, Themes, Customize, App embeds, switch Botsense on, click Save | "Turn on the Botsense app embed in the theme editor. This is how Botsense sees storefront visits." |
| 0:55 | Apps, Botsense (app home opens) | "Open Botsense from your admin. This is the app home." |
| 1:05 | Point at the overview numbers, then the needs-attention list | "These numbers show how many visits and checkouts were human, suspect or bot. Each item in the list has a plain-English reason." |
| 1:30 | Protection card, select Hold bot orders | "By default Botsense only labels. Hold bot orders is a Pro option." |
| 1:45 | Show Test first switched on, read the explanation | "Test first is on. Botsense only shows what it would have held. Nothing changes for any order until you turn Test first off." |
| 2:00 | Turn Test first off (demo store only), save | "When you trust what you see, turn Test first off. Now Botsense can hold orders it has proven came from bots." |
| 2:10 | Orders, open an order with the botsense:held tag, scroll to fulfillment section | "A held order shows a hold in its fulfillment section and a Botsense tag." |
| 2:25 | Click Release hold | "If the order is genuine, release the hold and fulfill it as normal." |
| 2:35 | Settings, Apps, Botsense, Uninstall (hover only, do not confirm) | "To uninstall, go to Settings, Apps. Botsense data is kept for 30 days, then deleted. Help is at the support page, or email support at getchatbait dot com." |

Before recording: create the held order on the demo store with fake data so the held-order shot is real. If a Pro plan is needed for the Hold option, start the 14-day trial on the demo store first.

## 13. Final checklist

| Requirement | Status | Note |
|---|---|---|
| Listing name Botsense, 30 characters or fewer | NEEDS OWNER | Change `name` in `shopify.app.toml` to `Botsense` and deploy |
| App icon 1200 x 1200, no text | DONE | `brand/app-icon-1200.png` |
| Introduction, details, features within limits | DONE | Section 2 and 3 |
| Search terms (5), categories | DONE | Section 4 |
| No pricing, statistics, superlatives or competitor names outside pricing | DONE | `listing/listing.md` audited |
| Support email works | NEEDS OWNER | Add a support@ alias in Cloudflare Email Routing for getchatbait.com |
| Support page and help documentation | DONE | `site/support.html`; deploy `site/` and confirm `/support` opens |
| Privacy policy URL | DONE | Deploy `site/` and confirm it opens |
| Mandatory compliance webhooks | DONE | In `shopify.app.toml` and `collector/compliance.go`; confirm the Partner Dashboard check passes |
| Protected customer data request | NEEDS OWNER | Submit in the Partner Dashboard using section 8 |
| 3 to 6 desktop screenshots with alt text | NEEDS NEW UI SCREENSHOTS | Dashboard is being redesigned; plan in section 11 |
| Feature media | NEEDS NEW UI SCREENSHOTS | After the redesign |
| Screencast for reviewers | NEEDS OWNER | Script in section 12; record after the redesign |
| Plans configured (Free, Pro $29.00, 14-day trial) | NEEDS OWNER | Verify in the Partner Dashboard (Shopify App Pricing) |
| Demo store URL and storefront password | NEEDS OWNER | Fill `<STOREFRONT PASSWORD>` in section 7 |
| Sales channel: merchant must have an online store | DONE | Section 5; enter in the form |
| Geography and plan eligibility | DONE | None; enter in the form |
| Emergency developer contact | NEEDS OWNER | Section 10 |
| In-app guidance (how-to, protection explanation) | NEEDS NEW UI SCREENSHOTS | Part of the redesign |
| Hold and checkout block verified on a test store | NEEDS OWNER | Verify before the reviewer does |
