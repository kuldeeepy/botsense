# Botsense — Shopify App Store demo video script

Target: 2:30–2:50, 1600×900, 30fps, H.264. Captions-first; optional Samantha
voiceover (macOS `say`, slow rate) layered under captions, no music.

Brand: Ink #0E1420, Paper #F6F7F9, Brand Blue #2451B5, Signal Green #1F9D55,
Flag Amber #D97706, Bot Red #DC2626. Display font Space Grotesk, body Inter.

Only claims used (see PRD): small script after page load; server labels
human/suspect/bot; never blocks; tags orders/customers botsense:bot /
botsense:suspect; embedded dashboard with plain-English reasons; works with
VPNs/privacy browsers; fails open if offline; caught 4/4 AI shopping agents in
tests; no change to page speed in tests.

---

## Scene 1 — Title card (0:00–0:08)
- Action: title card, logo on Ink background, static PNG held 8s, fade in/out.
- Caption: "Botsense" / "Bots are shopping in your store right now."
- Voiceover: "There are bots shopping in your store right now."

## Scene 2 — Landing hero b-roll (0:08–0:20)
- Action: record http://localhost:8743/index.html hero section, let the
  shoppers/bots-through-door animation play.
- Caption: "They look like real visitors. They aren't."
- Voiceover: "They look like real shoppers. They're not."

## Scene 3 — Real store, real shopper (0:20–0:45)
- Action: Playwright recording of chatbait-dev.myshopify.com — unlock with
  store password, browse a product page, add to cart. 1600×900. No payment,
  no order placed.
- Caption: "Real shoppers browse like this."
- Voiceover: "A real shopper clicks around, reads, decides, adds to cart."

## Scene 4 — The problem (0:45–1:00)
- Action: landing page "problem" section b-roll (static scroll/screenshot pan).
- Caption: "Bots do this thousands of times a day — fake checkouts, fake
  sign-ups."
- Voiceover: "But bots do this over and over — filling your store with fake
  checkouts and fake newsletter sign-ups."

## Scene 5 — How it works (1:00–1:20)
- Action: landing page "how-it-works" diagram section, slow pan/zoom.
- Caption: "A small script runs quietly after your page loads."
  Caption 2: "A server reads the signals and labels the visit."
- Voiceover: "Botsense adds a small script that runs quietly after your page
  has already loaded. It never slows your store down. A server looks at the
  signals and labels each visit: human, suspect, or bot."

## Scene 6 — Dashboard overview, typical day (1:20–1:45)
- Action: apphome_preview.py fixture=typical, Playwright recording scrolling
  the embedded dashboard — counts tiles (human/suspect/bot/unverified).
- Caption: "See the split at a glance."
- Voiceover: "Right inside your Shopify admin, you see the split at a glance."

## Scene 7 — Flagged list with plain-English reasons (1:45–2:10)
- Action: same dashboard, scroll to flagged list, hover/pause on 2–3 rows
  showing reasons like "Reached checkout without a single click, tap or key
  press."
- Caption: "Every flag comes with a plain-English reason."
- Voiceover: "Every flagged order or sign-up comes with a plain reason — no
  guessing."

## Scene 8 — Tags + never blocks (2:10–2:30)
- Action: title-card style graphic: order tag "botsense:bot" / customer tag
  "botsense:suspect" + reassurance line. Static composed card (not live UI,
  since tagging isn't visible in the preview fixtures).
- Caption: "Flagged orders get tagged — botsense:bot, botsense:suspect."
  Caption 2: "Botsense never blocks a shopper. You decide what happens next."
  Caption 3: "If Botsense is ever offline, your store keeps working."
- Voiceover: "Flagged orders and sign-ups get tagged automatically. Botsense
  never blocks a shopper — you decide what happens next. And if Botsense is
  ever offline, your store just keeps working."

## Scene 9 — Proof + CTA (2:30–2:48)
- Action: landing hero again (logo/mark), static end card on Brand Blue.
- Caption: "Caught 4 of 4 AI shopping agents in our tests."
  Caption 2: "No change to page speed in our tests."
  Caption 3: "Botsense — tags the bots. Never touches your shoppers."
- Voiceover: "In our tests, Botsense caught four out of four AI shopping
  agents, with no change to page speed. Botsense: tags the bots, never
  touches your shoppers."

---

## Stills for App Store screenshots (1600×900, video/screenshots/)
1. `dashboard-typical.png` — apphome typical fixture, counts visible.
2. `flagged-list.png` — apphome typical/busy fixture, flagged list with reasons.
3. `landing-hero.png` — localhost:8743 hero, animation mid-frame.
4. `how-it-works.png` — landing page how-it-works diagram section.
5. `never-blocks-proof.png` — landing page "proof" section (fail-open claim).

## Notes for founder
- Landing page hero is being revised — re-record Scenes 2/4/5/9 b-roll if the
  page changes before shipping.
- Scene 8 (tag names) is composed graphics, not live UI — there was no
  fixture showing the Shopify order/customer tag view; flag if a real
  tagged-order screenshot should replace it.
