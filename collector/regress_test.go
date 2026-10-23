package main

// Regression tests for red-team findings that are now fixed (see bench/redteam/FINDINGS.md).
// Each started life as a gated TestRedTeam... proof of concept that failed.

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// RT-03: an attacker controls the query string of the page they land on, and the exemption uses Contains().
func TestRegressLandingSiteQueryEvadesTokenlessVerdict(t *testing.T) {
	setup(t, "free")
	shop := "lp.myshopify.com"
	noteProbeAt(shop, time.Now())
	rtCheckout(t, "checkouts/create", shop, 1, "c1", "/", "web", nil)
	rtCheckout(t, "checkouts/create", shop, 2, "c2", "/", "web", nil)
	control := rtCheckout(t, "checkouts/create", shop, 3, "c3", "/", "web", nil)
	if control.Verdict != "suspect" || !contains(control.Reasons, "no_browser_token") {
		t.Fatalf("control should burst to suspect, got %s %v", control.Verdict, control.Reasons)
	}
	evader := rtCheckout(t, "checkouts/create", shop, 4, "c4", "/?x=/checkouts/", "web", nil)
	if evader.Verdict == "unverified" {
		t.Fatalf("a tokenless checkout became 'unverified' just by adding ?x=/checkouts/ to the entry URL: %v", evader.Reasons)
	}
}

// RT-03: off-site entries (cart permalinks, non-web sources) stay unjudged, but a wave of 8+ on one shop in 10
// minutes labels the later ones "suspect" (never tagged, never an action).
func TestRegressOffsiteEntryBurstIsLabelled(t *testing.T) {
	for name, c := range map[string][2]string{"cart-permalink": {"/cart/4242:1", "web"}, "storefront-api-source": {"/", "580111"}, "full-url": {"https://off.myshopify.com/cart/4242:1?x=1", ""}} {
		t.Run(name, func(t *testing.T) {
			setup(t, "free")
			shop := "off.myshopify.com"
			noteProbeAt(shop, time.Now())
			addShop(shop, shopRec{TagOrders: true})
			tagged := 0
			sendTagMutation = func(string, string, string, string) bool { tagged++; return true }
			for i := 1; i <= 10; i++ {
				cl := rtCheckout(t, "checkouts/create", shop, i, "c"+strconv.Itoa(i), c[0], c[1], nil)
				want := "unverified"
				if i > 8 {
					want = "suspect"
				}
				if cl.Verdict != want {
					t.Fatalf("checkout %d: %s %v, want %s", i, cl.Verdict, cl.Reasons, want)
				}
				if i > 8 && !contains(cl.Reasons, "offsite_burst") {
					t.Fatalf("missing offsite_burst: %v", cl.Reasons)
				}
			}
			order := rtCheckout(t, "orders/create", shop, 11, "c11", c[0], c[1], nil)
			if order.Verdict != "suspect" || tagged != 0 || order.Tagged {
				t.Fatalf("off-site burst must not tag orders (%d tags)", tagged)
			}
		})
	}
}

// RT-03: only the parsed landing path decides; query strings and look-alike paths do not.
func TestRegressOffsiteEntryUsesParsedPath(t *testing.T) {
	for landing, want := range map[string]bool{"/cart/1:1": true, "/checkouts/abc": true, "https://s.com/cart/1:1?a=b": true,
		"/?x=/checkouts/": false, "/products/cart/x": false, "/?next=/cart/": false, "": false, "%zz": false} {
		if got := offsiteEntry(landing, "web"); got != want {
			t.Errorf("offsiteEntry(%q) = %v, want %v", landing, got, want)
		}
	}
	if !offsiteEntry("/", "580111") || offsiteEntry("/", "") || offsiteEntry("/", "web") {
		t.Error("source_name rule changed")
	}
}

// RT-15: a valid token whose page session aged out (2h) is simply 'unverified'. Wait out the clock = never labelled.
func TestRegressExpiredSessionTokenIsAFreePass(t *testing.T) {
	setup(t, "free")
	shop := "exp.myshopify.com"
	s := &Session{SID: randHex(12), VID: "v", Shop: shop, Created: time.Now().Add(-3 * time.Hour), IP: "198.51.100.5", UA: macChrome}
	s.JS, s.Collected = map[string]any{"wd": true}, true
	store.put(s)
	score(s) // the probe's own /c call scored this page while it was alive
	store.mu.Lock()
	delete(store.sessions, s.SID) // pruned after 2h
	store.mu.Unlock()
	tok := signToken(s.SID, shop)
	cl := rtCheckout(t, "checkouts/create", shop, 1, "c1", "/", "web", map[string]string{"_bs": tok})
	if cl.Verdict != "bot" || !contains(cl.Reasons, "session_expired") || !contains(cl.Reasons, "HARD:webdriver") {
		t.Fatalf("a bot that holds its cart for >2h must keep its verdict: %s %v", cl.Verdict, cl.Reasons)
	}
	// A session that was never scored stays plainly unverified, and an expired memo is not used.
	cl = rtCheckout(t, "checkouts/create", shop, 2, "c2", "/", "web", map[string]string{"_bs": signToken("neverseen", shop)})
	if cl.Verdict != "unverified" || cl.Reasons[0] != "session_expired" {
		t.Fatalf("%s %v", cl.Verdict, cl.Reasons)
	}
	store.mu.Lock()
	m := verdictMemos[s.SID]
	m.At = time.Now().Add(-49 * time.Hour)
	verdictMemos[s.SID] = m
	store.mu.Unlock()
	if cl = rtCheckout(t, "checkouts/create", shop, 3, "c3", "/", "web", map[string]string{"_bs": tok}); cl.Verdict != "unverified" {
		t.Fatalf("memo older than 48h must expire: %s", cl.Verdict)
	}
}

// RT-04/RT-10: /bn is unauthenticated, not shop-scoped, and an empty variant matches any checkout. One good session
// can be re-used as the 'identity' of unlimited tokenless checkouts (evasion) and of someone else's checkout (framing).
func TestRegressBuyNowIntentReuseLaundersBotCheckouts(t *testing.T) {
	setup(t, "free")
	shop := "bn.myshopify.com"
	noteProbeAt(shop, time.Now())
	good := human()
	good.Shop = shop
	store.put(good)
	humans := 0
	for i := 1; i <= 5; i++ { // five different carts, one session, no token on any of them
		w := httptest.NewRecorder()
		handleBuyNow(w, httptest.NewRequest("POST", "/bn?bench=redteam-bn", strings.NewReader(fmt.Sprintf(`{"sid":%q,"variant":"4242"}`, good.SID))))
		if cl := rtCheckout(t, "checkouts/create", shop, i, "c"+strconv.Itoa(i), "/", "web", nil); cl.Verdict == "human" {
			humans++
		}
	}
	if humans > 1 { // one intent per session per 3 minutes
		t.Fatalf("%d/5 tokenless checkouts were labelled HUMAN by re-using one session through /bn", humans)
	}
}

func TestRegressBuyNowIntentFramesOtherShopsShopper(t *testing.T) {
	setup(t, "free")
	attackerShop, victimShop := "attacker.myshopify.com", "victim.myshopify.com"
	noteProbeAt(victimShop, time.Now())
	bad := human()
	bad.Shop = attackerShop
	bad.JS["wd"] = true // the attacker's own automation
	store.put(bad)
	w := httptest.NewRecorder()
	handleBuyNow(w, httptest.NewRequest("POST", "/bn", strings.NewReader(fmt.Sprintf(`{"sid":%q,"variant":"4242"}`, bad.SID))))
	cl := rtCheckout(t, "checkouts/create", victimShop, 1, "victim-cart", "/", "web", nil) // an innocent tokenless shopper
	if cl.Verdict == "bot" || contains(cl.Reasons, "linked_buy_now_intent") {
		t.Fatalf("victim shop's checkout inherited another shop's bot session: %s %v", cl.Verdict, cl.Reasons)
	}
}

// RT-11: one /t/ hit from a shared address must not make every shopper there a bot; repeated hits still do.
func TestRegressTrappedSharedIPLabelsInnocentShoppersBot(t *testing.T) {
	setup(t, "free")
	store.mu.Lock()
	store.trapIPs = map[string][]time.Time{}
	store.mu.Unlock()
	hit := func() {
		req := httptest.NewRequest("GET", "/t/x?bench=redteam-trap", nil)
		req.RemoteAddr = "203.0.113.7:5555" // same address as human(): a CGNAT / office / VPN exit shared with real shoppers
		handleTrap(httptest.NewRecorder(), req)
	}
	for n := 1; n <= 4; n++ {
		hit()
		s := human()
		store.sessions = map[string]*Session{s.SID: s}
		score(s)
		if n < 3 && (s.Verdict != "human" || !strings.Contains(strings.Join(s.Reasons, " "), "reputation:honeypot_ip_")) {
			t.Fatalf("%d hit(s): want human with +20 reputation, got %s %v", n, s.Verdict, s.Reasons)
		}
		if n >= 3 && (s.Verdict != "bot" || !contains(s.Reasons, "HARD:honeypot_ip")) {
			t.Fatalf("%d hits: want HARD honeypot_ip, got %s %v", n, s.Verdict, s.Reasons)
		}
	}
	for i := 0; i < maxTrapIPs+50; i++ { // junk IPs cannot grow the map without bound
		store.trap(fmt.Sprintf("10.%d.%d.%d", i>>16, i>>8&255, i&255))
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if len(store.trapIPs) > maxTrapIPs {
		t.Fatalf("trap map grew to %d", len(store.trapIPs))
	}
}

// RT-12: handleProxy must use the entry our own proxy appended (the last), not one the client can set.
func proxyReq(ts int64, path string, xff string) *http.Request {
	tss := strconv.FormatInt(ts, 10)
	q := url.Values{"shop": {"x.myshopify.com"}, "timestamp": {tss}}
	mac := hmac.New(sha256.New, []byte("test-secret"))
	mac.Write([]byte("shop=x.myshopify.comtimestamp=" + tss))
	q.Set("signature", hex.EncodeToString(mac.Sum(nil)))
	req := httptest.NewRequest("GET", path+"?"+q.Encode(), nil)
	if xff != "" {
		req.Header.Set("X-Forwarded-For", xff)
	}
	return req
}

func TestRegressProxyTrapUsesRightmostXFF(t *testing.T) {
	setup(t, "free")
	store.mu.Lock()
	store.trapIPs = map[string][]time.Time{}
	store.mu.Unlock()
	handleProxy(httptest.NewRecorder(), proxyReq(time.Now().Unix(), "/proxy/t/x", "198.51.100.77, 192.0.2.1"))
	if store.trapped("198.51.100.77") != 0 {
		t.Fatal("client-supplied first X-Forwarded-For entry was trapped")
	}
	if store.trapped("192.0.2.1") != 1 {
		t.Fatal("the proxy-appended entry should be trapped")
	}
}

// RT-23: the app proxy signature is only good for 10 minutes around its timestamp.
func TestRegressProxyTimestampWindow(t *testing.T) {
	setup(t, "free")
	for name, c := range map[string]struct {
		ts   int64
		want int
	}{"fresh": {time.Now().Unix(), 404}, "old": {time.Now().Add(-11 * time.Minute).Unix(), 401}, "future": {time.Now().Add(11 * time.Minute).Unix(), 401},
		"edge": {time.Now().Add(-9 * time.Minute).Unix(), 404}} {
		w := httptest.NewRecorder()
		handleProxy(w, proxyReq(c.ts, "/proxy/x", ""))
		if w.Code != c.want {
			t.Errorf("%s: %d, want %d", name, w.Code, c.want)
		}
	}
	// signed, but no timestamp at all
	mac := hmac.New(sha256.New, []byte("test-secret"))
	mac.Write([]byte("shop=x.myshopify.com"))
	w := httptest.NewRecorder()
	handleProxy(w, httptest.NewRequest("GET", "/proxy/x?shop=x.myshopify.com&signature="+hex.EncodeToString(mac.Sum(nil)), nil))
	if w.Code != 401 {
		t.Errorf("missing timestamp: %d", w.Code)
	}
}

// RT-13: junk bot sessions that name the victim shop push the one real bot sid out of the 200-entry block list.
func TestRegressBlockListFlushedByJunkSessions(t *testing.T) {
	setup(t, "pro")
	shop := "flush.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeBlock, Shadow: fbool(false)})
	registerBlock(shop, "realbotsid")
	for i := 0; i < 250; i++ { // each is one POST /s + one POST /c with {"js":{"wd":true}} from the attacker
		hs := httptest.NewRecorder()
		handleStart(hs, httptest.NewRequest("POST", "/s?bench=redteam-flush", strings.NewReader(fmt.Sprintf(`{"shop":%q,"vid":"j%d"}`, shop, i))))
		var out struct{ SID string }
		json.Unmarshal(hs.Body.Bytes(), &out)
		hc := httptest.NewRecorder()
		handleCollect(hc, httptest.NewRequest("POST", "/c", strings.NewReader(fmt.Sprintf(`{"sid":%q,"v":2,"cr":"x","js":{"wd":true}}`, out.SID))))
	}
	blockMu.Lock()
	defer blockMu.Unlock()
	for _, e := range blocked[shop].list {
		if e.SID == "realbotsid" {
			return
		}
	}
	t.Fatalf("real bot sid was evicted from the block list by %d attacker-made junk entries (list len %d)", 250, len(blocked[shop].list))
}

// RT-06: privacy/UA/timezone extensions patch the main world only; the worker keeps the truth. That is 'HARD' and
// block-eligible, so a real shopper can be held or stopped at checkout in live mode.
func TestRegressWorkerMismatchFromExtensionIsBlockEligible(t *testing.T) {
	setup(t, "pro")
	for _, k := range []string{"tz", "gl", "lang"} {
		s := human()
		m := map[string]any{}
		for kk, v := range s.JS["w"].(map[string]any) {
			m[kk] = v
		}
		m[k] = "spoofed-by-privacy-extension"
		s.JS["m"] = m
		store.sessions = map[string]*Session{s.SID: s}
		_, v, reasons := checkoutScore(s)
		if v == "bot" && blockEligible(reasons) {
			t.Errorf("main-vs-worker %q mismatch alone makes a real shopper block-eligible: %v", k, reasons)
		}
	}
}

// RT-07: ad-blockers / script-blocking privacy modes are common; three of those shoppers within 10 minutes on a
// busy shop get the 3rd (a real, paid order) labelled bot and tagged botsense:bot.
func TestRegressTokenlessRealShoppersBurstToBot(t *testing.T) {
	setup(t, "free")
	shop := "busy.myshopify.com"
	noteProbeAt(shop, time.Now())
	addShop(shop, shopRec{TagOrders: true})
	var tagged []string
	sendTagMutation = func(_, _, gid, verdict string) bool { tagged = append(tagged, gid+"="+verdict); return true }
	rtCheckout(t, "checkouts/create", shop, 1, "ca", "/", "web", nil)
	rtCheckout(t, "checkouts/create", shop, 2, "cb", "/", "web", nil)
	order := rtCheckout(t, "orders/create", shop, 3, "cc", "/", "web", nil)
	if order.Verdict != "suspect" || !contains(order.Reasons, "no_browser_token") || !contains(order.Reasons, "tokenless_burst_3_in_10m") {
		t.Fatalf("a tokenless burst must cap at suspect with its reasons kept: %s %v", order.Verdict, order.Reasons)
	}
	if len(tagged) != 0 || order.Tagged {
		t.Fatalf("an order whose only evidence is a missing token must not be tagged: tags=%v", tagged)
	}
	if !taggable("bot", []string{"HARD:webdriver"}) || !taggable("suspect", []string{"no_browser_token", "network:x(+30)"}) ||
		taggable("human", []string{"quirk:x"}) || taggable("suspect", []string{"no_browser_token"}) || taggable("unverified", []string{"HARD:webdriver"}) {
		t.Fatal("taggable rules")
	}
}

// RT-14: an attacker can make a shop look 'probe running' (so tokenless checkouts are judged) by minting a session for it.
func TestRegressSpoofedSessionTurnsOnTokenlessJudgement(t *testing.T) {
	setup(t, "free")
	victim := "no-embed.myshopify.com" // merchant never enabled the embed: probe_not_running must protect their shoppers
	cl := rtCheckout(t, "checkouts/create", victim, 1, "c1", "/", "web", nil)
	if cl.Verdict != "unverified" {
		t.Fatalf("control: %v", cl)
	}
	hs := httptest.NewRecorder()
	handleStart(hs, httptest.NewRequest("POST", "/s?bench=redteam-spoof", strings.NewReader(fmt.Sprintf(`{"shop":%q}`, victim))))
	cl = rtCheckout(t, "checkouts/create", victim, 2, "c2", "/", "web", nil)
	if cl.Verdict != "unverified" {
		t.Fatalf("one unauthenticated POST /s naming the shop flipped it to %q (%v)", cl.Verdict, cl.Reasons)
	}
}

// RT-16: every /b and /c rewrites the whole session (up to ~48 KB) to sessions.jsonl; 600 and 300 per minute per IP.
func TestRegressBehaviorEndpointWriteAmplification(t *testing.T) {
	setup(t, "free")
	dir := t.TempDir()
	f, err := os.OpenFile(filepath.Join(dir, "sessions.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	old := store.log
	store.log = f
	defer func() { store.log = old; f.Close() }()
	s := human()
	store.put(s)
	pad := map[string]any{}
	for i := 0; i < 400; i++ {
		pad[fmt.Sprintf("k%03d", i)] = strings.Repeat("x", 30)
	}
	body, _ := json.Marshal(map[string]any{"sid": s.SID, "b": pad})
	for i := 0; i < 10; i++ {
		handleBehavior(httptest.NewRecorder(), httptest.NewRequest("POST", "/b", strings.NewReader(string(body))))
	}
	st, _ := f.Stat()
	if per := st.Size() / 10; per > 4096 {
		t.Fatalf("each /b call persisted ~%d bytes (client-controlled map, no schema/size cap): 600/min/IP = %d MB/min/IP", per, per*600>>20)
	}
}

// RT-17: the 30-day purge keeps {"acted":...} and {"tagged":...} lines forever (they parse as Session with empty SID),
// and customers/redact leaves other sessions of the same visitor (IP, UA, fingerprint) behind.
func TestRegressRetentionPurgeMissesMarkLines(t *testing.T) {
	setup(t, "free")
	dir := t.TempDir()
	os.Setenv("BS_DATA", dir)
	defer os.Unsetenv("BS_DATA")
	path := filepath.Join(dir, "sessions.jsonl")
	old := time.Now().AddDate(0, 0, -45).UTC().Format(time.RFC3339Nano)
	lines := []string{
		`{"sid":"oldsession","created":"` + old + `","ip":"198.51.100.1"}`,
		`{"tagged":{"shop":"p.myshopify.com","at":"` + old + `","id":"555"}}`,
		`{"acted":{"shop":"p.myshopify.com","at":"` + old + `","id":"555","action":"held"}}`,
	}
	os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
	f, _ := os.OpenFile(path, os.O_RDWR|os.O_APPEND, 0o600)
	oldLog := store.log
	store.log = f
	defer func() { store.log = oldLog; f.Close() }()
	cut := time.Now().AddDate(0, 0, -30)
	rewriteSessionsFile(func(s *Session) bool { return s.Created.Before(cut) }, func(c checkoutLog) bool { return c.At.Before(cut) })
	b, _ := os.ReadFile(path)
	if strings.Contains(string(b), "555") {
		t.Fatalf("45-day-old shop/order-id marks survive the daily purge:\n%s", b)
	}
}

func TestRegressCustomerRedactLeavesSiblingSessions(t *testing.T) {
	setup(t, "free")
	shop := "red.myshopify.com"
	a, b := human(), human()
	a.Shop, b.Shop, b.VID = shop, shop, a.VID // second page view of the same visitor, never linked to the order
	store.put(a)
	store.put(b)
	noteProbeAt(shop, time.Now())
	rtCheckout(t, "orders/create", shop, 900, "c1", "/", "web", map[string]string{"_bs": signToken(a.SID, shop)})
	redactOrders(shop, []float64{900})
	if store.get(b.SID) != nil {
		t.Fatal("customers/redact deleted only the token's session; the same visitor's other sessions (IP/UA/fingerprint) remain")
	}
}

// RT-06: one worker_mismatch, token_reuse or dead-centre proof is not enough to hold or block; two different
// ones, or one of the three things no honest browser produces, are.
func TestRegressBlockEligibleNeedsTwoOfTheWeakerProofs(t *testing.T) {
	for _, r := range []string{"HARD:token_reused_on_3_carts", "HARD:worker_mismatch_tz", "HARD:dead_center_mouse_clicks", "HARD:visit_dead_center_mouse_clicks"} {
		if blockEligible([]string{r}) || blockEligible([]string{r, "network:x(+30)", r}) {
			t.Errorf("%s alone must not be block-eligible", r)
		}
	}
	if !blockEligible([]string{"HARD:worker_mismatch_tz", "HARD:dead_center_mouse_clicks"}) ||
		!blockEligible([]string{"HARD:token_reused_on_3_carts", "HARD:worker_mismatch_ua,tz"}) {
		t.Error("two different strong reasons should be eligible")
	}
	for _, r := range []string{"HARD:webdriver", "HARD:ua_headless", "HARD:challenge_wrong"} {
		if !blockEligible([]string{r}) {
			t.Errorf("%s alone should be eligible", r)
		}
	}
}

// RT-01: same_stack counts distinct IPs per (JA4 | SYN opts | UA) across ALL shops. With a frozen Chrome UA those three
// are identical for most of the web, so ordinary traffic (or 6 attacker proxies) makes every Chrome shopper 'reputation'.
func TestRegressSameStackReputationHitsOrdinaryChromeTraffic(t *testing.T) {
	setup(t, "free")
	var cur *Session
	for i := 0; i < 8; i++ { // 8 unrelated visitors, any shop, same browser build and OS, 10-minute window
		cur = human()
		cur.IP = fmt.Sprintf("203.0.113.%d", 10+i)
		cur.VID = randHex(6)
		store.put(cur)
	}
	_, v, reasons := checkoutScore(cur)
	if v != "human" {
		t.Errorf("8 ordinary Chrome visitors in 10 minutes made the 8th %q: %v", v, reasons)
	}
	// and with one more independent weak kind (a slow phone that fails the PoW budget: 'device' +40) it becomes BOT
	cur2 := human()
	cur2.IP, cur2.VID, cur2.PowOK = "203.0.113.99", randHex(6), false
	store.put(cur2)
	if _, v, reasons = checkoutScore(cur2); v == "bot" {
		t.Fatalf("a real shopper on a slow device is 'bot' just because the site is busy: %v", reasons)
	}
}

// RT-01: reputation is scoped to one shop and can never be a strong kind on its own.
func TestRegressReputationIsPerShopAndNeverStrongAlone(t *testing.T) {
	setup(t, "free")
	other := "other.myshopify.com"
	var cur *Session
	for i := 0; i < 40; i++ { // a busy other shop: same stack, many IPs, and one IP with huge velocity
		o := human()
		o.Shop, o.IP, o.VID = other, fmt.Sprintf("198.51.100.%d", i), randHex(6)
		if i >= 8 {
			o.IP = "203.0.113.7"
		}
		store.put(o)
	}
	cur = human()
	cur.Shop = "mine.myshopify.com"
	store.put(cur)
	if _, v, why := checkoutScore(cur); v != "human" || strings.Contains(strings.Join(why, " "), "reputation") {
		t.Fatalf("another shop's traffic leaked into this shop's score: %s %v", v, why)
	}
	e := newEvidence()
	e.add("reputation", 60, "x")
	if _, v := e.verdict(); v != "human" {
		t.Fatalf("reputation alone: %s", v)
	}
	e.add("device", 40, "bad_pow")
	if sc, v := e.verdict(); v != "suspect" || sc < 69 && sc < 29+40 {
		t.Fatalf("reputation + one other kind: %d %s", sc, v)
	}
	e.add("network", 45, "tls")
	if _, v := e.verdict(); v != "bot" {
		t.Fatalf("reputation + two strong kinds: %s", v)
	}
}

// RT-08 CORS, RT-18 headers, RT-19 healthz and /fp, RT-14 probe health, RT-13 block cap, RT-23 dedupe.
func TestRegressCORSEchoesAnyHTTPSOrigin(t *testing.T) {
	setup(t, "free")
	os.Unsetenv("BS_ORIGINS")
	h := cors(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	for o, want := range map[string]string{"https://shop.example-merchant.com": "https://shop.example-merchant.com", "https://a.myshopify.com": "https://a.myshopify.com",
		"http://shop.example.com": "", "null": "", "": ""} {
		req := httptest.NewRequest("OPTIONS", "/s", nil)
		if o != "" {
			req.Header.Set("Origin", o)
		}
		w := httptest.NewRecorder()
		h(w, req)
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != want {
			t.Errorf("Origin %q: allow-origin %q, want %q", o, got, want)
		}
		if want != "" && w.Header().Get("Vary") != "Origin" {
			t.Errorf("Origin %q: missing Vary", o)
		}
	}
}

func TestRegressAppHomeSecurityHeaders(t *testing.T) {
	w := httptest.NewRecorder()
	handleAppHome(w, httptest.NewRequest("GET", "/app/", nil))
	for k, want := range map[string]string{
		"Content-Security-Policy":   "frame-ancestors https://admin.shopify.com https://*.myshopify.com",
		"Strict-Transport-Security": "max-age=31536000", "X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer"} {
		if got := w.Header().Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
}

func TestRegressHealthzHidesInternals(t *testing.T) {
	os.Setenv("BS_CERT", "/nonexistent")
	w := httptest.NewRecorder()
	handleHealthz(w, httptest.NewRequest("GET", "/healthz", nil))
	var out map[string]any
	json.Unmarshal(w.Body.Bytes(), &out)
	if _, ok := out["cert_days_left"]; !ok || len(out) != 1 {
		t.Fatalf("healthz must expose only cert_days_left: %v", out)
	}
}

func TestRegressDebugKeyGatesFP(t *testing.T) {
	os.Setenv("BS_DEBUG_KEY", "k3y")
	defer os.Unsetenv("BS_DEBUG_KEY")
	if debugOK(httptest.NewRequest("GET", "/fp", nil)) || debugOK(httptest.NewRequest("GET", "/fp?key=nope", nil)) || !debugOK(httptest.NewRequest("GET", "/fp?key=k3y", nil)) {
		t.Fatal("debug key check")
	}
	os.Unsetenv("BS_DEBUG_KEY")
	if debugOK(httptest.NewRequest("GET", "/fp?key=", nil)) {
		t.Fatal("an unset key must never match an empty one")
	}
}

// RT-14: only installed shops count as "probe running".
func TestRegressProbeHealthOnlyForInstalledShops(t *testing.T) {
	setup(t, "free")
	addShop("real.myshopify.com", shopRec{TagOrders: true})
	for _, shop := range []string{"real.myshopify.com", "ghost.myshopify.com"} {
		handleStart(httptest.NewRecorder(), httptest.NewRequest("POST", "/s", strings.NewReader(fmt.Sprintf(`{"shop":%q}`, shop))))
	}
	if !probeSeen("real.myshopify.com", time.Hour) || probeSeen("ghost.myshopify.com", time.Hour) {
		t.Fatal("probe health must follow installed shops only")
	}
}

// RT-13: one IP can register at most 5 sids an hour; other IPs are unaffected.
func TestRegressBlockRegistrationCappedPerIP(t *testing.T) {
	setup(t, "pro")
	shop := "cap.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeBlock, Shadow: fbool(false)})
	regIPs = map[string]*regCount{}
	reg := func(ip string, n int) {
		for i := 0; i < n; i++ {
			s := human()
			s.IP = ip
			store.put(s)
			registerBlock(shop, s.SID)
		}
	}
	reg("198.51.100.1", 20)
	reg("198.51.100.2", 1)
	blockMu.Lock()
	defer blockMu.Unlock()
	if n := len(blocked[shop].list); n != 6 {
		t.Fatalf("want 5 from the flooding IP + 1 from the other, got %d", n)
	}
}

// RT-15 helper: a duplicate Shopify delivery is answered 200 and not processed twice.
func TestRegressWebhookDedupeByID(t *testing.T) {
	setup(t, "free")
	hookMu.Lock()
	hookSeen = map[string]time.Time{}
	hookMu.Unlock()
	noteProbeAt("dup.myshopify.com", time.Now())
	post := func(id string) {
		req := signedWebhookReq(t, "checkouts/create", "dup.myshopify.com", []byte(`{"id":1,"cart_token":"c1"}`))
		req.Header.Set("X-Shopify-Webhook-Id", id)
		w := httptest.NewRecorder()
		handleWebhook(w, req)
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
	}
	post("w1")
	post("w1")
	post("w2")
	if len(checkouts) != 2 {
		t.Fatalf("want 2 processed deliveries, got %d", len(checkouts))
	}
	for i := 0; i < maxHookIDs+10; i++ {
		webhookSeen("x" + strconv.Itoa(i))
	}
	hookMu.Lock()
	n := len(hookSeen)
	hookMu.Unlock()
	if n > maxHookIDs {
		t.Fatalf("dedupe map unbounded: %d", n)
	}
}

// RT-04/RT-10: exact, shop-scoped intents with a per-session cap.
func TestRegressBuyNowIntentRules(t *testing.T) {
	setup(t, "free")
	shop, other := "a.myshopify.com", "b.myshopify.com"
	mk := func(shop string) *Session {
		s := human()
		s.Shop = shop
		store.put(s)
		return s
	}
	bn := func(sid, variant, origin string) {
		req := httptest.NewRequest("POST", "/bn", strings.NewReader(fmt.Sprintf(`{"sid":%q,"variant":%q}`, sid, variant)))
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		handleBuyNow(httptest.NewRecorder(), req)
	}
	s := mk(shop)
	bn(s.SID, "777", "")
	if matchIntent(other, []string{"777"}) != nil {
		t.Fatal("matched another shop")
	}
	if matchIntent(shop, []string{"778"}) != nil || matchIntent(shop, []string{""}) != nil {
		t.Fatal("matched a different or empty variant")
	}
	if got := matchIntent(shop, []string{"777"}); got != s {
		t.Fatal("exact same-shop variant should match")
	}
	if matchIntent(shop, []string{"777"}) != nil {
		t.Fatal("an intent is single use")
	}
	// empty variant is never stored
	s2 := mk(shop)
	bn(s2.SID, "", "")
	if matchIntent(shop, []string{"", "5"}) != nil {
		t.Fatal("empty variant stored")
	}
	// one session links to at most 3 checkouts, even with fresh intents
	s3 := mk(shop)
	linked := 0
	for i := 0; i < 6; i++ {
		store.mu.Lock()
		for _, in := range intents { // let the 3-minute rate limit pass so only the link cap is under test
			if in.SID == s3.SID {
				in.At = time.Now().Add(-4 * time.Minute)
			}
		}
		store.mu.Unlock()
		bn(s3.SID, "900", "")
		if matchIntent(shop, []string{"900"}) != nil {
			linked++
		}
	}
	if linked != 3 {
		t.Fatalf("session linked to %d checkouts, want 3", linked)
	}
	// a second intent inside 3 minutes is ignored
	s4 := mk(shop)
	bn(s4.SID, "11", "")
	bn(s4.SID, "12", "")
	if matchIntent(shop, []string{"12"}) != nil {
		t.Fatal("second intent within 3 minutes accepted")
	}
	// session without a shop falls back to the request Origin if it is a myshopify.com host
	s5 := human()
	store.put(s5)
	bn(s5.SID, "55", "https://evil.example.com")
	if matchIntent(shop, []string{"55"}) != nil {
		t.Fatal("non-shopify origin accepted")
	}
	bn(s5.SID, "55", "https://"+shop)
	if matchIntent(shop, []string{"55"}) != s5 {
		t.Fatal("origin fallback failed")
	}
}

// RT-16: /b and /c keep only the probe's known keys, clamp them, and skip the write when nothing changed.
func TestRegressSanitizersAndNoRewriteWhenUnchanged(t *testing.T) {
	setup(t, "free")
	b := sanitizeBehavior(map[string]any{"mv": 5e9, "cl": -4.0, "pt": "mouse-and-more", "fi": -1.0, "evil": "x", "tp": "str", "ivn": 3.0})
	if b["mv"] != 1e6 || b["cl"] != 0.0 || b["pt"] != "mouse-an" || b["fi"] != -1.0 || b["evil"] != nil || b["tp"] != nil || b["ivn"] != 3.0 {
		t.Fatalf("behaviour: %v", b)
	}
	long := strings.Repeat("a", 500)
	js := sanitizeJS(map[string]any{"wd": true, "gl": long, "extra": "x", "m": map[string]any{"ua": long, "tz": long, "junk": 1.0, "deep": map[string]any{}},
		"uad": map[string]any{"plat": "Mac", "mobile": false, "zz": 1.0}, "ch": map[string]any{"a": 1.0}, "ow": 800.0})
	m := js["m"].(map[string]any)
	if js["wd"] != true || len(js["gl"].(string)) != 200 || js["extra"] != nil || len(m["ua"].(string)) != 400 || len(m["tz"].(string)) != 200 ||
		m["junk"] != nil || m["deep"] != nil || js["ch"] != nil || js["ow"] != 800.0 || len(js["uad"].(map[string]any)) != 2 {
		t.Fatalf("js: %v", js)
	}
	dir := t.TempDir()
	f, err := os.OpenFile(filepath.Join(dir, "sessions.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	old := store.log
	store.log = f
	defer func() { store.log = old; f.Close() }()
	s := human()
	s.Behavior, s.JS = nil, nil
	store.put(s)
	body := fmt.Sprintf(`{"sid":%q,"b":{"mv":10,"cl":2}}`, s.SID)
	size := func() int64 { st, _ := f.Stat(); return st.Size() }
	handleBehavior(httptest.NewRecorder(), httptest.NewRequest("POST", "/b", strings.NewReader(body)))
	first := size()
	handleBehavior(httptest.NewRecorder(), httptest.NewRequest("POST", "/b", strings.NewReader(body)))
	if first == 0 || size() != first {
		t.Fatalf("an unchanged /b must not persist again (%d -> %d)", first, size())
	}
	cbody := fmt.Sprintf(`{"sid":%q,"v":2,"cr":"","js":{"wd":false,"cs":true}}`, s.SID)
	handleCollect(httptest.NewRecorder(), httptest.NewRequest("POST", "/c", strings.NewReader(cbody)))
	afterC := size()
	handleCollect(httptest.NewRecorder(), httptest.NewRequest("POST", "/c", strings.NewReader(cbody)))
	if afterC == first || size() != afterC {
		t.Fatalf("/c: first call must persist, an identical repeat must not (%d, %d, %d)", first, afterC, size())
	}
}

// RT-16: one address cannot hold more than 300 live sessions; it only ever evicts its own oldest.
func TestRegressPerIPSessionCap(t *testing.T) {
	setup(t, "free")
	victim := human()
	victim.IP = "198.51.100.9"
	store.put(victim)
	first := human()
	first.IP, first.Created = "203.0.113.50", time.Now().Add(-time.Hour)
	store.put(first)
	for i := 0; i < maxSessionsPerIP+20; i++ {
		s := human()
		s.IP = "203.0.113.50"
		store.put(s)
	}
	n := 0
	for _, s := range store.sessions {
		if s.IP == "203.0.113.50" {
			n++
		}
	}
	if n > maxSessionsPerIP || store.sessions[victim.SID] == nil || store.sessions[first.SID] != nil {
		t.Fatalf("per-IP cap: %d live, victim kept=%v, oldest evicted=%v", n, store.sessions[victim.SID] != nil, store.sessions[first.SID] == nil)
	}
}

// RT-17: purge and redact also remove tagged/acted marks; customers/redact removes sibling sessions; data_request is honest.
func TestRegressRetentionAndRedactMarks(t *testing.T) {
	setup(t, "free")
	dir := t.TempDir()
	os.Setenv("BS_DATA", dir)
	defer os.Unsetenv("BS_DATA")
	path := filepath.Join(dir, "sessions.jsonl")
	old := time.Now().AddDate(0, 0, -45).UTC().Format(time.RFC3339Nano)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	lines := []string{
		`{"sid":"oldsession","created":"` + old + `","ip":"198.51.100.1"}`,
		`{"tagged":{"shop":"p.myshopify.com","at":"` + old + `","id":"555"}}`,
		`{"acted":{"shop":"p.myshopify.com","at":"` + old + `","id":"555","action":"held"}}`,
		`{"tagged":{"shop":"p.myshopify.com","at":"` + now + `","id":"556"}}`,
		`{"acted":{"shop":"q.myshopify.com","at":"` + now + `","id":"557","action":"held"}}`,
	}
	write := func() {
		os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
	}
	write()
	f, _ := os.OpenFile(path, os.O_RDWR|os.O_APPEND, 0o600)
	oldLog := store.log
	store.log = f
	defer func() { store.log = oldLog; f.Close() }()
	cut := time.Now().AddDate(0, 0, -30)
	rewriteSessionsFile(func(s *Session) bool { return s.Created.Before(cut) }, func(c checkoutLog) bool { return c.At.Before(cut) })
	b, _ := os.ReadFile(path)
	if strings.Contains(string(b), "555") || strings.Contains(string(b), "oldsession") || !strings.Contains(string(b), "556") || !strings.Contains(string(b), "557") {
		t.Fatalf("purge should drop only the 45-day-old lines:\n%s", b)
	}
	// shop/redact removes that shop's marks and nothing else
	redactShop("p.myshopify.com")
	b, _ = os.ReadFile(path)
	if strings.Contains(string(b), "556") || !strings.Contains(string(b), "557") {
		t.Fatalf("shop redact marks:\n%s", b)
	}
	// customers/redact removes marks for the listed order only
	redactOrders("q.myshopify.com", []float64{557})
	b, _ = os.ReadFile(path)
	if strings.Contains(string(b), "557") {
		t.Fatalf("customer redact marks:\n%s", b)
	}
}

func TestRegressCustomerRedactRemovesSiblingSessionsEvenOnDisk(t *testing.T) {
	setup(t, "free")
	dir := t.TempDir()
	os.Setenv("BS_DATA", dir)
	defer os.Unsetenv("BS_DATA")
	path := filepath.Join(dir, "sessions.jsonl")
	sess := func(sid, vid string) string {
		b, _ := json.Marshal(&Session{SID: sid, VID: vid, Shop: "d.myshopify.com", Created: time.Now(), IP: "198.51.100.3"})
		return string(b)
	}
	os.WriteFile(path, []byte(sess("tok", "vis1")+"\n"+sess("sibling", "vis1")+"\n"+sess("other", "vis2")+"\n"), 0o600)
	f, _ := os.OpenFile(path, os.O_RDWR|os.O_APPEND, 0o600)
	oldLog := store.log
	store.log = f
	defer func() { store.log = oldLog; f.Close() }()
	// the token's session already left memory; only its checkout entry and the disk line remain
	checkouts = []checkoutLog{{Shop: "d.myshopify.com", ID: 31.0, SID: "tok", At: time.Now()}}
	store.mu.Lock()
	store.sessions["sibling"] = &Session{SID: "sibling", VID: "vis1"}
	store.sessions["other"] = &Session{SID: "other", VID: "vis2"}
	store.mu.Unlock()
	redactOrders("d.myshopify.com", []float64{31})
	b, _ := os.ReadFile(path)
	if strings.Contains(string(b), "vis1") || !strings.Contains(string(b), "vis2") || store.get("sibling") != nil || store.get("other") == nil {
		t.Fatalf("sibling sessions of the redacted visitor remain:\n%s", b)
	}
}

func TestRegressDataRequestIsHonest(t *testing.T) {
	req := signedWebhookReq(t, "customers/data_request", "d.myshopify.com", []byte(`{"shop_domain":"d.myshopify.com"}`))
	w := httptest.NewRecorder()
	handleCompliance(w, req)
	body := w.Body.String()
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	for _, want := range []string{"IP address", "user agent", "browser id", "30 days"} {
		if !strings.Contains(body, want) {
			t.Errorf("data_request response must mention %q: %s", want, body)
		}
	}
	if strings.Contains(strings.ToLower(body), "nothing to export") || strings.Contains(strings.ToLower(body), "no personal data") {
		t.Fatalf("data_request must not claim no data is held: %s", body)
	}
}

// RT-26: cart API endpoints are called by scripts; only /cart/<variant>:<qty>[,...] is an off-site permalink.
func TestRegressCartAPIIsNotAnOffsiteEntry(t *testing.T) {
	for landing, want := range map[string]bool{"/cart/123:1": true, "/cart/123:1,456:2?x=1": true, "https://s.com/cart/9:2": true,
		"/cart/add.js": false, "/cart/update.js?x=y": false, "/cart/change.js": false, "/cart/clear.js": false,
		"/cart/add": false, "/cart/update": false, "/cart/change": false, "/cart/clear": false,
		"/cart/": false, "/cart/1:1/x": false, "/cart/1:": false, "/cart/a:1": false} {
		if got := offsiteEntry(landing, "web"); got != want {
			t.Errorf("offsiteEntry(%q) = %v, want %v", landing, got, want)
		}
	}
	for _, landing := range []string{"/cart/123:1", "/cart/123:1,456:2?x=1"} {
		setup(t, "free")
		shop := "perm.myshopify.com"
		noteProbeAt(shop, time.Now())
		cl := rtCheckout(t, "checkouts/create", shop, 1, "c1", landing, "web", nil)
		if cl.Verdict != "unverified" || !strings.HasPrefix(cl.Reasons[0], "no_token_offsite_entry") {
			t.Errorf("%s: %s %v", landing, cl.Verdict, cl.Reasons)
		}
	}
	for _, landing := range []string{"/cart/add.js", "/cart/update.js?x=y", "/cart/add", "/cart/clear"} {
		t.Run(landing, func(t *testing.T) {
			setup(t, "free")
			shop := "api.myshopify.com"
			tagged := 0
			sendTagMutation = func(string, string, string, string) bool { tagged++; return true }
			cl := rtCheckout(t, "checkouts/create", shop, 1, "c1", landing, "web", nil)
			if cl.Verdict != "unverified" || len(cl.Reasons) != 1 || cl.Reasons[0] != "probe_not_running" {
				t.Fatalf("probe off: %s %v", cl.Verdict, cl.Reasons)
			}
			noteProbeAt(shop, time.Now())
			cl = rtCheckout(t, "checkouts/create", shop, 2, "c2", landing, "web", nil)
			if cl.Verdict != "suspect" || !contains(cl.Reasons, "no_browser_token") {
				t.Fatalf("probe on: %s %v", cl.Verdict, cl.Reasons)
			}
			if blockEligible(cl.Reasons) || taggable(cl.Verdict, cl.Reasons) || tagged != 0 || cl.Tagged {
				t.Fatalf("tokenless cart API entry must be neither block-eligible nor taggable: %v", cl.Reasons)
			}
		})
	}
	// A wave of 8 genuine permalinks is still the unchanged offsite_burst rule, and stays non-actionable.
	setup(t, "free")
	shop := "wave.myshopify.com"
	noteProbeAt(shop, time.Now())
	var cl checkoutLog
	for i := 1; i <= 10; i++ {
		cl = rtCheckout(t, "checkouts/create", shop, i, "w"+strconv.Itoa(i), "/cart/77:1", "web", nil)
	}
	if cl.Verdict != "suspect" || !contains(cl.Reasons, "offsite_burst") || blockEligible(cl.Reasons) || taggable(cl.Verdict, cl.Reasons) {
		t.Fatalf("permalink burst: %s %v", cl.Verdict, cl.Reasons)
	}
}
