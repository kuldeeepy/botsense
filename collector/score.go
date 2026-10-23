package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// JA4 cipher-list hashes (JA4_b) measured on real browsers (Chrome 151-155, Firefox 158, Safari 27).
var browserJA4b = map[string][]string{
	"chromium": {"8daaf6152771"},
	"firefox":  {"8daaf6152771"},
	"safari":   {"a09f3c656075"},
}

var softwareGL = regexp.MustCompile(`(?i)swiftshader|llvmpipe|softpipe|software|mesa offscreen`)

func uaInfo(ua string) (family, os string) {
	switch {
	case strings.Contains(ua, "Firefox/"):
		family = "firefox"
	case strings.Contains(ua, "Chrome/") || strings.Contains(ua, "CriOS/") || strings.Contains(ua, "Edg/"):
		family = "chromium"
	case strings.Contains(ua, "Safari/") && strings.Contains(ua, "Version/"):
		family = "safari"
	}
	switch {
	case strings.Contains(ua, "Windows NT"):
		os = "windows"
	case strings.Contains(ua, "iPhone") || strings.Contains(ua, "iPad") || strings.Contains(ua, "Mac OS X"):
		os = "apple"
	case strings.Contains(ua, "Android") || strings.Contains(ua, "Linux") || strings.Contains(ua, "CrOS"):
		os = "linux"
	}
	// iOS browsers all run WebKit regardless of the name in the UA.
	if strings.Contains(ua, "iPhone") || strings.Contains(ua, "iPad") {
		family = "safari"
	}
	return
}

// Evidence is split so a real shopper is never labelled a bot on one trait:
//   - hard proof: things no human browser produces; any one is enough for "bot".
//   - circumstantial, in independent kinds (network, device, behaviour, reputation): each kind is capped,
//     and "bot" needs two different kinds. A VPN, a privacy browser or assistive tech is one kind at most.
//   - quirks: platform oddities real people have too; they raise the score but never count as a kind.
type evidence struct {
	hard  []string
	kinds map[string]int
	why   []string
}

func newEvidence() *evidence { return &evidence{kinds: map[string]int{}} }

func (e *evidence) proof(r string) { e.hard = append(e.hard, r); e.why = append(e.why, "HARD:"+r) }

func (e *evidence) add(kind string, p int, r string) {
	e.kinds[kind] += p
	e.why = append(e.why, fmt.Sprintf("%s:%s(+%d)", kind, r, p))
}

func (e *evidence) info(r string) { e.why = append(e.why, "info:"+r) }

func (e *evidence) verdict() (int, string) {
	if len(e.hard) > 0 {
		return 100, "bot"
	}
	sum, strong := 0, 0
	for k, p := range e.kinds {
		// Platform quirks (VDI graphics, multi-monitor windows, privacy noise) add up to a hint, never to proof.
		if k == "quirk" {
			sum += min(p, 25)
			continue
		}
		if p > 50 {
			p = 50
		}
		// Reputation alone is never proof: busy traffic or a shared stack can trip it, so it adds to the sum
		// and combines with other kinds, but can't be one of the two "strong" kinds itself.
		if k == "reputation" && p > 29 {
			p = 29
		}
		sum += p
		if p >= 30 {
			strong++
		}
	}
	switch {
	case strong >= 2:
		return min(100, max(sum, 70)), "bot"
	case strong == 1:
		return min(69, max(sum, 40)), "suspect"
	}
	return min(39, sum), "human"
}

// pageEvidence collects everything known about one page session. Caller holds store.mu.
func pageEvidence(s *Session, trapped int) *evidence {
	e := newEvidence()
	family, uaOS := uaInfo(s.UA)
	relay, tor := relayIPs.has(s.IP), torIPs.has(s.IP)

	if strings.Contains(s.UA, "HeadlessChrome") {
		e.proof("ua_headless")
	}
	if family == "" {
		e.add("network", 30, "ua_not_browser")
	}
	// One /t/ hit can come from anyone on a shared address (office, CGNAT, VPN) and anyone can fetch it, so a
	// single hit is only reputation; repeated hits are the crawler pattern the trap exists to catch.
	switch {
	case trapped >= 3:
		e.proof("honeypot_ip")
	case trapped > 0:
		e.add("reputation", 20, fmt.Sprintf("honeypot_ip_%d_hits", trapped))
	}

	// Network: TLS stack, first packet and round-trip physics all describe the same path, so they share one kind.
	if parts := strings.Split(s.JA4, "_"); len(parts) == 3 && family != "" {
		if want, ok := browserJA4b[family]; ok && !contains(want, parts[1]) {
			e.add("network", 45, "tls_not_"+family)
		}
	}
	if s.SYN.OS != "" && s.SYN.OS != "unknown" && uaOS != "" && s.SYN.OS != uaOS {
		e.add("network", 35, "syn_os_"+s.SYN.OS+"_vs_ua_"+uaOS)
	}
	if len(s.AppRTT) >= 3 && s.TCPMin > 0 {
		app, ref := minF(s.AppRTT), s.TCPMin
		if gap := app - ref; (gap > 80 && app > 2*ref) || (gap > 30 && app > 3*ref) {
			e.add("network", 50, fmt.Sprintf("proxy_rtt_gap_%.0fms", gap))
		} else if gap > 30 && app > 1.6*ref {
			e.add("network", 30, fmt.Sprintf("proxy_rtt_gap_%.0fms", gap))
		}
	}
	switch {
	case relay:
		// Apple's relay is a proxy by design; its network traits say nothing about bots.
		delete(e.kinds, "network")
		e.info("icloud_private_relay")
	case tor:
		e.kinds["network"] = min(e.kinds["network"], 30)
		e.info("tor_exit")
	}

	// Reputation: humans are one session at a time; farms reuse the same stack across many sessions and addresses.
	sameIP, ips := 0, map[string]bool{}
	key := s.JA4 + "|" + s.SYN.Opts + "|" + s.UA
	for _, o := range store.sessions {
		// Same shop only: a shared browser build across unrelated stores says nothing about this shopper.
		if o == s || o.Shop != s.Shop || time.Since(o.Created) > 10*time.Minute {
			continue
		}
		if o.IP == s.IP {
			sameIP++
		}
		if o.JA4+"|"+o.SYN.Opts+"|"+o.UA == key {
			ips[o.IP] = true
		}
	}
	if sameIP > 30 && !relay {
		e.add("reputation", 30, fmt.Sprintf("velocity_ip_%d", sameIP))
	}
	if len(ips) > 5 {
		e.add("reputation", 30, fmt.Sprintf("same_stack_%d_ips", len(ips)))
	}

	// Did a real browser engine run our script?
	if !s.Collected {
		// /s itself needs JavaScript, so a missing follow-up usually means the visitor left fast.
		if time.Since(s.Created) > 20*time.Second && !visitorCollected(s) {
			e.add("quirk", 25, "no_js_followup")
		}
	} else {
		// A slow device, an extension or a script error can fail these alone, so they are one device
		// signal, not proof. A wrong answer is different: only something that ran our code differently gets it wrong.
		if !s.PowOK {
			e.add("device", 40, "bad_pow")
		}
		switch s.ChallengeState {
		case "ok":
		case "csp":
			e.add("device", 30, "challenge_blocked_by_csp")
		case "wrong":
			e.proof("challenge_wrong")
		default: // missing, err
			e.add("device", 40, "challenge_"+s.ChallengeState)
		}
		jsEvidence(s, family, uaOS, e)
	}
	behaviourEvidence(s.Behavior, e)
	return e
}

func jsEvidence(s *Session, family, uaOS string, e *evidence) {
	js := s.JS
	if b(js["wd"]) {
		e.proof("webdriver")
	}
	if b(js["cdp"]) {
		e.add("device", 40, "cdp_attached")
	}
	if softwareGL.MatchString(str(js["gl"])) {
		// Windows Chrome falls back to SwiftShader on blocklisted GPUs, VDI and RDP, and Linux often lacks a GPU;
		// real Macs and iPhones never render in software.
		switch uaOS {
		case "apple":
			e.add("device", 45, "software_gl_on_apple")
		case "windows":
			e.add("quirk", 25, "software_gl_on_windows")
		default:
			e.add("quirk", 15, "software_gl")
		}
	}
	if v, ok := js["cs"].(bool); ok && !v {
		// Privacy modes (Safari private browsing, Brave, Firefox) add canvas noise too: weak on its own.
		e.add("quirk", 20, "canvas_noise")
	}
	if m, ok := js["m"].(map[string]any); ok {
		if w, ok := js["w"].(map[string]any); ok {
			var diff []string
			for _, k := range []string{"ua", "plat", "hc", "lang", "tz", "gl"} {
				if fmt.Sprint(m[k]) != fmt.Sprint(w[k]) && w[k] != nil && str(w[k]) != "" {
					diff = append(diff, k)
				}
			}
			if len(diff) > 0 {
				e.proof("worker_mismatch_" + strings.Join(diff, ","))
			}
		}
		if str(m["ua"]) != "" && str(m["ua"]) != s.UA {
			e.proof("js_ua_ne_header_ua")
		}
	}
	if uad, ok := js["uad"].(map[string]any); ok && family == "chromium" {
		p := strings.ToLower(str(uad["plat"]))
		want := map[string]string{"windows": "windows", "macos": "apple", "android": "linux", "linux": "linux", "chrome os": "linux", "chromeos": "linux"}[p]
		if p != "" && want != "" && uaOS != "" && want != uaOS {
			e.add("device", 40, "uadata_platform_mismatch")
		}
	}
	if v, ok := js["mq"].(bool); ok && !v {
		e.add("device", 30, "screen_mediaquery_mismatch")
	}
	if sw, sh := num(js["sw"]), num(js["sh"]); sw > 0 && sh > 0 && (num(js["ow"]) > sw+4 || num(js["oh"]) > sh+4) {
		// Automation fakes the screen size, but a window stretched across two monitors does this too.
		e.add("quirk", 25, "window_larger_than_screen")
	}
	if js["ow"] != nil && num(js["ow"]) == 0 && num(js["oh"]) == 0 {
		e.add("device", 40, "zero_outer_window")
	}
	if family == "chromium" && uaOS != "linux" && js["pl"] != nil && num(js["pl"]) == 0 && !strings.Contains(s.UA, "Mobile") {
		e.add("quirk", 15, "no_plugins")
	}
	if b(js["np"]) {
		e.add("quirk", 20, "permissions_quirk")
	}
}

// Behaviour on one page. Exact-centre clicks only count for real mouse pointers (the probe skips
// simulated clicks from keyboards and assistive tech, which Chrome places at the centre).
func behaviourEvidence(bh map[string]any, e *evidence) {
	if bh == nil {
		return
	}
	if num(bh["ut"]) > 0 && num(bh["cl"])+num(bh["kd"])+num(bh["tc"]) == 0 {
		e.add("behaviour", 40, "only_untrusted_events")
	}
	cl := num(bh["cl"])
	if cl >= 1 && num(bh["tp"])/cl >= 0.5 {
		e.add("behaviour", 20, "teleport_clicks")
	}
	if cc := num(bh["cc"]); cc >= 2 {
		e.proof("dead_center_mouse_clicks")
	} else if cc == 1 {
		e.add("behaviour", 30, "dead_center_mouse_click")
	}
	if num(bh["ivn"]) >= 20 && num(bh["ivsd"]) < 1 {
		e.add("behaviour", 30, "metronome_moves")
	}
}

// score refreshes the page-level verdict.
func score(s *Session) {
	trapped := store.trapped(s.IP)
	store.mu.Lock()
	defer store.mu.Unlock()
	e := pageEvidence(s, trapped)
	s.Score, s.Verdict = e.verdict()
	s.Reasons = e.why
	rememberVerdict(s.SID, s.Score, s.Verdict, s.Reasons)
}

// checkoutScore judges the whole visit at checkout: the token's page plus every page of the same visitor.
func checkoutScore(s *Session) (int, string, []string) {
	trapped := store.trapped(s.IP)
	store.mu.Lock()
	defer store.mu.Unlock()
	e := pageEvidence(s, trapped)
	var acts, cl, cc, mv, co float64
	mouse := false
	for _, o := range store.sessions {
		if o == s || (s.VID != "" && o.VID == s.VID && time.Since(o.Created) < 2*time.Hour) {
			if bh := o.Behavior; bh != nil {
				acts += num(bh["cl"]) + num(bh["kd"]) + num(bh["tc"])
				cl, cc, mv, co = cl+num(bh["cl"]), cc+num(bh["cc"]), mv+num(bh["mv"]), co+num(bh["co"])
				mouse = mouse || strings.Contains(str(bh["pt"]), "m")
			}
		}
	}
	if acts == 0 {
		// Nobody reaches checkout from the storefront without a trusted click, tap or key press.
		e.proof("no_interaction_before_checkout")
	}
	if cc >= 2 && !contains(e.hard, "dead_center_mouse_clicks") {
		e.proof("visit_dead_center_mouse_clicks")
	}
	// A real mouse/trackpad on Chrome delivers some moves as hardware bursts (coalesced events); synthetic
	// input never does. Safari rarely coalesces, so this only applies to Chromium.
	if fam, _ := uaInfo(s.UA); fam == "chromium" && mouse && mv >= 40 && co == 0 {
		e.add("behaviour", 35, "visit_no_hardware_coalescing")
	}
	if mouse && cl >= 2 && mv/cl < 3 {
		e.add("behaviour", 30, fmt.Sprintf("visit_no_approach_moves_%.0f_per_click", mv/cl))
	}
	sc, v := e.verdict()
	return sc, v, e.why
}

// visitorCollected reports whether another page of the same visitor finished its checks (caller holds store.mu).
func visitorCollected(s *Session) bool {
	if s.VID == "" {
		return false
	}
	for _, o := range store.sessions {
		if o != s && o.VID == s.VID && o.Collected {
			return true
		}
	}
	return false
}

func contains(a []string, v string) bool {
	for _, x := range a {
		if x == v {
			return true
		}
	}
	return false
}

func b(v any) bool      { x, _ := v.(bool); return x }
func str(v any) string  { x, _ := v.(string); return x }
func num(v any) float64 { x, _ := v.(float64); return x }
func minF(a []float64) float64 {
	m := a[0]
	for _, v := range a[1:] {
		if v < m {
			m = v
		}
	}
	return m
}
