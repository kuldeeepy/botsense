package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func signedWebhookReq(t *testing.T, topic, shop string, body []byte) *http.Request {
	t.Helper()
	os.Setenv("SHOPIFY_SECRET", "test-secret")
	mac := hmac.New(sha256.New, []byte("test-secret"))
	mac.Write(body)
	sig := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	req := httptest.NewRequest("POST", "/wh/lifecycle", strings.NewReader(string(body)))
	req.Header.Set("X-Shopify-Hmac-Sha256", sig)
	req.Header.Set("X-Shopify-Topic", topic)
	req.Header.Set("X-Shopify-Shop-Domain", shop)
	return req
}

func TestUninstallDeletesTokenAndSettings(t *testing.T) {
	orig := goAsync
	goAsync = func(func()) {} // no background network calls in this test
	defer func() { goAsync = orig }()
	shop := "uninstall-me.myshopify.com"
	shopSetToken(shop, "a-real-offline-token")
	shopSetTagOrders(shop, true)
	if _, ok := offlineToken(shop); !ok {
		t.Fatal("setup: token not stored")
	}
	planCacheMu.Lock()
	planCache[shop] = planCacheEntry{plan: "pro"}
	planCacheMu.Unlock()

	req := signedWebhookReq(t, "app/uninstalled", shop, []byte(`{}`))
	w := httptest.NewRecorder()
	handleLifecycle(w, req)

	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	if _, ok := offlineToken(shop); ok {
		t.Fatal("offline token still present after uninstall")
	}
	if shopGet(shop) != nil {
		t.Fatal("shop record still present after uninstall")
	}
	planCacheMu.Lock()
	_, cached := planCache[shop]
	planCacheMu.Unlock()
	if cached {
		t.Fatal("plan cache not cleared after uninstall")
	}
}

func TestUninstallRejectsBadHMAC(t *testing.T) {
	req := httptest.NewRequest("POST", "/wh/lifecycle", strings.NewReader(`{}`))
	req.Header.Set("X-Shopify-Hmac-Sha256", "bogus")
	req.Header.Set("X-Shopify-Topic", "app/uninstalled")
	req.Header.Set("X-Shopify-Shop-Domain", "x.myshopify.com")
	w := httptest.NewRecorder()
	handleLifecycle(w, req)
	if w.Code != 401 {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestAppSubscriptionsUpdateClearsCache(t *testing.T) {
	orig := goAsync
	goAsync = func(func()) {} // no background network calls in this test
	defer func() { goAsync = orig }()
	shop := "sub-update.myshopify.com"
	planCacheMu.Lock()
	planCache[shop] = planCacheEntry{plan: "free"}
	planCacheMu.Unlock()

	body := []byte(`{"app_subscription":{"name":"Pro","status":"ACTIVE"}}`)
	req := signedWebhookReq(t, "app_subscriptions/update", shop, body)
	w := httptest.NewRecorder()
	handleLifecycle(w, req)

	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	planCacheMu.Lock()
	_, cached := planCache[shop]
	planCacheMu.Unlock()
	if cached {
		t.Fatal("plan cache not cleared on app_subscriptions/update")
	}
}

func TestSummaryIncludesPlan(t *testing.T) {
	shop := "summary-plan-test.myshopify.com"
	os.Setenv("BS_DEV_STORES", shop)
	defer os.Unsetenv("BS_DEV_STORES")
	clearPlanCache(shop)
	s := buildSummary(shop)
	if s.Plan != "pro" {
		t.Fatalf("expected pro plan for dev store, got %q", s.Plan)
	}
	if !strings.Contains(s.UpgradeURL, "pricing_plans") {
		t.Fatalf("upgrade_url missing pricing_plans: %q", s.UpgradeURL)
	}
}
