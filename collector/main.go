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
	"os"
	"path/filepath"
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
	trapIPs  map[string]time.Time
	log      *os.File
}

var checkouts []checkoutLog

var (
	store  = &Store{sessions: map[string]*Session{}, trapIPs: map[string]time.Time{}}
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
	store.reload(filepath.Join(dataDir, "sessions.jsonl"))
	loadShops(dataDir)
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
	if s == nil || i < 0 || i > 20 {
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
	store.mu.Lock()
	s.JS, s.Collected = in.JS, true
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
	store.mu.Unlock()
	score(s)
	store.persist(s)
	onSessionScored(s)
	writeJSON(w, map[string]any{"score": s.Score, "verdict": s.Verdict})
}

func handleBehavior(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SID string         `json:"sid"`
		B   map[string]any `json:"b"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&in) == nil {
		if s := store.get(in.SID); s != nil {
			store.mu.Lock()
			s.Behavior = in.B
			store.mu.Unlock()
			score(s)
			store.persist(s)
			onSessionScored(s)
		}
	}
	w.WriteHeader(204)
}

type buyIntent struct {
	SID, Variant string
	At           time.Time
	Used         bool
}

var (
	intents   []*buyIntent
	cartLinks = map[string]string{} // checkout cart_token -> session linked through a buy-now intent
)

// linkedSession returns the session already linked to this checkout, or links it to a fresh buy-now intent.
func linkedSession(cartToken string, variants []string) *Session {
	store.mu.Lock()
	sid, ok := cartLinks[cartToken]
	store.mu.Unlock()
	if ok {
		return store.get(sid)
	}
	s := matchIntent(variants)
	if s != nil && cartToken != "" {
		store.mu.Lock()
		cartLinks[cartToken] = s.SID
		store.mu.Unlock()
	}
	return s
}

func handleBuyNow(w http.ResponseWriter, r *http.Request) {
	var in struct{ SID, VID, Variant string }
	if json.NewDecoder(io.LimitReader(r.Body, 2<<10)).Decode(&in) == nil && (store.get(in.SID) != nil || in.VID != "") {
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
		intents = append(intents, &buyIntent{SID: in.SID, Variant: clip(in.Variant, 30), At: time.Now()})
		if len(intents) > 1000 {
			intents = intents[len(intents)-1000:]
		}
		store.mu.Unlock()
	}
	w.WriteHeader(204)
}

// matchIntent finds an unused buy-now intent for one of these variants from the last 3 minutes.
func matchIntent(variants []string) *Session {
	store.mu.Lock()
	defer store.mu.Unlock()
	for i := len(intents) - 1; i >= 0; i-- {
		in := intents[i]
		if in.Used || time.Since(in.At) > 3*time.Minute {
			continue
		}
		for _, v := range variants {
			if v != "" && (in.Variant == v || in.Variant == "") {
				in.Used = true
				return store.sessions[in.SID]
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
	if !verifyProxySig(r.URL.Query()) {
		http.Error(w, "", 401)
		return
	}
	if strings.Contains(r.URL.Path, "/t/") {
		ip := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-For"), ",")[0])
		store.trap(ip)
		log.Printf("proxy trap hit ip=%s ua=%q", ip, r.UserAgent())
	}
	w.WriteHeader(404)
}

func handleDebug(w http.ResponseWriter, r *http.Request) {
	if !hmac.Equal([]byte(r.URL.Query().Get("key")), []byte(os.Getenv("BS_DEBUG_KEY"))) || os.Getenv("BS_DEBUG_KEY") == "" {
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
	} else if s := linkedSession(p.CartToken, variantIDs(p.LineItems)); s != nil && strings.HasPrefix(r.Header.Get("X-Shopify-Topic"), "checkouts/") {
		cl.SID, cl.Path = s.SID, s.Path
		cl.Score, cl.Verdict, cl.Reasons = checkoutScore(s)
		cl.Reasons = append([]string{"linked_buy_now_intent"}, cl.Reasons...)
	} else if strings.HasPrefix(p.LandingSite, "/cart/") || strings.Contains(p.LandingSite, "/checkouts/") || (p.SourceName != "" && p.SourceName != "web") {
		// Cart links from emails/ads, recovery emails and other channels skip the storefront, so a missing token proves nothing.
		cl.Verdict, cl.Reasons = "unverified", []string{"no_token_offsite_entry:" + clip(p.LandingSite, 60) + ":" + p.SourceName}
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
			cl.Score, cl.Verdict, cl.Reasons = 100, "bot", []string{"no_browser_token", fmt.Sprintf("tokenless_burst_%d_in_10m", burst+1)}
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
	if gid := resourceGID(cl.Topic, cl.ID); gid != "" && (cl.Verdict == "bot" || cl.Verdict == "suspect") {
		go func() { // async, never blocks the webhook response
			if tagResource(cl.Shop, gid, cl.Verdict) {
				markTagged(cl.Shop, cl.At, cl.ID)
			}
		}()
	}
	if cl.Verdict == "bot" {
		goAsync(func() { applyActions(cl) }) // shadow/live prevention, off the response path like tagging
	}
	log.Printf("webhook %s id=%s verdict=%s reasons=%v", cl.Topic, idStr(cl.ID), cl.Verdict, cl.Reasons)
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
				if w.Checkout.Valid { // a valid token proves the shop's script was running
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
		noteProbeAt(s.Shop, s.Created)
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

func (st *Store) put(s *Session) {
	st.mu.Lock()
	// Hard cap so a flood of fake sessions can't exhaust memory.
	for len(st.order) >= maxSessions {
		delete(st.sessions, st.order[0])
		st.order = st.order[1:]
	}
	st.sessions[s.SID] = s
	st.order = append(st.order, s.SID)
	st.mu.Unlock()
	noteProbeAt(s.Shop, s.Created)
}

func (st *Store) get(sid string) *Session {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.sessions[sid]
}

func (st *Store) trap(ip string) {
	st.mu.Lock()
	st.trapIPs[ip] = time.Now()
	st.mu.Unlock()
}

func (st *Store) trapped(ip string) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	t, ok := st.trapIPs[ip]
	return ok && time.Since(t) < time.Hour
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
			if s := st.sessions[id]; s != nil && s.Created.Before(cut) {
				delete(st.sessions, id)
			} else {
				keep = append(keep, id)
			}
		}
		st.order = keep
		for ip, t := range st.trapIPs {
			if time.Since(t) > time.Hour {
				delete(st.trapIPs, ip)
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
		if o := r.Header.Get("Origin"); strings.HasSuffix(o, ".myshopify.com") || (o != "" && strings.Contains(","+os.Getenv("BS_ORIGINS")+",", ","+o+",")) {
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
