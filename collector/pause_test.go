package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPausedShopIgnoresWebhooks(t *testing.T) {
	setup(t, "pro")
	const shop, other = "paused.myshopify.com", "live.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeHold, Shadow: fbool(false), Paused: true})
	addShop(other, shopRec{TagOrders: true})
	tags, holds := 0, 0
	sendTagMutation = func(_, _, _, _ string) bool { tags++; return true }
	adminGQL = func(_, _, q string, _ map[string]any) (map[string]any, error) {
		if strings.Contains(q, "fulfillmentOrderHold") {
			holds++
		}
		return map[string]any{}, nil
	}
	send := func(domain string) int {
		body := `{"id":5,"name":"#1","cart_token":"c1","note_attributes":[]}`
		mac := hmac.New(sha256.New, []byte("test-secret"))
		mac.Write([]byte(body))
		r := httptest.NewRequest("POST", "/wh/orders", strings.NewReader(body))
		r.Header.Set("X-Shopify-Hmac-Sha256", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
		r.Header.Set("X-Shopify-Topic", "orders/create")
		r.Header.Set("X-Shopify-Shop-Domain", domain)
		r.Header.Set("X-Shopify-Webhook-Id", "wh-"+domain)
		w := httptest.NewRecorder()
		handleWebhook(w, r)
		return w.Code
	}
	if c := send(shop); c != 200 {
		t.Fatalf("paused webhook: %d", c)
	}
	store.mu.Lock()
	n := len(checkouts)
	store.mu.Unlock()
	if n != 0 || tags != 0 || holds != 0 {
		t.Fatalf("paused shop was processed: logs=%d tags=%d holds=%d", n, tags, holds)
	}
	if c := send(other); c != 200 {
		t.Fatalf("other shop: %d", c)
	}
	store.mu.Lock()
	n = len(checkouts)
	store.mu.Unlock()
	if n != 1 {
		t.Fatalf("other shop must still be processed, logs=%d", n)
	}
}

func TestPausedStartCreatesNoSession(t *testing.T) {
	setup(t, "free")
	addShop("paused.myshopify.com", shopRec{TagOrders: true, Paused: true})
	addShop("live.myshopify.com", shopRec{TagOrders: true})
	start := func(shop string) map[string]any {
		r := httptest.NewRequest("POST", "/s", strings.NewReader(`{"shop":"`+shop+`","path":"/"}`))
		w := httptest.NewRecorder()
		handleStart(w, r)
		var out map[string]any
		json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	out := start("paused.myshopify.com")
	if out["paused"] != true || out["sid"] != nil {
		t.Fatalf("paused /s: %v", out)
	}
	store.mu.Lock()
	n := len(store.sessions)
	store.mu.Unlock()
	if n != 0 {
		t.Fatalf("paused shop created %d sessions", n)
	}
	if out := start("live.myshopify.com"); out["sid"] == nil || out["paused"] != nil {
		t.Fatalf("live shop /s: %v", out)
	}
}

func TestPausedSyncWritesOffAndDeletesValidation(t *testing.T) {
	setup(t, "pro")
	const shop = "pz.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeBlock, Shadow: fbool(false), Paused: true})
	exists, deleted, mode := true, 0, ""
	adminGQL = func(_, _, q string, vars map[string]any) (map[string]any, error) {
		switch {
		case strings.Contains(q, "shop { id }"):
			return map[string]any{"shop": map[string]any{"id": "gid://shopify/Shop/1"}}, nil
		case strings.Contains(q, "metafieldsSet"):
			for _, m := range vars["m"].([]map[string]string) {
				if m["key"] == "mode" {
					mode = m["value"]
				}
			}
		case strings.Contains(q, "validations(first"):
			if exists {
				return map[string]any{"validations": map[string]any{"nodes": []any{map[string]any{"id": "gid://shopify/Validation/1", "title": validationTitle}}}}, nil
			}
			return map[string]any{"validations": map[string]any{"nodes": []any{}}}, nil
		case strings.Contains(q, "validationDelete"):
			deleted++
			exists = false
		}
		return map[string]any{}, nil
	}
	syncShopMeta(shop, "")
	if mode != "off" || deleted != 1 {
		t.Fatalf("paused sync: mode=%q deleted=%d", mode, deleted)
	}
	if effectiveMode(shop) != modeLabel || liveBlock(shop) {
		t.Fatal("paused shop must not act")
	}
	registerBlock(shop, "sid1") // still callable, but live blocking is off so nothing is ever registered by the scorer
}

func TestPauseToggleOnFreeAndUnpauseRestores(t *testing.T) {
	plan := setup(t, "pro")
	const shop = "toggle.myshopify.com"
	addShop(shop, shopRec{TagOrders: false, Mode: modeHold, Shadow: fbool(false)})
	mode := ""
	adminGQL = func(_, _, q string, vars map[string]any) (map[string]any, error) {
		switch {
		case strings.Contains(q, "shop { id }"):
			return map[string]any{"shop": map[string]any{"id": "gid://shopify/Shop/1"}}, nil
		case strings.Contains(q, "metafieldsSet"):
			for _, m := range vars["m"].([]map[string]string) {
				if m["key"] == "mode" {
					mode = m["value"]
				}
			}
		case strings.Contains(q, "validations(first"):
			return map[string]any{"validations": map[string]any{"nodes": []any{}}}, nil
		}
		return map[string]any{}, nil
	}
	if w := settingsReq(t, shop, "POST", `{"paused":true}`); w.Code != 204 {
		t.Fatalf("pause: %d", w.Code)
	}
	if mode != "off" || !shopPaused(shop) {
		t.Fatalf("after pause mode=%q paused=%v", mode, shopPaused(shop))
	}
	var got map[string]any
	json.Unmarshal(settingsReq(t, shop, "GET", "").Body.Bytes(), &got)
	if got["paused"] != true || got["mode"] != "hold" {
		t.Fatalf("GET while paused keeps the saved mode: %v", got)
	}
	if s := buildSummary(shop); !s.Paused || s.Headline != "BotSense is paused" || s.Mode != modeHold {
		t.Fatalf("summary: %+v", s)
	}
	// Free plan can pause and unpause: never 403.
	*plan = "free"
	if w := settingsReq(t, shop, "POST", `{"paused":false}`); w.Code != 204 {
		t.Fatalf("unpause on free: %d", w.Code)
	}
	if w := settingsReq(t, shop, "POST", `{"paused":true}`); w.Code != 204 {
		t.Fatalf("pause on free: %d", w.Code)
	}
	*plan = "pro"
	settingsReq(t, shop, "POST", `{"paused":false}`)
	r := shopGet(shop)
	if r.Paused || r.Mode != modeHold || r.Shadow == nil || *r.Shadow || r.TagOrders {
		t.Fatalf("unpause must restore saved settings: %+v", r)
	}
	if mode != "hold" && mode != "off" { // hold acts on orders; the checkout Function stays idle
		t.Fatalf("mode after unpause: %q", mode)
	}
	if effectiveMode(shop) != modeHold {
		t.Fatal("saved mode not restored")
	}
}

func TestPausedOnlyRequestLeavesSettingsUntouched(t *testing.T) {
	setup(t, "pro")
	const shop = "keep.myshopify.com"
	addShop(shop, shopRec{TagOrders: false, Mode: modeHold, Shadow: fbool(true)})
	adminGQL = func(_, _, q string, _ map[string]any) (map[string]any, error) {
		if strings.Contains(q, "shop { id }") {
			return map[string]any{"shop": map[string]any{"id": "gid://shopify/Shop/1"}}, nil
		}
		if strings.Contains(q, "validations(first") {
			return map[string]any{"validations": map[string]any{"nodes": []any{}}}, nil
		}
		return map[string]any{}, nil
	}
	for _, body := range []string{`{"paused":true}`, `{"paused":false}`, `{"paused":true}`, `{"paused":false}`} {
		if w := settingsReq(t, shop, "POST", body); w.Code != 204 {
			t.Fatalf("%s: %d", body, w.Code)
		}
		r := shopGet(shop)
		if r.Mode != modeHold || r.Shadow == nil || !*r.Shadow || r.TagOrders {
			t.Fatalf("%s changed saved settings: %+v", body, r)
		}
	}
	// While paused, a stray mode or preview change is refused and nothing is saved.
	settingsReq(t, shop, "POST", `{"paused":true}`)
	for _, body := range []string{`{"mode":"label"}`, `{"shadow":false}`, `{"mode":"block","shadow":false}`} {
		if w := settingsReq(t, shop, "POST", body); w.Code != 409 {
			t.Fatalf("%s while paused: %d", body, w.Code)
		}
	}
	if r := shopGet(shop); r.Mode != modeHold || !*r.Shadow {
		t.Fatalf("stray change got through: %+v", r)
	}
	// Unpausing and changing settings in one request is still allowed.
	if w := settingsReq(t, shop, "POST", `{"paused":false,"mode":"label"}`); w.Code != 204 || shopGet(shop).Mode != modeLabel {
		t.Fatalf("unpause with change: %d", w.Code)
	}
}

func TestPageSavesOnlyWhatTheMerchantChanged(t *testing.T) {
	r := httptest.NewRequest("GET", "/app", nil)
	w := httptest.NewRecorder()
	handleAppHome(w, r)
	page := w.Body.String()
	for _, want := range []string{"save({ paused: true }", "save({ paused: false }"} {
		if !strings.Contains(page, want) {
			t.Fatalf("page is missing %q", want)
		}
	}
	// Pause and unpause never carry mode or shadow, and rendering never saves.
	for _, bad := range []string{"paused: true, mode", "paused: false, mode", "mode: cur.mode", "shadow: cur.shadow"} {
		if strings.Contains(page, bad) {
			t.Fatalf("page must not send %q", bad)
		}
	}
	if strings.Contains(page, "<dialog") {
		t.Fatal("confirmations use s-modal, not a native dialog")
	}
}

func TestPreviousPeriodCounts(t *testing.T) {
	const shop = "prev.myshopify.com"
	now := time.Now()
	store.mu.Lock()
	checkouts = []checkoutLog{
		{At: now.Add(-9 * 24 * time.Hour), Topic: "orders/create", ID: 1, Shop: shop, Verdict: "bot"},
		{At: now.Add(-9*24*time.Hour + time.Hour), Topic: "orders/updated", ID: 1, Shop: shop, Verdict: "bot"},
		{At: now.Add(-10 * 24 * time.Hour), Topic: "orders/create", ID: 2, Shop: shop, Verdict: "bot"},
		{At: now.Add(-11 * 24 * time.Hour), Topic: "customers/create", ID: 3, Shop: shop, Verdict: "bot"},
		{At: now.Add(-9 * 24 * time.Hour), Topic: "orders/create", ID: 4, Shop: shop, Verdict: "suspect"},
		{At: now.Add(-9 * 24 * time.Hour), Topic: "checkouts/create", Shop: shop, Verdict: "bot"},
		{At: now.Add(-20 * 24 * time.Hour), Topic: "orders/create", ID: 5, Shop: shop, Verdict: "bot"},
		{At: now.Add(-9 * 24 * time.Hour), Topic: "orders/create", ID: 6, Shop: "other.myshopify.com", Verdict: "bot"},
		{At: now.Add(-time.Hour), Topic: "orders/create", ID: 7, Shop: shop, Verdict: "bot"},
	}
	store.mu.Unlock()
	s := buildSummary(shop)
	if s.PrevBotOrders != 2 || s.PrevFakeSignups != 1 || s.BotOrders != 1 {
		t.Fatalf("prev orders=%d signups=%d current orders=%d", s.PrevBotOrders, s.PrevFakeSignups, s.BotOrders)
	}
	if z := buildSummary("none.myshopify.com"); z.PrevBotOrders != 0 || z.PrevFakeSignups != 0 {
		t.Fatalf("zero state: %+v", z)
	}
}

func TestNotSureNeverActs(t *testing.T) {
	// The page says Not sure visitors are never held or blocked: actions need a bot verdict with proof.
	if blockEligible([]string{"software_gl", "no_browser_token"}) || blockEligible(nil) {
		t.Fatal("weak evidence must never be eligible to act")
	}
	r := httptest.NewRequest("GET", "/app", nil)
	w := httptest.NewRecorder()
	handleAppHome(w, r)
	if !strings.Contains(w.Body.String(), "BotSense never holds or blocks them") {
		t.Fatal("not-sure wording missing")
	}
}
