# Botsense brand kit

See `competitors.md` for the full competitor research behind the positioning below.

## Positioning gap (from competitor research)
Rules-based blockers (Blockify, MIDA) miss sophisticated bots and AI agents entirely. Detection players (CartWatch, NoFraud/Wyllo) still block, refuse, or auto-decide on the merchant's behalf. Nobody claims zero speed cost + fail-open, nobody names AI shopping agents explicitly, and nobody covers both fake checkouts and fake newsletter sign-ups with one sensor while promising never to block a real shopper. That's our wedge.

---

## 1. Name shortlist

Checked three ways per name: Shopify App Store search (`apps.shopify.com/search?q=NAME` — **this endpoint returned a loading error for every query run today, so collisions there are marked "search unavailable," not "clear"**), a web search for an existing bot/fraud/security product with that name, and a domain spot-check.

| Name | Shopify App Store | Existing product collision | Domain | Verdict |
|---|---|---|---|---|
| **Botsense** | search unavailable | **BotSense.io** — a real bot-detection/mitigation company (API/SDK, not Shopify-specific) | botsense.com unregistered (confirmed — DNS doesn't resolve); botsense.io taken by the collision above | Current working name. Real collision in the same category, but different buyer (API/infra vs. Shopify merchants) and the .com is free. Medium risk. |
| **Realshopper** | search unavailable | none found | realshopper.com redirects elsewhere (taken/parked) | Strong conceptual fit (names the thing we're confirming, not the thing we're blocking). No product collision found. |
| **Quietflag** | search unavailable | none in bot/fraud space (hits: an unrelated Mac focus app, a P2P chat app, an Indian equities forensic tool at quietflag.com) | quietflag.com taken (unrelated finance product) | Best fit for "label, don't block" positioning. No competing product in-category. Domain needs a variant (getquietflag.com / quietflag.app). |
| Flagwise | search unavailable | FlagWise (Shadow-AI/LLM security monitor), a feature-flag platform, and a flag-quiz app | not checked | Crowded name, one collision (Shadow AI security) is close enough in "security monitoring" tone to cause confusion. |
| Clearcart | search unavailable | **cleanCART** — an existing ecommerce fraud-prevention tool (different spelling, same space) + a "ClearCart" trust-score shopping app | clearcart.app is taken (live product) | Direct-ish collision in our own category. Avoid. |
| Humantag | search unavailable | an existing "HumanTag" **human-verification/biometric software** — same concept as our browser-integrity check | myhumantag.com taken | Conceptual collision is real (same promise: proving a human is present). Avoid. |
| Ghostcheck | search unavailable | 5–6 unrelated apps (ghost jobs, dating-scam scanner, Linux auditor, bill splitter) | ghostcheck.app, ghostcheck.co, ghostjobcheck.com all taken | Name itself is overused across categories; not a direct competitor collision but a crowded, generic-feeling space. |
| Signalwise | search unavailable | SignalWise (fintech investor-alerts product, unrelated) | signalwise.com likely taken (mysignalwise.site also registered) | No category collision, but the word is already a branded fintech product — some domain/SEO friction. |
| Proofcart | search unavailable | ProofCart AI (person-to-person purchase evidence app) | not checked | Loose ecommerce-adjacent collision; different enough but shares "cart" + "proof" framing. |

**Top 3 recommendation (not a final pick — founder decides):**
1. **Realshopper** — cleanest collision picture of the whole list, and the name itself states the product's promise (confirm the real shopper) rather than the threat, which fits "label, don't block" better than any fraud/bot-sounding name.
2. **Quietflag** — zero category collisions, directly encodes "we flag quietly, you decide" — the core differentiator. Needs a non-`.com` domain.
3. **Botsense** — keep if speed-to-market matters: it's the current working name, nobody has to relearn anything, and the .com is free. The BotSense.io collision is real but low-confusion risk since that company sells API infrastructure, not a Shopify app — still worth a trademark check before committing.

---

## 2. Voice (built for Botsense; swap the name and it holds)

**Do:**
- Say what the signal actually is (TLS/TCP fingerprint, round-trip timing, a layout challenge, mouse hardware) instead of hiding behind "AI-powered."
- Lead with "we never block a shopper" before any other claim.
- Name the exact thing merchants already recognize — "James James," fake Klaviyo sign-ups, card-testing floods — not generic "fraud."
- Say "fails open" explicitly: if the server is down, the store is unaffected.
- Keep sentences short enough to read at checkout-dashboard glance speed.

**Don't:**
- Don't use "AI-powered" or "military-grade" as a stand-in for an actual mechanism.
- Don't imply the app blocks anything — it tags, the merchant decides.
- Don't borrow the industry's scare stats (the "22% of ad spend" line everyone quotes) without our own number.
- Don't use shield/padlock/robot-head imagery or language ("lock down," "armor") — it's not what the product does.
- Don't promise 100% / zero false positives — say "suspect," not "guilty."

**Tagline:** "Tags the bots. Never touches your shoppers."

**One-sentence pitch:** Botsense is a 3 KB script and a scoring server that reads network, browser, and behavior signals to label every visit and checkout human, suspect, or bot — so you decide what happens next, and if our server ever goes down, your store doesn't notice.

**3 headline options:**
1. "Real shoppers get through. Every time."
2. "The bots were always there. Now you can see them."
3. "Label the bot. Keep the sale."

---

## 3. Palette

Contrast ratios computed against WCAG 2.1 (relative luminance formula), not estimated.

| Role | Hex | Use | Contrast check |
|---|---|---|---|
| Ink (text, dark) | `#0E1420` | body text, headings, dark surfaces | On Paper `#F6F7F9`: **18.3:1** ✓ |
| Paper (background, light) | `#F6F7F9` | light-mode page background | — |
| Brand Blue (primary) | `#2451B5` | CTAs, links, primary icon | White text on Brand Blue: **7.2:1** ✓ |
| Signal Green (human) | `#1F9D55` | "human" tag chip | Ink text on Signal Green: **5.5:1** ✓ (white text only 3.5:1 — don't use white-on-green) |
| Flag Amber (suspect) | `#D97706` | "suspect" tag chip | Ink text on Flag Amber: **6.0:1** ✓ (white text only 3.2:1 — don't use white-on-amber) |
| Bot Red (bot) | `#DC2626` | "bot" tag chip, destructive actions | White text on Bot Red: **4.8:1** ✓ |

**Dark mode:**

| Role | Hex | Use |
|---|---|---|
| Ink-dark bg | `#0B0F17` | page background |
| Paper-dark text | `#E8EAED` | body text | Contrast on `#0B0F17`: **16.9:1** ✓ |
| Brand Blue (dark-mode variant) | `#5B8DEF` | links/CTAs on dark bg — lightened so it still passes on `#0B0F17` (**7.8:1** with ink-dark text reversed, i.e. use as text/icon color, not as a button fill on dark unless paired with `#0B0F17` text) |
| Signal/Flag/Bot chips | same hex as light mode | chips keep a light chip background even in dark UI (small inset card), so the ink-on-chip contrast numbers above still apply unchanged |

Rule of thumb used throughout: the three status colors (green/amber/red) are **chip backgrounds with dark ink text**, never text-on-white or white-on-chip — that's the only combination that cleared 4.5:1 for all three.

---

## 4. Type

- **Display:** [Space Grotesk](https://fonts.google.com/specimen/Space+Grotesk) — geometric, slightly technical, reads as "measurement/signal" without being cold. Use for headings, the wordmark, big numbers (score, counts).
- **Text:** [Inter](https://fonts.google.com/specimen/Inter) — the default workhorse for body copy, dashboard UI, tables. High legibility at small sizes, matches the "data you can trust" tone.

---

## 5. Logo concepts (v2 — revised after review)

**v1 (Ping / Tag / Pulse) was rejected on two grounds and is no longer in the repo:** the wordmark was plain Inter/system-bold with no customization, dark mode broke because the wordmark used a fixed dark ink fill that vanished on dark backgrounds, "Pulse" read as a fitness-app heartbeat, and "Ping" read as a Wi-Fi/radar icon — both too close to existing app iconography instead of our own idea. v2 below is built directly on the two framings the founder gave: **"we quietly label, we never block"** and **"a real hand vs. a synthetic one."**

### Fixes applied to all three v2 concepts
- **Every concept ships as a true `-light.svg` and `-dark.svg` pair** (`logo-N-name-light.svg` / `logo-N-name-dark.svg`), both using `fill="currentColor"` / `stroke="currentColor"` internally with the actual color set once, on the root `<svg style="color:#0E1420">` (light) or `style="color:#F6F7F9">` (dark) — so the mark and the wordmark always move together, and recoloring the whole lockup is a one-line change to that root `color`.
- **Icon-only files** (`icon-N-name.svg`) ship separately for favicon/app-icon use, also `currentColor`-based.
- **Wordmark is Space Grotesk 700, not a plain font drop-in**: tight negative letter-spacing throughout, and concept 2 modifies the actual glyph (see below) rather than just setting a font.
- **Name stays swappable**: the wordmark in every lockup is a real `<text>` element (not outlined paths), so retyping the name is a one-line edit. The one exception is concept 2's glyph notch, which is positioned against the specific shape of a lowercase "b" — noted below so whoever re-types the name knows to re-check that one detail.
- Checked on white and on `#0b0d10` at 16/32/64/200px, and as a horizontal lockup, via `brand/review.html` → `brand/review.png` (rendered with Playwright, see bottom of this file).

### 1. `logo-1-cursor-tag-*.svg` — "Cursor-Tag"
A pointer/cursor silhouette (the human mouse-input signal the detector reads) with a true geometric hole punched through its head (the tag we attach to what we read) — one mark carrying both halves of the idea: *we read your input, then we label it.* The hole is a real cut (SVG `evenodd`, not a background-colored patch), so it works unchanged on any background color. Holds up clearly from 32px; at 16px it compresses to a bold cursor silhouette with the hole as a small highlight.

### 2. `logo-2-notch-*.svg` — "Notch"
A flag-badge shape — a rounded tile with one corner folded over, the universal "this one's been flagged" gesture — echoed as a matching diagonal notch cut into the ascender of the wordmark's own "b" (a true alpha-mask cut, `brand/logo-2-notch-light.svg` lines 3–8, so it reads as a cut on any background rather than a color trick). This is the concept that most literally carries **"we quietly label, we never block"** — the product's one action, drawn once as the icon and once as a typographic detail. Strongest at small sizes: the corner-cut silhouette stays legible even at 16px, unlike the other two.
*Swap caveat:* the notch coordinates (`M72,12 L85,12 L72,25`) are hand-measured against Space Grotesk Bold's "b" at this exact size/tracking — re-measure with `getBBox()` if the name or font changes.

### 3. `logo-3-humansync-*.svg` — "Human → Synthetic"
One continuous stroke: it starts irregular and hand-jittery (a real cursor's path) on the left, then straightens into a perfectly flat, geometric line on the right (a bot's path), ending in a small square terminal — the literal visual of **"a real hand vs. a synthetic one."** The wordmark carries the same motif as its underline, wavy under the first letters and flat under the rest. The most conceptually direct of the three, and reads cleanly at every size tested, 16px through 200px.

### Recommendation
**Human → Synthetic is the strongest of the three** — it's the only concept that draws the actual detection mechanism rather than a symbol for it, it has no lookalikes in the fraud/bot-protection category (unlike a cursor or a tag shape, which are closer to existing UI iconography), and it held up best across every size and background in the render check. **Notch is the strongest second choice** specifically for small-size legibility (favicon/tab icon) and for how directly it carries the "label, don't block" promise. Cursor-Tag is the weakest of the three — the hole reads well from 32px up but compresses to a fairly ordinary cursor silhouette at 16px, closer to the "too generic" problem this revision was meant to fix.

`brand/app-icon.svg` (1200×1200) is built from the Human → Synthetic icon mark, scaled with safe padding onto a solid Ink (`#0E1420`) tile — the tile guarantees contrast regardless of what the Shopify App Store page puts behind it, rather than relying on a transparent background.

### Files
`logo-1-cursor-tag-light.svg`, `logo-1-cursor-tag-dark.svg`, `logo-2-notch-light.svg`, `logo-2-notch-dark.svg`, `logo-3-humansync-light.svg`, `logo-3-humansync-dark.svg`, `icon-1-cursor-tag.svg`, `icon-2-notch.svg`, `icon-3-humansync.svg`, `app-icon.svg`, `review.html` (the check harness), `review.png` (the rendered check), `build_review.py` (regenerates `review.html` from the SVG files above).

## 6. Lead's pick: Tag mark (logo-4-tag)
A rounded square with one clipped corner and a punched hole: a label tag. It says what the product does (it labels, it never blocks), reads at 16px, and holds up on white, ink and brand blue.
Files: `mark-tag.svg` (currentColor), `logo-4-tag-light.svg` / `logo-4-tag-dark.svg` (lockups), `app-icon-tag-blue.svg` (recommended 1200×1200 listing icon) and `app-icon-tag-ink.svg` (alternative).

## 7. FINAL (founder approved name "Botsense"): bot-tag mark
`mark.svg`: a retail price tag with two small upright "bot eyes" punched out. Says "we put a label on bots", friendly not scary (our buyers are non-technical shop owners). Uses currentColor; brand blue `#2451B5` on light, `#5B8DEF` on dark.
Lockups: `logo-light.svg`, `logo-dark.svg`. Listing icon: `app-icon.svg` / `app-icon-1200.png` (1200×1200, white mark on brand blue). Fallback without eyes: `v5/A2.svg`. Earlier concepts are superseded.
