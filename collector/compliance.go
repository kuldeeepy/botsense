package main

import (
	"bufio"
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

// handleCompliance serves Shopify's three mandatory privacy webhooks.
func handleCompliance(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	mac := hmac.New(sha256.New, []byte(os.Getenv("SHOPIFY_SECRET")))
	mac.Write(body)
	if !hmac.Equal([]byte(base64.StdEncoding.EncodeToString(mac.Sum(nil))), []byte(r.Header.Get("X-Shopify-Hmac-Sha256"))) {
		http.Error(w, "", 401)
		return
	}
	var p struct {
		ShopDomain      string    `json:"shop_domain"`
		OrdersToRedact  []float64 `json:"orders_to_redact"`
		OrdersRequested []float64 `json:"orders_requested"`
	}
	json.Unmarshal(body, &p)
	topic := r.Header.Get("X-Shopify-Topic")
	switch topic {
	case "customers/data_request":
		// We don't store any customer-identifying data (no email, no name, no address) — checkoutLog
		// only ever holds shop domain, order/customer id, bot-detection score and reasons. Nothing to export.
	case "customers/redact":
		redactOrders(p.ShopDomain, p.OrdersToRedact)
	case "shop/redact":
		redactShop(p.ShopDomain)
	}
	log.Printf("compliance webhook %s shop=%s", topic, p.ShopDomain)
	w.WriteHeader(200)
}

// redactOrders drops any checkoutLog/order record for the listed order ids, for this shop.
func redactOrders(shop string, orderIDs []float64) {
	ids := map[string]bool{}
	for _, id := range orderIDs {
		ids[idStr(id)] = true
	}
	match := func(c checkoutLog) bool { return c.Shop == shop && ids[idStr(c.ID)] }
	// The order's browsing session (IP, fingerprint) goes too, not just the verdict record.
	sids := map[string]bool{}
	store.mu.Lock()
	for _, c := range checkouts {
		if match(c) && c.SID != "" {
			sids[c.SID] = true
		}
	}
	for sid := range sids {
		delete(store.sessions, sid)
	}
	store.mu.Unlock()
	scrubLog(match)
	rewriteSessionsFile(func(s *Session) bool { return sids[s.SID] }, func(checkoutLog) bool { return false })
}

// idStr prints Shopify ids the same way whether they arrived as JSON numbers or strings.
func idStr(v any) string {
	if f, ok := v.(float64); ok {
		return fmt.Sprintf("%.0f", f)
	}
	return fmt.Sprint(v)
}

// redactShop deletes every record we hold for a shop: sessions, checkout logs and the shops.json entry.
func redactShop(shop string) {
	store.mu.Lock()
	kept := checkouts[:0]
	for _, c := range checkouts {
		if c.Shop != shop {
			kept = append(kept, c)
		}
	}
	checkouts = kept
	var keepOrder []string
	for _, sid := range store.order {
		if s := store.sessions[sid]; s != nil && s.Shop == shop {
			delete(store.sessions, sid)
			continue
		}
		keepOrder = append(keepOrder, sid)
	}
	store.order = keepOrder
	store.mu.Unlock()
	rewriteSessionsFile(func(s *Session) bool { return s.Shop == shop }, func(c checkoutLog) bool { return c.Shop == shop })

	shopsDB.mu.Lock()
	shopDeleteLocked(shop)
	shopsDB.mu.Unlock()
	dropShopState(shop)
}

// scrubLog removes matching checkoutLog entries from memory and from the persisted sessions.jsonl.
func scrubLog(match func(checkoutLog) bool) {
	store.mu.Lock()
	kept := checkouts[:0]
	for _, c := range checkouts {
		if !match(c) {
			kept = append(kept, c)
		}
	}
	checkouts = kept
	store.mu.Unlock()
	rewriteSessionsFile(func(*Session) bool { return false }, match)
}

// rewriteSessionsFile drops lines matching dropSession/dropCheckout from the append-only log in place.
// store.log stays open in O_APPEND mode, so writes after Truncate land at the new end of file.
func rewriteSessionsFile(dropSession func(*Session) bool, dropCheckout func(checkoutLog) bool) {
	// Hold the lock for the whole read+rewrite so lines appended meanwhile aren't lost.
	store.mu.Lock()
	defer store.mu.Unlock()
	path := filepath.Join(envOr("BS_DATA", "."), "sessions.jsonl")
	f, err := os.Open(path)
	if err != nil {
		return
	}
	var buf bytes.Buffer
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := append([]byte(nil), sc.Bytes()...)
		if bytes.HasPrefix(line, []byte(`{"checkout":`)) {
			var wrap struct{ Checkout checkoutLog }
			if json.Unmarshal(line, &wrap) == nil && dropCheckout(wrap.Checkout) {
				continue
			}
		} else {
			s := &Session{}
			if json.Unmarshal(line, s) == nil && s.SID != "" && dropSession(s) {
				continue
			}
		}
		buf.Write(line)
		buf.WriteByte('\n')
	}
	f.Close()
	store.log.Truncate(0)
	store.log.Write(buf.Bytes())
}
