package main

import (
	"os"
	"testing"
)

func TestActivePlanDevStoreOverride(t *testing.T) {
	os.Setenv("BS_DEV_STORES", "dev-shop.myshopify.com,other.myshopify.com")
	defer os.Unsetenv("BS_DEV_STORES")
	if p := activePlan("dev-shop.myshopify.com"); p != "pro" {
		t.Fatalf("dev store should be pro, got %q", p)
	}
	clearPlanCache("dev-shop.myshopify.com")
}

func TestActivePlanDefaultsFreeWithoutToken(t *testing.T) {
	os.Unsetenv("BS_DEV_STORES")
	shop := "no-token-shop.myshopify.com"
	clearPlanCache(shop)
	defer clearPlanCache(shop)
	if p := activePlan(shop); p != "free" {
		t.Fatalf("shop with no offline token should be free, got %q", p)
	}
}

func TestTagResourceGatedByPlan(t *testing.T) {
	shop := "gate-test.myshopify.com"
	shopsDB.mu.Lock()
	shopsDB.m[shop] = &shopRec{TagOrders: true, Token: "irrelevant-not-decrypted-in-this-test"}
	shopsDB.mu.Unlock()
	defer func() {
		shopsDB.mu.Lock()
		delete(shopsDB.m, shop)
		shopsDB.mu.Unlock()
	}()

	origPlan, origSend := activePlanFn, sendTagMutation
	defer func() { activePlanFn, sendTagMutation = origPlan, origSend }()

	calls := 0
	sendTagMutation = func(shop, tok, gid, verdict string) bool { calls++; return true }

	// Free: offlineToken() will fail to decrypt the bogus token and return early before sendTagMutation
	// even runs, which is also a valid "no tag call" outcome - but we want to assert the plan check
	// itself gates it, so point the token lookup at a real encrypted token via shopSetToken.
	shopSetToken(shop, "fake-offline-token")

	activePlanFn = func(string) string { return "free" }
	tagResource(shop, "gid://shopify/Order/1", "bot")
	if calls != 0 {
		t.Fatalf("free plan: expected no tag call, got %d", calls)
	}

	activePlanFn = func(string) string { return "pro" }
	tagResource(shop, "gid://shopify/Order/1", "bot")
	if calls != 1 {
		t.Fatalf("pro plan: expected 1 tag call, got %d", calls)
	}
}

func TestTagResourceDevStoreOverrideTags(t *testing.T) {
	shop := "dev-gate-test.myshopify.com"
	os.Setenv("BS_DEV_STORES", shop)
	defer os.Unsetenv("BS_DEV_STORES")
	shopsDB.mu.Lock()
	shopsDB.m[shop] = &shopRec{TagOrders: true}
	shopsDB.mu.Unlock()
	defer func() {
		shopsDB.mu.Lock()
		delete(shopsDB.m, shop)
		shopsDB.mu.Unlock()
	}()
	shopSetToken(shop, "fake-offline-token")

	origPlan, origSend := activePlanFn, sendTagMutation
	activePlanFn = activePlan // use the real function so the BS_DEV_STORES override is exercised
	defer func() { activePlanFn, sendTagMutation = origPlan, origSend }()

	calls := 0
	sendTagMutation = func(shop, tok, gid, verdict string) bool { calls++; return true }

	tagResource(shop, "gid://shopify/Order/1", "bot")
	if calls != 1 {
		t.Fatalf("dev store override: expected 1 tag call, got %d", calls)
	}
}

func TestUpgradeURLPattern(t *testing.T) {
	os.Unsetenv("BS_APP_HANDLE")
	got := upgradeURL("acme-store.myshopify.com")
	want := "https://admin.shopify.com/store/acme-store/charges/botsense/pricing_plans"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
