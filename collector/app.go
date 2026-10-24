package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const clientID = "5106b920a85e17f5bf3fc7ad48c04956"
const apiVersion = "2026-10"

var startTime = time.Now()

// ---- per-shop store: offline token (encrypted) + settings ----

type shopRec struct {
	Token     string `json:"token"` // base64 AES-GCM(nonce||ciphertext), empty until token exchange runs
	TagOrders bool   `json:"tag_orders"`
	// Pro prevention settings. Mode is "label" (default), "hold" or "block"; Shadow nil/true = log only.
	// Only effectiveMode/shadowOn may be used to decide anything: they apply the plan check.
	Mode   string `json:"mode,omitempty"`
	Shadow *bool  `json:"shadow,omitempty"`
	// Paused is the merchant's kill switch, free on every plan. While set, nothing for this shop is
	// checked, logged, tagged, held or blocked. Mode/Shadow/TagOrders are kept as they were.
	Paused bool `json:"paused,omitempty"`
	// Expiring offline tokens (required by Shopify): access token lasts 1h, refresh token 90 days.
	Refresh        string `json:"refresh,omitempty"` // encrypted like Token
	Expires        int64  `json:"expires,omitempty"` // unix seconds; 0 = legacy non-expiring token
	RefreshExpires int64  `json:"refresh_expires,omitempty"`
}

var shopsDB = struct {
	mu   sync.Mutex
	m    map[string]*shopRec
	path string
}{m: map[string]*shopRec{}}

func loadShops(dataDir string) {
	shopsDB.path = filepath.Join(dataDir, "shops.json")
	b, err := os.ReadFile(shopsDB.path)
	if err != nil {
		return
	}
	shopsDB.mu.Lock()
	json.Unmarshal(b, &shopsDB.m)
	shopsDB.mu.Unlock()
}

// saveShops persists the whole map; caller must hold shopsDB.mu.
func saveShopsLocked() {
	b, _ := json.Marshal(shopsDB.m)
	tmp := shopsDB.path + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		os.Rename(tmp, shopsDB.path)
	}
}

func shopGet(shop string) *shopRec {
	shopsDB.mu.Lock()
	defer shopsDB.mu.Unlock()
	return shopsDB.m[shop]
}

func shopSetToken(shop, offlineToken string) {
	enc, err := encrypt([]byte(offlineToken))
	if err != nil {
		log.Printf("encrypt offline token for %s: %v", shop, err)
		return
	}
	shopsDB.mu.Lock()
	r := shopsDB.m[shop]
	if r == nil {
		r = &shopRec{TagOrders: true} // default on, per spec
		shopsDB.m[shop] = r
	}
	r.Token = base64.StdEncoding.EncodeToString(enc)
	saveShopsLocked()
	shopsDB.mu.Unlock()
}

func shopSetTagOrders(shop string, on bool) {
	shopsDB.mu.Lock()
	r := shopsDB.m[shop]
	if r == nil {
		r = &shopRec{TagOrders: true}
		shopsDB.m[shop] = r
	}
	r.TagOrders = on
	saveShopsLocked()
	shopsDB.mu.Unlock()
}

// shopPaused reports the merchant kill switch. Unknown shops are never paused.
func shopPaused(shop string) bool {
	r := shopGet(strings.ToLower(shop))
	if r == nil {
		r = shopGet(shop)
	}
	return r != nil && r.Paused
}

func shopSetPaused(shop string, on bool) {
	shopsDB.mu.Lock()
	r := shopsDB.m[shop]
	if r == nil {
		r = &shopRec{TagOrders: true}
		shopsDB.m[shop] = r
	}
	r.Paused = on
	saveShopsLocked()
	shopsDB.mu.Unlock()
}

// sessionPaused is true when the session belongs to a paused shop.
func sessionPaused(sid string) bool {
	s := store.get(sid)
	if s == nil {
		return false
	}
	store.mu.Lock()
	shop := s.Shop
	store.mu.Unlock()
	return shopPaused(shop)
}

func shopDeleteLocked(shop string) {
	delete(shopsDB.m, shop)
	saveShopsLocked()
}

// ---- AES-GCM at rest, keyed from the same BS_SECRET the collector already has ----

func encrypt(plain []byte) ([]byte, error) {
	key := sha256.Sum256(secret)
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plain, nil), nil
}

func decrypt(enc []byte) ([]byte, error) {
	key := sha256.Sum256(secret)
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(enc) < gcm.NonceSize() {
		return nil, fmt.Errorf("ciphertext too short")
	}
	nonce, ct := enc[:gcm.NonceSize()], enc[gcm.NonceSize():]
	return gcm.Open(nil, nonce, ct, nil)
}

func offlineToken(shop string) (string, bool) {
	r := shopGet(shop)
	if r == nil || r.Token == "" {
		return "", false
	}
	if r.Expires != 0 && time.Now().Unix() > r.Expires-300 {
		return refreshOfflineToken(shop)
	}
	enc, err := base64.StdEncoding.DecodeString(r.Token)
	if err != nil {
		return "", false
	}
	tok, err := decrypt(enc)
	if err != nil {
		return "", false
	}
	return string(tok), true
}

// ---- session token (JWT HS256) verification ----

// verifySessionToken checks the embedded app's id token and returns the shop domain from `dest`.
func verifySessionToken(tok string) (shop string, ok bool) {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return "", false
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || os.Getenv("SHOPIFY_SECRET") == "" {
		return "", false
	}
	mac := hmac.New(sha256.New, []byte(os.Getenv("SHOPIFY_SECRET")))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal(mac.Sum(nil), sig) {
		return "", false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", false
	}
	var claims struct {
		Aud  string `json:"aud"`
		Exp  int64  `json:"exp"`
		Nbf  int64  `json:"nbf"`
		Dest string `json:"dest"`
	}
	if json.Unmarshal(payload, &claims) != nil || claims.Aud != clientID {
		return "", false
	}
	// 10s leeway: Shopify's clock and ours drift a little, and a spurious 401 breaks the app home.
	now := time.Now().Unix()
	if claims.Exp == 0 || now >= claims.Exp+10 || (claims.Nbf != 0 && now < claims.Nbf-10) {
		return "", false
	}
	shop = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(claims.Dest, "https://"), "http://"), "/")
	if !strings.HasSuffix(shop, ".myshopify.com") || strings.ContainsAny(shop, "/?#@") {
		return "", false
	}
	return shop, true
}


// ensureOfflineToken runs token exchange once per shop, using whichever valid session token we have in hand.
func ensureOfflineToken(shop, sessionToken string) {
	if r := shopGet(shop); r != nil && r.Token != "" && r.Expires != 0 && r.RefreshExpires > time.Now().Unix()+86400 {
		return
	}
	ts, err := exchangeExpiringToken(shop, sessionToken)
	if err != nil {
		log.Printf("token exchange for %s: %v", shop, err)
		return
	}
	shopSetTokens(shop, ts)
}

// ---- tagging (free on every plan; it only labels, never blocks or cancels anything) ----

// resourceGID maps a webhook topic to the Admin GraphQL node the verdict should be tagged on.
// Checkouts aren't orders yet, so only orders/* and customers/* get a gid.
func resourceGID(topic string, id any) string {
	n := idStr(id)
	switch {
	case strings.HasPrefix(topic, "orders/"):
		return "gid://shopify/Order/" + n
	case strings.HasPrefix(topic, "customers/"):
		return "gid://shopify/Customer/" + n
	}
	return ""
}

// tagResource adds a botsense:<verdict> tag via Admin GraphQL. Called in a goroutine so it never
// delays the webhook's 200. Retries once on transient failure; gives up quietly otherwise.
// Reports whether the tag was actually added.
func tagResource(shop, gid, verdict string) bool {
	r := shopGet(shop)
	if r == nil || !r.TagOrders {
		return false
	}
	tok, ok := offlineToken(shop)
	if !ok {
		return false
	}
	return sendTagMutation(shop, tok, gid, verdict)
}

// markTagged records a successful tagsAdd on the logged webhook entry, so the app home can say "Tagged".
func markTagged(shop string, at time.Time, id any) {
	store.mu.Lock()
	defer store.mu.Unlock()
	for i := len(checkouts) - 1; i >= 0; i-- {
		if c := &checkouts[i]; c.Shop == shop && c.At.Equal(at) && idStr(c.ID) == idStr(id) {
			c.Tagged = true
			// Persist so the "Tagged" status survives restarts.
			b, _ := json.Marshal(map[string]taggedMark{"tagged": {Shop: shop, At: at, ID: idStr(id)}})
			store.log.Write(append(b, '\n'))
			return
		}
	}
}

// activePlanFn/sendTagMutation are test seams: unit tests swap these (plan-gated prevention, tagging)
// without hitting the network. Production always points them at activePlan and doSendTagMutation.
var (
	activePlanFn    = activePlan
	sendTagMutation = doSendTagMutation
)

// doSendTagMutation adds a botsense:<verdict> tag via Admin GraphQL. Retries once on transient failure;
// gives up quietly otherwise.
func doSendTagMutation(shop, tok, gid, verdict string) bool {
	q := fmt.Sprintf(`mutation { tagsAdd(id: %q, tags: [%q]) { userErrors { message } } }`, gid, "botsense:"+verdict)
	body, _ := json.Marshal(map[string]string{"query": q})
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		req, _ := http.NewRequest("POST", "https://"+shop+"/admin/api/"+apiVersion+"/graphql.json", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Shopify-Access-Token", tok)
		resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
		if err == nil {
			// GraphQL reports failures (e.g. a missing scope) inside a 200 response.
			var out struct {
				Errors []any `json:"errors"`
				Data   struct {
					TagsAdd struct {
						UserErrors []struct{ Message string } `json:"userErrors"`
					} `json:"tagsAdd"`
				} `json:"data"`
			}
			json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&out)
			resp.Body.Close()
			if resp.StatusCode < 300 && len(out.Errors) == 0 && len(out.Data.TagsAdd.UserErrors) == 0 {
				return true
			}
			lastErr = fmt.Errorf("status %d errors %v %v", resp.StatusCode, out.Errors, out.Data.TagsAdd.UserErrors)
		} else {
			lastErr = err
		}
		time.Sleep(500 * time.Millisecond)
	}
	log.Printf("tagResource %s %s: %v", shop, gid, lastErr)
	return false
}

// ---- app home ----

// activateEmbedURL sends the merchant straight to turning on the theme app embed.
func activateEmbedURL(shop string) string {
	return "https://" + shop + "/admin/themes/current/editor?context=apps&activateAppId=" + clientID + "/probe"
}

// reasonSentence turns a score reason code into a plain-English sentence for merchants.
// Plain words for store owners; most aren't technical.
var reasonSentences = map[string]string{
	"no_interaction_before_checkout": "Got to checkout without a single click, tap or key press",
	"no_browser_token":               "Checked out without ever opening your store's pages",
	"webdriver":                      "The browser is being remote-controlled by software",
	"cdp_attached":                   "The browser looks like it's being remote-controlled",
	"ua_headless":                    "An invisible browser that bots use, with no screen",
	"dead_center_mouse_click":        "Clicked the exact centre of buttons, which people never do",
	"only_untrusted_events":          "Every click was faked by software, not made by a person",
	"teleport_clicks":                "Clicked without moving the mouse there first",
	"metronome_moves":                "The mouse moved in perfectly even, machine-like steps",
	"window_larger_than_screen":      "The browser window was bigger than the screen",
	"zero_outer_window":              "The browser had no visible window",
	"screen_mediaquery_mismatch":     "The browser lied about its screen size",
	"uadata_platform_mismatch":       "The browser said one device but looked like another",
	"worker_mismatch":                "The browser gave two different answers about itself",
	"js_ua_ne_header_ua":             "The browser gave two different answers about itself",
	"software_gl":                    "No real graphics card, which is common for bots in data centres",
	"canvas_noise":                   "Privacy settings scrambled some details (normal for some people)",
	"permissions_quirk":              "The browser behaved oddly in a way real ones don't",
	"bad_pow":                        "Failed a quick check that every real browser passes",
	"challenge_wrong":                "Failed a hidden check that every real browser passes",
	"challenge_missing":              "Skipped a hidden check that every real browser does",
	"challenge_blocked_by_csp":       "Our check couldn't run on this page",
	"tls_not":                        "Its connection didn't match the browser it claimed to be",
	"syn_os":                         "Its connection came from a different kind of device than it claimed",
	"proxy_rtt_gap":                  "Its traffic was routed through another computer first",
	"velocity_ip":                    "Lots of visits from the same address in a short time",
	"same_stack":                     "The same setup showed up from many different addresses",
	"no_js_followup":                 "Left before the page finished loading",
	"token_reused_on":                "The same visit was reused to fill several carts",
	"tokenless_burst":                "Several checkouts in a row skipped your store's pages",
	"no_hardware_coalescing":         "Mouse movement didn't come from a real mouse or trackpad",
	"no_approach_moves":              "Clicked without moving the mouse towards the button",
	"ua_not_browser":                 "Not a normal web browser at all",
	"honeypot_ip":                    "From an address already caught acting like a bot",
	"no_plugins":                     "The browser was missing things every normal browser has",
	"no_token_offsite_entry":         "Came from a link straight to checkout, so we couldn't check it",
	"not_a_storefront_form":          "Created at checkout or in your admin, not by a sign-up form",
	"session_expired":                "Too long passed between browsing and checking out to tell",
	"linked_buy_now_intent":          "Matched to the visit where they clicked Buy it now",
	"icloud_private_relay":           "Uses Apple's Private Relay, so not counted against them",
	"tor_exit":                       "Came through the Tor privacy network",
}

// plainReason turns a reason code into a plain-English sentence. Reasons come in three shapes:
// "HARD:code", "kind:code(+points)" and bare "code" (from the webhook handler) - strip down to the
// code and match it against known fragments.
func plainReason(reason string) string {
	r := strings.TrimPrefix(reason, "HARD:")
	if i := strings.Index(r, ":"); i >= 0 {
		r = r[i+1:]
	}
	if i := strings.Index(r, "("); i >= 0 {
		r = r[:i]
	}
	for frag, sentence := range reasonSentences {
		if strings.Contains(r, frag) {
			return sentence
		}
	}
	return "Something about this visit didn't look like a normal shopper"
}

type flaggedItem struct {
	At          time.Time `json:"at"`
	Type        string    `json:"type"`
	ID          any       `json:"id,omitempty"`
	Name        string    `json:"name,omitempty"` // order name, e.g. "#1042"
	Verdict     string    `json:"verdict"`
	Reasons     []string  `json:"reasons"`
	Tagged      bool      `json:"tagged"`
	BecameOrder bool      `json:"became_order,omitempty"` // checkouts only: an order shares its cart token
	Action      string    `json:"action,omitempty"`       // would_hold | held | hold_failed | would_block
}

type summary struct {
	Human      int `json:"human"`
	Suspect    int `json:"suspect"`
	Bot        int `json:"bot"`
	Unverified int `json:"unverified"`
	// BotSignups counts customers/* webhooks scored bot or suspect in the last 7 days -
	// i.e. sign-ups labelled before they could reach a marketing list.
	BotSignups int           `json:"bot_signups"`
	Flagged    []flaggedItem `json:"flagged"`
	EmbedURL   string        `json:"embed_url"`
	TagOrders  bool          `json:"tag_orders"`
	HasToken   bool          `json:"has_token"`
	Plan       string        `json:"plan"`        // "free" | "pro"
	UpgradeURL string        `json:"upgrade_url"` // Shopify-hosted managed-pricing plan page
	// Presentation fields for the app home, all derived from the same 7-day window.
	Total        int           `json:"total"`         // every verdict, all four kinds
	BotsByDay    [7]int        `json:"bots_by_day"`   // bot verdicts per rolling 24h, oldest first, last = past 24h
	FlaggedTotal int           `json:"flagged_total"` // bot+suspect before the 50-item cap
	LastAt       *time.Time    `json:"last_at"`       // most recent verdict of any kind, null if none
	TopReasons   []reasonCount `json:"top_reasons"`   // most common plain reasons on flagged items, max 3
	// Prevention (Pro). Mode is the effective one: "label" on Free whatever was saved.
	Mode         string         `json:"mode"`
	Shadow       bool           `json:"shadow"`
	ProbeRunning bool           `json:"probe_running"` // false = no session from this shop's script in 24h
	Decisions    []decisionItem `json:"decisions"`     // recent shadow/live prevention decisions, newest first, max 10
	// Merchant-first fields (same 7-day window). Only orders and sign-ups, never raw visits.
	Headline       string          `json:"headline"`        // short bold headline for the top of the page
	Support        string          `json:"support"`         // one supporting line under the headline
	Paused         bool            `json:"paused"`          // merchant kill switch
	BotOrders      int             `json:"bot_orders"`      // orders/* scored bot
	FakeSignups    int             `json:"fake_signups"`    // customers/* scored bot
	Attention      []attentionItem `json:"attention"`       // orders and sign-ups scored bot or suspect, newest first, max attentionMax
	AttentionTotal int             `json:"attention_total"` // before the cap
	TrafficBots    int             `json:"traffic_bots"`    // bot/suspect checkouts that never became an order
	PrevBotOrders   int            `json:"prev_bot_orders"`   // same count for the 7 days before this window
	PrevFakeSignups int            `json:"prev_fake_signups"` // same, for fake sign-ups
	CaughtByDay    [7]int          `json:"caught_by_day"`   // bot orders + fake sign-ups per rolling 24h, oldest first, zero filled
}

const attentionMax = 25

// attentionItem is one order or sign-up the merchant may want to look at.
type attentionItem struct {
	At      time.Time `json:"at"`
	Kind    string    `json:"kind"` // "order" | "signup"
	ID      any       `json:"id,omitempty"`
	Name    string    `json:"name,omitempty"` // order number like "#1042"; empty for sign-ups (no personal data is returned)
	Verdict string    `json:"verdict"`        // "bot" | "suspect"
	Reason  string    `json:"reason"`         // the strongest plain reason, one sentence
	Outcome string    `json:"outcome"`        // tagged | held | would_hold | hold_failed | none
	Did     string    `json:"did"`            // plain-words outcome
}

// outcomeFor says what BotSense did about an order or sign-up, in code and in plain words.
func outcomeFor(c checkoutLog) (string, string) {
	switch c.Action {
	case "held":
		return "held", "Held for review"
	case "would_hold", "would_block":
		return "would_hold", "Would hold (preview)"
	case "hold_failed":
		return "hold_failed", "Could not hold"
	}
	if c.Tagged {
		return "tagged", "Tagged"
	}
	return "none", "No action"
}

func outcomeRank(o string) int {
	switch o {
	case "held":
		return 4
	case "would_hold":
		return 3
	case "tagged":
		return 2
	}
	return 1
}

// mergeAttention combines two entries for the same resource: worst verdict, most advanced outcome, latest time.
func mergeAttention(a, b attentionItem) attentionItem {
	m := a
	if b.Verdict == "bot" && a.Verdict != "bot" {
		m.Verdict, m.Reason = b.Verdict, b.Reason
	}
	if outcomeRank(b.Outcome) > outcomeRank(a.Outcome) {
		m.Outcome, m.Did = b.Outcome, b.Did
	}
	if b.At.After(a.At) {
		m.At = b.At
	}
	if m.Name == "" {
		m.Name = b.Name
	}
	return m
}

// headlineFor builds the short headline and the supporting line for the top of the app home.
// mode is the plan-effective saved mode, shadow means test mode, held counts orders actually held.
func headlineFor(orders, signups int, mode string, shadow, tagging, paused bool, held int) (string, string) {
	if paused {
		return "BotSense is paused", "Nothing is being checked or changed."
	}
	signupNote := func(prefix string) string {
		if signups == 0 {
			return ""
		}
		return prefix + fmt.Sprintf("%d fake %s.", signups, map[bool]string{true: "sign-up", false: "sign-ups"}[signups == 1])
	}
	if orders == 0 {
		if signups > 0 {
			return "No bot orders this week", "BotSense is checking every visit." + signupNote(" It flagged ")
		}
		return "No bot orders this week", "BotSense is checking every visit. Nothing needs your attention."
	}
	noun := map[bool]string{true: "order", false: "orders"}[orders == 1]
	head := fmt.Sprintf("%d bot %s flagged this week", orders, noun)
	var support string
	switch {
	case mode != modeHold && mode != modeBlock:
		if tagging {
			support = "Each one is tagged in your orders so you can decide what to do."
		} else {
			support = "Each one is listed below so you can decide what to do."
		}
	case shadow:
		support = "Preview mode is on: BotSense shows what it would hold or block, without doing it."
	default:
		if held > 0 {
			head = fmt.Sprintf("%d bot %s flagged, %d held for you", orders, noun, held)
		}
		support = "Held orders wait in your fulfillment queue until you release them."
	}
	return head, support + signupNote(" BotSense also flagged ")
}

type decisionItem struct {
	At     time.Time `json:"at"`
	Action string    `json:"action"`
	Name   string    `json:"name,omitempty"` // order name, orders only
	Reason string    `json:"reason"`
}

type reasonCount struct {
	Reason string `json:"reason"`
	Count  int    `json:"count"`
}

func buildSummary(shop string) summary {
	out := summary{EmbedURL: activateEmbedURL(shop), Plan: activePlanFn(shop), UpgradeURL: upgradeURL(shop)}
	out.Mode, out.Shadow, out.ProbeRunning = modeForPlan(shop, out.Plan), shadowOn(shop), probeSeen(shop, 24*time.Hour)
	out.Decisions = []decisionItem{}
	if r := shopGet(shop); r != nil {
		out.TagOrders, out.HasToken = r.TagOrders, r.Token != ""
	} else {
		out.TagOrders = true // default shown before any settings call has run
	}
	now := time.Now()
	cut := now.Add(-7 * 24 * time.Hour)
	reasonN := map[string]int{}
	store.mu.Lock()
	logs := append([]checkoutLog(nil), checkouts...)
	store.mu.Unlock()
	ordered := map[string]bool{} // cart tokens that became orders
	for _, c := range logs {
		if c.Shop == shop && strings.HasPrefix(c.Topic, "orders/") && c.CartToken != "" {
			ordered[c.CartToken] = true
		}
	}
	attnIdx := map[string]int{}
	for _, c := range logs {
		if c.Shop != shop || c.At.Before(cut) {
			continue
		}
		switch c.Verdict {
		case "human":
			out.Human++
		case "suspect":
			out.Suspect++
		case "bot":
			out.Bot++
		case "unverified", "not_evaluated":
			out.Unverified++
		}
		if out.LastAt == nil || c.At.After(*out.LastAt) {
			at := c.At
			out.LastAt = &at
		}
		if d := int(now.Sub(c.At) / (24 * time.Hour)); c.Verdict == "bot" && d >= 0 && d < 7 {
			out.BotsByDay[6-d]++
		}
		if c.Action != "" {
			// logs are oldest first; reversed below with the flagged list
			why := ""
			for _, rs := range c.Reasons {
				if strongReason(rs) {
					why = plainReason(rs)
					break
				}
			}
			out.Decisions = append(out.Decisions, decisionItem{At: c.At, Action: c.Action, Name: c.Name, Reason: why})
		}
		if c.Verdict == "bot" || c.Verdict == "suspect" {
			isOrder, isSignup := strings.HasPrefix(c.Topic, "orders/"), strings.HasPrefix(c.Topic, "customers/")
			if isSignup {
				out.BotSignups++
			}
			if strings.HasPrefix(c.Topic, "checkouts/") && !(c.CartToken != "" && ordered[c.CartToken]) {
				out.TrafficBots++
			}
			if isOrder || isSignup {
				why := ""
				for _, rs := range c.Reasons {
					if strongReason(rs) {
						why = plainReason(rs)
						break
					}
				}
				if why == "" && len(c.Reasons) > 0 {
					why = plainReason(c.Reasons[0])
				}
				if why == "" {
					why = "Something about this did not look like a normal shopper"
				}
				kind := "order"
				if isSignup {
					kind = "signup"
				}
				oc, did := outcomeFor(c)
				it := attentionItem{At: c.At, Kind: kind, ID: c.ID, Name: c.Name, Verdict: c.Verdict, Reason: why, Outcome: oc, Did: did}
				// One row per order / customer: Shopify can deliver several webhooks for the same resource.
				key := kind + ":" + idStr(c.ID)
				if c.ID == nil || idStr(c.ID) == "" {
					key = fmt.Sprintf("%s:anon%d", kind, len(out.Attention))
				}
				if i, ok := attnIdx[key]; ok {
					out.Attention[i] = mergeAttention(out.Attention[i], it)
				} else {
					attnIdx[key] = len(out.Attention)
					out.Attention = append(out.Attention, it)
				}
			}
			sentences := make([]string, 0, len(c.Reasons))
			for _, rs := range c.Reasons {
				p := plainReason(rs)
				sentences = append(sentences, p)
				reasonN[p]++
			}
			out.Flagged = append(out.Flagged, flaggedItem{At: c.At, Type: c.Topic, ID: c.ID, Verdict: c.Verdict, Reasons: sentences})
		}
	}
	out.Total = out.Human + out.Suspect + out.Bot + out.Unverified
	out.FlaggedTotal = len(out.Flagged)
	out.AttentionTotal = len(out.Attention)
	for _, a := range out.Attention {
		if a.Verdict != "bot" {
			continue
		}
		if a.Kind == "order" {
			out.BotOrders++
		} else {
			out.FakeSignups++
		}
		if d := int(now.Sub(a.At) / (24 * time.Hour)); d >= 0 && d < 7 {
			out.CaughtByDay[6-d]++
		}
	}
	held := 0
	for _, a := range out.Attention {
		if a.Kind == "order" && a.Outcome == "held" {
			held++
		}
	}
	// Previous 7 days (days 8 to 14 back), counted like the current window: bot verdicts only, one per order or customer.
	prevSeen := map[string]bool{}
	for _, c := range logs {
		if c.Shop != shop || c.Verdict != "bot" || c.At.After(cut) || c.At.Before(cut.Add(-7*24*time.Hour)) {
			continue
		}
		kind := ""
		switch {
		case strings.HasPrefix(c.Topic, "orders/"):
			kind = "order"
		case strings.HasPrefix(c.Topic, "customers/"):
			kind = "signup"
		default:
			continue
		}
		if k := kind + ":" + idStr(c.ID); c.ID == nil || !prevSeen[k] {
			prevSeen[kind+":"+idStr(c.ID)] = true
			if kind == "order" {
				out.PrevBotOrders++
			} else {
				out.PrevFakeSignups++
			}
		}
	}
	out.Paused = shopPaused(shop)
	out.Headline, out.Support = headlineFor(out.BotOrders, out.FakeSignups, out.Mode, out.Shadow, out.TagOrders, out.Paused, held)
	for i, j := 0, len(out.Attention)-1; i < j; i, j = i+1, j-1 {
		out.Attention[i], out.Attention[j] = out.Attention[j], out.Attention[i]
	}
	if len(out.Attention) > attentionMax {
		out.Attention = out.Attention[:attentionMax]
	}
	if out.Attention == nil {
		out.Attention = []attentionItem{}
	}
	for r, n := range reasonN {
		out.TopReasons = append(out.TopReasons, reasonCount{r, n})
	}
	sort.Slice(out.TopReasons, func(i, j int) bool {
		a, b := out.TopReasons[i], out.TopReasons[j]
		return a.Count > b.Count || (a.Count == b.Count && a.Reason < b.Reason)
	})
	if len(out.TopReasons) > 3 {
		out.TopReasons = out.TopReasons[:3]
	}
	// Most recent first; only a handful here, the full list comes from /app/api/flagged.
	for i, j := 0, len(out.Flagged)-1; i < j; i, j = i+1, j-1 {
		out.Flagged[i], out.Flagged[j] = out.Flagged[j], out.Flagged[i]
	}
	if len(out.Flagged) > 5 {
		out.Flagged = out.Flagged[:5]
	}
	for i, j := 0, len(out.Decisions)-1; i < j; i, j = i+1, j-1 {
		out.Decisions[i], out.Decisions[j] = out.Decisions[j], out.Decisions[i]
	}
	if len(out.Decisions) > 10 {
		out.Decisions = out.Decisions[:10]
	}
	return out
}

const flaggedPageSize = 7

// flaggedRow is one line in the app home's "Needs a look" list: a single item, or a burst of
// items from the same visitor (same sid) or a tokenless burst, collapsed into one row.
type flaggedRow struct {
	flaggedItem               // the newest item in the row
	Count       int           `json:"count"`           // 1 for a single item
	Since       time.Time     `json:"since"`           // oldest item in the row
	Group       string        `json:"group,omitempty"` // "visitor" | "burst"
	Items       []flaggedItem `json:"items,omitempty"` // every item when Count > 1, newest first (max 50)
}

type flaggedPage struct {
	Items      []flaggedRow   `json:"items"`
	NextCursor string         `json:"next_cursor"`
	Counts     map[string]int `json:"counts"` // bot/suspect in the window (ignores verdict filter and cursor)
}

// listFlagged returns one page of flagged rows for shop, newest first. verdict is bot|suspect|all,
// q matches an order number, cursor is the opaque next_cursor from the previous page.
func listFlagged(shop, verdict string, days int, q, cursor string) flaggedPage {
	now := time.Now()
	cut := now.Add(-time.Duration(days) * 24 * time.Hour)
	before := now.Add(time.Hour)
	if b, err := base64.RawURLEncoding.DecodeString(cursor); err == nil && len(b) > 0 {
		var ns int64
		if _, err := fmt.Sscan(string(b), &ns); err == nil {
			before = time.Unix(0, ns)
		}
	}
	q = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(q), "#"))
	store.mu.Lock()
	logs := append([]checkoutLog(nil), checkouts...)
	store.mu.Unlock()

	ordered := map[string]bool{} // cart tokens that became orders
	for _, c := range logs {
		if c.Shop == shop && strings.HasPrefix(c.Topic, "orders/") && c.CartToken != "" {
			ordered[c.CartToken] = true
		}
	}
	page := flaggedPage{Items: []flaggedRow{}, Counts: map[string]int{"bot": 0, "suspect": 0}}
	var lastAt time.Time // oldest item already placed in a row
	var lastSID string
	var lastTokenless, full bool
	for i := len(logs) - 1; i >= 0; i-- {
		c := logs[i]
		if c.Shop != shop || c.At.Before(cut) || (c.Verdict != "bot" && c.Verdict != "suspect") {
			continue
		}
		if q != "" && strings.TrimPrefix(c.Name, "#") != q && idStr(c.ID) != q {
			continue
		}
		page.Counts[c.Verdict]++
		if full || !c.At.Before(before) || (verdict != "all" && c.Verdict != verdict) {
			continue
		}
		sentences := make([]string, 0, len(c.Reasons))
		for _, rs := range c.Reasons {
			sentences = append(sentences, plainReason(rs))
		}
		it := flaggedItem{At: c.At, Type: c.Topic, ID: c.ID, Name: c.Name, Verdict: c.Verdict, Reasons: sentences, Tagged: c.Tagged,
			BecameOrder: strings.HasPrefix(c.Topic, "checkouts/") && c.CartToken != "" && ordered[c.CartToken], Action: c.Action}
		tokenless := !c.Valid && c.SID == ""
		n := len(page.Items)
		if n > 0 && lastAt.Sub(c.At) <= 10*time.Minute && ((c.SID != "" && c.SID == lastSID) || (tokenless && lastTokenless)) {
			row := &page.Items[n-1]
			if row.Count == 1 {
				row.Items = []flaggedItem{row.flaggedItem}
				row.Group = map[bool]string{true: "burst", false: "visitor"}[tokenless]
			}
			row.Count++
			row.Since = c.At
			if c.Verdict == "bot" {
				row.Verdict = "bot"
			}
			if len(row.Items) < 50 {
				row.Items = append(row.Items, it)
			}
		} else if n == flaggedPageSize {
			// Page is full and this item starts a new row: the next page starts here.
			page.NextCursor = base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprint(lastAt.UnixNano())))
			full = true
			continue
		} else {
			page.Items = append(page.Items, flaggedRow{flaggedItem: it, Count: 1, Since: c.At})
		}
		lastAt, lastSID, lastTokenless = c.At, c.SID, tokenless
	}
	return page
}

func handleAppFlagged(w http.ResponseWriter, r *http.Request) {
	auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	shop, ok := verifySessionToken(auth)
	if !ok {
		http.Error(w, "", 401)
		return
	}
	qs := r.URL.Query()
	verdict := qs.Get("verdict")
	if verdict != "suspect" && verdict != "all" {
		verdict = "bot"
	}
	days := 7
	if qs.Get("days") == "30" {
		days = 30
	}
	writeJSON(w, listFlagged(shop, verdict, days, qs.Get("q"), qs.Get("cursor")))
}

func handleAppSummary(w http.ResponseWriter, r *http.Request) {
	auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	shop, ok := verifySessionToken(auth)
	if !ok {
		http.Error(w, "", 401)
		return
	}
	go ensureOfflineToken(shop, auth)
	writeJSON(w, buildSummary(shop))
}

func handleAppSettings(w http.ResponseWriter, r *http.Request) {
	auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	shop, ok := verifySessionToken(auth)
	if !ok {
		http.Error(w, "", 401)
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, currentSettings(shop))
		return
	case http.MethodPost:
	default:
		http.Error(w, "", 405)
		return
	}
	var in struct {
		TagOrders *bool   `json:"tag_orders"`
		Mode      *string `json:"mode"`
		Shadow    *bool   `json:"shadow"`
		Paused    *bool   `json:"paused"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 1<<10)).Decode(&in) != nil {
		http.Error(w, "", 400)
		return
	}
	if in.Mode != nil && !validMode(*in.Mode) {
		jsonError(w, 400, "Unknown mode.")
		return
	}
	// While paused the saved mode and preview setting are frozen: only unpausing (or tagging) may change anything.
	if (in.Mode != nil || in.Shadow != nil) && shopPaused(shop) && (in.Paused == nil || *in.Paused) {
		jsonError(w, 409, "BotSense is paused. Turn it back on to change these settings.")
		return
	}
	// Never trust the browser: acting on shoppers (hold/block, or leaving shadow mode) is Pro, checked here.
	if (in.Mode != nil && *in.Mode != modeLabel) || (in.Shadow != nil && !*in.Shadow) {
		if activePlanFn(shop) != "pro" {
			jsonError(w, 403, "Holding and blocking are part of the Pro plan. Upgrade to turn them on.")
			return
		}
	}
	if in.TagOrders != nil {
		shopSetTagOrders(shop, *in.TagOrders)
	}
	if in.Paused != nil { // the kill switch is never plan-gated, in either direction
		shopSetPaused(shop, *in.Paused)
		goAsync(func() { syncShopMeta(shop, "") })
	}
	if in.Mode != nil || in.Shadow != nil {
		shopSetPrevention(shop, in.Mode, in.Shadow)
		goAsync(func() { syncShopMeta(shop, "") })
	}
	w.WriteHeader(204)
}

func jsonError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func currentSettings(shop string) map[string]any {
	tag := true
	if r := shopGet(shop); r != nil {
		tag = r.TagOrders
	}
	return map[string]any{"tag_orders": tag, "mode": modeForPlan(shop, activePlanFn(shop)), "shadow": shadowOn(shop), "paused": shopPaused(shop)}
}

// handleAppHome serves the static App Bridge page. Shopify passes id_token as a query param on the
// embedded app's first load; we use it to run token exchange without waiting for an API call.
func handleAppHome(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", "frame-ancestors https://admin.shopify.com https://*.myshopify.com")
	h.Set("Strict-Transport-Security", "max-age=31536000")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	if r.URL.Path != "/app" && r.URL.Path != "/app/" {
		http.NotFound(w, r)
		return
	}
	if idTok := r.URL.Query().Get("id_token"); idTok != "" {
		if shop, ok := verifySessionToken(idTok); ok {
			go ensureOfflineToken(shop, idTok)
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, strings.ReplaceAll(appHomeHTML, "{{CLIENT_ID}}", clientID))
}

// ---- health ----

func handleHealthz(w http.ResponseWriter, r *http.Request) {
	days := certDaysLeft() // the uptime monitor reads this field; session count and uptime stay private
	out := map[string]any{"cert_days_left": days}
	if days < 7 {
		w.WriteHeader(503)
	}
	writeJSON(w, out)
}

func certDaysLeft() int {
	certPath := os.Getenv("BS_CERT")
	b, err := os.ReadFile(certPath)
	if err != nil {
		return -1
	}
	block, _ := pem.Decode(b)
	if block == nil {
		return -1
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return -1
	}
	return int(time.Until(cert.NotAfter).Hours() / 24)
}
