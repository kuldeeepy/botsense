package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// setup isolates global state and makes background work synchronous; returns a plan setter.
func setup(t *testing.T, plan string) *string {
	t.Helper()
	os.Setenv("SHOPIFY_SECRET", "test-secret")
	os.Unsetenv("BS_DEV_STORES")
	secret = []byte("test-bs-secret")
	origPlan, origGQL, origAsync, origSend, origDelay := activePlanFn, adminGQL, goAsync, sendTagMutation, holdRetryDelay
	p := plan
	activePlanFn = func(string) string { return p }
	goAsync = func(f func()) { f() }
	holdRetryDelay = 0
	store.mu.Lock()
	checkouts = nil
	store.sessions, store.order = map[string]*Session{}, nil
	store.mu.Unlock()
	probeMu.Lock()
	probeLast = map[string]time.Time{}
	probeMu.Unlock()
	blockMu.Lock()
	blocked = map[string]*blockState{}
	blockMu.Unlock()
	heldMu.Lock()
	heldOrders = map[string]time.Time{}
	heldMu.Unlock()
	t.Cleanup(func() {
		activePlanFn, adminGQL, goAsync, sendTagMutation, holdRetryDelay = origPlan, origGQL, origAsync, origSend, origDelay
		shopsDB.mu.Lock()
		shopsDB.m = map[string]*shopRec{}
		shopsDB.mu.Unlock()
	})
	return &p
}

func addShop(shop string, r shopRec) {
	shopsDB.mu.Lock()
	shopsDB.m[shop] = &r
	shopsDB.mu.Unlock()
	shopSetToken(shop, "fake-offline-token")
}

func fbool(b bool) *bool { return &b }

func TestEffectiveModeAndShadowDefaults(t *testing.T) {
	plan := setup(t, "free")
	shop := "mode.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeBlock, Shadow: fbool(false)})
	if m := effectiveMode(shop); m != modeLabel {
		t.Fatalf("free must be label whatever was saved, got %s", m)
	}
	*plan = "pro"
	if m := effectiveMode(shop); m != modeBlock {
		t.Fatalf("pro saved block, got %s", m)
	}
	shopSetPrevention(shop, ptr("bogus"), nil) // corrupt stored value falls back to label
	if m := effectiveMode(shop); m != modeLabel {
		t.Fatalf("unknown stored mode must be label, got %s", m)
	}
	if !shadowOn("unknown.myshopify.com") {
		t.Fatal("unknown shop must default to shadow")
	}
	addShop("new.myshopify.com", shopRec{TagOrders: true})
	if !shadowOn("new.myshopify.com") || effectiveMode("new.myshopify.com") != modeLabel {
		t.Fatal("unspecified shop must be label+shadow")
	}
}

func ptr[T any](v T) *T { return &v }

func TestMetaModeOnlyBlocksWhenProBlockAndShadowOff(t *testing.T) {
	plan := setup(t, "pro")
	shop := "meta.myshopify.com"
	cases := []struct {
		plan string
		r    shopRec
		want string
	}{
		{"pro", shopRec{Mode: modeBlock, Shadow: fbool(false)}, "block"},
		{"pro", shopRec{Mode: modeBlock}, "shadow"},
		{"pro", shopRec{Mode: modeBlock, Shadow: fbool(true)}, "shadow"},
		{"pro", shopRec{Mode: modeHold, Shadow: fbool(false)}, "off"},
		{"pro", shopRec{Mode: modeLabel, Shadow: fbool(false)}, "off"},
		{"free", shopRec{Mode: modeBlock, Shadow: fbool(false)}, "off"},
	}
	for i, c := range cases {
		*plan = c.plan
		addShop(shop, c.r)
		if got := metaMode(shop); got != c.want {
			t.Errorf("case %d: got %s want %s", i, got, c.want)
		}
	}
}

func settingsReq(t *testing.T, shop, method, body string) *httptest.ResponseRecorder {
	t.Helper()
	now := time.Now().Unix()
	tok := signSessionToken(t, clientID, "https://"+shop, now+60, now-60, "test-secret")
	req := httptest.NewRequest(method, "/app/api/settings", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	handleAppSettings(w, req)
	return w
}

func TestSettingsRejectPreventionOnFree(t *testing.T) {
	plan := setup(t, "free")
	shop := "set.myshopify.com"
	addShop(shop, shopRec{TagOrders: true})
	adminGQL = func(string, string, string, map[string]any) (map[string]any, error) { return nil, nil }
	for _, body := range []string{`{"mode":"hold"}`, `{"mode":"block"}`, `{"shadow":false}`, `{"mode":"block","shadow":false,"tag_orders":false}`} {
		w := settingsReq(t, shop, "POST", body)
		if w.Code != 403 || !strings.Contains(w.Body.String(), "Pro") {
			t.Fatalf("%s: code %d body %s", body, w.Code, w.Body.String())
		}
	}
	if r := shopGet(shop); r.Mode != "" || r.Shadow != nil || !r.TagOrders {
		t.Fatalf("rejected request changed state: %+v", r)
	}
	if w := settingsReq(t, shop, "POST", `{"mode":"label","shadow":true,"tag_orders":false}`); w.Code != 204 {
		t.Fatalf("free may set label/shadow/tagging: %d", w.Code)
	}
	if shopGet(shop).TagOrders {
		t.Fatal("tag_orders not saved")
	}
	if w := settingsReq(t, shop, "POST", `{"mode":"nope"}`); w.Code != 400 {
		t.Fatalf("bad mode: %d", w.Code)
	}
	// Omitting tag_orders must not switch tagging off.
	shopSetTagOrders(shop, true)
	settingsReq(t, shop, "POST", `{"shadow":true}`)
	if !shopGet(shop).TagOrders {
		t.Fatal("partial update reset tag_orders")
	}
	*plan = "pro"
	if w := settingsReq(t, shop, "POST", `{"mode":"block"}`); w.Code != 204 {
		t.Fatalf("pro: %d", w.Code)
	}
	r := shopGet(shop)
	if r.Mode != modeBlock || r.Shadow == nil || !*r.Shadow {
		t.Fatalf("pro block should stay in shadow until turned off: %+v", r)
	}
	if w := settingsReq(t, shop, "POST", `{"shadow":false}`); w.Code != 204 || *shopGet(shop).Shadow {
		t.Fatalf("pro shadow off: %d", w.Code)
	}
	var got map[string]any
	w := settingsReq(t, shop, "GET", "")
	json.Unmarshal(w.Body.Bytes(), &got)
	if got["mode"] != "block" || got["shadow"] != false {
		t.Fatalf("GET: %v", got)
	}
}

func TestSettingsRejectsBadSessionToken(t *testing.T) {
	setup(t, "pro")
	req := httptest.NewRequest("POST", "/app/api/settings", strings.NewReader(`{"mode":"block"}`))
	req.Header.Set("Authorization", "Bearer x.y.z")
	w := httptest.NewRecorder()
	handleAppSettings(w, req)
	if w.Code != 401 {
		t.Fatalf("%d", w.Code)
	}
}

func TestDowngradeImmediatelyLabelsAndResets(t *testing.T) {
	plan := setup(t, "pro")
	shop := "down.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeBlock, Shadow: fbool(false)})
	if effectiveMode(shop) != modeBlock {
		t.Fatal("setup")
	}
	*plan = "free"
	if effectiveMode(shop) != modeLabel {
		t.Fatal("downgrade must be label at once")
	}
	var modes []string
	adminGQL = func(_, _, q string, vars map[string]any) (map[string]any, error) {
		switch {
		case strings.Contains(q, "shop { id }"):
			return map[string]any{"shop": map[string]any{"id": "gid://shopify/Shop/1"}}, nil
		case strings.Contains(q, "metafieldsSet"):
			for _, m := range vars["m"].([]map[string]string) {
				if m["key"] == "mode" {
					modes = append(modes, m["value"])
				}
			}
		case strings.Contains(q, "validations(first"):
			return map[string]any{"validations": map[string]any{"nodes": []any{map[string]any{"id": "gid://shopify/Validation/9", "title": validationTitle}}}}, nil
		}
		return map[string]any{}, nil
	}
	w := httptest.NewRecorder()
	handleLifecycle(w, signedWebhookReq(t, "app_subscriptions/update", shop, []byte(`{"app_subscription":{"status":"CANCELLED"}}`)))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	if r := shopGet(shop); r.Mode != "" || r.Shadow != nil {
		t.Fatalf("settings not reset: %+v", r)
	}
	if len(modes) != 1 || modes[0] != "off" {
		t.Fatalf("mode metafield: %v", modes)
	}
}

func TestBlockEligibleAllowlist(t *testing.T) {
	// one of these alone is enough
	for _, r := range []string{"HARD:webdriver", "HARD:ua_headless", "HARD:challenge_wrong"} {
		if !blockEligible([]string{"network:x(+30)", r}) {
			t.Errorf("%s should be eligible", r)
		}
	}
	// these can happen to honest shoppers (extensions, multi-tab carts, assistive input): one is not enough, two different ones are
	weak := []string{"HARD:dead_center_mouse_clicks", "HARD:visit_dead_center_mouse_clicks", "HARD:token_reused_on_5_carts", "HARD:worker_mismatch_ua,tz"}
	for i, r := range weak {
		if blockEligible([]string{"network:x(+30)", r}) {
			t.Errorf("%s alone must not be eligible", r)
		}
		for _, r2 := range weak[i+1:] {
			same := strings.Contains(r, "dead_center") && strings.Contains(r2, "dead_center")
			if blockEligible([]string{r, r2}) == same {
				t.Errorf("%s + %s: eligible=%v", r, r2, !same)
			}
		}
	}
	for _, r := range []string{"no_browser_token", "tokenless_burst_3_in_10m", "HARD:no_interaction_before_checkout", "HARD:honeypot_ip",
		"HARD:js_ua_ne_header_ua", "device:bad_pow(+40)", "HARD:bad_pow", "device:challenge_missing(+40)", "quirk:canvas_noise(+20)",
		"network:tls_not_chromium(+45)", "network:proxy_rtt_gap_90ms(+50)", "behaviour:visit_no_hardware_coalescing(+35)", "device:cdp_attached(+40)"} {
		if blockEligible([]string{r}) {
			t.Errorf("%s alone must not be eligible", r)
		}
	}
	if blockEligible([]string{"no_browser_token", "tokenless_burst_3_in_10m", "HARD:no_interaction_before_checkout", "HARD:honeypot_ip", "HARD:js_ua_ne_header_ua"}) || blockEligible(nil) {
		t.Fatal("weak combos must not be eligible")
	}
}

// Real scoring: lone bad_pow / missing challenge can never become eligible, webdriver can.
func TestEligibilityFromRealScoring(t *testing.T) {
	setup(t, "pro")
	s := human()
	s.PowOK = false
	_, v, why := checkoutScore(withStore(s))
	if v == "bot" || blockEligible(why) {
		t.Fatalf("lone bad_pow: %s %v", v, why)
	}
	s = human()
	s.JS["wd"] = true
	_, v, why = checkoutScore(withStore(s))
	if v != "bot" || !blockEligible(why) {
		t.Fatalf("webdriver: %s %v", v, why)
	}
	s = human()
	s.Behavior = nil // nobody clicked: bot, but never block-eligible
	_, v, why = checkoutScore(withStore(s))
	if v != "bot" || blockEligible(why) {
		t.Fatalf("no interaction: %s %v", v, why)
	}
}

func withStore(s *Session) *Session {
	store.mu.Lock()
	store.sessions = map[string]*Session{s.SID: s}
	store.mu.Unlock()
	return s
}

func logEntry(cl checkoutLog) {
	store.mu.Lock()
	checkouts = append(checkouts, cl)
	store.mu.Unlock()
}

func TestHoldShadowVsLive(t *testing.T) {
	plan := setup(t, "pro")
	shop := "hold.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeHold}) // shadow nil = on
	var holds, tags int
	sendTagMutation = func(_, _, _, verdict string) bool {
		if verdict == "held" {
			tags++
		}
		return true
	}
	adminGQL = func(_, _, q string, vars map[string]any) (map[string]any, error) {
		switch {
		case strings.Contains(q, "fulfillmentOrders(first"):
			return map[string]any{"order": map[string]any{"fulfillmentOrders": map[string]any{"nodes": []any{
				map[string]any{"id": "gid://shopify/FulfillmentOrder/1", "status": "OPEN", "supportedActions": []any{map[string]any{"action": "HOLD"}}},
				map[string]any{"id": "gid://shopify/FulfillmentOrder/2", "status": "CLOSED", "supportedActions": []any{}},
			}}}}, nil
		case strings.Contains(q, "fulfillmentOrderHold"):
			holds++
			if vars["id"] != "gid://shopify/FulfillmentOrder/1" {
				t.Errorf("held the wrong fulfillment order %v", vars["id"])
			}
		}
		return map[string]any{}, nil
	}
	cl := checkoutLog{At: time.Now(), Topic: "orders/create", ID: 77, Shop: shop, Name: "#1001", Verdict: "bot", Reasons: []string{"HARD:webdriver"}}
	logEntry(cl)
	applyActions(cl)
	if holds != 0 || checkouts[0].Action != "would_hold" {
		t.Fatalf("shadow: holds=%d action=%q", holds, checkouts[0].Action)
	}
	shopSetPrevention(shop, nil, fbool(false))
	applyActions(cl)
	if holds != 1 || tags != 1 || checkouts[0].Action != "held" {
		t.Fatalf("live: holds=%d tags=%d action=%q", holds, tags, checkouts[0].Action)
	}
	applyActions(cl) // webhook redelivery: no second hold
	if holds != 1 {
		t.Fatalf("not idempotent: %d", holds)
	}
	// Not eligible (only weak proof) -> nothing, even live.
	weak := checkoutLog{At: time.Now(), Topic: "orders/create", ID: 78, Shop: shop, Verdict: "bot", Reasons: []string{"no_browser_token", "tokenless_burst_3_in_10m"}}
	logEntry(weak)
	applyActions(weak)
	if holds != 1 || checkouts[1].Action != "" {
		t.Fatal("weak evidence acted")
	}
	// Free plan: nothing, even with live settings saved.
	*plan = "free"
	cl2 := checkoutLog{At: time.Now(), Topic: "orders/create", ID: 79, Shop: shop, Verdict: "bot", Reasons: []string{"HARD:webdriver"}}
	logEntry(cl2)
	applyActions(cl2)
	if holds != 1 || checkouts[2].Action != "" {
		t.Fatal("free plan acted")
	}
}

func TestHoldFailsOpenAndRetriesOnce(t *testing.T) {
	setup(t, "pro")
	shop := "holdfail.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeHold, Shadow: fbool(false)})
	calls := 0
	adminGQL = func(string, string, string, map[string]any) (map[string]any, error) {
		calls++
		return nil, os.ErrDeadlineExceeded
	}
	sendTagMutation = func(_, _, _, _ string) bool { t.Fatal("tagged a failed hold"); return false }
	cl := checkoutLog{At: time.Now(), Topic: "orders/create", ID: 5, Shop: shop, Verdict: "bot", Reasons: []string{"HARD:webdriver"}}
	logEntry(cl)
	applyActions(cl)
	if calls != 2 || checkouts[0].Action != "hold_failed" {
		t.Fatalf("calls=%d action=%q", calls, checkouts[0].Action)
	}
}

func TestWouldBlockInShadowAndRegisterWhenLive(t *testing.T) {
	setup(t, "pro")
	shop := "blk.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeBlock})
	adminGQL = func(string, string, string, map[string]any) (map[string]any, error) { return nil, os.ErrClosed }
	cl := checkoutLog{At: time.Now(), Topic: "checkouts/create", ID: 1, Shop: shop, SID: "abc", Verdict: "bot", Reasons: []string{"HARD:webdriver"}}
	logEntry(cl)
	applyActions(cl)
	if checkouts[0].Action != "would_block" {
		t.Fatalf("shadow: %q", checkouts[0].Action)
	}
	blockMu.Lock()
	n := len(blocked)
	blockMu.Unlock()
	if n != 0 {
		t.Fatal("shadow mode must not register blocks")
	}
	// A hold-only shop never blocks.
	shopSetPrevention(shop, ptr(modeHold), fbool(false))
	applyActions(cl)
	blockMu.Lock()
	n = len(blocked)
	blockMu.Unlock()
	if n != 0 {
		t.Fatal("hold mode registered a block")
	}
}

func TestBlockedListCoalescesCapsAndExpires(t *testing.T) {
	setup(t, "pro")
	shop := "list.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeBlock, Shadow: fbool(false)})
	oldGap := blockWriteGap
	blockWriteGap = 150 * time.Millisecond
	defer func() { blockWriteGap = oldGap }()
	var mu sync.Mutex
	var writes []string
	adminGQL = func(_, _, q string, vars map[string]any) (map[string]any, error) {
		mu.Lock()
		defer mu.Unlock()
		if strings.Contains(q, "shop { id }") {
			return map[string]any{"shop": map[string]any{"id": "gid://shopify/Shop/1"}}, nil
		}
		for _, m := range vars["m"].([]map[string]string) {
			if m["key"] == "blocked_sids" && m["namespace"] == "$app:botsense" && m["type"] == "json" {
				writes = append(writes, m["value"])
			}
		}
		return map[string]any{}, nil
	}
	// 230 sids: cap at 200, newest kept.
	for i := 0; i < 230; i++ {
		registerBlock(shop, "sid"+string(rune('a'+i%26))+strings.Repeat("x", i/26)+itoa(i))
	}
	registerBlock("not-installed.myshopify.com", "zzz")
	time.Sleep(500 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(writes) < 1 || len(writes) > 2 {
		t.Fatalf("writes not coalesced: %d", len(writes))
	}
	var last []blockEntry
	json.Unmarshal([]byte(writes[len(writes)-1]), &last)
	if len(last) != 200 || last[len(last)-1].At == 0 {
		t.Fatalf("last write: %d entries", len(last))
	}
	blockMu.Lock()
	if blocked["not-installed.myshopify.com"] != nil {
		t.Fatal("state for uninstalled shop")
	}
	// expiry: an old entry is dropped at the next flush
	blocked[shop].list = []blockEntry{{SID: "old", At: time.Now().Add(-7 * time.Hour).Unix()}, {SID: "new", At: time.Now().Unix()}}
	blockMu.Unlock()
	mu.Unlock()
	flushBlocked(shop)
	mu.Lock()
	json.Unmarshal([]byte(writes[len(writes)-1]), &last)
	if len(last) != 1 || last[0].SID != "new" {
		t.Fatalf("expiry: %+v", last)
	}
}

func TestPruneBlockedListsExpiresWithoutNewBots(t *testing.T) {
	setup(t, "pro")
	shop := "prune.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeBlock, Shadow: fbool(false)})
	var last string
	adminGQL = func(_, _, q string, vars map[string]any) (map[string]any, error) {
		if strings.Contains(q, "shop { id }") {
			return map[string]any{"shop": map[string]any{"id": "gid://shopify/Shop/1"}}, nil
		}
		for _, m := range vars["m"].([]map[string]string) {
			if m["key"] == "blocked_sids" {
				last = m["value"]
			}
		}
		return map[string]any{}, nil
	}
	blockMu.Lock()
	blocked[shop] = &blockState{list: []blockEntry{{SID: "old", At: time.Now().Add(-7 * time.Hour).Unix()}}}
	blockMu.Unlock()
	pruneBlockedLists()
	if last != "[]" {
		t.Fatalf("an expired entry must be removed by the timer, wrote %q", last)
	}
}

func itoa(i int) string { b, _ := json.Marshal(i); return string(b) }

func TestNoBlockedListWrittenWhenNotLive(t *testing.T) {
	setup(t, "pro")
	shop := "nolive.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeBlock}) // shadow on
	wrote := false
	adminGQL = func(string, string, string, map[string]any) (map[string]any, error) { wrote = true; return nil, nil }
	blockMu.Lock()
	blocked[shop] = &blockState{list: []blockEntry{{SID: "s1", At: time.Now().Unix()}}}
	blockMu.Unlock()
	flushBlocked(shop)
	if wrote {
		t.Fatal("wrote blocked list in shadow mode")
	}
}

func TestSyncCreatesAndDeletesValidation(t *testing.T) {
	setup(t, "pro")
	shop := "val.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeBlock, Shadow: fbool(false)})
	var created map[string]any
	deleted, exists := 0, false
	var mode string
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
		case strings.Contains(q, "validationCreate"):
			created = vars["v"].(map[string]any)
			exists = true
		case strings.Contains(q, "validationDelete"):
			deleted++
			exists = false
		}
		return map[string]any{}, nil
	}
	syncShopMeta(shop, "")
	if mode != "block" || created == nil || created["blockOnFailure"] != false || created["functionHandle"] != "bs-validate" {
		t.Fatalf("mode=%s created=%v", mode, created)
	}
	created = nil
	syncShopMeta(shop, "")
	if created != nil {
		t.Fatal("created twice")
	}
	shopSetPrevention(shop, nil, fbool(true)) // back to shadow
	syncShopMeta(shop, "")
	if mode != "shadow" || deleted != 1 {
		t.Fatalf("mode=%s deleted=%d", mode, deleted)
	}
}

func TestSyncAllShopMetaRepublishesAfterRestart(t *testing.T) {
	setup(t, "pro")
	live, label := "live.myshopify.com", "label.myshopify.com"
	addShop(live, shopRec{TagOrders: true, Mode: modeBlock, Shadow: fbool(false)})
	addShop(label, shopRec{TagOrders: true}) // never switched prevention on: left alone
	touched := map[string]int{}
	var created int
	adminGQL = func(shop, _, q string, vars map[string]any) (map[string]any, error) {
		touched[shop]++
		switch {
		case strings.Contains(q, "shop { id }"):
			return map[string]any{"shop": map[string]any{"id": "gid://shopify/Shop/1"}}, nil
		case strings.Contains(q, "validations(first"):
			return map[string]any{"validations": map[string]any{"nodes": []any{}}}, nil
		case strings.Contains(q, "validationCreate"):
			created++
		}
		return map[string]any{}, nil
	}
	syncAllShopMeta()
	if created != 1 || touched[live] == 0 || touched[label] != 0 {
		t.Fatalf("created=%d touched=%v", created, touched)
	}
}

func TestSyncFailsOpenOnAPIError(t *testing.T) {
	setup(t, "pro")
	shop := "err.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeBlock, Shadow: fbool(false)})
	adminGQL = func(string, string, string, map[string]any) (map[string]any, error) { return nil, os.ErrClosed }
	syncShopMeta(shop, "") // must not panic or create anything
}

// ---- webhook behaviour ----

func postWebhook(t *testing.T, topic, shop string, body string) {
	t.Helper()
	req := signedWebhookReq(t, topic, shop, []byte(body))
	w := httptest.NewRecorder()
	handleWebhook(w, req)
	if w.Code != 200 {
		t.Fatalf("webhook %d", w.Code)
	}
}

func TestTokenlessBurstIsPerShop(t *testing.T) {
	setup(t, "free")
	noteProbeAt("a.myshopify.com", time.Now())
	noteProbeAt("b.myshopify.com", time.Now())
	for i := 0; i < 5; i++ { // five tokenless checkouts on shop A
		postWebhook(t, "checkouts/create", "a.myshopify.com", `{"id":`+itoa(i+1)+`,"cart_token":"ca`+itoa(i)+`"}`)
	}
	postWebhook(t, "checkouts/create", "b.myshopify.com", `{"id":100,"cart_token":"cb"}`)
	last := checkouts[len(checkouts)-1]
	if last.Shop != "b.myshopify.com" || last.Verdict != "suspect" || len(last.Reasons) != 1 {
		t.Fatalf("shop B inherited A's burst: %+v", last)
	}
	// and A itself does burst, but a missing token alone never goes past "suspect"
	if a := checkouts[4]; a.Verdict != "suspect" || !contains(a.Reasons, "tokenless_burst_5_in_10m") {
		t.Fatalf("shop A burst lost: %+v", a)
	}
}

func TestTokenlessWithoutProbeIsUnverifiedNeverAction(t *testing.T) {
	setup(t, "pro")
	shop := "noprobe.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeBlock, Shadow: fbool(false)})
	adminGQL = func(string, string, string, map[string]any) (map[string]any, error) {
		t.Fatal("API call")
		return nil, nil
	}
	tagged := false
	sendTagMutation = func(string, string, string, string) bool { tagged = true; return true }
	for i := 0; i < 4; i++ {
		postWebhook(t, "checkouts/create", shop, `{"id":`+itoa(i+1)+`,"cart_token":"c`+itoa(i)+`"}`)
	}
	postWebhook(t, "orders/create", shop, `{"id":9,"name":"#9","cart_token":"c9"}`)
	for _, c := range checkouts {
		if c.Verdict != "unverified" || len(c.Reasons) != 1 || c.Reasons[0] != "probe_not_running" || c.Action != "" {
			t.Fatalf("%+v", c)
		}
	}
	if tagged {
		t.Fatal("tagged an unverified order")
	}
	s := buildSummary(shop)
	if s.ProbeRunning || s.Unverified != 5 {
		t.Fatalf("summary: %+v", s)
	}
	// Once the probe is seen again the same shape is "suspect" as before.
	store.put(&Session{SID: "s1", Shop: shop, Created: time.Now()})
	if !probeSeen(shop, 24*time.Hour) || !buildSummary(shop).ProbeRunning {
		t.Fatal("probe not noticed")
	}
	postWebhook(t, "checkouts/create", shop, `{"id":50,"cart_token":"cz"}`)
	if v := checkouts[len(checkouts)-1].Verdict; v != "bot" && v != "suspect" {
		t.Fatalf("got %s", v)
	}
}

func TestProbeSeenWindow(t *testing.T) {
	setup(t, "free")
	noteProbeAt("Old.myshopify.com", time.Now().Add(-25*time.Hour))
	noteProbeAt("fresh.myshopify.com", time.Now().Add(-time.Hour))
	if probeSeen("old.myshopify.com", 24*time.Hour) || !probeSeen("FRESH.myshopify.com", 24*time.Hour) || probeSeen("none.myshopify.com", 24*time.Hour) {
		t.Fatal("window wrong")
	}
	for i := 0; i < maxProbeShops+10; i++ {
		noteProbeAt("s"+itoa(i)+".myshopify.com", time.Now())
	}
	probeMu.Lock()
	n := len(probeLast)
	probeMu.Unlock()
	if n > maxProbeShops {
		t.Fatalf("probe map unbounded: %d", n)
	}
}

func TestSummaryListsDecisions(t *testing.T) {
	setup(t, "pro")
	shop := "dec.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeHold})
	logEntry(checkoutLog{At: time.Now(), Topic: "orders/create", ID: 1, Shop: shop, Name: "#1001", Verdict: "bot", Reasons: []string{"no_browser_token", "HARD:webdriver"}, Action: "would_hold"})
	logEntry(checkoutLog{At: time.Now(), Topic: "orders/create", ID: 2, Shop: "other.myshopify.com", Verdict: "bot", Reasons: []string{"HARD:webdriver"}, Action: "would_hold"})
	s := buildSummary(shop)
	if len(s.Decisions) != 1 || s.Decisions[0].Name != "#1001" || s.Decisions[0].Action != "would_hold" || s.Decisions[0].Reason != reasonSentences["webdriver"] {
		t.Fatalf("%+v", s.Decisions)
	}
	if s.Mode != modeHold || !s.Shadow {
		t.Fatalf("%+v", s)
	}
}

func TestShopcheckEndpointGone(t *testing.T) {
	b, _ := os.ReadFile("main.go")
	if strings.Contains(string(b), "shopcheck") {
		t.Fatal("/debug/shopcheck must stay removed")
	}
}

var _ = http.StatusOK
