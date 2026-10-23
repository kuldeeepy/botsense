package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
)

// handleLifecycle serves app/uninstalled and app_subscriptions/update, HMAC-verified like the other
// Shopify webhooks. Subscribed in shopify.app.toml -> uri .../wh/lifecycle.
func handleLifecycle(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	mac := hmac.New(sha256.New, []byte(os.Getenv("SHOPIFY_SECRET")))
	mac.Write(body)
	if !hmac.Equal([]byte(base64.StdEncoding.EncodeToString(mac.Sum(nil))), []byte(r.Header.Get("X-Shopify-Hmac-Sha256"))) {
		http.Error(w, "", 401)
		return
	}
	shop := r.Header.Get("X-Shopify-Shop-Domain")
	switch r.Header.Get("X-Shopify-Topic") {
	case "app/uninstalled":
		// The offline token dies with the uninstall anyway, so delete it (and settings/plan cache) right
		// away rather than waiting on shop/redact - that's Shopify's separate 48h-delayed GDPR flow and
		// only concerns verdict/session data, which we deliberately keep until it arrives (see compliance.go).
		tok, hadTok := offlineToken(shop)
		shopsDB.mu.Lock()
		shopDeleteLocked(shop)
		shopsDB.mu.Unlock()
		clearPlanCache(shop)
		dropShopState(shop)
		if hadTok { // best effort: the token is usually revoked already, Shopify also removes app metafields/validations itself
			goAsync(func() { syncShopMeta(shop, tok) })
		}
		log.Printf("app/uninstalled shop=%s: token+settings deleted, verdict data kept pending shop/redact", shop)
	case "app_subscriptions/update":
		// Plan changed (upgrade/downgrade/cancel) - drop the cached plan so the next summary call re-queries.
		clearPlanCache(shop)
		// effectiveMode checks the plan at action time, so this is already "label" for a downgraded shop;
		// the background step also resets saved settings and rewrites the Function's mode metafield.
		goAsync(func() { downgradeIfNotPro(shop) })
		var p struct {
			AppSubscription struct {
				Name   string `json:"name"`
				Status string `json:"status"`
			} `json:"app_subscription"`
		}
		json.Unmarshal(body, &p)
		log.Printf("app_subscriptions/update shop=%s name=%s status=%s", shop, p.AppSubscription.Name, p.AppSubscription.Status)
	}
	w.WriteHeader(200)
}
