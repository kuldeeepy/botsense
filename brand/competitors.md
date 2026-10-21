# Competitor research — bot/fraud protection for ecommerce

## Fraud Blocker
https://fraudblocker.com/
- **Promise:** "Block click fraud and improve your ad performance."
- **Problem framing:** leads with a scary macro stat — 22% of all ad spend ($84B/yr) lost to fraud — then lists bots, competitor clicks, click farms, fake leads.
- **Pricing:** not shown on the page; only a 7-day free trial CTA. No tiers visible without signing up.
- **Proof/trust:** 4,500+ client accounts, 1B IPs analyzed/yr, 500M ad clicks analyzed/yr, Meta & Google API-approved badges, 6+ G2 awards (Leader, Best ROI, Best Usability...), 4.6★ across 171+ reviews, logos (Playboy, Jellyfish, UCSD, Steelcase, Tumi...).
- **Claims:** blocks bots/competitors/click-farms in real time, "verify emails with 99% accuracy," tracks 50+ data points per visitor, works with Shopify/WordPress/Wix/Elementor.
- **Weakness merchants would notice:** no pricing transparency, the ROI number is the same "22%" as the generic industry stat (feels borrowed, not measured), no explicit claim about site speed or about not blocking real customers, no comparison vs. named competitors.
Source: https://fraudblocker.com/

## Blockify Fraud Filter, Blocker (Shopify)
https://apps.shopify.com/blockify
- **Promise:** block fraud via IP/country/bot blocking + VPN/Proxy/TOR detection + AI fraud filters.
- **Pricing:** Free (4 rules, 200-visitor analytics) → Premium $9.99/mo (unlimited rules, auto-block VPN/Proxy) → Enterprise $19.99/mo (block TOR, checkout conditions) → Plus $39.99/mo (auto-cancel high-risk orders, full analytics).
- **Weakness:** the model is literally "block" at every tier — no visible "flag and let the merchant decide" option, so any false positive is a lost sale, not a tag.
Sources: https://apps.shopify.com/blockify, https://blockifyapp.com/blog/shopify-fraud-filter-app/

## MIDA Fraud Filter, Bot Blocker (Shopify)
https://apps.shopify.com/mida-fraud-ip-blocker
- **Promise:** block VPNs/IP/country, filter fraudulent orders, "block fake orders at checkout."
- **Pricing:** Free (4 rules, 300-visitor log) → Advanced $9/mo → Unlimited $19/mo (adds "block checkout with conditions").
- **Proof:** 4.9★, 553 reviews, 3-day free trial.
- **Weakness:** same as Blockify — rules-based IP/country blocking, not network/behavioral physics; a bot behind a clean residential IP (or a VPN-less card-testing script) slips past the whole model. Again, blocks rather than labels.
Source: https://apps.shopify.com/mida-fraud-ip-blocker

## CartWatch: Bot Detection Block (Shopify)
https://cartwatch.app/
- **Promise:** "Stop bots before they wreck your checkout" — real-time bot-driven abandoned-checkout and fraud detection.
- **Problem framing:** fake abandoned checkouts polluting analytics/CRM, fraudulent orders with stolen cards, downstream corruption of ROAS/email flows.
- **Pricing:** not disclosed on the homepage (links to a /pricing page with no details surfaced).
- **Proof:** 2.57M+ bot checkouts detected, 2.78M+ checkouts screened, 5.0★/16 reviews, Klaviyo Tech Partner badge.
- **Claims:** real-time screening, "minutes" to first screened checkout, suppresses bot profiles in Klaviyo/Omnisend, auto-deletes fake customer records, "refuses payment" for high-risk bots at checkout.
- **Weakness:** no performance-impact claim (silent on speed), no mention of AI shopping agents, and it blends "flag / suppress / refuse payment" without a clear merchant-control model — closest competitor to us, but still describes itself as blocking rather than consistently "label and let the merchant decide."
Source: https://cartwatch.app/

## Negate – Bot Protection (Shopify)
https://apps.shopify.com/partners/negate-llc
- **Promise:** stop bots from firing marketing pixels / inflating analytics and ad spend; can redirect bots off-site.
- **Pricing:** from $19/mo, free trial, 2,616 installs, 4.7★/48 reviews.
- **Weakness:** positioned mainly around ad/analytics fraud, not checkout fraud or fake newsletter sign-ups — narrower scope than us.
Source: https://rankbase.io/best-shopify-apps/bot-protection (app data), https://apps.shopify.com/partners/negate-llc

## NoFraud → rebranded Wyllo
https://apps.shopify.com/nofraud-chargeback-prevention-and-protection
- **Promise:** "Prevent fraud & abuse, protect revenue, and automate operations," with a chargeback guarantee.
- **Pricing:** guarantee tiers carry a monthly minimum regardless of volume (per reviews).
- **Proof:** 4.8★/163 reviews, 91% five-star, rebranded March 2026 after acquiring Yofi (post-purchase risk).
- **Merchant complaints:** occasional false positives add a verification step for known-good customers; decision logic doesn't always surface full reasoning per order, making manual review of edge cases harder.
- **Weakness:** it's an order-decisioning/chargeback-insurance product (pass/fail + guarantee), not a lightweight always-on bot sensor — heavier, more enterprise, and still a block/approve decision rather than a tag.
Source: https://apps.shopify.com/nofraud-chargeback-prevention-and-protection, https://www.g2.com/products/nofraud/reviews

## ClickCease / CHEQ
https://www.clickcease.com/ , powered by CHEQ's detection engine
- **Promise:** stop click fraud, protect ad budgets; "below 0.009% false positive rate," SOC 2 Type II / ISO 27001 / ISO 27701.
- **Pricing:** Starter $99/mo (5k visits), Pro $149/mo (10–40k visits), Advanced $349/mo (50–80k visits); ~30% cheaper on annual billing.
- **Weakness for our niche:** priced and scoped for ad-spend/PPC protection on any site, not Shopify checkout/order-tag workflows; too expensive and too ad-centric for a small-merchant bot/fraud tagging tool.
Source: https://www.g2.com/products/clickcease/pricing, https://www.clickcease.com/blog/clickcease-vs-fraud-blocker-2026/

## What merchants are actually complaining about (Shopify Community)
- Bots hit cart permalinks (`/cart/{variant_id}:1`) straight to checkout, bypassing storefront pages — so CAPTCHA, JS-based blockers, and page-level analytics never fire.
- Classic pattern merchants name themselves: **"James James"**-style fake names, repeated nonsense addresses, email+digits patterns — polluting abandoned-checkout emails, Klaviyo/Omnisend lists, and conversion/ROAS numbers.
- Shopify's own June 2026 "reduced bot noise" fix only suppressed card-testing sessions that never complete payment — merchants report the broader cart-permalink bot pattern is still untouched weeks later.
- Non-Plus merchants have no direct access to the cart/checkout layer, so they're stuck with storefront-level tools that structurally can't see the problem.
Source: https://community.shopify.com/t/100s-of-bots-are-abandoning-cart-and-abusing-checkout-everyday-nothing-works/418603, https://community.shopify.com/t/james-james-and-the-world-of-automated-abandoned-cart-robots/293343

## The positioning gap for us
Every rules-based competitor (Blockify, MIDA) blocks on IP/country/VPN signals that sophisticated bots and AI agents don't trip. Every "detection" competitor (CartWatch, NoFraud/Wyllo) still ultimately blocks, refuses, or auto-decides — none make "never block a real shopper, you decide" the headline. None mention site-speed impact, a fail-open guarantee, or detecting AI shopping agents specifically. None credibly cover both order fraud AND fake newsletter sign-ups with one sensor. That's the open gap:
- **"We never block a shopper — we label, you decide."** (different from every competitor above)
- **Zero speed cost, fails open** — nobody else makes this claim at all.
- **Catches what IP rules miss**: TLS/TCP fingerprints, round-trip timing, a per-session layout challenge, real mouse-hardware signals — explicitly framed against AI agents and stealth/headless browsers, not just "known bad IPs."
- **One sensor, two problems**: fake checkouts and fake newsletter sign-ups, tagged the same way.
- **Privacy-forward**: no stored emails, IPs deleted at 30 days — none of the above state a retention policy.
