package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func signSessionToken(t *testing.T, aud, dest string, exp, nbf int64, key string) string {
	t.Helper()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	claims, _ := json.Marshal(map[string]any{"aud": aud, "dest": dest, "exp": exp, "nbf": nbf})
	payload := base64.RawURLEncoding.EncodeToString(claims)
	signed := header + "." + payload
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(signed))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return signed + "." + sig
}

func TestVerifySessionTokenValid(t *testing.T) {
	os.Setenv("SHOPIFY_SECRET", "test-secret")
	now := time.Now().Unix()
	tok := signSessionToken(t, clientID, "https://shop1.myshopify.com", now+60, now-60, "test-secret")
	shop, ok := verifySessionToken(tok)
	if !ok || shop != "shop1.myshopify.com" {
		t.Fatalf("got shop=%q ok=%v", shop, ok)
	}
}

func TestVerifySessionTokenWrongAud(t *testing.T) {
	os.Setenv("SHOPIFY_SECRET", "test-secret")
	now := time.Now().Unix()
	tok := signSessionToken(t, "someone-else", "https://shop1.myshopify.com", now+60, now-60, "test-secret")
	if _, ok := verifySessionToken(tok); ok {
		t.Fatal("wrong aud accepted")
	}
}

func TestVerifySessionTokenExpired(t *testing.T) {
	os.Setenv("SHOPIFY_SECRET", "test-secret")
	now := time.Now().Unix()
	tok := signSessionToken(t, clientID, "https://shop1.myshopify.com", now-10, now-120, "test-secret")
	if _, ok := verifySessionToken(tok); ok {
		t.Fatal("expired token accepted")
	}
}

func TestVerifySessionTokenBadSignature(t *testing.T) {
	os.Setenv("SHOPIFY_SECRET", "test-secret")
	now := time.Now().Unix()
	tok := signSessionToken(t, clientID, "https://shop1.myshopify.com", now+60, now-60, "wrong-secret")
	if _, ok := verifySessionToken(tok); ok {
		t.Fatal("bad signature accepted")
	}
}

func TestSummaryScopedToShop(t *testing.T) {
	store.mu.Lock()
	checkouts = []checkoutLog{
		{At: time.Now(), Topic: "orders/create", ID: 1, Shop: "shop1.myshopify.com", Verdict: "bot", Reasons: []string{"no_browser_token"}},
		{At: time.Now(), Topic: "orders/create", ID: 2, Shop: "shop2.myshopify.com", Verdict: "bot", Reasons: []string{"no_browser_token"}},
		{At: time.Now(), Topic: "checkouts/create", ID: 3, Shop: "shop1.myshopify.com", Verdict: "human"},
	}
	store.mu.Unlock()
	s := buildSummary("shop1.myshopify.com")
	if s.Bot != 1 || s.Human != 1 {
		t.Fatalf("shop1 summary leaked other shop's data: %+v", s)
	}
	for _, f := range s.Flagged {
		if f.Verdict == "bot" && len(s.Flagged) != 1 {
			t.Fatalf("expected exactly one flagged item for shop1, got %d", len(s.Flagged))
		}
	}
	if s.Total != 2 || s.BotsByDay[6] != 1 || s.LastAt == nil || len(s.TopReasons) != 1 || s.TopReasons[0].Count != 1 {
		t.Fatalf("shop1 presentation fields wrong: %+v", s)
	}
	s2 := buildSummary("shop2.myshopify.com")
	if s2.Bot != 1 || s2.Human != 0 {
		t.Fatalf("shop2 summary wrong: %+v", s2)
	}
}

func TestFlaggedScopedToShopGroupedAndPaged(t *testing.T) {
	now := time.Now()
	var logs []checkoutLog
	// 45 separate shop1 bots, 20 min apart (oldest first, as the log is stored).
	for i := 44; i >= 0; i-- {
		logs = append(logs, checkoutLog{At: now.Add(-time.Duration(i+1) * 20 * time.Minute), Topic: "orders/create", ID: 1000 + i,
			Shop: "shop1.myshopify.com", Valid: true, SID: fmt.Sprintf("s%d", i), Verdict: "bot", Reasons: []string{"webdriver"}})
	}
	// A tokenless burst of 3 checkouts within 10 minutes, newest of all.
	for i := 3; i >= 1; i-- {
		logs = append(logs, checkoutLog{At: now.Add(-time.Duration(i) * time.Minute), Topic: "checkouts/create", Shop: "shop1.myshopify.com",
			Verdict: "bot", Reasons: []string{"no_browser_token"}})
	}
	logs = append(logs, checkoutLog{At: now, Topic: "orders/create", ID: 9999, Shop: "shop2.myshopify.com", Verdict: "bot"})
	store.mu.Lock()
	checkouts = logs
	store.mu.Unlock()

	p1 := listFlagged("shop1.myshopify.com", "all", 7, "", "")
	if len(p1.Items) != flaggedPageSize || p1.NextCursor == "" {
		t.Fatalf("page 1: %d rows, cursor %q", len(p1.Items), p1.NextCursor)
	}
	if p1.Items[0].Count != 3 || p1.Items[0].Group != "burst" || len(p1.Items[0].Items) != 3 {
		t.Fatalf("burst not grouped: %+v", p1.Items[0])
	}
	if p1.Counts["bot"] != 48 {
		t.Fatalf("counts: %+v", p1.Counts)
	}
	seen := 0
	for cur := p1.NextCursor; cur != ""; {
		p := listFlagged("shop1.myshopify.com", "all", 7, "", cur)
		for _, r := range p.Items {
			if idStr(r.ID) == "9999" {
				t.Fatal("other shop's item leaked")
			}
		}
		seen += len(p.Items)
		cur = p.NextCursor
	}
	if seen != 46-flaggedPageSize { // 46 rows total (1 burst + 45 singles)
		t.Fatalf("expected %d rows after page 1, got %d", 46-flaggedPageSize, seen)
	}
	if q := listFlagged("shop1.myshopify.com", "all", 7, "1003", ""); len(q.Items) != 1 || idStr(q.Items[0].ID) != "1003" {
		t.Fatalf("search by order number: %+v", q.Items)
	}
	if s := listFlagged("shop1.myshopify.com", "suspect", 7, "", ""); len(s.Items) != 0 {
		t.Fatalf("suspect filter returned bots: %+v", s.Items)
	}
	for _, r := range listFlagged("shop2.myshopify.com", "all", 7, "", "").Items {
		if idStr(r.ID) != "9999" {
			t.Fatalf("shop2 saw shop1 item: %+v", r)
		}
	}
}

func TestMarkTagged(t *testing.T) {
	at := time.Now()
	store.mu.Lock()
	checkouts = []checkoutLog{
		{At: at, Topic: "orders/create", ID: 7, Shop: "shop1.myshopify.com", Verdict: "bot"},
		{At: at, Topic: "orders/create", ID: 7, Shop: "shop2.myshopify.com", Verdict: "bot"},
	}
	store.mu.Unlock()
	markTagged("shop1.myshopify.com", at, 7)
	if !checkouts[0].Tagged || checkouts[1].Tagged {
		t.Fatalf("markTagged hit the wrong entry: %+v", checkouts)
	}
	if !listFlagged("shop1.myshopify.com", "bot", 7, "", "").Items[0].Tagged {
		t.Fatal("tagged flag not surfaced in the list")
	}
}

func TestComplianceShopRedactDeletesEverything(t *testing.T) {
	dir := t.TempDir()
	os.Setenv("BS_DATA", dir)
	f, err := os.OpenFile(dir+"/sessions.jsonl", os.O_CREATE|os.O_RDWR, 0o640)
	if err != nil {
		t.Fatal(err)
	}
	old := store.log
	store.log = f
	defer func() { store.log = old }()

	sessA := &Session{SID: "a1", Shop: "redact-me.myshopify.com", Created: time.Now()}
	sessB := &Session{SID: "b1", Shop: "keep-me.myshopify.com", Created: time.Now()}
	store.mu.Lock()
	store.sessions = map[string]*Session{"a1": sessA, "b1": sessB}
	store.order = []string{"a1", "b1"}
	checkouts = []checkoutLog{
		{At: time.Now(), Topic: "orders/create", ID: 1, Shop: "redact-me.myshopify.com", Verdict: "bot"},
		{At: time.Now(), Topic: "orders/create", ID: 2, Shop: "keep-me.myshopify.com", Verdict: "human"},
	}
	store.mu.Unlock()
	store.persist(sessA)
	store.persist(sessB)
	ab, _ := json.Marshal(checkouts[0])
	store.log.Write(append([]byte(`{"checkout":`), append(ab, '}', '\n')...))

	shopsDB.mu.Lock()
	shopsDB.m = map[string]*shopRec{"redact-me.myshopify.com": {Token: "x"}}
	shopsDB.path = dir + "/shops.json"
	shopsDB.mu.Unlock()

	redactShop("redact-me.myshopify.com")

	store.mu.Lock()
	if _, ok := store.sessions["a1"]; ok {
		t.Fatal("redacted shop's session still in memory")
	}
	if _, ok := store.sessions["b1"]; !ok {
		t.Fatal("other shop's session was deleted")
	}
	for _, c := range checkouts {
		if c.Shop == "redact-me.myshopify.com" {
			t.Fatal("redacted shop's checkout still in memory")
		}
	}
	store.mu.Unlock()

	if r := shopGet("redact-me.myshopify.com"); r != nil {
		t.Fatal("redacted shop's record still in shops.json")
	}

	b, _ := os.ReadFile(dir + "/sessions.jsonl")
	if len(b) == 0 {
		t.Fatal("sessions.jsonl unexpectedly empty")
	}
	if strings.Contains(string(b), "redact-me") {
		t.Fatal("redacted shop's data still on disk")
	}
	if !strings.Contains(string(b), "keep-me") {
		t.Fatal("other shop's data was wiped from disk")
	}
}

// Real Shopify order ids are 13+ digits; they must match however they were stored.
func TestCustomerRedactDeletesOrderAndItsSession(t *testing.T) {
	dir := t.TempDir()
	os.Setenv("BS_DATA", dir)
	f, _ := os.OpenFile(dir+"/sessions.jsonl", os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o640)
	old := store.log
	store.log = f
	defer func() { store.log = old }()

	const shop = "s.myshopify.com"
	sess := &Session{SID: "sx", Shop: shop, IP: "203.0.113.9", Created: time.Now()}
	other := &Session{SID: "sy", Shop: shop, Created: time.Now()}
	store.mu.Lock()
	store.sessions = map[string]*Session{"sx": sess, "sy": other}
	store.order = []string{"sx", "sy"}
	checkouts = []checkoutLog{
		{At: time.Now(), Topic: "orders/create", ID: float64(6778361466070), Shop: shop, SID: "sx", Verdict: "suspect"},
		{At: time.Now(), Topic: "orders/create", ID: float64(1234567890123), Shop: shop, SID: "sy", Verdict: "human"},
	}
	store.mu.Unlock()
	store.persist(sess)
	store.persist(other)

	redactOrders(shop, []float64{6778361466070})

	if len(checkouts) != 1 || idStr(checkouts[0].ID) != "1234567890123" {
		t.Fatalf("wrong orders left: %+v", checkouts)
	}
	if _, ok := store.sessions["sx"]; ok {
		t.Fatal("redacted order's session still in memory")
	}
	b, _ := os.ReadFile(dir + "/sessions.jsonl")
	if strings.Contains(string(b), "203.0.113.9") || !strings.Contains(string(b), `"sid":"sy"`) {
		t.Fatalf("file not scrubbed correctly: %s", b)
	}
}

func TestResourceGIDKeepsLargeIDsIntact(t *testing.T) {
	if g := resourceGID("customers/create", float64(31324161212509)); g != "gid://shopify/Customer/31324161212509" {
		t.Fatal(g)
	}
	if g := resourceGID("orders/create", float64(6778361466070)); g != "gid://shopify/Order/6778361466070" {
		t.Fatal(g)
	}
}

// The dashboard's week/month views must survive a restart, including which items were tagged.
func TestReloadKeepsThirtyDaysOfVerdictsAndTaggedMarks(t *testing.T) {
	dir := t.TempDir()
	f, _ := os.OpenFile(dir+"/sessions.jsonl", os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o640)
	old := store.log
	store.log = f
	defer func() { store.log = old }()
	at := time.Now().Add(-5 * 24 * time.Hour).UTC().Truncate(time.Second)
	checkouts = []checkoutLog{{At: at, Topic: "orders/create", ID: float64(5180), Shop: "s.myshopify.com", Verdict: "bot"}}
	b, _ := json.Marshal(checkouts[0])
	f.Write(append([]byte(`{"checkout":`), append(b, '}', '\n')...))
	stale, _ := json.Marshal(checkoutLog{At: time.Now().AddDate(0, 0, -40), Topic: "orders/create", ID: float64(1), Shop: "s.myshopify.com"})
	f.Write(append([]byte(`{"checkout":`), append(stale, '}', '\n')...))
	markTagged("s.myshopify.com", at, float64(5180))

	checkouts = nil
	store.sessions = map[string]*Session{}
	store.reload(dir + "/sessions.jsonl")
	if len(checkouts) != 1 || !checkouts[0].Tagged {
		t.Fatalf("after reload want 1 tagged verdict from 5 days ago, got %+v", checkouts)
	}
}

func TestHeadlineText(t *testing.T) {
	cases := []struct {
		name                       string
		orders, signups, held      int
		mode                       string
		shadow, tagging, paused    bool
		wantHead, wantSupportParts string
	}{
		{"zero", 0, 0, 0, modeLabel, true, true, false, "No bot orders this week", "BotSense is checking every visit. Nothing needs your attention."},
		{"zero with signups", 0, 1, 0, modeLabel, true, true, false, "No bot orders this week", "It flagged 1 fake sign-up."},
		{"label singular", 1, 0, 0, modeLabel, true, true, false, "1 bot order flagged this week", "Each one is tagged in your orders so you can decide what to do."},
		{"label plural with signups", 4, 2, 0, modeLabel, true, true, false, "4 bot orders flagged this week", "BotSense also flagged 2 fake sign-ups."},
		{"label tagging off", 3, 0, 0, modeLabel, true, false, false, "3 bot orders flagged this week", "Each one is listed below so you can decide what to do."},
		{"hold live", 4, 0, 1, modeHold, false, true, false, "4 bot orders flagged, 1 held for you", "Held orders wait in your fulfillment queue until you release them."},
		{"hold live nothing held", 4, 0, 0, modeHold, false, true, false, "4 bot orders flagged this week", "Held orders wait in your fulfillment queue"},
		{"block live", 2, 0, 0, modeBlock, false, true, false, "2 bot orders flagged this week", "Held orders wait"},
		{"hold test mode", 4, 0, 0, modeHold, true, true, false, "4 bot orders flagged this week", "Preview mode is on: BotSense shows what it would hold or block, without doing it."},
		{"paused", 4, 2, 1, modeHold, false, true, true, "BotSense is paused", "Nothing is being checked or changed."},
	}
	for _, c := range cases {
		h, sup := headlineFor(c.orders, c.signups, c.mode, c.shadow, c.tagging, c.paused, c.held)
		if h != c.wantHead || !strings.Contains(sup, c.wantSupportParts) {
			t.Errorf("%s: got %q / %q", c.name, h, sup)
		}
	}
}

func TestSummaryMerchantFields(t *testing.T) {
	const shop = "shop1.myshopify.com"
	now := time.Now()
	store.mu.Lock()
	checkouts = []checkoutLog{
		{At: now.Add(-5 * time.Hour), Topic: "orders/create", ID: 1, Name: "#1001", Shop: shop, Verdict: "bot", Reasons: []string{"no_browser_token", "HARD:webdriver"}, Tagged: true},
		{At: now.Add(-4 * time.Hour), Topic: "orders/create", ID: 2, Name: "#1002", Shop: shop, Verdict: "suspect", Reasons: []string{"software_gl"}, Action: "would_hold"},
		{At: now.Add(-3 * time.Hour), Topic: "customers/create", ID: 3, Shop: shop, Verdict: "bot", Reasons: []string{"not_a_storefront_form"}},
		{At: now.Add(-2 * time.Hour), Topic: "orders/create", ID: 4, Name: "#1003", Shop: shop, Verdict: "bot", Reasons: []string{"webdriver"}, Action: "held"},
		{At: now.Add(-90 * time.Minute), Topic: "checkouts/create", Shop: shop, Verdict: "bot", CartToken: "never", Reasons: []string{"webdriver"}},
		{At: now.Add(-80 * time.Minute), Topic: "checkouts/create", Shop: shop, Verdict: "bot", CartToken: "ordered", Reasons: []string{"webdriver"}},
		{At: now.Add(-70 * time.Minute), Topic: "orders/create", ID: 5, Shop: shop, Verdict: "bot", CartToken: "ordered", Reasons: []string{"webdriver"}},
		{At: now.Add(-60 * time.Minute), Topic: "orders/create", ID: 6, Shop: shop, Verdict: "human"},
		{At: now, Topic: "orders/create", ID: 7, Name: "#9", Shop: "other.myshopify.com", Verdict: "bot"},
	}
	store.mu.Unlock()
	s := buildSummary(shop)
	if s.BotOrders != 3 || s.FakeSignups != 1 || s.TrafficBots != 1 {
		t.Fatalf("counts: orders=%d signups=%d traffic=%d", s.BotOrders, s.FakeSignups, s.TrafficBots)
	}
	if s.Headline != "3 bot orders flagged this week" || !strings.Contains(s.Support, "1 fake sign-up") {
		t.Fatalf("headline: %q", s.Headline)
	}
	// Orders and sign-ups only (never raw checkouts), newest first.
	if s.AttentionTotal != 5 || len(s.Attention) != 5 {
		t.Fatalf("attention: %+v", s.Attention)
	}
	for _, a := range s.Attention {
		if a.Kind != "order" && a.Kind != "signup" {
			t.Fatalf("raw visit in attention list: %+v", a)
		}
	}
	got := map[string]attentionItem{}
	for _, a := range s.Attention {
		got[idStr(a.ID)] = a
	}
	if a := got["1"]; a.Outcome != "tagged" || a.Did != "Tagged" || a.Reason != plainReason("webdriver") || a.Name != "#1001" {
		t.Fatalf("strongest reason / tagged: %+v", a)
	}
	if a := got["2"]; a.Verdict != "suspect" || a.Outcome != "would_hold" || a.Did != "Would hold (preview)" {
		t.Fatalf("test mode: %+v", a)
	}
	if a := got["3"]; a.Kind != "signup" || a.Name != "" || a.Outcome != "none" || a.Did != "No action" {
		t.Fatalf("sign-up: %+v", a)
	}
	if a := got["4"]; a.Outcome != "held" || a.Did != "Held for review" {
		t.Fatalf("held: %+v", a)
	}
	if !s.Attention[0].At.After(s.Attention[len(s.Attention)-1].At) {
		t.Fatal("attention not newest first")
	}
	if s2 := buildSummary("empty.myshopify.com"); s2.Headline != "No bot orders this week" || s2.Attention == nil || len(s2.Attention) != 0 {
		t.Fatalf("zero state: %+v", s2)
	}
}

func TestCaughtByDaySparkline(t *testing.T) {
	const shop = "shop1.myshopify.com"
	now := time.Now()
	store.mu.Lock()
	checkouts = []checkoutLog{
		{At: now.Add(-50 * time.Hour), Topic: "orders/create", ID: 1, Shop: shop, Verdict: "bot"},
		{At: now.Add(-49 * time.Hour), Topic: "customers/create", ID: 2, Shop: shop, Verdict: "bot"},
		{At: now.Add(-time.Hour), Topic: "orders/create", ID: 3, Shop: shop, Verdict: "bot"},
		{At: now.Add(-time.Hour), Topic: "orders/create", ID: 4, Shop: shop, Verdict: "suspect"},
		{At: now.Add(-time.Hour), Topic: "checkouts/create", Shop: shop, Verdict: "bot"},
		{At: now.Add(-time.Hour), Topic: "orders/create", ID: 5, Shop: "other.myshopify.com", Verdict: "bot"},
	}
	store.mu.Unlock()
	if got := buildSummary(shop).CaughtByDay; got != [7]int{0, 0, 0, 0, 2, 0, 1} {
		t.Fatalf("caught_by_day = %v", got)
	}
	b, _ := json.Marshal(buildSummary("none.myshopify.com"))
	if !strings.Contains(string(b), `"caught_by_day":[0,0,0,0,0,0,0]`) {
		t.Fatalf("zero state JSON: %s", b)
	}
}

func TestAttentionDedupesByResource(t *testing.T) {
	const shop = "shop1.myshopify.com"
	now := time.Now()
	store.mu.Lock()
	checkouts = []checkoutLog{
		{At: now.Add(-3 * time.Hour), Topic: "orders/create", ID: float64(11), Name: "#1001", Shop: shop, Verdict: "suspect", Reasons: []string{"software_gl"}},
		{At: now.Add(-2 * time.Hour), Topic: "orders/updated", ID: float64(11), Name: "#1001", Shop: shop, Verdict: "bot", Reasons: []string{"HARD:webdriver"}, Tagged: true},
		{At: now.Add(-1 * time.Hour), Topic: "orders/updated", ID: float64(11), Shop: shop, Verdict: "bot", Reasons: []string{"HARD:webdriver"}},
		{At: now.Add(-3 * time.Hour), Topic: "customers/create", ID: float64(21), Shop: shop, Verdict: "bot"},
		{At: now.Add(-2 * time.Hour), Topic: "customers/update", ID: float64(21), Shop: shop, Verdict: "bot"},
		{At: now.Add(-time.Hour), Topic: "orders/create", ID: float64(12), Shop: shop, Verdict: "bot", Action: "would_hold"},
	}
	store.mu.Unlock()
	s := buildSummary(shop)
	if s.AttentionTotal != 3 || len(s.Attention) != 3 || s.BotOrders != 2 || s.FakeSignups != 1 {
		t.Fatalf("dedupe: total=%d orders=%d signups=%d %+v", s.AttentionTotal, s.BotOrders, s.FakeSignups, s.Attention)
	}
	for _, a := range s.Attention {
		if idStr(a.ID) == "11" {
			if a.Verdict != "bot" || a.Outcome != "tagged" || a.Name != "#1001" || a.At.Before(now.Add(-70*time.Minute)) {
				t.Fatalf("merged row: %+v", a)
			}
		}
	}
}
