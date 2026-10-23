# Botsense — Positioning & Pricing

Working name "Botsense" — not final. Based on findings in `research.md`.

---

## Current model (supersedes the pricing proposal below)

- **Free: label, forever.** Tags every suspicious order, checkout and customer in Shopify admin with a plain-English reason. Dashboard included. No limits. Never holds, blocks or slows anything.
- **Pro, $29/month: prevent.** Holds fulfillment on bot orders, blocks checkouts only on hard proof, and keeps bot sign-ups off the email list.
- **Shadow mode first.** Pro starts by showing what it would have held or blocked. Merchants switch to live when they trust it. Pro is designed never to block a real customer, but do not claim it cannot.
- **Billing:** Shopify App Pricing, billed through Shopify. Pro has a free trial.

The "Recommendation for founder" section below (Free / Growth / Scale / Plus) is the original proposal and no longer applies.

---

## Positioning line

**Botsense labels who's really shopping, and who's a bot, for free. Pro prevents bot orders and sign-ups, starting in shadow mode, and is built never to block a real customer.**

(Why this line: every competitor's #1 complaint is false positives from blocking logic. Leading with "label, never block" is the wedge that's missing from the entire category.)

---

## The 3 core marketing messages

### 1. "It catches what blocklists can't see"
Blocklist-based apps (Blockify, MIDA, etc.) only see IP/country/VPN/user-agent — they miss bots that skip the storefront entirely and hit the cart/checkout API directly. Merchants on Shopify Community confirm this is exactly how bots beat them: *"hundreds of bots using permalink checkout URL directly (no browsing in storefront)"* and *"We've tried Blockify and other solutions... marketing and analytics are pretty much dead."* (community.shopify.com, Bot Exploit thread / "100s of bots" thread)

Botsense's TLS/TCP fingerprinting + timing + browser-integrity checks see the bot at the network/session level before it ever reaches a page — catching Playwright/Puppeteer/stealth tooling and API-direct cart floods that IP-based tools are structurally blind to.

### 2. "It never blocks your real customers"
This is the single most common 1-3★ complaint across Blockify, MIDA, and Wyllo: *"it was blocking all my traffic and marking it as fraud"* (Honeypiekids, Blockify); *"it ended up denying access to even my current clients"* (Dilara Saatci Jewelry, MIDA); *"cancelling genuine orders. Its probably costing me more in lost / cancelled orders"* (UK Race Support, Wyllo). All three apps work by blocking on heuristics (IP/country/VPN) that also flag real shoppers.

Botsense labels and tags — dashboard + order/customer tags — and fails open if the detection server is down. VPN, iCloud Private Relay, privacy-browser, assistive-tech, and corporate-remote-desktop users are explicitly protected from false flags. The merchant decides what to do with a tag; Botsense never decides for them by blocking a checkout.

### 3. "It keeps your Klaviyo list and analytics clean, automatically"
Merchants are flooded with fake signups and it's actively costing them money: *"I am getting FLOODED with 100s and 1000s of fake customer sign ups every week... completely messing up my email marketing"* (mochi93, Shopify Community); one merchant's bot sign-up volume pushed them into a higher Klaviyo billing tier with no refund. Another deleted ~50,000 fake accounts to protect sender reputation.

Botsense tags fake signups and fake carts at the point of creation — before they inflate your Klaviyo tier, pollute your conversion analytics, or put your sender reputation at risk.

---

## Objection handling

**"Won't this slow down my store?"**
Detection runs on signals already present in the request (TLS/TCP handshake, round-trip timing) plus a lightweight client-side integrity check — not a redirect or a synchronous blocking call on checkout. It fails open: if the detection service is slow or down, the store behaves exactly as if Botsense weren't installed. Contrast with "Armex" (WAF-based bot blocker), where merchants on Shopify Community reported it *"caused slowdowns, downtime, and false Chrome user blocking"* — the risk of a hard block/WAF approach that Botsense's label-only model avoids by design.

**"What about false positives?"**
Structurally lower risk than competitors because Botsense never acts on a flag by itself — it tags, the merchant decides. And the signals used (automation leftovers, synthetic mouse input, TLS fingerprint mismatches) are harder to accidentally trigger on a real device than "this IP is in a flagged range" or "this is a VPN," which is what causes Blockify/MIDA/Wyllo's false-positive complaints. VPN/Private Relay/assistive-tech/remote-desktop users are allowlisted by design, not as an afterthought.

**"Does this hurt my SEO?"**
No. Detection doesn't touch robots.txt, crawl rules, rendering, or response codes for any traffic — it only adds tags/labels after the fact. Nothing about the storefront's HTML, headers, or availability changes for any visitor, bot or not.

**"Why label instead of just blocking the bot traffic outright?"**
Three reasons, in order of how much they'll matter to a skeptical merchant:
1. Blocking is where every competitor's false-positive complaints come from — you cannot block without occasionally blocking a real customer, and merchants already told us (sourced quotes above) that this costs them real sales.
2. Not all "bot" traffic is bad — AI shopping agents are a bot category Botsense explicitly detects, but blocking them outright forecloses a sales channel merchants may want to support as agentic commerce grows.
3. Labeling composes with what merchants already have: a tag lets them build their own Shopify Flow rule, segment their own email list, or manually review — rather than trusting a black-box app to make the block/allow decision for them.

---

## RECOMMENDATION FOR FOUNDER — not final (pricing)

Pricing is the founder's call; this is a starting proposal with reasoning, positioned deliberately against the table in `research.md`.

### Reasoning
- Competitors cluster into two bands: cheap/blocklist apps at **$0–$40/mo** (Blockify, MIDA, CartWatch, FraudBlock) and expensive/enterprise fraud-scoring tools at **$250+/mo** (Wyllo). There's a visible gap in the $40–$150 range for a mid-market store that's outgrown free blocklist apps but isn't an enterprise fraud case.
- Negate's metered-by-API-request model drew a specific complaint (*"unexpected API limit charges and confusion over cost escalation"*) — avoid usage-based pricing that spikes bills exactly when a store is under a bot attack and most needs the product.
- The free tier should be generous enough to prove the "never blocks real shoppers" claim with real traffic before asking for money — trust is the product's whole pitch, so the free tier needs to let a skeptical merchant (who's been burned by Blockify/MIDA false positives) actually see tagged bot traffic before paying.

### Proposed structure (Shopify-billed, monthly, USD)

| Tier | Price | Included | Positioning vs. competitors |
|---|---|---|---|
| **Free** | $0 | Up to 1,000 sessions/mo scanned, dashboard tagging, order/customer tags, fail-open guarantee | Matches Blockify/MIDA free tiers on price, beats them on trust (labels only, never blocks) |
| **Growth** | $29/mo | Unlimited sessions, full detection suite (fingerprint + behavioral + integrity), Klaviyo/email-list auto-tagging, Shopify Flow trigger support | Undercuts Wyllo by 8x; priced in line with Blockify Enterprise ($19.99) / MIDA top tier ($39) but with strictly more detection surface (those are blocklist-only) |
| **Scale** | $79/mo | Everything in Growth + AI shopping-agent detection/labeling, priority support, multi-store | Sits below Negate Enterprise ($299) and Wyllo ($250+), above the blocklist-app ceiling — targets stores big enough to care about agentic-commerce traffic and ad-spend protection |
| **Plus (optional, for Shopify Plus merchants)** | $149/mo | Everything in Scale + dedicated account contact, custom tag rules, SLA on detection-server uptime | Only add if early customers ask for it — don't build this tier speculatively |

Notes:
- Keep it flat-rate per tier, not metered by traffic volume or API calls, to avoid the Negate bill-shock complaint.
- Consider whether "Scale" AI-agent detection should instead be a feature that ships to everyone once mature, given it's a current product differentiator worth using to drive signups rather than gating behind a higher tier early on — founder's call based on how differentiated it stays once competitors catch up.
- Re-evaluate the Plus tier's existence after the first 20-30 paying customers; don't pre-build for enterprise before there's demand.
