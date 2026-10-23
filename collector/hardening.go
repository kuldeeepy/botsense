package main

import (
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ---- input shaping: /b and /c bodies are client-controlled, so only the keys the probe sends are kept ----

var behaviorKeys = []string{"mv", "co", "ut", "cl", "tp", "cc", "kd", "wh", "sc", "tc", "fi", "pt", "ivn", "ivsd"}

// sanitizeBehavior keeps the known counters, clamped to 0..1e6 (fi is -1 until the first interaction).
func sanitizeBehavior(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := map[string]any{}
	for _, k := range behaviorKeys {
		switch v := in[k].(type) {
		case float64:
			lo := 0.0
			if k == "fi" {
				lo = -1
			}
			out[k] = min(max(v, lo), 1e6)
		case string:
			if k == "pt" {
				out[k] = clip(v, 8)
			}
		}
	}
	return out
}

var jsKeys = []string{"wd", "cdp", "gl", "cs", "ch", "m", "w", "uad", "mq", "ow", "oh", "sw", "sh", "iw", "ih", "pl", "np", "dpr"}
var jsNested = map[string][]string{
	"m":   {"ua", "plat", "hc", "lang", "tz", "gl"},
	"w":   {"ua", "plat", "hc", "lang", "tz", "gl"},
	"uad": {"plat", "mobile"},
}

// sanitizeJS keeps the probe's known keys with scalar values; m, w and uad may hold one level of known scalars.
func sanitizeJS(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := map[string]any{}
	for _, k := range jsKeys {
		if sub, ok := in[k].(map[string]any); ok {
			if keys := jsNested[k]; keys != nil {
				m := map[string]any{}
				for _, nk := range keys {
					// m.ua is compared with the header UA (kept to 400 bytes), so it must not be cut shorter.
					n := 200
					if nk == "ua" {
						n = 400
					}
					if v, ok := scalar(sub[nk], n); ok {
						m[nk] = v
					}
				}
				out[k] = m
			}
		} else if v, ok := scalar(in[k], 200); ok {
			out[k] = v
		}
	}
	return out
}

func scalar(v any, n int) (any, bool) {
	switch x := v.(type) {
	case bool, float64:
		return x, true
	case string:
		return clip(x, n), true
	}
	return nil, false
}

// ---- webhook replay guard ----

var (
	hookMu   sync.Mutex
	hookSeen = map[string]time.Time{}
)

const maxHookIDs = 20000

// webhookSeen reports whether this X-Shopify-Webhook-Id was already processed in the last 24h, and records it.
func webhookSeen(id string) bool {
	if id == "" {
		return false
	}
	hookMu.Lock()
	defer hookMu.Unlock()
	if t, ok := hookSeen[id]; ok && time.Since(t) < 24*time.Hour {
		return true
	}
	if len(hookSeen) >= maxHookIDs {
		for k, t := range hookSeen {
			if time.Since(t) > 24*time.Hour {
				delete(hookSeen, k)
			}
		}
		for k := range hookSeen { // still full: make room, bounded memory beats perfect dedupe
			if len(hookSeen) < maxHookIDs {
				break
			}
			delete(hookSeen, k)
		}
	}
	hookSeen[id] = time.Now()
	return false
}

// ---- remembered page verdicts (RT-15): a session that left memory still gets its last verdict ----

type verdictMemo struct {
	Score   int
	Verdict string
	Reasons []string
	At      time.Time
}

var verdictMemos = map[string]verdictMemo{} // guarded by store.mu

const (
	maxVerdictMemos = 50000
	memoTTL         = 48 * time.Hour
)

// rememberVerdict records a page verdict. Caller holds store.mu.
func rememberVerdict(sid string, sc int, v string, why []string) {
	if _, ok := verdictMemos[sid]; !ok && len(verdictMemos) >= maxVerdictMemos {
		pruneMemosLocked()
		for k := range verdictMemos {
			if len(verdictMemos) < maxVerdictMemos {
				break
			}
			delete(verdictMemos, k)
		}
	}
	verdictMemos[sid] = verdictMemo{sc, v, append([]string(nil), why...), time.Now()}
}

// recallVerdict returns the remembered verdict, expiring it on read. Caller must not hold store.mu.
func recallVerdict(sid string) (verdictMemo, bool) {
	store.mu.Lock()
	defer store.mu.Unlock()
	m, ok := verdictMemos[sid]
	if ok && time.Since(m.At) > memoTTL {
		delete(verdictMemos, sid)
		return verdictMemo{}, false
	}
	return m, ok
}

func pruneMemosLocked() {
	for k, m := range verdictMemos {
		if time.Since(m.At) > memoTTL {
			delete(verdictMemos, k)
		}
	}
}

// ---- checkout entry classification ----

// offsiteEntry: cart permalinks, recovery emails and non-web channels skip the storefront, so no token proves
// nothing. Only the parsed landing path counts: the query string is attacker-controlled.
func offsiteEntry(landing, source string) bool {
	if source != "" && source != "web" {
		return true
	}
	u, err := url.Parse(landing)
	return err == nil && (isCartPermalink(u.Path) || strings.HasPrefix(u.Path, "/checkouts/"))
}

var cartPermalinkRe = regexp.MustCompile(`^/cart/[0-9]+:[0-9]+(,[0-9]+:[0-9]+)*$`)

// isCartPermalink: only /cart/<variant>:<qty>[,<variant>:<qty>...] is a link a shopper clicks. Cart API endpoints
// (/cart/add.js, /cart/update, ...) are called by scripts, so they are not an off-site entry (RT-26).
// Takes the parsed path (no query) and is deliberately strict.
func isCartPermalink(path string) bool { return cartPermalinkRe.MatchString(path) }

// taggable: a tokenless or off-site entry alone is circumstantial (ad-blockers, recovery-email waves), so it is
// shown on the dashboard but never written onto the merchant's orders and customers.
func taggable(verdict string, reasons []string) bool {
	if verdict != "bot" && verdict != "suspect" {
		return false
	}
	for _, r := range reasons {
		if r != "no_browser_token" && r != "offsite_burst" && !strings.HasPrefix(r, "tokenless_burst_") && !strings.HasPrefix(r, "no_token_offsite_entry") {
			return true
		}
	}
	return false
}

// ---- app proxy replay window ----

func freshProxyTimestamp(q url.Values) bool {
	ts, err := strconv.ParseInt(q.Get("timestamp"), 10, 64)
	if err != nil {
		return false
	}
	d := time.Since(time.Unix(ts, 0))
	return d < 10*time.Minute && d > -10*time.Minute
}

// lastForwarded is the entry our own proxy appended: earlier ones were supplied by the client.
func lastForwarded(r *http.Request) string {
	parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	return strings.TrimSpace(parts[len(parts)-1])
}
