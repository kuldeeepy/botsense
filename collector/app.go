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

// exchangeToken trades a session token for an offline access token (token exchange, no OAuth redirect).
func exchangeToken(shop, sessionToken string) (string, error) {
	body, _ := json.Marshal(map[string]string{
		"client_id":            clientID,
		"client_secret":        os.Getenv("SHOPIFY_SECRET"),
		"grant_type":           "urn:ietf:params:oauth:grant-type:token-exchange",
		"subject_token":        sessionToken,
		"subject_token_type":   "urn:ietf:params:oauth:token-type:id_token",
		"requested_token_type": "urn:shopify:params:oauth:token-type:offline-access-token",
	})
	resp, err := http.Post("https://"+shop+"/admin/oauth/access_token", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if json.Unmarshal(raw, &out) != nil || out.AccessToken == "" {
		return "", fmt.Errorf("token exchange failed, status %d: %s", resp.StatusCode, raw)
	}
	return out.AccessToken, nil
}

// ensureOfflineToken runs token exchange once per shop, using whichever valid session token we have in hand.
func ensureOfflineToken(shop, sessionToken string) {
	if _, has := offlineToken(shop); has {
		return
	}
	tok, err := exchangeToken(shop, sessionToken)
	if err != nil {
		log.Printf("token exchange for %s: %v", shop, err)
		return
	}
	shopSetToken(shop, tok)
}

// ---- tagging (label only, never blocks or cancels anything) ----

// resourceGID maps a webhook topic to the Admin GraphQL node the verdict should be tagged on.
// Checkouts aren't orders yet, so only orders/* and customers/* get a gid.
func resourceGID(topic string, id any) string {
	n := strings.TrimSuffix(fmt.Sprintf("%v", id), ".0")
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
func tagResource(shop, gid, verdict string) {
	r := shopGet(shop)
	if r == nil || !r.TagOrders {
		return
	}
	tok, ok := offlineToken(shop)
	if !ok {
		return
	}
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
				return
			}
			lastErr = fmt.Errorf("status %d errors %v %v", resp.StatusCode, out.Errors, out.Data.TagsAdd.UserErrors)
		} else {
			lastErr = err
		}
		time.Sleep(500 * time.Millisecond)
	}
	log.Printf("tagResource %s %s: %v", shop, gid, lastErr)
}

// ---- app home ----

// activateEmbedURL sends the merchant straight to turning on the theme app embed.
func activateEmbedURL(shop string) string {
	return "https://" + shop + "/admin/themes/current/editor?context=apps&activateAppId=" + clientID + "/probe"
}

// reasonSentence turns a score reason code into a plain-English sentence for merchants.
var reasonSentences = map[string]string{
	"no_interaction_before_checkout": "Reached checkout without a single click, tap or key press",
	"no_browser_token":               "Checked out without ever loading the storefront page",
	"webdriver":                      "Browser reported itself as automated (webdriver)",
	"cdp_attached":                   "A remote debugging tool was attached to the browser",
	"ua_headless":                    "Browser identified itself as headless Chrome",
	"dead_center_mouse_click":        "Clicks landed exactly in the centre of their target, which real pointers don't do",
	"only_untrusted_events":          "All clicks and key presses were synthetic, not from real input",
	"teleport_clicks":                "Clicks appeared with no mouse movement leading up to them",
	"metronome_moves":                "Mouse moved in perfectly even, robotic steps",
	"window_larger_than_screen":      "Browser window reported as larger than the screen itself",
	"zero_outer_window":              "Browser reported a zero-size window, typical of automation tools",
	"screen_mediaquery_mismatch":     "Reported screen size didn't match what the browser could actually render",
	"uadata_platform_mismatch":       "Claimed operating system didn't match other device signals",
	"worker_mismatch":                "Signals from a background thread didn't match the main page",
	"js_ua_ne_header_ua":             "Browser's JavaScript identity didn't match its HTTP headers",
	"software_gl":                    "Graphics card reported as software-rendered, typical of bots",
	"canvas_noise":                   "Canvas fingerprint was randomized, as privacy browsers also do",
	"permissions_quirk":              "Browser permissions behaved in a way real browsers don't",
	"bad_pow":                        "Failed a proof-of-work check that only a real browser can pass",
	"challenge_wrong":                "Failed a hidden layout challenge that needs a real browser engine",
	"challenge_missing":              "Skipped a hidden layout challenge entirely",
	"challenge_blocked_by_csp":       "A content-security-policy blocked our check from running",
	"tls_not":                        "Network fingerprint didn't match the browser it claimed to be",
	"syn_os":                         "Network-level OS signal didn't match the browser's reported OS",
	"proxy_rtt_gap":                  "Timing suggests a proxy sat between the shopper and us",
	"velocity_ip":                    "Unusually many sessions came from this one address recently",
	"same_stack":                     "The same exact browser fingerprint showed up from many addresses",
	"no_js_followup":                 "Left before the page finished its normal checks",
	"token_reused_on":                "The same checkout token was used across several different carts",
	"tokenless_burst":                "Several checkouts in a row skipped the storefront entirely",
	"no_hardware_coalescing":         "Mouse movement lacked the natural bursts real hardware produces",
	"no_approach_moves":              "Clicked without the mouse ever approaching the target first",
	"ua_not_browser":                 "Browser's user-agent didn't look like a real browser at all",
	"honeypot_ip":                    "Came from an address we'd already caught probing a decoy link",
	"no_plugins":                     "Browser reported no plugins at all, which real desktop browsers don't do",
	"no_token_offsite_entry":         "Arrived through a cart or checkout link from outside the storefront, so our checks never ran",
	"not_a_storefront_form":          "Customer was created outside the storefront form (checkout or admin), judged there instead",
	"session_expired":                "The matching storefront session had already expired by checkout",
	"linked_buy_now_intent":          "Matched to a storefront session through a buy-now click",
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
	return r
}

type flaggedItem struct {
	At      time.Time `json:"at"`
	Type    string    `json:"type"`
	Verdict string    `json:"verdict"`
	Reasons []string  `json:"reasons"`
}

type summary struct {
	Human      int           `json:"human"`
	Suspect    int           `json:"suspect"`
	Bot        int           `json:"bot"`
	Unverified int           `json:"unverified"`
	Flagged    []flaggedItem `json:"flagged"`
	EmbedURL   string        `json:"embed_url"`
	TagOrders  bool          `json:"tag_orders"`
	HasToken   bool          `json:"has_token"`
}

func buildSummary(shop string) summary {
	out := summary{EmbedURL: activateEmbedURL(shop)}
	if r := shopGet(shop); r != nil {
		out.TagOrders, out.HasToken = r.TagOrders, r.Token != ""
	} else {
		out.TagOrders = true // default shown before any settings call has run
	}
	cut := time.Now().Add(-7 * 24 * time.Hour)
	store.mu.Lock()
	logs := append([]checkoutLog(nil), checkouts...)
	store.mu.Unlock()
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
		if c.Verdict == "bot" || c.Verdict == "suspect" {
			sentences := make([]string, 0, len(c.Reasons))
			for _, rs := range c.Reasons {
				sentences = append(sentences, plainReason(rs))
			}
			out.Flagged = append(out.Flagged, flaggedItem{At: c.At, Type: c.Topic, Verdict: c.Verdict, Reasons: sentences})
		}
	}
	// Most recent first, capped so the page stays light.
	for i, j := 0, len(out.Flagged)-1; i < j; i, j = i+1, j-1 {
		out.Flagged[i], out.Flagged[j] = out.Flagged[j], out.Flagged[i]
	}
	if len(out.Flagged) > 50 {
		out.Flagged = out.Flagged[:50]
	}
	return out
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
	if r.Method != http.MethodPost {
		http.Error(w, "", 405)
		return
	}
	var in struct {
		TagOrders bool `json:"tag_orders"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 1<<10)).Decode(&in) != nil {
		http.Error(w, "", 400)
		return
	}
	shopSetTagOrders(shop, in.TagOrders)
	w.WriteHeader(204)
}

// handleAppHome serves the static App Bridge page. Shopify passes id_token as a query param on the
// embedded app's first load; we use it to run token exchange without waiting for an API call.
func handleAppHome(w http.ResponseWriter, r *http.Request) {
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
	store.mu.Lock()
	n := len(store.sessions)
	store.mu.Unlock()
	days := certDaysLeft()
	out := map[string]any{"sessions": n, "uptime_s": int(time.Since(startTime).Seconds()), "cert_days_left": days}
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
