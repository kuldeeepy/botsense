package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ---- plans: "free" (detection + dashboard) and "pro" (adds order/customer tagging), $29/mo ----
//
// Pricing runs on Shopify's hosted plan picker - "Shopify App Pricing" (renamed from "Managed pricing";
// shopify.dev/docs/apps/launch/billing/shopify-app-pricing). Merchants pick a plan on a Shopify-hosted
// page and we never call appSubscriptionCreate ourselves - we just read back whichever subscription is
// active via currentAppInstallation. Partner Dashboard setup (one-time, done by the lead):
//   1. Partner Dashboard -> app -> Distribution -> manage the app store listing -> Pricing content ->
//      Settings -> Pricing method -> switch to "Shopify App Pricing" (confirms it - can't go back to
//      appSubscriptionCreate for new charges afterwards).
//   2. Add a public plan "Free" ($0) and a public plan "Pro" ($29.00/month, USD - Shopify App Pricing
//      only bills in USD; a local-currency Pro plan would need the old Billing API instead).
//   3. Note the app's handle (the `handle` Shopify assigns the app, visible in the listing/pricing URL -
//      not the API key) and set it as BS_APP_HANDLE in /etc/botsense.env if it differs from "botsense".
//   4. Publish. New and existing installs then see the plan picker; activeSubscriptions below starts
//      reflecting their choice immediately (no webhook needed, but app_subscriptions/update still fires
//      on changes so we invalidate the cache - see lifecycle.go).

// appHandle is the app's handle (slug) as shown in the Partner Dashboard pricing page URL, overridable
// since we can't confirm it matches the app name until the lead finishes the dashboard setup.
func appHandle() string { return envOr("BS_APP_HANDLE", "botsense") }

// upgradeURL is Shopify's hosted managed-pricing plan page for this shop.
func upgradeURL(shop string) string {
	storeHandle := strings.TrimSuffix(shop, ".myshopify.com")
	return "https://admin.shopify.com/store/" + storeHandle + "/charges/" + appHandle() + "/pricing_plans"
}

// isDevStore lets our own dev store keep Pro behaviour without a real subscription.
func isDevStore(shop string) bool {
	for _, s := range strings.Split(os.Getenv("BS_DEV_STORES"), ",") {
		if strings.TrimSpace(s) == shop {
			return true
		}
	}
	return false
}

type planCacheEntry struct {
	plan    string
	fetchAt time.Time
}

var (
	planCacheMu sync.Mutex
	planCache   = map[string]planCacheEntry{}
)

const planCacheTTL = 10 * time.Minute

func clearPlanCache(shop string) {
	planCacheMu.Lock()
	delete(planCache, shop)
	planCacheMu.Unlock()
}

// activePlan returns "pro" if the shop has an active paid subscription (or is a dev-store override),
// otherwise "free". Cached for 10 minutes; app_subscriptions/update invalidates the cache immediately.
func activePlan(shop string) string {
	if isDevStore(shop) {
		return "pro"
	}
	planCacheMu.Lock()
	if e, ok := planCache[shop]; ok && time.Since(e.fetchAt) < planCacheTTL {
		planCacheMu.Unlock()
		return e.plan
	}
	planCacheMu.Unlock()

	plan := queryActivePlan(shop)
	planCacheMu.Lock()
	planCache[shop] = planCacheEntry{plan: plan, fetchAt: time.Now()}
	planCacheMu.Unlock()
	return plan
}

// queryActivePlan asks Shopify which subscription is active for this shop via the offline token.
// Any failure (no token yet, network error, no active subscription) falls back to "free".
func queryActivePlan(shop string) string {
	tok, ok := offlineToken(shop)
	if !ok {
		return "free"
	}
	const q = `{ currentAppInstallation { activeSubscriptions { name status lineItems { plan { pricingDetails { ... on AppRecurringPricing { price { amount } } } } } } } }`
	body, _ := json.Marshal(map[string]string{"query": q})
	req, _ := http.NewRequest("POST", "https://"+shop+"/admin/api/"+apiVersion+"/graphql.json", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Shopify-Access-Token", tok)
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return "free"
	}
	defer resp.Body.Close()
	var out struct {
		Data struct {
			CurrentAppInstallation struct {
				ActiveSubscriptions []struct {
					Status    string `json:"status"`
					LineItems []struct {
						Plan struct {
							PricingDetails struct {
								Price struct {
									Amount string `json:"amount"`
								} `json:"price"`
							} `json:"pricingDetails"`
						} `json:"plan"`
					} `json:"lineItems"`
				} `json:"activeSubscriptions"`
			} `json:"currentAppInstallation"`
		} `json:"data"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&out) != nil {
		return "free"
	}
	for _, sub := range out.Data.CurrentAppInstallation.ActiveSubscriptions {
		if sub.Status != "ACTIVE" {
			continue
		}
		for _, li := range sub.LineItems {
			amt, _ := strconv.ParseFloat(li.Plan.PricingDetails.Price.Amount, 64)
			if amt > 0 {
				return "pro"
			}
		}
	}
	return "free"
}
