package main

import (
	"bufio"
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Session struct {
	SID     string    `json:"sid"`
	VID     string    `json:"vid"`
	Shop    string    `json:"shop"`
	Path    string    `json:"path"`
	Created time.Time `json:"created"`
	IP      string    `json:"ip"`
	UA      string    `json:"ua"`
	Lang    string    `json:"lang"`
	CHUA    string    `json:"chua"`
	CHPlat  string    `json:"chplat"`
	JA4     string    `json:"ja4"`
	SYN     SYNInfo   `json:"syn"`
	PowSeed string    `json:"-"`
	PowBits int       `json:"-"`
	PowOK   bool      `json:"pow_ok"`

	ChallengeAns   string `json:"-"`
	ChallengeState string `json:"challenge"` // ok | wrong | missing | csp

	pingSent map[int]time.Time
	AppRTT   []float64 `json:"app_rtt_ms"` // server-measured: response i sent -> request i+1 received
	TCPMin   float64   `json:"tcp_min_ms"`

	JS        map[string]any `json:"js,omitempty"`
	Behavior  map[string]any `json:"beh,omitempty"`
	Collected bool           `json:"collected"`

	Score   int      `json:"score"`
	Verdict string   `json:"verdict"`
	Reasons []string `json:"reasons"`
}

type Store struct {
	mu       sync.Mutex
	sessions map[string]*Session
	order    []string
	trapIPs  map[string][]time.Time // recent /t/ hits per IP (last 3 kept)
	log      *os.File
}

var checkouts []checkoutLog

var (
	store  = &Store{sessions: map[string]*Session{}, trapIPs: map[string][]time.Time{}}
	secret []byte
)

func main() {
	secret = []byte(mustEnv("BS_SECRET"))
	dataDir := envOr("BS_DATA", ".")
	f, err := os.OpenFile(filepath.Join(dataDir, "sessions.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		log.Fatal(err)
	}
	store.log = f
	loadShops(dataDir)                                              // before reload: probe health is only restored for installed shops
	go func() { time.Sleep(20 * time.Second); syncAllShopMeta() }() // after the listeners are up
	store.reload(filepath.Join(dataDir, "sessions.jsonl"))
	go store.janitor()
	go refreshLists()

	// Internal plain-HTTP listener for Shopify webhooks and the app proxy (Caddy forwards to it).
	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/wh/compliance", handleCompliance)
		mux.HandleFunc("/wh/lifecycle", handleLifecycle)
		mux.HandleFunc("/wh/", handleWebhook)
		mux.HandleFunc("/proxy/", handleProxy)
		mux.HandleFunc("/app/api/summary", handleAppSummary)
		mux.HandleFunc("/app/api/settings", handleAppSettings)
		mux.HandleFunc("/app/api/flagged", handleAppFlagged)
		mux.HandleFunc("/app/", handleAppHome)
		// Debug views are only reachable on the box itself (bench uses an SSH tunnel).
		mux.HandleFunc("/debug/sessions", handleDebug)
		// Same internal listener as above: not reachable from the internet.
		mux.HandleFunc("/debug/checkouts", func(w http.ResponseWriter, r *http.Request) {
			store.mu.Lock()
			out := append([]checkoutLog(nil), checkouts...)
			store.mu.Unlock()
			writeJSON(w, out)
		})
		log.Fatal(http.ListenAndServe(envOr("BS_INTERNAL", "127.0.0.1:8444"), mux))
	}()

	mux := http.NewServeMux()
	// Limits are per IP per minute and sized for shared addresses (offices, mobile carriers); they cap abuse, not shoppers.
	mux.HandleFunc("/s", cors(limit("s", 300, handleStart)))
	mux.HandleFunc("/p", cors(limit("p", 4000, handlePing)))
	mux.HandleFunc("/c", cors(limit("c", 300, handleCollect)))
	mux.HandleFunc("/b", cors(limit("b", 600, handleBehavior)))
	mux.HandleFunc("/bn", cors(limit("bn", 300, handleBuyNow)))
	mux.HandleFunc("/bench/verdicts", limit("bench", 120, handleBenchVerdicts))
	mux.HandleFunc("/t/", handleTrap)
	mux.HandleFunc("/healthz", handleHealthz)
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "User-agent: *\nDisallow: /\n") })
	mux.HandleFunc("/fp", func(w http.ResponseWriter, r *http.Request) {
		if !debugOK(r) { // shows the exact JA4/SYN the detector sees: debug key only
			http.Error(w, "", 404)
			return
		}
		fc := connFrom(r)
		out := map[string]any{"ua": r.UserAgent()}
		if fc != nil {
			out["ja4"], out["syn"] = fc.JA4(), fc.syn
		}
		log.Printf("fp ua=%q ja4=%v syn=%+v", r.UserAgent(), out["ja4"], out["syn"])
		writeJSON(w, out)
	})

	ln, err := listenFP(envOr("BS_ADDR", ":8443"))
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{
		Handler: mux,
		TLSConfig: &tls.Config{
			GetCertificate: certLoader(mustEnv("BS_CERT"), mustEnv("BS_KEY")),
			NextProtos:     []string{"http/1.1"}, // HTTP/1.1 keeps one request per round trip, which the RTT check relies on
			MinVersion:     tls.VersionTLS12,
		},
		TLSNextProto:      map[string]func(*http.Server, *tls.Conn, http.Handler){},
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ConnContext: func(ctx contextT, c net.Conn) contextT {
			if tc, ok := c.(*tls.Conn); ok {
				if fc, ok := tc.NetConn().(*fpConn); ok {
					return withConn(ctx, fc)
				}
			}
			return ctx
		},
	}
	log.Printf("listening on %s", ln.Addr())
	log.Fatal(srv.ServeTLS(ln, "", ""))
}

// ---- handlers ----

func handleStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "", 405)
		return
	}
	var in struct{ Shop, Path, VID string }
	json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&in)
	if shopPaused(clip(in.Shop, 100)) { // kill switch: no session, nothing recorded; the probe stops itself
		writeJSON(w, map[string]any{"paused": true})
		return
	}
	fc := connFrom(r)
	s := &Session{
		SID: randHex(12), VID: clip(in.VID, 40), Shop: clip(in.Shop, 100), Path: clip(in.Path, 200),
		Created: time.Now(), IP: clientIP(r), UA: clip(r.UserAgent(), 400),
		Lang: clip(r.Header.Get("Accept-Language"), 100), CHUA: clip(r.Header.Get("Sec-CH-UA"), 200),
		CHPlat: clip(r.Header.Get("Sec-CH-UA-Platform"), 40), PowSeed: randHex(8), PowBits: 12,
		pingSent: map[int]time.Time{},
	}
	src, ans := newChallenge()
	s.ChallengeAns = ans
	if fc != nil {
		s.JA4, s.SYN = fc.JA4(), fc.syn
		if m, _ := fc.MinRTT(); m > 0 {
			s.TCPMin = float64(m) / 1000
		}
	}
	store.put(s)
	// The token only proves our script started a session in a browser; the score is looked up when it's used.
	writeJSON(w, map[string]any{"sid": s.SID, "seed": s.PowSeed, "bits": s.PowBits, "token": signToken(s.SID, s.Shop), "ch": src})
}

// Pings run back to back from a Worker; the gap between our response and the next request is a full round trip
// through every hop (proxy included), measured on our clock so the client cannot shorten it.
func handlePing(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	sid := r.URL.Query().Get("sid")
	i, _ := strconv.Atoi(r.URL.Query().Get("i"))
	s := store.get(sid)
	if s == nil || i < 0 || i > 20 || sessionPaused(sid) {
		w.WriteHeader(204)
		return
	}
	fc := connFrom(r)
	store.mu.Lock()
	if prev, ok := s.pingSent[i-1]; ok {
		s.AppRTT = append(s.AppRTT, float64(now.Sub(prev).Microseconds())/1000)
	}
	if fc != nil {
		m, _ := fc.MinRTT()
		if m > 0 && (s.TCPMin == 0 || float64(m)/1000 < s.TCPMin) {
			s.TCPMin = float64(m) / 1000
		}
	}
	// Stamp before writing: scheduler pauses after this can only lengthen the next sample, never shorten it.
	s.pingSent[i] = time.Now()
	store.mu.Unlock()
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(204)
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func handleCollect(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SID   string         `json:"sid"`
		Nonce string         `json:"nonce"`
		CR    string         `json:"cr"`
		V     int            `json:"v"`
		JS    map[string]any `json:"js"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 32<<10)).Decode(&in) != nil {
		http.Error(w, "", 400)
		return
	}
	s := store.get(in.SID)
	if s == nil {
		http.Error(w, "", 404)
		return
	}
	if sessionPaused(in.SID) {
		writeJSON(w, map[string]any{"paused": true})
		return
	}
	store.mu.Lock()
	oldJS, oldPow, oldCh, oldCol := s.JS, s.PowOK, s.ChallengeState, s.Collected
	s.JS, s.Collected = sanitizeJS(in.JS), true
	s.PowOK = checkPow(s.PowSeed, in.Nonce, s.PowBits)
	switch {
	case in.CR == "csp":
		s.ChallengeState = "csp"
	case in.CR == "" && in.V == 0:
		s.ChallengeState = "ok" // pre-challenge client still cached; nothing to check
	case in.CR == "":
		s.ChallengeState = "missing"
	case hmac.Equal([]byte(in.CR), []byte(s.ChallengeAns)):
		s.ChallengeState = "ok"
	default:
		s.ChallengeState = "wrong"
	}
	unchanged := oldCol && oldPow == s.PowOK && oldCh == s.ChallengeState && reflect.DeepEqual(oldJS, s.JS)
	store.mu.Unlock()
	if !unchanged { // a repeat of the same body must not cost a disk write
		score(s)
		store.persist(s)
		onSessionScored(s)
	}
	store.mu.Lock()
	sc, v := s.Score, s.Verdict
	store.mu.Unlock()
	writeJSON(w, map[string]any{"score": sc, "verdict": v})
}

func handleBehavior(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SID string         `json:"sid"`
		B   map[string]any `json:"b"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&in) == nil {
		if s := store.get(in.SID); s != nil && !sessionPaused(in.SID) {
			nb := sanitizeBehavior(in.B)
			store.mu.Lock()
			same := reflect.DeepEqual(s.Behavior, nb)
			s.Behavior = nb
			store.mu.Unlock()
			if !same {
				score(s)
				store.persist(s)
				onSessionScored(s)
			}
		}
	}
	w.WriteHeader(204)
}

type buyIntent struct {
	SID, Shop, Variant string
	At                 time.Time
	Used               bool
}

var (
	intents   []*buyIntent
	cartLinks = map[string]string{} // checkout cart_token -> session linked through a buy-now intent
	sidLinks  = map[string]int{}    // session -> checkouts linked to it through intents (max 3, like tokenUse)
)

// linkedSession returns the session already linked to this checkout, or links it to a fresh buy-now intent.
func linkedSession(shop, cartToken string, variants []string) *Session {
	store.mu.Lock()
	sid, ok := cartLinks[cartToken]
	store.mu.Unlock()
	if ok {
		return store.get(sid)
	}
	s := matchIntent(shop, variants)
	if s != nil && cartToken != "" {
		store.mu.Lock()
		cartLinks[cartToken] = s.SID
		store.mu.Unlock()
	}
	return s
}

func handleBuyNow(w http.ResponseWriter, r *http.Request) {
	var in struct{ SID, VID, Variant string }
	if json.NewDecoder(io.LimitReader(r.Body, 2<<10)).Decode(&in) == nil && (store.get(in.SID) != nil || in.VID != "") && !sessionPaused(in.SID) {
		store.mu.Lock()
		// Early clicks (before the probe started) only know the visitor; use their latest page session.
		if in.SID == "" {
			var last *Session
			for _, o := range store.sessions {
				if o.VID == in.VID && (last == nil || o.Created.After(last.Created)) {
					last = o
				}
			}
			if last != nil {
				in.SID = last.SID
			}
		}
		// An intent only counts for the shop it came from: the session's, else the page's Origin.
		shop := ""
		if s := store.sessions[in.SID]; s != nil {
			shop = strings.ToLower(s.Shop)
		}
		if shop == "" {
			if u, err := url.Parse(r.Header.Get("Origin")); err == nil && strings.HasSuffix(u.Hostname(), ".myshopify.com") {
				shop = strings.ToLower(u.Hostname())
			}
		}
		fresh := in.SID != "" && shop != "" && in.Variant != ""
		for _, o := range intents { // one intent per session per 3 minutes
			if fresh && o.SID == in.SID && time.Since(o.At) < 3*time.Minute {
				fresh = false
			}
		}
		if fresh && store.sessions[in.SID] != nil {
			intents = append(intents, &buyIntent{SID: in.SID, Shop: shop, Variant: clip(in.Variant, 30), At: time.Now()})
			if len(intents) > 1000 {
				intents = intents[len(intents)-1000:]
			}
		}
		store.mu.Unlock()
	}
	w.WriteHeader(204)
}

// matchIntent finds an unused buy-now intent of this shop for one of these variants from the last 3 minutes.
// An exact, non-empty variant is required, and one session links to at most 3 checkouts.
func matchIntent(shop string, variants []string) *Session {
	store.mu.Lock()
	defer store.mu.Unlock()
	shop = strings.ToLower(shop)
	for i := len(intents) - 1; i >= 0; i-- {
		in := intents[i]
		if in.Used || in.Shop != shop || in.Variant == "" || time.Since(in.At) > 3*time.Minute {
			continue
		}
		for _, v := range variants {
			if v == in.Variant {
				s := store.sessions[in.SID]
				if s == nil || sidLinks[in.SID] >= 3 {
					continue
				}
				in.Used = true
				sidLinks[in.SID]++
				return s
			}
		}
	}
	return nil
}

func handleTrap(w http.ResponseWriter, r *http.Request) {
	store.trap(clientIP(r))
	log.Printf("trap hit ip=%s ua=%q path=%s", clientIP(r), r.UserAgent(), r.URL.Path)
	w.WriteHeader(404)
}

// App proxy: /apps/bs/* on the shop is forwarded here by Shopify (through Caddy).
func handleProxy(w http.ResponseWriter, r *http.Request) {
	if !verifyProxySig(r.URL.Query()) || !freshProxyTimestamp(r.URL.Query()) {
		http.Error(w, "", 401)
		return
	}
	if strings.Contains(r.URL.Path, "/t/") {
		ip := lastForwarded(r) // the entry our proxy appended; earlier ones are client-supplied
		store.trap(ip)
		log.Printf("proxy trap hit ip=%s ua=%q", ip, r.UserAgent())
	}
	w.WriteHeader(404)
}

func debugOK(r *http.Request) bool {
	return os.Getenv("BS_DEBUG_KEY") != "" && hmac.Equal([]byte(r.URL.Query().Get("key")), []byte(os.Getenv("BS_DEBUG_KEY")))
}

func handleDebug(w http.ResponseWriter, r *http.Request) {
	if !debugOK(r) {
		http.Error(w, "", 404)
		return
	}
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	if n <= 0 || n > 500 {
		n = 50
	}
	store.mu.Lock()
	var out []*Session
	for i := len(store.order) - 1; i >= 0 && len(out) < n; i-- {
		if s := store.sessions[store.order[i]]; s != nil {
			out = append(out, s)
		}
	}
	store.mu.Unlock()
	for _, s := range out {
		score(s)
	}
	writeJSON(w, out)
}

// ---- Shopify webhooks ----

type checkoutLog struct {
	At        time.Time `json:"at"`
	Topic     string    `json:"topic"`
	ID        any       `json:"id"`
	Shop      string    `json:"shop"`
	Token     string    `json:"token"`
	Valid     bool      `json:"token_valid"`
	SID       string    `json:"sid"`
	Path      string    `json:"path"`
	CartToken string    `json:"cart_token"`
	Score     int       `json:"score"`
	Verdict   string    `json:"verdict"`
	Reasons   []string  `json:"reasons"`
	Name      string    `json:"name,omitempty"`   // order name like "#1042", orders only
	Tagged    bool      `json:"tagged,omitempty"` // set by markTagged once tagsAdd succeeded
	Action    string    `json:"action,omitempty"` // would_hold | held | hold_failed | would_block, set by markAction
	Bench     string    `json:"bench,omitempty"`  // test tag from the `bench` note attribute (see bench.go)
}

func handleWebhook(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	mac := hmac.New(sha256.New, []byte(os.Getenv("SHOPIFY_SECRET")))
	mac.Write(body)
	if !hmac.Equal([]byte(base64.StdEncoding.EncodeToString(mac.Sum(nil))), []byte(r.Header.Get("X-Shopify-Hmac-Sha256"))) {
		http.Error(w, "", 401)
		return
	}
	// Merchant kill switch: a paused shop's checkout, order and customer webhooks are acknowledged and dropped
	// (no verdict, log, tag, hold or block). Compliance and lifecycle webhooks use their own handlers.
	if t := r.Header.Get("X-Shopify-Topic"); strings.HasPrefix(t, "checkouts/") || strings.HasPrefix(t, "orders/") || strings.HasPrefix(t, "customers/") {
		if shopPaused(r.Header.Get("X-Shopify-Shop-Domain")) {
			w.WriteHeader(200)
			return
		}
	}
	if webhookSeen(r.Header.Get("X-Shopify-Webhook-Id")) { // Shopify redelivers; replays must not re-judge or re-tag
		w.WriteHeader(200)
		return
	}
	var p struct {
		ID          any    `json:"id"`
		Name        string `json:"name"`
		Tags        string `json:"tags"`
		LandingSite string `json:"landing_site"`
		CartToken   string `json:"cart_token"`
		LineItems   []struct {
			VariantID any `json:"variant_id"`
		} `json:"line_items"`
		SourceName     string `json:"source_name"`
		NoteAttributes []struct {
			Name  string `json:"name"`
			Value any    `json:"value"`
		} `json:"note_attributes"`
	}
	json.Unmarshal(body, &p)
	shopDomain := r.Header.Get("X-Shopify-Shop-Domain")
	cl := checkoutLog{At: time.Now(), Topic: r.Header.Get("X-Shopify-Topic"), ID: p.ID, Shop: shopDomain}
	for _, a := range p.NoteAttributes {
		if a.Name == "_bs" {
			cl.Token, _ = a.Value.(string)
		}
		if a.Name == "bench" {
			if v, _ := a.Value.(string); benchTagRe.MatchString(clip(v, 80)) {
				cl.Bench = clip(v, 80)
			}
		}
	}
	for _, t := range strings.Split(p.Tags, ",") {
		if t = strings.TrimSpace(t); strings.HasPrefix(t, "bs-") {
			cl.Token = strings.TrimPrefix(t, "bs-")
		}
	}
	if sid, ok := verifyToken(cl.Token, shopDomain); ok {
		cl.Valid, cl.SID = true, sid
		if s := store.get(sid); s != nil {
			cl.Score, cl.Verdict, cl.Reasons = checkoutScore(s)
			cl.Path = s.Path
		} else if m, ok := recallVerdict(sid); ok {
			// The page session aged out of memory, but waiting must not erase what we saw: keep its last verdict.
			cl.Score, cl.Verdict, cl.Reasons = m.Score, m.Verdict, append(append([]string(nil), m.Reasons...), "session_expired")
		} else {
			cl.Verdict, cl.Reasons = "unverified", []string{"session_expired"}
		}
		// One page session belongs to one shopper's cart; a token showing up on many carts was harvested.
		if n := tokenUse(sid, p.CartToken); n > 2 {
			cl.Score, cl.Verdict = 100, "bot"
			cl.Reasons = append(cl.Reasons, fmt.Sprintf("HARD:token_reused_on_%d_carts", n))
		}
	} else if topic := r.Header.Get("X-Shopify-Topic"); topic == "customers/create" && !strings.Contains(p.Tags, "newsletter") {
		// Customers created by checkout or the admin are judged through their checkout, not here.
		cl.Verdict, cl.Reasons = "not_evaluated", []string{"not_a_storefront_form"}
	} else if s := linkedSession(shopDomain, p.CartToken, variantIDs(p.LineItems)); s != nil && strings.HasPrefix(r.Header.Get("X-Shopify-Topic"), "checkouts/") {
		cl.SID, cl.Path = s.SID, s.Path
		cl.Score, cl.Verdict, cl.Reasons = checkoutScore(s)
		cl.Reasons = append([]string{"linked_buy_now_intent"}, cl.Reasons...)
	} else if offsiteEntry(p.LandingSite, p.SourceName) {
		// Cart links from emails/ads, recovery emails and other channels skip the storefront, so a missing token proves nothing.
		cl.Verdict, cl.Reasons = "unverified", []string{"no_token_offsite_entry:" + clip(p.LandingSite, 60) + ":" + p.SourceName}
		// ...but a wave of them on one shop is worth a label (never a tag or an action: recovery emails go out in waves).
		n := 0
		store.mu.Lock()
		for _, c := range checkouts {
			if c.Shop == shopDomain && c.Topic == "checkouts/create" && !c.Valid && time.Since(c.At) < 10*time.Minute && c.CartToken != p.CartToken &&
				len(c.Reasons) > 0 && strings.HasPrefix(c.Reasons[0], "no_token_offsite_entry") {
				n++
			}
		}
		store.mu.Unlock()
		if n >= 8 {
			cl.Score, cl.Verdict, cl.Reasons = 60, "suspect", append(cl.Reasons, "offsite_burst")
		}
	} else {
		// No token: our script never ran before this checkout. One alone could be a very fast human,
		// so it is "suspect"; a burst of them is how cart-API bot attacks look.
		burst := 0
		store.mu.Lock()
		for _, c := range checkouts {
			if c.Shop == shopDomain && c.Topic == "checkouts/create" && !c.Valid && time.Since(c.At) < 10*time.Minute && c.CartToken != p.CartToken {
				burst++
			}
		}
		store.mu.Unlock()
		if !probeSeen(shopDomain, 24*time.Hour) {
			// Our script hasn't started a single session for this shop in a day (embed off, blocked, collector
			// unreachable), so the missing token says nothing about the shopper. Never a verdict, never an action.
			cl.Verdict, cl.Reasons = "unverified", []string{"probe_not_running"}
		} else if burst >= 2 {
			// A missing token alone is never proof (ad-blockers, privacy browsers), so a burst caps at "suspect".
			cl.Score, cl.Verdict, cl.Reasons = 65, "suspect", []string{"no_browser_token", fmt.Sprintf("tokenless_burst_%d_in_10m", burst+1)}
		} else {
			cl.Score, cl.Verdict, cl.Reasons = 60, "suspect", []string{"no_browser_token"}
		}
	}
	cl.CartToken = p.CartToken
	if strings.HasPrefix(cl.Topic, "orders/") {
		cl.Name = p.Name
	}
	b, _ := json.Marshal(cl)
	store.mu.Lock()
	store.log.Write(append([]byte(`{"checkout":`), append(b, '}', '\n')...))
	checkouts = append(checkouts, cl)
	if len(checkouts) > maxCheckouts {
		checkouts = checkouts[len(checkouts)-maxCheckouts:]
	}
	store.mu.Unlock()
	// Tag after the entry is logged so markTagged can find it.
	if gid := resourceGID(cl.Topic, cl.ID); gid != "" && taggable(cl.Verdict, cl.Reasons) {
		go func() { // async, never blocks the webhook response
			if tagResource(cl.Shop, gid, cl.Verdict) {
				markTagged(cl.Shop, cl.At, cl.ID)
			}
		}()
	}
	if cl.Verdict == "bot" {
		goAsync(func() { applyActions(cl) }) // shadow/live prevention, off the response path like tagging
	}
	log.Printf("webhook %s id=%s verdict=%s reasons=%q", cl.Topic, idStr(cl.ID), cl.Verdict, cl.Reasons) // %q: landing_site is client-controlled
	w.WriteHeader(200)
}

func verifyProxySig(q map[string][]string) bool {
	sig := ""
	var parts []string
	for k, v := range q {
		if k == "signature" {
			sig = strings.Join(v, "")
			continue
		}
		parts = append(parts, k+"="+strings.Join(v, ","))
	}
	sort.Strings(parts)
	mac := hmac.New(sha256.New, []byte(os.Getenv("SHOPIFY_SECRET")))
	mac.Write([]byte(strings.Join(parts, "")))
	return sig != "" && hmac.Equal([]byte(hex.EncodeToString(mac.Sum(nil))), []byte(sig))
}

// ---- store ----

// reload restores the last two hours from the append-only log so restarts don't forget live visitors.
func (st *Store) reload(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	// Verdicts feed the 7/30-day dashboard, so keep 30 days; raw sessions are only needed for 2 hours.
	cut, verdictCut := time.Now().Add(-2*time.Hour), time.Now().AddDate(0, 0, -30)
	for sc.Scan() {
		line := sc.Bytes()
		if bytes.HasPrefix(line, []byte(`{"checkout":`)) {
			var w struct{ Checkout checkoutLog }
			if json.Unmarshal(line, &w) == nil && w.Checkout.At.After(verdictCut) {
				checkouts = append(checkouts, w.Checkout)
				if w.Checkout.Valid && shopGet(strings.ToLower(w.Checkout.Shop)) != nil { // a valid token proves an installed shop's script ran
					noteProbeAt(w.Checkout.Shop, w.Checkout.At)
				}
			}
			continue
		}
		if bytes.HasPrefix(line, []byte(`{"acted":`)) {
			var w struct{ Acted actedMark }
			if json.Unmarshal(line, &w) == nil {
				for i := len(checkouts) - 1; i >= 0; i-- {
					if c := &checkouts[i]; c.Shop == w.Acted.Shop && c.At.Equal(w.Acted.At) && idStr(c.ID) == w.Acted.ID {
						c.Action = w.Acted.Action
						break
					}
				}
			}
			continue
		}
		if bytes.HasPrefix(line, []byte(`{"tagged":`)) {
			var w struct{ Tagged taggedMark }
			if json.Unmarshal(line, &w) == nil {
				for i := len(checkouts) - 1; i >= 0; i-- {
					if c := &checkouts[i]; c.Shop == w.Tagged.Shop && c.At.Equal(w.Tagged.At) && idStr(c.ID) == w.Tagged.ID {
						c.Tagged = true
						break
					}
				}
			}
			continue
		}
		s := &Session{}
		if json.Unmarshal(line, s) != nil || s.SID == "" || s.Created.Before(cut) {
			continue
		}
		s.pingSent = map[int]time.Time{}
		if _, ok := st.sessions[s.SID]; !ok {
			st.order = append(st.order, s.SID)
		}
		st.sessions[s.SID] = s
		if shopGet(strings.ToLower(s.Shop)) != nil {
			noteProbeAt(s.Shop, s.Created)
		}
	}
	log.Printf("reloaded %d sessions, %d checkouts", len(st.sessions), len(checkouts))
}

const maxSessions = 100000

// ~400 bytes each: 30k verdicts is ~12 MB, enough for 30 days on a busy store within the service's memory cap.
const maxCheckouts = 30000

type taggedMark struct {
	Shop string    `json:"shop"`
	At   time.Time `json:"at"`
	ID   string    `json:"id"`
}

const maxSessionsPerIP = 300

func (st *Store) put(s *Session) {
	st.mu.Lock()
	// Hard cap so a flood of fake sessions can't exhaust memory.
	for len(st.order) >= maxSessions {
		delete(st.sessions, st.order[0])
		st.order = st.order[1:]
	}
	// One address can't hold more than 300 live sessions: its oldest goes first, so a flood from one IP
	// only ever evicts that IP's own sessions (and a new real visitor behind a shared IP still gets one).
	n, oldest := 0, ""
	for id, o := range st.sessions {
		if o.IP == s.IP {
			n++
			if oldest == "" || o.Created.Before(st.sessions[oldest].Created) {
				oldest = id
			}
		}
	}
	if n >= maxSessionsPerIP {
		delete(st.sessions, oldest)
	}
	st.sessions[s.SID] = s
	st.order = append(st.order, s.SID)
	st.mu.Unlock()
	// Only installed shops count as "probe running": a spoofed shop name must not switch judging on for a victim.
	if shopGet(strings.ToLower(s.Shop)) != nil {
		noteProbeAt(s.Shop, s.Created)
	}
}

func (st *Store) get(sid string) *Session {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.sessions[sid]
}

const maxTrapIPs = 10000

func (st *Store) trap(ip string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if _, ok := st.trapIPs[ip]; !ok && len(st.trapIPs) >= maxTrapIPs {
		st.pruneTrapsLocked()
		if len(st.trapIPs) >= maxTrapIPs {
			return
		}
	}
	h := append(st.trapIPs[ip], time.Now())
	if len(h) > 3 {
		h = h[len(h)-3:]
	}
	st.trapIPs[ip] = h
}

// trapped returns how many honeypot hits this IP made in the last hour (at most 3 are kept).
func (st *Store) trapped(ip string) int {
	st.mu.Lock()
	defer st.mu.Unlock()
	n := 0
	for _, t := range st.trapIPs[ip] {
		if time.Since(t) < time.Hour {
			n++
		}
	}
	return n
}

func (st *Store) pruneTrapsLocked() {
	for ip, h := range st.trapIPs {
		if time.Since(h[len(h)-1]) > time.Hour {
			delete(st.trapIPs, ip)
		}
	}
}

func (st *Store) persist(s *Session) {
	st.mu.Lock()
	defer st.mu.Unlock()
	b, _ := json.Marshal(s)
	st.log.Write(append(b, '\n'))
}

// Sessions live in memory for 2h; the JSONL file keeps the history for analysis.
func (st *Store) janitor() {
	// Daily: drop anything older than 30 days from disk (IPs are personal data; the privacy policy promises 30 days).
	go func() {
		for ; ; time.Sleep(24 * time.Hour) {
			cut := time.Now().AddDate(0, 0, -30)
			rewriteSessionsFile(func(s *Session) bool { return s.Created.Before(cut) }, func(c checkoutLog) bool { return c.At.Before(cut) })
		}
	}()
	go func() { // safety net for a missed plan-change webhook
		for ; ; time.Sleep(time.Hour) {
			reconcileLiveBlock()
		}
	}()
	for range time.Tick(5 * time.Minute) {
		pruneProbes()
		pruneBlockedLists()
		heldMu.Lock()
		for g, t := range heldOrders {
			if time.Since(t) > 24*time.Hour {
				delete(heldOrders, g)
			}
		}
		heldMu.Unlock()
		cut := time.Now().Add(-2 * time.Hour)
		st.mu.Lock()
		keep := st.order[:0]
		for _, id := range st.order {
			if s := st.sessions[id]; s == nil || s.Created.Before(cut) { // nil: evicted or redacted earlier
				if s != nil {
					delete(st.sessions, id)
				}
			} else {
				keep = append(keep, id)
			}
		}
		st.order = keep
		st.pruneTrapsLocked()
		pruneMemosLocked()
		for sid := range sidLinks {
			if st.sessions[sid] == nil {
				delete(sidLinks, sid)
			}
		}
		for sid, m := range tokenCarts {
			for c, t := range m {
				if time.Since(t) > 24*time.Hour {
					delete(m, c)
				}
			}
			if len(m) == 0 {
				delete(tokenCarts, sid)
			}
		}
		for k, sid := range cartLinks {
			if st.sessions[sid] == nil {
				delete(cartLinks, k)
			}
		}
		st.mu.Unlock()
	}
}

// ---- helpers ----

func checkPow(seed, nonce string, bits int) bool {
	if nonce == "" || len(nonce) > 32 {
		return false
	}
	h := sha256.Sum256([]byte(seed + nonce))
	for i := 0; i < bits; i++ {
		if h[i/8]&(0x80>>(i%8)) != 0 {
			return false
		}
	}
	return true
}

// Tokens are bound to the shop, so one harvested on another store is worthless here.
func signToken(sid, shop string) string {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte(sid + "|" + strings.ToLower(shop)))
	return sid + "." + hex.EncodeToString(m.Sum(nil))[:24]
}

func verifyToken(t, shop string) (string, bool) {
	sid, _, ok := strings.Cut(t, ".")
	return sid, ok && shop != "" && hmac.Equal([]byte(signToken(sid, shop)), []byte(t))
}

var (
	tokenCarts = map[string]map[string]time.Time{}
	limits     = map[string]int{}
	limitReset = time.Now()
)

// tokenUse records that a token's session tagged this cart and returns how many carts it has tagged in 24h.
func tokenUse(sid, cart string) int {
	store.mu.Lock()
	defer store.mu.Unlock()
	m := tokenCarts[sid]
	if m == nil {
		m = map[string]time.Time{}
		tokenCarts[sid] = m
	}
	if cart != "" {
		m[cart] = time.Now()
	}
	return len(m)
}

func limit(name string, perMin int, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := name + "|" + clientIP(r)
		store.mu.Lock()
		if time.Since(limitReset) > time.Minute {
			limits, limitReset = map[string]int{}, time.Now()
		}
		limits[key]++
		over := limits[key] > perMin
		store.mu.Unlock()
		if over {
			http.Error(w, "", http.StatusTooManyRequests)
			return
		}
		h(w, r)
	}
}

// Only storefronts may read our responses; scripts can still call us, which is what the scoring is for.
func cors(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// These endpoints take no cookies and return nothing secret, so any https storefront (custom domains
		// included) may read them; the token only proves the script ran, and scripts can call us anyway.
		if o := r.Header.Get("Origin"); strings.HasPrefix(o, "https://") || (o != "" && strings.Contains(","+os.Getenv("BS_ORIGINS")+",", ","+o+",")) {
			w.Header().Set("Access-Control-Allow-Origin", o)
			w.Header().Set("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		h(w, r)
	}
}

func certLoader(certPath, keyPath string) func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	var mu sync.Mutex
	var cert *tls.Certificate
	var loaded time.Time
	return func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
		mu.Lock()
		defer mu.Unlock()
		// Caddy renews the file in place; reload hourly.
		if cert == nil || time.Since(loaded) > time.Hour {
			c, err := tls.LoadX509KeyPair(certPath, keyPath)
			if err != nil && cert == nil {
				return nil, err
			}
			if err == nil {
				cert, loaded = &c, time.Now()
			}
		}
		return cert, nil
	}
}

func clientIP(r *http.Request) string { h, _, _ := net.SplitHostPort(r.RemoteAddr); return h }

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func randHex(n int) string { b := make([]byte, n); rand.Read(b); return hex.EncodeToString(b) }

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("missing env %s", k)
	}
	return v
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func variantIDs[T any](items []T) []string {
	var out []string
	for _, it := range items {
		b, _ := json.Marshal(it)
		var v struct {
			VariantID any `json:"variant_id"`
		}
		json.Unmarshal(b, &v)
		if v.VariantID != nil {
			out = append(out, strings.TrimSuffix(fmt.Sprintf("%.0f", v.VariantID), ".0"))
		}
	}
	return out
}
