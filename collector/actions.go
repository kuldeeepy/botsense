package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ---- prevention (Pro): modes, eligibility and the actions themselves ----
//
// Labels are free forever. Pro adds actions that ship in shadow mode (log only) until the merchant turns shadow
// off. Everything here fails open: any error, unknown state or missing token means "do nothing to the shopper".

const (
	modeLabel = "label"
	modeHold  = "hold"
	modeBlock = "block"
)

func validMode(m string) bool { return m == modeLabel || m == modeHold || m == modeBlock }

// modeForPlan is the mode that may act for a shop on this plan: anything but Pro is label-only,
// whatever was saved (a downgrade must take effect at once, not when settings are next opened).
func modeForPlan(shop, plan string) string {
	if plan != "pro" {
		return modeLabel
	}
	if r := shopGet(shop); r != nil && (r.Mode == modeHold || r.Mode == modeBlock) {
		return r.Mode
	}
	return modeLabel
}

// effectiveMode is evaluated at action time. activePlan falls back to "free" on any error.
// A paused shop never acts, whatever was saved.
func effectiveMode(shop string) string {
	if shopPaused(shop) {
		return modeLabel
	}
	return modeForPlan(shop, activePlanFn(shop))
}

// shadowOn: nil (never set) means shadow, so new and unspecified shops never act for real by accident.
func shadowOn(shop string) bool {
	r := shopGet(shop)
	return r == nil || r.Shadow == nil || *r.Shadow
}

// metaMode is the value of the $app:botsense/mode shop metafield the checkout Function reads.
// "block" only when Pro AND mode block AND shadow off.
func metaMode(shop string) string {
	if shopPaused(shop) {
		return "off"
	}
	switch eff := effectiveMode(shop); {
	case eff == modeLabel:
		return "off"
	case shadowOn(shop):
		return "shadow"
	case eff == modeBlock:
		return "block"
	}
	return "off" // hold mode acts on orders, the checkout Function stays idle
}

// Only proofs no real browser produces. Network-only evidence, shared IPs (honeypot_ip), a missing token,
// no interaction, js/header UA differences, bad_pow and every quirk are deliberately absent.
func strongReason(r string) bool {
	switch r {
	case "HARD:webdriver", "HARD:ua_headless", "HARD:dead_center_mouse_clicks", "HARD:visit_dead_center_mouse_clicks", "HARD:challenge_wrong":
		return true
	}
	return strings.HasPrefix(r, "HARD:token_reused_on_") || strings.HasPrefix(r, "HARD:worker_mismatch_")
}

// blockEligible reports whether the reasons justify acting. Webdriver, a headless UA and a wrong layout answer
// are things no honest browser produces, so one is enough. worker_mismatch (privacy extensions patch only the
// main world), token_reuse (multi-tab shoppers) and dead-centre clicks can happen to honest shoppers, so two
// different ones are needed. Callers also require verdict == "bot".
func blockEligible(reasons []string) bool {
	fams := map[string]bool{}
	for _, r := range reasons {
		switch {
		case r == "HARD:webdriver", r == "HARD:ua_headless", r == "HARD:challenge_wrong":
			return true
		case strings.HasPrefix(r, "HARD:worker_mismatch_"):
			fams["worker"] = true
		case strings.HasPrefix(r, "HARD:token_reused_on_"):
			fams["token"] = true
		case r == "HARD:dead_center_mouse_clicks", r == "HARD:visit_dead_center_mouse_clicks":
			fams["center"] = true
		}
	}
	return len(fams) >= 2
}

// ---- Admin GraphQL ----

// adminGQL is a test seam. It returns the response's data object; GraphQL errors count as errors.
var adminGQL = doAdminGQL

func doAdminGQL(shop, tok, query string, vars map[string]any) (map[string]any, error) {
	body, _ := json.Marshal(map[string]any{"query": query, "variables": vars})
	req, err := http.NewRequest("POST", "https://"+shop+"/admin/api/"+apiVersion+"/graphql.json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Shopify-Access-Token", tok)
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed") // never echo the URL/headers
	}
	defer resp.Body.Close()
	var out struct {
		Errors []any          `json:"errors"`
		Data   map[string]any `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<18)).Decode(&out); err != nil {
		return nil, fmt.Errorf("status %d, bad body", resp.StatusCode)
	}
	if resp.StatusCode >= 300 || len(out.Errors) > 0 {
		return nil, fmt.Errorf("status %d errors %v", resp.StatusCode, out.Errors)
	}
	return out.Data, nil
}

// userErrs returns a description of data[root].userErrors, or "" when there are none.
func userErrs(data map[string]any, root string) string {
	m, _ := data[root].(map[string]any)
	if ue, _ := m["userErrors"].([]any); len(ue) > 0 {
		return fmt.Sprint(ue)
	}
	return ""
}

// goAsync runs background work; tests swap it for a synchronous call.
var goAsync = func(f func()) { go f() }

// ---- hold fulfillment ----

var (
	holdRetryDelay = 2 * time.Second
	heldMu         sync.Mutex
	heldOrders     = map[string]time.Time{} // gid -> when we held it; dedupes webhook redeliveries
)

const maxHeldTracked = 5000

// holdOrder places a fulfillment hold on every open fulfillment order of the order, then tags it botsense:held.
// Idempotent (already-held orders are skipped), retries once, reports success.
func holdOrder(shop, gid string) bool {
	heldMu.Lock()
	if _, dup := heldOrders[gid]; dup {
		heldMu.Unlock()
		return true
	}
	heldMu.Unlock()
	tok, ok := offlineToken(shop)
	if !ok {
		return false
	}
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			time.Sleep(holdRetryDelay)
		}
		held, err := holdOnce(shop, tok, gid)
		if err == nil && held {
			heldMu.Lock()
			if len(heldOrders) >= maxHeldTracked {
				heldOrders = map[string]time.Time{}
			}
			heldOrders[gid] = time.Now()
			heldMu.Unlock()
			sendTagMutation(shop, tok, gid, "held")
			return true
		}
		lastErr = err
		if err == nil {
			lastErr = fmt.Errorf("no holdable fulfillment order yet")
		}
	}
	log.Printf("hold %s %s: %v", shop, gid, lastErr)
	return false
}

// holdOnce returns true when at least one fulfillment order is (now or already) on hold.
func holdOnce(shop, tok, gid string) (bool, error) {
	const q = `query($id: ID!) { order(id: $id) { fulfillmentOrders(first: 20) { nodes { id status supportedActions { action } } } } }`
	data, err := adminGQL(shop, tok, q, map[string]any{"id": gid})
	if err != nil {
		return false, err
	}
	order, _ := data["order"].(map[string]any)
	fos, _ := order["fulfillmentOrders"].(map[string]any)
	nodes, _ := fos["nodes"].([]any)
	held := false
	for _, n := range nodes {
		fo, _ := n.(map[string]any)
		id, _ := fo["id"].(string)
		status, _ := fo["status"].(string)
		if id == "" {
			continue
		}
		if status == "ON_HOLD" {
			held = true
			continue
		}
		can := false
		acts, _ := fo["supportedActions"].([]any)
		for _, a := range acts {
			if m, _ := a.(map[string]any); m["action"] == "HOLD" {
				can = true
			}
		}
		if !can { // already fulfilled/closed, or assigned to a fulfillment service we may not hold
			continue
		}
		const m = `mutation($id: ID!, $h: FulfillmentOrderHoldInput!) { fulfillmentOrderHold(id: $id, fulfillmentHold: $h) { userErrors { field message } } }`
		res, err := adminGQL(shop, tok, m, map[string]any{"id": id, "h": map[string]any{
			"reason":         "HIGH_RISK_OF_FRAUD",
			"reasonNotes":    "BotSense: this order came from an automated browser. Release the hold in the order's fulfillment section if it is genuine.",
			"handle":         "botsense",
			"notifyMerchant": false,
		}})
		if err != nil {
			return false, err
		}
		if e := userErrs(res, "fulfillmentOrderHold"); e != "" {
			return false, fmt.Errorf("hold: %s", e)
		}
		held = true
	}
	return held, nil
}

// ---- deciding what to do for a logged webhook entry ----

// applyActions runs after the entry is logged, off the webhook's path. Shadow mode only records what it would do.
func applyActions(cl checkoutLog) {
	if cl.Verdict != "bot" || !blockEligible(cl.Reasons) {
		return
	}
	eff := effectiveMode(cl.Shop)
	if eff == modeLabel {
		return
	}
	shadow := shadowOn(cl.Shop)
	switch {
	case cl.Topic == "orders/create":
		gid := resourceGID(cl.Topic, cl.ID)
		switch {
		case shadow:
			markAction(cl.Shop, cl.At, cl.ID, "would_hold")
		case holdOrder(cl.Shop, gid):
			markAction(cl.Shop, cl.At, cl.ID, "held")
		default:
			markAction(cl.Shop, cl.At, cl.ID, "hold_failed")
		}
	case cl.Topic == "checkouts/create" && eff == modeBlock && cl.SID != "":
		if shadow {
			markAction(cl.Shop, cl.At, cl.ID, "would_block")
			log.Printf("would_block shop=%s sid=%s", cl.Shop, cl.SID)
		} else {
			registerBlock(cl.Shop, cl.SID)
		}
	}
}

// markAction records the outcome on the logged entry (and in the log file, like markTagged).
func markAction(shop string, at time.Time, id any, action string) {
	store.mu.Lock()
	defer store.mu.Unlock()
	for i := len(checkouts) - 1; i >= 0; i-- {
		if c := &checkouts[i]; c.Shop == shop && c.At.Equal(at) && idStr(c.ID) == idStr(id) {
			c.Action = action
			b, _ := json.Marshal(map[string]actedMark{"acted": {Shop: shop, At: at, ID: idStr(id), Action: action}})
			store.log.Write(append(b, '\n'))
			log.Printf("action %s shop=%s id=%s", action, shop, idStr(id))
			return
		}
	}
}

type actedMark struct {
	Shop   string    `json:"shop"`
	At     time.Time `json:"at"`
	ID     string    `json:"id"`
	Action string    `json:"action"`
}

// onSessionScored registers a page session as block-eligible once its own evidence proves it is a bot.
// Bounded: at most 32 checks in flight, extra ones are skipped (fail open).
var scoreSem = make(chan struct{}, 32)

func onSessionScored(s *Session) {
	store.mu.Lock()
	shop, sid, ok := s.Shop, s.SID, s.Verdict == "bot" && blockEligible(s.Reasons)
	store.mu.Unlock()
	if !ok || shop == "" {
		return
	}
	select {
	case scoreSem <- struct{}{}:
	default:
		return
	}
	goAsync(func() {
		defer func() { <-scoreSem }()
		if liveBlock(shop) {
			registerBlock(shop, sid)
		}
	})
}

func liveBlock(shop string) bool { return metaMode(shop) == "block" }

// ---- probe health ----

var (
	probeMu   sync.Mutex
	probeLast = map[string]time.Time{}
)

const maxProbeShops = 5000

func noteProbeAt(shop string, t time.Time) {
	shop = strings.ToLower(shop)
	if shop == "" {
		return
	}
	probeMu.Lock()
	if old, ok := probeLast[shop]; (ok && t.After(old)) || (!ok && len(probeLast) < maxProbeShops) {
		probeLast[shop] = t
	}
	probeMu.Unlock()
}

// probeSeen reports whether this shop's script started any session within d. When it didn't (embed off,
// blocked, collector unreachable) a missing token proves nothing about the shopper.
func probeSeen(shop string, d time.Duration) bool {
	probeMu.Lock()
	defer probeMu.Unlock()
	t, ok := probeLast[strings.ToLower(shop)]
	return ok && time.Since(t) < d
}

func pruneProbes() {
	probeMu.Lock()
	for k, t := range probeLast {
		if time.Since(t) > 48*time.Hour {
			delete(probeLast, k)
		}
	}
	probeMu.Unlock()
}

// ---- shop metafields for the checkout Function ----

const (
	metaNS          = "$app:botsense"
	maxBlocked      = 200
	blockedMaxAge   = 6 * time.Hour
	validationTitle = "BotSense checkout protection"
)

type blockEntry struct {
	SID string `json:"sid"`
	At  int64  `json:"at"` // unix seconds
}

type blockState struct {
	list      []blockEntry // oldest first
	dirty     bool
	pending   bool
	lastWrite time.Time
}

var (
	blockMu       sync.Mutex
	blocked       = map[string]*blockState{}
	regIPs        = map[string]*regCount{} // client IP -> registrations this hour (bounded)
	blockWriteGap = 10 * time.Second
	// one writer at a time so a stale mode can't land after a newer one
	syncMu sync.Mutex
)

type regCount struct {
	n     int
	since time.Time
}

const (
	maxRegPerIP = 5
	maxRegIPs   = 10000
)

// regAllowed counts one registration for this IP: at most 5 per hour, so junk sessions from one address cannot
// push the real bot sids out of the 200-entry list. Caller holds blockMu.
func regAllowed(ip string) bool {
	c := regIPs[ip]
	if c == nil || time.Since(c.since) > time.Hour {
		if c == nil && len(regIPs) >= maxRegIPs {
			for k, v := range regIPs {
				if time.Since(v.since) > time.Hour {
					delete(regIPs, k)
				}
			}
			if len(regIPs) >= maxRegIPs {
				regIPs = map[string]*regCount{}
			}
		}
		c = &regCount{since: time.Now()}
		regIPs[ip] = c
	}
	c.n++
	return c.n <= maxRegPerIP
}

// registerBlock adds a bot sid to the shop's list and schedules a (coalesced) metafield write.
// Only installed shops get state, so a spoofed shop name in a session cannot grow the map.
func registerBlock(shop, sid string) {
	if shopGet(shop) == nil || sid == "" {
		return
	}
	ip := ""
	if s := store.get(sid); s != nil {
		ip = s.IP
	}
	blockMu.Lock()
	st := blocked[shop]
	if st == nil {
		st = &blockState{}
		blocked[shop] = st
	}
	for _, e := range st.list {
		if e.SID == sid {
			blockMu.Unlock()
			return
		}
	}
	if ip != "" && !regAllowed(ip) {
		blockMu.Unlock()
		return
	}
	st.list = append(st.list, blockEntry{SID: sid, At: time.Now().Unix()})
	if len(st.list) > maxBlocked {
		st.list = st.list[len(st.list)-maxBlocked:]
	}
	st.dirty = true
	if !st.pending {
		st.pending = true
		wait := blockWriteGap - time.Since(st.lastWrite)
		if wait < 0 {
			wait = 0
		}
		time.AfterFunc(wait, func() { flushBlocked(shop) })
	}
	blockMu.Unlock()
}

// flushBlocked writes the list; at most one write per shop per blockWriteGap.
func flushBlocked(shop string) {
	blockMu.Lock()
	st := blocked[shop]
	if st == nil {
		blockMu.Unlock()
		return
	}
	cut := time.Now().Add(-blockedMaxAge).Unix()
	keep := st.list[:0]
	for _, e := range st.list {
		if e.At >= cut {
			keep = append(keep, e)
		}
	}
	st.list = keep
	payload, _ := json.Marshal(append([]blockEntry{}, keep...))
	st.dirty, st.pending, st.lastWrite = false, false, time.Now()
	blockMu.Unlock()

	// Never publish a list while the shop isn't in live block mode.
	if !liveBlock(shop) {
		return
	}
	tok, ok := offlineToken(shop)
	if !ok {
		return
	}
	syncMu.Lock()
	defer syncMu.Unlock()
	if err := setShopMetafields(shop, tok, map[string][2]string{"blocked_sids": {"json", string(payload)}}); err != nil {
		log.Printf("blocked_sids write %s: %v", shop, err) // fail open: the Function just sees an older list
	}
}

// pruneBlockedLists rewrites the list of any shop that still holds an expired entry. The checkout Function
// cannot read the clock, so expiry has to happen here, even when no new bot has registered.
func pruneBlockedLists() {
	cut := time.Now().Add(-blockedMaxAge).Unix()
	var stale []string
	blockMu.Lock()
	for shop, st := range blocked {
		for _, e := range st.list {
			if e.At < cut {
				stale = append(stale, shop)
				break
			}
		}
	}
	blockMu.Unlock()
	for _, shop := range stale {
		goAsync(func() { flushBlocked(shop) })
	}
}

func dropShopState(shop string) {
	blockMu.Lock()
	delete(blocked, shop)
	blockMu.Unlock()
	probeMu.Lock()
	delete(probeLast, strings.ToLower(shop))
	probeMu.Unlock()
}

// setShopMetafields writes app-owned shop metafields: key -> {type, value}.
func setShopMetafields(shop, tok string, kv map[string][2]string) error {
	data, err := adminGQL(shop, tok, `{ shop { id } }`, nil)
	if err != nil {
		return err
	}
	sh, _ := data["shop"].(map[string]any)
	owner, _ := sh["id"].(string)
	if owner == "" {
		return fmt.Errorf("no shop id")
	}
	var in []map[string]string
	for k, tv := range kv {
		in = append(in, map[string]string{"ownerId": owner, "namespace": metaNS, "key": k, "type": tv[0], "value": tv[1]})
	}
	res, err := adminGQL(shop, tok, `mutation($m: [MetafieldsSetInput!]!) { metafieldsSet(metafields: $m) { userErrors { field message } } }`, map[string]any{"m": in})
	if err != nil {
		return err
	}
	if e := userErrs(res, "metafieldsSet"); e != "" {
		return fmt.Errorf("metafieldsSet: %s", e)
	}
	return nil
}

// syncShopMeta makes the Function's inputs and the checkout validation match the shop's current state.
// Call after settings change, plan change and uninstall. tokOverride is for uninstall, where the record is gone.
func syncShopMeta(shop, tokOverride string) {
	syncMu.Lock()
	defer syncMu.Unlock()
	tok, ok := tokOverride, tokOverride != ""
	if !ok {
		tok, ok = offlineToken(shop)
	}
	if !ok {
		return
	}
	mode := metaMode(shop)
	if err := setShopMetafields(shop, tok, map[string][2]string{"mode": {"single_line_text_field", mode}}); err != nil {
		log.Printf("mode metafield %s: %v", shop, err)
		return
	}
	if err := ensureValidation(shop, tok, mode == "block"); err != nil {
		log.Printf("validation %s: %v", shop, err)
	}
}

// validationHandle is the Function handle declared in the bs-validate extension's toml.
func validationHandle() string { return envOr("BS_VALIDATION_HANDLE", "bs-validate") }

// ensureValidation creates the checkout validation when want, deletes it otherwise.
// blockOnFailure is false: if the Function crashes or times out, checkout proceeds.
func ensureValidation(shop, tok string, want bool) error {
	data, err := adminGQL(shop, tok, `{ validations(first: 50) { nodes { id title } } }`, nil)
	if err != nil {
		return err
	}
	vs, _ := data["validations"].(map[string]any)
	nodes, _ := vs["nodes"].([]any)
	var ids []string
	for _, n := range nodes {
		if m, _ := n.(map[string]any); m["title"] == validationTitle {
			if id, _ := m["id"].(string); id != "" {
				ids = append(ids, id)
			}
		}
	}
	if want {
		if len(ids) > 0 {
			return nil
		}
		res, err := adminGQL(shop, tok, `mutation($v: ValidationCreateInput!) { validationCreate(validation: $v) { userErrors { field message } } }`,
			map[string]any{"v": map[string]any{"functionHandle": validationHandle(), "title": validationTitle, "enable": true, "blockOnFailure": false}})
		if err != nil {
			return err
		}
		if e := userErrs(res, "validationCreate"); e != "" {
			return fmt.Errorf("validationCreate: %s", e)
		}
		return nil
	}
	for _, id := range ids {
		res, err := adminGQL(shop, tok, `mutation($id: ID!) { validationDelete(id: $id) { userErrors { field message } } }`, map[string]any{"id": id})
		if err != nil {
			return err
		}
		if e := userErrs(res, "validationDelete"); e != "" {
			return fmt.Errorf("validationDelete: %s", e)
		}
	}
	return nil
}

// reconcileLiveBlock is a safety net for a missed app_subscriptions/update: shops saved as live block get
// their plan re-checked from Shopify, and are demoted and re-synced when it is no longer Pro.
func reconcileLiveBlock() {
	var shops []string
	shopsDB.mu.Lock()
	for s, r := range shopsDB.m {
		if r.Mode == modeBlock && r.Shadow != nil && !*r.Shadow {
			shops = append(shops, s)
		}
	}
	shopsDB.mu.Unlock()
	for _, s := range shops {
		clearPlanCache(s)
		downgradeIfNotPro(s)
	}
}

// syncAllShopMeta re-publishes the mode metafield and the checkout validation of every shop that has prevention
// switched on. Run at start so a restart or deploy never leaves Shopify out of step with the saved settings.
func syncAllShopMeta() {
	var shops []string
	shopsDB.mu.Lock()
	for s, r := range shopsDB.m {
		if r.Mode == modeHold || r.Mode == modeBlock || r.Paused {
			shops = append(shops, s)
		}
	}
	shopsDB.mu.Unlock()
	for _, s := range shops {
		syncShopMeta(s, "")
	}
}

// downgradeIfNotPro resets saved prevention settings (so a later re-subscribe starts in shadow again) and re-syncs.
func downgradeIfNotPro(shop string) {
	if activePlanFn(shop) != "pro" {
		shopResetPrevention(shop)
	}
	syncShopMeta(shop, "")
}

// ---- settings persistence ----

func shopSetPrevention(shop string, mode *string, shadow *bool) {
	shopsDB.mu.Lock()
	r := shopsDB.m[shop]
	if r == nil {
		r = &shopRec{TagOrders: true}
		shopsDB.m[shop] = r
	}
	if mode != nil {
		r.Mode = *mode
	}
	if shadow != nil {
		v := *shadow
		r.Shadow = &v
	}
	saveShopsLocked()
	shopsDB.mu.Unlock()
}

func shopResetPrevention(shop string) {
	shopsDB.mu.Lock()
	if r := shopsDB.m[shop]; r != nil {
		r.Mode, r.Shadow = "", nil
		saveShopsLocked()
	}
	shopsDB.mu.Unlock()
}
