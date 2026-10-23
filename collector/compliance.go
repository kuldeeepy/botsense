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
	"time"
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
		// We hold no name, email or address, but we do hold an IP address, user agent, a browser id and verdict
		// records for 30 days; say so rather than claim there is nothing.
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"personal_data_held":"BotSense holds no name, email or address. For storefront visits and orders it holds the visitor's IP address, user agent, a random browser id, device and behaviour signals and the resulting bot verdict records, kept for 30 days and then deleted."}`)
	case "customers/redact":
		redactOrders(p.ShopDomain, p.OrdersToRedact)
	case "shop/redact":
		redactShop(p.ShopDomain)
	}
	log.Printf("compliance webhook %s shop=%s", topic, p.ShopDomain)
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
	store.mu.Unlock()
	// The same visitor's other page sessions (same browser id) hold the same IP/UA, so they go too. Sessions
	// that already left memory are still on disk, so read their browser ids from there.
	vids := map[string]bool{}
	store.mu.Lock()
	for sid := range sids {
		if s := store.sessions[sid]; s != nil && s.VID != "" {
			vids[s.VID] = true
		}
	}
	store.mu.Unlock()
	rewriteSessionsFile(func(s *Session) bool {
		if sids[s.SID] && s.VID != "" {
			vids[s.VID] = true
		}
		return false
	}, func(checkoutLog) bool { return false })
	store.mu.Lock()
	for sid, s := range store.sessions {
		if sids[sid] || (s.VID != "" && vids[s.VID]) {
			delete(store.sessions, sid)
			delete(verdictMemos, sid)
		}
	}
	store.mu.Unlock()
	scrubLog(match)
	rewriteSessionsFile(func(s *Session) bool { return sids[s.SID] || (s.VID != "" && vids[s.VID]) }, func(checkoutLog) bool { return false })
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
			delete(verdictMemos, sid)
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
lines:
	for sc.Scan() {
		line := append([]byte(nil), sc.Bytes()...)
		if bytes.HasPrefix(line, []byte(`{"tagged":`)) || bytes.HasPrefix(line, []byte(`{"acted":`)) {
			// Marks carry the shop, order id and time, so they follow the same rules as the checkout entry.
			var m map[string]struct {
				Shop string    `json:"shop"`
				At   time.Time `json:"at"`
				ID   string    `json:"id"`
			}
			if json.Unmarshal(line, &m) == nil {
				for _, x := range m {
					if dropCheckout(checkoutLog{Shop: x.Shop, At: x.At, ID: x.ID}) {
						continue lines
					}
				}
			}
		} else if bytes.HasPrefix(line, []byte(`{"checkout":`)) {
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
