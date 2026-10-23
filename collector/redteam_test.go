package main

// Red-team proof-of-concept tests. Each test asserts the DESIRED behaviour, so a FAILING test is a confirmed flaw.
// Gated: the normal `go test ./...` skips them. Run: cd collector && REDTEAM=1 go test -run RedTeam ./...
// See bench/redteam/FINDINGS.md for the finding each test backs (RT-xx ids in the test names).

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
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

func skipRT(t *testing.T) {
	t.Helper()
	if os.Getenv("REDTEAM") == "" {
		t.Skip("red-team proof of concept; set REDTEAM=1")
	}
}

func rtCheckout(t *testing.T, topic, shop string, id int, cart, landing, source string, attrs map[string]string) checkoutLog {
	t.Helper()
	na := []map[string]string{}
	for k, v := range attrs {
		na = append(na, map[string]string{"name": k, "value": v})
	}
	body, _ := json.Marshal(map[string]any{"id": id, "cart_token": cart, "landing_site": landing, "source_name": source,
		"note_attributes": na, "line_items": []map[string]any{{"variant_id": 4242}}, "name": "#" + strconv.Itoa(id)})
	postWebhook(t, topic, shop, string(body))
	return checkouts[len(checkouts)-1]
}

// RT-01: an attacker controls the query string of the page they land on, and the exemption uses Contains().
func TestRedTeamLandingSiteQueryEvadesTokenlessVerdict(t *testing.T) {
	skipRT(t)
	setup(t, "free")
	shop := "lp.myshopify.com"
	noteProbeAt(shop, time.Now())
	rtCheckout(t, "checkouts/create", shop, 1, "c1", "/", "web", nil)
	rtCheckout(t, "checkouts/create", shop, 2, "c2", "/", "web", nil)
	control := rtCheckout(t, "checkouts/create", shop, 3, "c3", "/", "web", nil)
	if control.Verdict != "bot" {
		t.Fatalf("control should burst to bot, got %s", control.Verdict)
	}
	evader := rtCheckout(t, "checkouts/create", shop, 4, "c4", "/?x=/checkouts/", "web", nil)
	if evader.Verdict == "unverified" {
		t.Fatalf("a tokenless checkout became 'unverified' just by adding ?x=/checkouts/ to the entry URL: %v", evader.Reasons)
	}
}

// RT-02: /cart/<variant>:1 permalinks and any non-web source_name are never judged, so bots simply enter that way.
func TestRedTeamOffsiteEntryIsAFreePass(t *testing.T) {
	skipRT(t)
	for name, c := range map[string][2]string{"cart-permalink": {"/cart/4242:1", "web"}, "storefront-api-source": {"/", "580111"}} {
		t.Run(name, func(t *testing.T) {
			setup(t, "free")
			shop := "off.myshopify.com"
			noteProbeAt(shop, time.Now())
			for i := 1; i <= 4; i++ { // a burst of tokenless checkouts, the textbook cart-API bot pattern
				cl := rtCheckout(t, "checkouts/create", shop, i, "c"+strconv.Itoa(i), c[0], c[1], nil)
				if i == 4 && cl.Verdict == "unverified" {
					t.Fatalf("4 tokenless checkouts in a row via %s were never judged: %v", name, cl.Reasons)
				}
			}
		})
	}
}

// RT-03: a valid token whose page session aged out (2h) is simply 'unverified'. Wait out the clock = never labelled.
func TestRedTeamExpiredSessionTokenIsAFreePass(t *testing.T) {
	skipRT(t)
	setup(t, "free")
	shop := "exp.myshopify.com"
	s := &Session{SID: randHex(12), VID: "v", Shop: shop, Created: time.Now().Add(-3 * time.Hour), IP: "198.51.100.5", UA: macChrome}
	tok := signToken(s.SID, shop) // session is NOT in the store: it was pruned after 2h
	cl := rtCheckout(t, "checkouts/create", shop, 1, "c1", "/", "web", map[string]string{"_bs": tok})
	if cl.Verdict == "unverified" && cl.Reasons[0] == "session_expired" {
		t.Fatalf("a bot that holds its cart for >2h is never evaluated: %v", cl.Reasons)
	}
}

// RT-04: /bn is unauthenticated, not shop-scoped, and an empty variant matches any checkout. One good session
// can be re-used as the 'identity' of unlimited tokenless checkouts (evasion) and of someone else's checkout (framing).
func TestRedTeamBuyNowIntentReuseLaundersBotCheckouts(t *testing.T) {
	skipRT(t)
	setup(t, "free")
	shop := "bn.myshopify.com"
	noteProbeAt(shop, time.Now())
	good := human()
	good.Shop = shop
	store.put(good)
	humans := 0
	for i := 1; i <= 5; i++ { // five different carts, one session, no token on any of them
		w := httptest.NewRecorder()
		handleBuyNow(w, httptest.NewRequest("POST", "/bn?bench=redteam-bn", strings.NewReader(fmt.Sprintf(`{"sid":%q,"variant":""}`, good.SID))))
		if cl := rtCheckout(t, "checkouts/create", shop, i, "c"+strconv.Itoa(i), "/", "web", nil); cl.Verdict == "human" {
			humans++
		}
	}
	if humans >= 3 {
		t.Fatalf("%d/5 tokenless checkouts were labelled HUMAN by re-using one session through /bn (no per-session cap, unlike tokens)", humans)
	}
}

func TestRedTeamBuyNowIntentFramesOtherShopsShopper(t *testing.T) {
	skipRT(t)
	setup(t, "free")
	attackerShop, victimShop := "attacker.myshopify.com", "victim.myshopify.com"
	noteProbeAt(victimShop, time.Now())
	bad := human()
	bad.Shop = attackerShop
	bad.JS["wd"] = true // the attacker's own automation
	store.put(bad)
	w := httptest.NewRecorder()
	handleBuyNow(w, httptest.NewRequest("POST", "/bn", strings.NewReader(fmt.Sprintf(`{"sid":%q,"variant":""}`, bad.SID))))
	cl := rtCheckout(t, "checkouts/create", victimShop, 1, "victim-cart", "/", "web", nil) // an innocent tokenless shopper
	if cl.Verdict == "bot" || contains(cl.Reasons, "linked_buy_now_intent") {
		t.Fatalf("victim shop's checkout inherited another shop's bot session: %s %v", cl.Verdict, cl.Reasons)
	}
}

// RT-05: honeypot_ip is HARD proof for every session from that address for an hour, and anyone can hit /t/.
func TestRedTeamTrappedSharedIPLabelsInnocentShoppersBot(t *testing.T) {
	skipRT(t)
	setup(t, "free")
	store.mu.Lock()
	store.trapIPs = map[string]time.Time{}
	store.mu.Unlock()
	req := httptest.NewRequest("GET", "/t/x?bench=redteam-trap", nil)
	req.RemoteAddr = "203.0.113.7:5555" // same address as human(): a CGNAT / office / VPN exit shared with real shoppers
	handleTrap(httptest.NewRecorder(), req)
	s := human()
	store.sessions = map[string]*Session{s.SID: s}
	score(s)
	if s.Verdict == "bot" {
		t.Fatalf("an otherwise perfect shopper is 'bot' because someone else touched /t/ from the same IP: %v", s.Reasons)
	}
}

// RT-06: handleProxy trusts the FIRST X-Forwarded-For entry, which the original client can set.
func TestRedTeamProxyTrapUsesClientSuppliedXFF(t *testing.T) {
	skipRT(t)
	setup(t, "free")
	store.mu.Lock()
	store.trapIPs = map[string]time.Time{}
	store.mu.Unlock()
	q := url.Values{"shop": {"x.myshopify.com"}, "timestamp": {"1"}}
	mac := hmac.New(sha256.New, []byte("test-secret"))
	mac.Write([]byte("shop=x.myshopify.comtimestamp=1"))
	q.Set("signature", hex.EncodeToString(mac.Sum(nil)))
	req := httptest.NewRequest("GET", "/proxy/t/x?"+q.Encode(), nil)
	req.Header.Set("X-Forwarded-For", "198.51.100.77, 192.0.2.1") // first value: attacker-chosen victim IP; last: what the proxy chain appended
	handleProxy(httptest.NewRecorder(), req)
	if store.trapped("198.51.100.77") {
		t.Fatal("an arbitrary victim IP was trapped through a validly signed proxy request carrying a forged X-Forwarded-For")
	}
}

var (
	rtBox  = regexp.MustCompile(`box-sizing:(content|border)-box;display:block;width:(\d+)px;padding:(\d+)px;border:(\d+)px solid #000;margin-left:calc\((\d+)px \+ (\d+)%\);transform:scale\(([0-9.]+)\)'.*?\*4\)\*(\d+)\+\w+\.offsetWidth\*(\d+)\+`)
	rtSalt = regexp.MustCompile(`\^(\d+)\)>>>0`)
)

// rtSolve answers the layout challenge with arithmetic only: no browser, no layout engine.
func rtSolve(src string) string {
	total := 0
	for _, m := range rtBox.FindAllStringSubmatch(src, -1) {
		w, p, b, mpx, mpc := atoi(m[2]), atoi(m[3]), atoi(m[4]), atoi(m[5]), atoi(m[6])
		scale, _ := strconv.ParseFloat(m[7], 64)
		k1, k2 := atoi(m[8]), atoi(m[9])
		ow := w
		if m[1] == "content" {
			ow = w + 2*p + 2*b
		}
		total += int(float64(ow)*scale*4)*k1 + ow*k2 + mpx + mpc*400/100
	}
	salt := atoi(rtSalt.FindStringSubmatch(src)[1])
	return fmt.Sprint(uint32(total ^ salt))
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

// RT-07: the 'needs a real layout engine' challenge is plain arithmetic once you read the generated source.
func TestRedTeamLayoutChallengeSolvableWithoutBrowser(t *testing.T) {
	skipRT(t)
	solved := 0
	const n = 200
	for i := 0; i < n; i++ {
		src, ans := newChallenge()
		if rtSolve(src) == ans {
			solved++
		}
	}
	if solved > 0 {
		t.Fatalf("regex+arithmetic solver answered %d/%d challenges correctly without any browser", solved, n)
	}
}

// RT-08: junk bot sessions that name the victim shop push the one real bot sid out of the 200-entry block list.
func TestRedTeamBlockListFlushedByJunkSessions(t *testing.T) {
	skipRT(t)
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

// RT-09: privacy/UA/timezone extensions patch the main world only; the worker keeps the truth. That is 'HARD' and
// block-eligible, so a real shopper can be held or stopped at checkout in live mode.
func TestRedTeamWorkerMismatchFromExtensionIsBlockEligible(t *testing.T) {
	skipRT(t)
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

// RT-10: ad-blockers / script-blocking privacy modes are common; three of those shoppers within 10 minutes on a
// busy shop get the 3rd (a real, paid order) labelled bot and tagged botsense:bot.
func TestRedTeamTokenlessRealShoppersBurstToBot(t *testing.T) {
	skipRT(t)
	setup(t, "free")
	shop := "busy.myshopify.com"
	noteProbeAt(shop, time.Now())
	addShop(shop, shopRec{TagOrders: true})
	var tagged []string
	sendTagMutation = func(_, _, gid, verdict string) bool { tagged = append(tagged, gid+"="+verdict); return true }
	rtCheckout(t, "checkouts/create", shop, 1, "ca", "/", "web", nil)
	rtCheckout(t, "checkouts/create", shop, 2, "cb", "/", "web", nil)
	order := rtCheckout(t, "orders/create", shop, 3, "cc", "/", "web", nil)
	if order.Verdict == "bot" {
		t.Fatalf("a paying shopper with the probe blocked was labelled bot purely by arrival rate: %v tags=%v", order.Reasons, tagged)
	}
}

// RT-11: an attacker can make a shop look 'probe running' (so tokenless checkouts are judged) by minting a session for it.
func TestRedTeamSpoofedSessionTurnsOnTokenlessJudgement(t *testing.T) {
	skipRT(t)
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

// RT-12: any valid-signature token can be put on any cart; the first cart it is seen on is accepted, so a bot token
// attached to somebody else's order holds THEIR order in live mode (needs a way to set a cart attribute remotely).
func TestRedTeamTokenNotBoundToCartOwner(t *testing.T) {
	skipRT(t)
	setup(t, "pro")
	shop := "bind.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeHold, Shadow: fbool(false)})
	holds := 0
	adminGQL = func(_, _, q string, _ map[string]any) (map[string]any, error) {
		if strings.Contains(q, "fulfillmentOrderHold") {
			holds++
		}
		return map[string]any{"order": map[string]any{"fulfillmentOrders": map[string]any{"nodes": []any{map[string]any{
			"id": "gid://shopify/FulfillmentOrder/1", "status": "OPEN", "supportedActions": []any{map[string]any{"action": "HOLD"}}}}}}}, nil
	}
	sendTagMutation = func(string, string, string, string) bool { return true }
	atk := human()
	atk.Shop, atk.IP = shop, "198.51.100.200" // attacker's own session, own IP
	atk.JS["wd"] = true
	store.put(atk)
	tok := signToken(atk.SID, shop)
	// victim: different IP, different cart; the only link is the attribute value the attacker managed to plant
	rtCheckout(t, "orders/create", shop, 77, "victim-cart", "/", "web", map[string]string{"_bs": tok})
	if holds > 0 {
		t.Fatalf("the victim's order was held (%d holds) on the strength of a token minted by a different client/IP", holds)
	}
}

// RT-13: every /b and /c rewrites the whole session (up to ~48 KB) to sessions.jsonl; 600 and 300 per minute per IP.
func TestRedTeamBehaviorEndpointWriteAmplification(t *testing.T) {
	skipRT(t)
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

// RT-14: the 30-day purge keeps {"acted":...} and {"tagged":...} lines forever (they parse as Session with empty SID),
// and customers/redact leaves other sessions of the same visitor (IP, UA, fingerprint) behind.
func TestRedTeamRetentionPurgeMissesMarkLines(t *testing.T) {
	skipRT(t)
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

func TestRedTeamCustomerRedactLeavesSiblingSessions(t *testing.T) {
	skipRT(t)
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

// RT-15: sorted keys / helper used by findings; keeps `sort` import honest and documents block-eligible reasons.
func TestRedTeamBlockEligibleReasonsInventory(t *testing.T) {
	skipRT(t)
	var got []string
	for _, r := range []string{"HARD:webdriver", "HARD:ua_headless", "HARD:dead_center_mouse_clicks", "HARD:visit_dead_center_mouse_clicks",
		"HARD:challenge_wrong", "HARD:token_reused_on_3_carts", "HARD:worker_mismatch_tz", "HARD:js_ua_ne_header_ua", "HARD:honeypot_ip"} {
		if strongReason(r) {
			got = append(got, r)
		}
	}
	sort.Strings(got)
	// Desired: only proofs an honest browser can never produce. worker_mismatch_* and token_reused are producible
	// by extensions / multi-tab carts, so they should not be in the set that triggers hold/block.
	for _, r := range got {
		if strings.HasPrefix(r, "HARD:worker_mismatch_") || strings.HasPrefix(r, "HARD:token_reused_on_") {
			t.Errorf("%s is block-eligible but can occur for honest shoppers", r)
		}
	}
}

// RT-16: same_stack counts distinct IPs per (JA4 | SYN opts | UA) across ALL shops. With a frozen Chrome UA those three
// are identical for most of the web, so ordinary traffic (or 6 attacker proxies) makes every Chrome shopper 'reputation'.
func TestRedTeamSameStackReputationHitsOrdinaryChromeTraffic(t *testing.T) {
	skipRT(t)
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

var _ = http.StatusOK
