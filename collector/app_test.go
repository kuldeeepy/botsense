package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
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
	s2 := buildSummary("shop2.myshopify.com")
	if s2.Bot != 1 || s2.Human != 0 {
		t.Fatalf("shop2 summary wrong: %+v", s2)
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
