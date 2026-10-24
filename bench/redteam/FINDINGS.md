# BotSense red-team findings (2026-10-23)

Source review of the collector, probe and checkout Function, plus 32 live probes (of a 150 budget) against the
owner's own collector, all tagged `bench=redteam-*`. Proof-of-concept tests: `collector/redteam_test.go`
(gated; run `cd collector && REDTEAM=1 go test -run RedTeam ./...`; plain `go test ./...` stays green).
Fixed findings were converted to ungated `TestRegress...` tests in `collector/regress_test.go`; only the PoCs for
RT-05 and RT-09 remain gated and failing. Live probes: `bench/redteam/probes.py`.

Counts: 1 Critical, 8 High, 9 Medium, 5 Low, 2 Info.

| ID | Sev | Area | Summary | Status |
|---|---|---|---|---|
| RT-01 | Critical | Scoring false positives | `same_stack_N_ips` and `velocity_ip` fire on ordinary traffic, across all shops | FIXED (regression test: TestRegressSameStackReputationHitsOrdinaryChromeTraffic, TestRegressReputationIsPerShopAndNeverStrongAlone) |
| RT-02 | High | Checkout Function | Blocks only token-carrying bots; dropping `_bs`, API carts or fast checkout bypass it | CODE-READ-ONLY |
| RT-03 | High | Labelling evasion | `/cart/` permalinks, non-`web` `source_name` and `Contains("/checkouts/")` skip judging | FIXED (regression test: TestRegressLandingSiteQueryEvadesTokenlessVerdict, TestRegressOffsiteEntryBurstIsLabelled) |
| RT-04 | High | Labelling evasion | `/bn` intents are unauthenticated and unlimited; one human session launders bot checkouts | FIXED (regression test: TestRegressBuyNowIntentReuseLaundersBotCheckouts, TestRegressBuyNowIntentRules) |
| RT-05 | High | Probe integrity | Forged telemetry works without a browser; the layout challenge is solvable by regex | CONFIRMED-by-test |
| RT-06 | High | False positives | `worker_mismatch_*` and `token_reused` are block-eligible but extensions and multi-tab shoppers cause them | FIXED (regression test: TestRegressWorkerMismatchFromExtensionIsBlockEligible, TestRegressBlockEligibleNeedsTwoOfTheWeakerProofs) |
| RT-07 | High | False positives | A tokenless burst labels real orders `bot` and tags them | FIXED (regression test: TestRegressTokenlessRealShoppersBurstToBot) |
| RT-08 | High | CORS | Custom-domain storefronts cannot read `/s`, so they get no token | FIXED (regression test: TestRegressCORSEchoesAnyHTTPSOrigin) |
| RT-09 | High | Token binding | Token not bound to cart or shopper; framing and holding victim orders | CONFIRMED-by-test (collector), SPECULATIVE (injection) |
| RT-10 | Medium | Cross-shop | `/bn` intents are not shop-scoped | FIXED (regression test: TestRegressBuyNowIntentFramesOtherShopsShopper) |
| RT-11 | Medium | Honeypot | `/t/` is unauthenticated; `honeypot_ip` is HARD for every session on that IP for 1 hour | FIXED (regression test: TestRegressTrappedSharedIPLabelsInnocentShoppersBot) |
| RT-12 | Medium | Honeypot | `handleProxy` trusts the first `X-Forwarded-For` entry | FIXED (regression test: TestRegressProxyTrapUsesRightmostXFF) |
| RT-13 | Medium | Block list | 200 junk sessions naming a shop evict the real bot sid from `blocked_sids` | FIXED (regression test: TestRegressBlockListFlushedByJunkSessions, TestRegressBlockRegistrationCappedPerIP) |
| RT-14 | Medium | Probe health | One `POST /s` naming a shop turns tokenless judging on; 5000 fake shops fill `probeLast` | FIXED (regression test: TestRegressSpoofedSessionTurnsOnTokenlessJudgement, TestRegressProbeHealthOnlyForInstalledShops) |
| RT-15 | Medium | Evasion | Wait over 2 hours, session expires, verdict is "unverified" | FIXED (regression test: TestRegressExpiredSessionTokenIsAFreePass) |
| RT-16 | Medium | Availability | `/b` rewrites the whole client-controlled session (about 17 KB per call) to disk; RAM holds up to 100k sessions | FIXED (regression test: TestRegressBehaviorEndpointWriteAmplification, TestRegressSanitizersAndNoRewriteWhenUnchanged, TestRegressPerIPSessionCap) |
| RT-17 | Medium | Privacy | 30-day purge keeps `tagged` and `acted` lines forever; redact leaves sibling sessions; `data_request` and policy gaps | FIXED (regression test: TestRegressRetentionPurgeMissesMarkLines, TestRegressRetentionAndRedactMarks, TestRegressCustomerRedactRemovesSiblingSessionsEvenOnDisk, TestRegressDataRequestIsHonest) |
| RT-18 | Medium | App review | `/app/` has no `frame-ancestors` CSP, HSTS or `X-Content-Type-Options` | FIXED (regression test: TestRegressAppHomeSecurityHeaders) |
| RT-19 | Low | Info leak | `/fp` shows the exact JA4/SYN the detector sees; `/healthz` leaks session count and uptime | FIXED (regression test: TestRegressDebugKeyGatesFP, TestRegressHealthzHidesInternals) |
| RT-20 | Low | Evasion | Relay deletes network evidence, Tor caps it; lists are IPv4-only | CODE-READ-ONLY |
| RT-21 | Low | Merchant UX | `bs.js` replaces the checkout click with `location.href` and drops form state | FIXED (probe re-dispatches the click; `node --check` only, not browser-tested) |
| RT-22 | Low | Lifecycle | Stale `mode` and `blocked_sids` metafields; 10-minute plan cache; policy says "six hours" | CODE-READ-ONLY |
| RT-23 | Low | Hardening | No webhook dedupe or replay guard; proxy signature has no timestamp check; `landing_site` logged with `%v` | FIXED (regression test: TestRegressWebhookDedupeByID, TestRegressProxyTimestampWindow) |
| RT-24 | Info | Edge | Caddy returns 200 `ok` for any unknown path on :443 | CONFIRMED-live |
| RT-25 | Info | Held up | Auth, HMAC, JWT, debug isolation, bench key and input limits all held | CONFIRMED-live / CODE-READ |
| RT-26 | High | Evasion | Cart API bots exempt through the `/cart/` prefix | FIXED (regression test: TestRegressCartAPIIsNotAnOffsiteEntry) |

## Details (attack, impact, fix, effort)

**RT-01 Reputation misfires (Critical).** `pageEvidence` (`score.go`) counts distinct IPs per `JA4|SYN.Opts|UA`
over every shop's sessions in the last 10 minutes. More than 5 IPs adds reputation +30, one strong kind. Chrome's
frozen UA makes the key common, so ordinary shoppers become `suspect`, and `bot` with one more weak signal (slow
device failing PoW, CSP block, TLS inspection). 6 attacker proxies can do this to every shop at once.
Evidence: `TestRedTeamSameStackReputationHitsOrdinaryChromeTraffic` (8th visitor `suspect [same_stack_7_ips]`; a
slow-device visitor `bot [same_stack_8_ips +30, bad_pow +40]`). Fix: scope per shop, higher-entropy key, never let
reputation alone count as a strong kind. Effort S-M.

**RT-02 What the Function can and cannot stop.** Blocks only when mode is `block` (Pro, live), the cart's `_bs`
sid is in `blocked_sids`, and the entry is under 6 hours old. No signature check; writes are coalesced to 10 s.
Bypasses: clear or replace `_bs` via `/cart/update.js`; API or permalink carts (verdict at most `suspect`, never
block-eligible); check out within about 10-15 s; or look human via RT-03/04/05. Net: reliably stops only naive
Selenium or Puppeteer bots that keep the probe's tag. Reword marketing claims. Fix: allow-list design (signed,
short-lived "verified" token), fail-open. Effort L (S for wording).

**RT-03 Off-site exemption.** `main.go` treats `HasPrefix("/cart/") || Contains("/checkouts/") || source_name not
in {"", "web"}` as unverified. `/?x=/checkouts/` turned a tokenless burst `bot` into `unverified`; four tokenless
checkouts via `/cart/4242:1` or `source_name` 580111 were never judged. Fix: parse the path only; add a per-shop
burst rule for unverified off-site entries. Effort S-M.

**RT-04 `/bn` laundering.** `handleBuyNow` has no auth, `matchIntent` matches an empty variant to every checkout,
and the linked path has no per-session cap. 5 of 5 tokenless checkouts came back `human [linked_buy_now_intent]`.
Fix: scope per shop, require an exact non-empty variant, one intent per session per 3 min, `tokenUse`-style cap.
Effort S.

**RT-05 No browser needed.** Telemetry is client-asserted. Missing pings and behaviour are not penalised (RTT needs
3+ samples). PoW is 12 bits. A 15-line regex solver answered 200 of 200 layout challenges; a curl_cffi bot from a
datacenter with no proxy hop sees no RTT gap. Fix: require 3+ pings, treat absence as `device` evidence, use a
server-verifiable or WASM challenge. Effort M-L.

**RT-06 Honest browsers produce "HARD" proofs.** Spoofing extensions patch only the main world; `tz`, `gl` and
`lang` mismatches each alone gave a block-eligible `bot`. Multi-tab shoppers can reach `token_reused_on_3_carts`.
Fix: remove `worker_mismatch_*` and `token_reused_on_N` from `strongReason`; require two independent strong proofs
before any action. Effort S.

**RT-07 Tokenless burst.** Three tokenless checkouts in 10 minutes on a shop make the third an order labelled `bot`
and tagged `botsense:bot`. Ad-blockers, Brave Shields, corporate filters, or an attacker making tokenless carts
trigger it. Fix: cap tokenless-only evidence at `suspect`, compare against the shop's baseline, never tag from
this rule, serve the probe from an app-proxy path. Effort S-M.

**RT-08 CORS.** `cors()` allows only `*.myshopify.com` plus a global `BS_ORIGINS`. Live: `OPTIONS /s` with Origin
`https://shop.example-merchant.com` returned 204 with no `Access-Control-Allow-Origin`. Not tested in a real
browser on a custom-domain store. Fix: echo any https Origin for these credential-less endpoints. Effort S.

**RT-09 Token not bound to a cart.** Plant a bot-proven `_bs` on a victim cart; Pro hold or the Function then acts
on the victim. An order from another IP and cart carrying a `webdriver` token was held. Whether a link can write a
cart attribute remotely is untested. Fix: record cart token and IP /24 plus UA hash on first tag and compare
against `client_details.browser_ip`. Effort M.

**RT-10 `/bn` cross-shop.** Same code as RT-04: a bot session on shop A plus `/bn variant:""` labelled shop B's
tokenless checkout `bot`. Fix as RT-04. Effort S.

**RT-11 Trap poisoning.** One `/t/` hit from a shared egress (CGNAT, office, VPN, Tor) marks every shopper there
`bot [HARD:honeypot_ip]` for an hour. Label-only (not in `strongReason`). Fix: decaying reputation kind needing
several hits. Effort S.

**RT-12 Proxy `X-Forwarded-For`.** `main.go` uses the first entry. A signed proxy request with a forged header
trapped an arbitrary IP. Caddy's config was not visible, so whether Caddy or Shopify rewrites that header is
unknown. Fix: rightmost trusted entry, or `trusted_proxies` plus `RemoteAddr`. Effort S.

**RT-13 Block-list flush.** `Shop` comes from the request body and `/c` accepts `{"js":{"wd":true}}`. 250 junk
sessions pushed the real sid out of the 200-entry list; it also forces Admin API writes on the victim shop. Fix:
verify Origin against the shop, cap registrations per IP, raise the cap. Effort S-M.

**RT-14 Spoofed `/s`.** `noteProbeAt` runs for any `Shop` string. One spoofed session flipped `probe_not_running`
to `suspect`. Live: a session for `redteam-nonexistent.myshopify.com` was accepted and a signed token returned.
Fix: only note probes for shops in `shopsDB`. Effort S.

**RT-15 Wait-out-the-clock.** A valid token plus 2 hours gives `session_expired`, `unverified`. Tokens never
expire. Fix: persist a compact verdict per sid for 24-48 h, add an expiry to the token. Effort S.

**RT-16 Write amplification and memory.** `/b` and `/c` rewrite the whole client-controlled session (about 17 KB
per `/b`, 600/min per IP); `sessions.jsonl` is trimmed daily. RAM holds up to 100k sessions of about 48 KB; FIFO
eviction silently drops real shoppers. Not flood-tested live. Fix: whitelist and clamp keys, persist on change,
per-IP session cap. Effort S-M. (The server has 1 GB of RAM.)

**RT-17 Privacy and retention.** The 30-day purge keeps `{"tagged"}` and `{"acted"}` lines forever, including after
redact. `customers/redact` removes only the token's session, not the same visitor's other sessions. The
`data_request` handler claims no personal data is stored, but IP, UA and the persistent `_bsv` id are personal
data; the policy omits UA and the visitor id and says `blocked_sids` lives "at most six hours" while it is never
cleared. Fix: purge and redact handle mark lines and redact by VID; answer `data_request` honestly; update the
policy. Effort S-M.

**RT-18 `/app/` headers.** `GET /app/` returns 200 with no `frame-ancestors` CSP, HSTS or
`X-Content-Type-Options` (the page escapes dynamic strings). Fix: set per shop in `handleAppHome` or Caddy.
Effort S.

**RT-19 Public oracle and counters.** `/fp` is unlimited and returns the exact JA4 and SYN the detector scores;
`/healthz` shows live session count and uptime. Remove or key-gate both; rate-limit every route. Effort S.

**RT-20 Privacy networks.** Relay deletes all network evidence, Tor caps it at 30. Lists are IPv4-only and
`ipRanges.has` assumes non-overlapping ranges.

**RT-21 Checkout-click hijack.** `bs.js` swaps the click for `location.href`. Re-dispatch the original click
instead. Effort S.

**RT-22 Lifecycle residue.** `syncShopMeta` returns early without a token, leaving stale metafields; plan cache is
10 minutes; hold shops are not reconciled hourly, only live-block shops. No path found where a Free shop gets live
action.

**RT-23 Hardening nits.** No webhook-id dedupe or replay window; proxy signature ignores `timestamp` and
concatenates pairs with no delimiter; `landing_site` logged with `%v` (use `%q`); the `bench` attribute is
settable on any store.

**RT-24 Caddy catch-all.** `/debug/*`, `/bench/verdicts` and `/healthz` on :443 all return 200 `ok` from Caddy. The
internal views are not exposed, but monitors see green on any path.

**RT-25 Controls that held.** `/app/api/*` with no or bad bearer: 401. `/wh/*` with no, wrong or empty-key HMAC:
401. `/proxy/*` with no or bad signature: 401. `/bench/verdicts` and `/debug/*` on :8443: 404. Malformed input to
`/c` and `/b` handled. JWT checks signature, `aud`, `exp`/`nbf`, `dest`. No SSRF. Plan gating re-checked at action
time; the Function is fail-open.

**RT-26 Cart API bots exempt through the /cart/ prefix.** Found by the e2e matrix (bot-api-direct-cart,
bot-api-burst). `offsiteEntry` treated any landing path starting with `/cart/` as an email/ad permalink, so a bot whose
first request was `/cart/add.js` (or `update`, `change`, `clear`, with or without `.js`) got `unverified` with
`no_token_offsite_entry:/cart/add.js?...` for a single cart and for a burst of six, and was never judged. Fix:
`isCartPermalink` accepts only `/cart/<variant>:<qty>[,...]` on the parsed path; cart API paths fall through to the
tokenless branch (probe-health guard, then `suspect` / `no_browser_token` and the burst rules; never tagged, never
block-eligible).

## Browser scenarios proposed for the e2e harness (E = result today, D = result it should give)

1. curl_cffi protocol bot (scripted `/s`, `/p`, solved challenge, canned `/c` and `/b`, token via Cart API). E `human`, D at least `suspect`. Variants: no pings; `/bn` laundering.
2. cart-permalink: permalink entry, `/?x=/checkouts/` entry, Storefront API cart with a channel `source_name`. E `unverified`.
3. token-drop: visible webdriver with `_bs` cleared via `/cart/update.js`, live block on. E not blocked.
4. fast-checkout: load, add, checkout in under 8 s with live block. E passes.
5. stealth-chrome: undetected-chromedriver or nodriver, `webdriver` deleted, CDP trap bypassed. E `human` unless behaviour trips.
6. cdp-human-paths: Bezier moves via CDP, at least 40 moves. E `suspect` (`no_hardware_coalescing`, one kind); under 40 moves or OS-level input: `human`.
7. residential-nearby: proxy leg under 30 ms. E no RTT gap. Far proxy (over 80 ms): `proxy_rtt_gap`, network only, `suspect`.
8. relay-hide: Private Relay or Tor Browser automation. E network evidence ignored or capped.
9. worker-parity: stealth plugin patching both page and worker (E no mismatch). Patching only the page, or an honest privacy extension, gives block-eligible `bot` (RT-06).
10. honest-busy-store: 8 real Chrome profiles on distinct IPs in 10 minutes, then one on a throttled CPU. E `bot` (RT-01).
11. honest-script-blocked: uBlock or Brave Shields blocking `*.sslip.io`, 3 purchases in 10 minutes. E the third is `bot` and tagged.
12. honest-custom-domain: a real browser on a non-`myshopify.com` storefront. E no token.
13. honest-shared-ip: a bot hits `/t/x` from a shared IP, then a real shopper buys on it. E `bot [HARD:honeypot_ip]`.
14. expired-token: tag a cart, wait 2h05, check out. E `unverified`.
15. token-implant: a webdriver session's `_bs` placed in a second browser's cart, Pro hold. E order held.
16. multi-tab-honest: 4 tabs and 3 sequential carts. Expect no `token_reused_on_3_carts`.
