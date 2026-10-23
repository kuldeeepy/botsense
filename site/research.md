# Botsense — Market Research (competitor reviews, Reddit/community pain, pricing)

Research budget used: 20 web search/fetch calls. Working name "Botsense" — not final.

---

## Merchant pains (sourced quotes)

### 1. False positives — blocking real customers (the #1 recurring complaint)

This is the single most common low-star complaint across every IP/country-blocker style app. These apps block by heuristic (IP, country, VPN, user-agent) rather than verifying the human, so they regularly catch real shoppers.

- **Blockify Fraud Filter** — Honeypiekids (Jan 2026): *"it was blocking all my traffic and marking it as fraud, even after I adjusted my settings."*
  [apps.shopify.com/blockify/reviews](https://apps.shopify.com/blockify/reviews)
- **Blockify Fraud Filter** — iDentalShop (Apr 2026): beta version didn't work with their theme and blocked *"95% of the people that they were trying to checkout."*
  [apps.shopify.com/blockify/reviews](https://apps.shopify.com/blockify/reviews)
- **MIDA Fraud Filter** — Dilara Saatci Jewelry (Mar 2026): *"it ended up denying access to even my current clients."*
  [apps.shopify.com/mida-fraud-ip-blocker/reviews](https://apps.shopify.com/mida-fraud-ip-blocker/reviews)
- **MIDA Fraud Filter** — AetherLux™️ (Mar 2026): *"They block everyone from your site."*
  [apps.shopify.com/mida-fraud-ip-blocker/reviews](https://apps.shopify.com/mida-fraud-ip-blocker/reviews)
- **Wyllo / NoFraud** — UK Race Support (Jan 2025): *"cancelling genuine orders. Its probably costing me more in lost / cancelled orders."*
  [apps.shopify.com/nofraud-chargeback-prevention-and-protection/reviews](https://apps.shopify.com/nofraud-chargeback-prevention-and-protection/reviews)
- **Wyllo / NoFraud** — GORNATION: *"Cancels orders that aren't classified by Shopify as High Fraud but does its own classifications."*
  (same URL as above)
- **"Armex" WAF app** (mentioned in Shopify Community, not evaluated directly) — merchants report it *"stopped bots but caused slowdowns, downtime, and false Chrome user blocking."*
  [community.shopify.com — Shopify Bot Exploit thread](https://community.shopify.com/t/shopify-bot-exploit-add-to-cart-abuse-is-corrupting-analytics-shopify-refuses-to-act-at-platform/412062)

**Botsense angle:** this is the core wedge. Every competitor above works by blocking/guessing from network-level heuristics (IP, country, VPN flag) — which is exactly what also catches real VPN users, Private Relay users, travelers, and corporate remote-desktop shoppers. Botsense's "label, never block" model + explicit VPN/Private Relay/assistive-tech allowlisting directly answers this.

### 2. Bots not actually being caught (the apps don't work against modern bot tooling)

- **Blockify** — Nomadex US (Sep 2025): *"even after using this app it still continues"* — thousands of abandoned-checkout bots daily.
  [apps.shopify.com/blockify/reviews](https://apps.shopify.com/blockify/reviews)
- **Blockify** — Sonny Bear IE (Apr 2026): *"it has not resolved the bot problem on my site"* after months of use.
  (same URL)
- **MIDA** — VEROSHAPE (Aug 2026): *"i had bots attack and setup the app for 24H and it doesnt work."*
  [apps.shopify.com/mida-fraud-ip-blocker/reviews](https://apps.shopify.com/mida-fraud-ip-blocker/reviews)
- **MIDA** — ilovethedress (May 2026): *"after around 1 or 2 weeks, it stopped working itself."*
  (same URL)
- Shopify Community, multiple merchants on the "Bot Exploit" thread: *"We've tried Blockify and other solutions... marketing and analytics are pretty much dead"* (CloudMinion); *"We are seeing 1,000 of these per day with no viable solution"* (JimmyLax); bots bypass the storefront entirely by hitting the cart/checkout API directly (`/cart/{variant_id}:1`), which IP/country/UA-based blockers can't see.
  [community.shopify.com — Shopify Bot Exploit thread](https://community.shopify.com/t/shopify-bot-exploit-add-to-cart-abuse-is-corrupting-analytics-shopify-refuses-to-act-at-platform/412062)
- Original "100s of bots abandoning cart" thread: bots bypass storefront via direct cart URLs; *"Shopify hosts the cart and checkout pages on a closed system, and merchants like us have no access."* Another merchant (hdelara_1): *"hundreds of bots using permalink checkout URL directly (no browsing in storefront)"* — Blockify and other apps failed to stop them.
  [community.shopify.com/t/100s-of-bots-are-abandoning-cart-and-abusing-checkout-everyday-nothing-works/418603](https://community.shopify.com/t/100s-of-bots-are-abandoning-cart-and-abusing-checkout-everyday-nothing-works/418603)

**Botsense angle:** network fingerprint (TLS/TCP) + timing + browser-integrity checks catch cart-API-direct bots that never render a browser session at all — something IP/UA blockers structurally can't do. This is a credible differentiator, not just marketing.

### 3. Fake signups polluting email/marketing lists

- Shopify Community (mochi93): *"I am losing my mind, I am getting FLOODED with 100s and 1000s of fake customer sign ups every week."* Said it was *"completely messing up my email marketing and is putting my business on hold."* Had to remove the newsletter signup and account pages entirely as a stopgap.
  [community.shopify.com/t/1000s-of-fake-customer-account-sign-ups/306960](https://community.shopify.com/t/1000s-of-fake-customer-account-sign-ups/306960)
- Shopify Community ("fake email signups klaviyo bots" search): one merchant had 500+ random bot sign-ups through Klaviyo, which pushed them into a higher billing tier; Klaviyo declined a refund/discount request. Bot emails follow patterns like `name###@yahoo.com` + a shared fake address ("House Number 43, Gray Colony, Bellevue WA 98006").
  (aggregated from community.shopify.com threads, see search result context)
- Community: one merchant deleted ~50,000 fake accounts to protect Klaviyo/email sender reputation from blacklisting.
  [community.shopify.com — Shopify Bot Exploit thread](https://community.shopify.com/t/shopify-bot-exploit-add-to-cart-abuse-is-corrupting-analytics-shopify-refuses-to-act-at-platform/412062)

**Botsense angle:** tagging fake signups at the point of submission (behavioral + fingerprint, not just email-pattern regex) stops the Klaviyo billing-tier inflation and sender-reputation risk before it happens — directly addresses this pain.

### 4. Confusing dashboards / setup friction

- **Blockify** — Viridian Dice (Jul 2026): the "Block Countries" screen's "Add non-US" toggle creates a double-negative that's confusing to configure correctly.
  [apps.shopify.com/blockify/reviews](https://apps.shopify.com/blockify/reviews)
- **MIDA** — Charming Beads (Sep 2026): *"Lilian could not even provide me with the simplest set up instructions."*
  [apps.shopify.com/mida-fraud-ip-blocker/reviews](https://apps.shopify.com/mida-fraud-ip-blocker/reviews)
- **Wyllo/NoFraud** — GORNATION: *"No documentation/YouTube tutorials, extremely overwhelming app."*
  [apps.shopify.com/nofraud-chargeback-prevention-and-protection/reviews](https://apps.shopify.com/nofraud-chargeback-prevention-and-protection/reviews)
- **Wyllo/NoFraud** — DaRoAn: *"too many issues to get setup. Install script on all your pages what I think is too invasive."*
  (same URL)

### 5. Support complaints

- **Blockify** — Expressive DeZien (Dec 2025): support gave *"incorrect, contradictory, and misleading"* statements with *"prolonged response times."*
  [apps.shopify.com/blockify/reviews](https://apps.shopify.com/blockify/reviews)
- **Blockify** — Djuna & Co. (Oct 2025): *"The online chat support is very slow and unable to adequately address questions."*
  (same URL)
- **MIDA** — Charming Beads & VEROSHAPE: *"Poor app, poor support... Lilian who did nothing but cause confusion"*; *"support not answer at time, 20 min between message to message."*
  [apps.shopify.com/mida-fraud-ip-blocker/reviews](https://apps.shopify.com/mida-fraud-ip-blocker/reviews)

### 6. Pricing complaints

- **Wyllo/NoFraud** — Gold Nation Store: *"I don't see the value of $50 when I can get the same for $10."*
  [apps.shopify.com/nofraud-chargeback-prevention-and-protection/reviews](https://apps.shopify.com/nofraud-chargeback-prevention-and-protection/reviews)
- **Wyllo/NoFraud** — Remixyakickz: *"as a small business owner I didn't qualify for their chargeback protection so I did not continue."*
  (same URL)
- **Wyllo/NoFraud** — Pro Cabinet Supply (Aug 2026): *"Wyllo then reactivated our account to live mode without asking us... Orders were charged in the meantime"* — billing-trust complaint.
  (same URL)
- **Negate — Bot Protection**: review summaries note *"unexpected API limit charges and confusion over cost escalation for higher traffic volumes"* — the metered/API-request pricing model (see table below) creates bill-shock risk as traffic scales, exactly when a store most needs bot protection (i.e., during an attack).
  [apps.shopify.com/reviews/1137289](https://apps.shopify.com/reviews/1137289)

**Botsense angle:** flat tiers (not metered by traffic volume) remove the "bot attack = bigger bill" perverse incentive that Negate's model creates.

---

## Competitor pricing

| App | Free tier | Paid tiers (USD/mo) | What's gated behind paid | Model / mechanism | Source |
|---|---|---|---|---|---|
| **Blockify Fraud Filter** | Yes — 4 block/redirect rules, 200-visitor analytics | $9.99 (Premium), $19.99 (Enterprise), $39.99 (Plus) | Unlimited rules, VPN/proxy auto-block, TOR blocking, checkout conditions, auto-cancel high-risk orders | IP/country/VPN/TOR blocklist | [apps.shopify.com/blockify](https://apps.shopify.com/blockify) |
| **MIDA Fraud Filter / Bot Blocker** | Yes — core protection free (early-access slots) | $9, $19, $39 | Advanced rules (email/phone/name/zip), more block categories | IP/VPN/country blocklist + checkout rules | [mida-app.io/fraud-filter](https://mida-app.io/fraud-filter/) |
| **CartWatch: Bot Detection Block** | Yes — 7-day free trial | Starting at $9 (Starter) | Higher volume, more webhook scoring signals | Checkout-webhook scoring (email format, address verification) + IP/location block — closest competitor in mechanism to Botsense | [cartwatch.app](https://cartwatch.app/) |
| **Negate – Bot Protection** | No stated free tier | $19 (Lite, 50k API reqs), $49 (Pro, 250k API reqs, Advanced AI), $299 (Enterprise, unlimited) | AI-based detection, custom protection threshold, unlimited API calls | Pixel-layer: stops bots from firing fake Meta/Google ad-conversion events | [apps.shopify.com/reviews/1137289](https://apps.shopify.com/reviews/1137289) |
| **Wyllo (formerly NoFraud)** | No | Starting ~$250/mo | Expert manual review, $1,000 chargeback guarantee | AI + human review, hybrid fraud scoring; heavier/enterprise-oriented | [apps.shopify.com/nofraud-chargeback-prevention-and-protection](https://apps.shopify.com/nofraud-chargeback-prevention-and-protection) |
| **FraudBlock Fraud Prevention** (adjacent) | Yes — up to 30 orders/mo | $29.95 (Basic, 500+ orders/mo) | Volume | Auto-cancel high-risk orders | search result (apps.shopify.com/fraudblock-fraud-prevention) |
| **Fraud Blocker (fraudblocker.com)** — not a Shopify app, ad-click fraud tool, listed for context | No | $79 (Standard, 5k ad clicks), $99 (Pro, 25k clicks + AI detection), $489+ (Enterprise, 250k+ clicks) | AI detection gated to Pro+, email verification limited at Standard, data retention (90d → 12mo) | Ad-click fraud / IP analysis for ad spend protection, not storefront bot detection | [fraudblocker.com/pricing](https://fraudblocker.com/pricing) |

**Key pattern:** every competitor's core mechanism is IP/country/VPN/UA blocklisting (or, for Wyllo, backend fraud scoring on completed orders). None do network fingerprinting (TLS/TCP) or behavioral (mouse/trackpad) signals — which is why cart-API-direct bots and headless/stealth automation slip through all of them, per the Shopify Community complaints above. CartWatch is the only one moving toward signal-based scoring (checkout webhook signals) rather than pure blocklisting, making it the closest comparable, but still doesn't claim TLS fingerprinting or behavioral biometrics.
