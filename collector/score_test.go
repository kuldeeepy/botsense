package main

import (
	"testing"
	"time"
)

const macChrome = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/155.0.0.0 Safari/537.36"

// human returns a clean, collected Mac Chrome session.
func human() *Session {
	m := map[string]any{"ua": macChrome, "plat": "MacIntel", "hc": 10.0, "lang": "en", "tz": "Asia/Calcutta", "gl": "ANGLE (Apple M4)"}
	return &Session{SID: randHex(6), VID: randHex(6), Created: time.Now(), IP: "203.0.113.7", UA: macChrome,
		JA4: "t13d1517h2_8daaf6152771_x", SYN: SYNInfo{OS: "apple"}, TCPMin: 25, AppRTT: []float64{27, 26, 28},
		Collected: true, PowOK: true, ChallengeState: "ok",
		JS:       map[string]any{"m": m, "w": m, "cs": true, "mq": true, "ow": 1400.0, "oh": 800.0, "sw": 1470.0, "sh": 956.0, "pl": 5.0},
		Behavior: map[string]any{"mv": 60.0, "co": 6.0, "cl": 3.0, "pt": "m"}}
}

func verdictOf(s *Session) string {
	store.sessions = map[string]*Session{s.SID: s}
	_, v, _ := checkoutScore(s)
	return v
}

func TestCleanHumanIsHuman(t *testing.T) {
	if v := verdictOf(human()); v != "human" {
		t.Fatal(v)
	}
}

// One kind of circumstantial evidence, however strong, must never make a bot: a VPN/proxy user.
func TestProxyAloneIsNeverBot(t *testing.T) {
	s := human()
	s.SYN.OS, s.TCPMin, s.AppRTT = "linux", 0.3, []float64{60, 61, 62}
	s.JA4 = "t13d1517h2_000000000000_x"
	if v := verdictOf(s); v == "bot" {
		t.Fatal("proxy-only shopper labelled bot")
	}
}

func TestPrivacyBrowserAloneIsNeverBot(t *testing.T) {
	s := human()
	s.JS["cs"], s.JS["mq"] = false, false // canvas noise + screen spoofing, as privacy modes do
	if v := verdictOf(s); v == "bot" {
		t.Fatal("privacy-mode shopper labelled bot")
	}
}

func TestTwoKindsIsBot(t *testing.T) {
	s := human()
	s.SYN.OS, s.TCPMin, s.AppRTT = "linux", 0.3, []float64{60, 61, 62}
	s.JS["ow"], s.JS["sw"] = 2000.0, 1280.0 // window larger than screen
	s.JS["mq"] = false                       // plus a screen media-query contradiction
	if v := verdictOf(s); v != "bot" {
		t.Fatal(v)
	}
}

func TestPrivateRelayNetworkTraitsIgnored(t *testing.T) {
	s := human()
	s.IP = "172.224.226.10"
	relayIPs.ranges = [][2]uint32{{0xACE0E200, 0xACE0E2FF}} // 172.224.226.0/24
	defer func() { relayIPs.ranges = nil }()
	s.SYN.OS, s.TCPMin, s.AppRTT = "linux", 0.3, []float64{60, 61, 62}
	if v := verdictOf(s); v != "human" {
		t.Fatalf("private relay shopper got %s", v)
	}
	s.JS["cs"] = false // Safari private browsing adds canvas noise as well
	if v := verdictOf(s); v != "human" {
		t.Fatalf("private relay + safari privacy noise got %s", v)
	}
}

func TestTorIsAtMostSuspect(t *testing.T) {
	s := human()
	s.IP = "198.51.100.9"
	torIPs.ranges = [][2]uint32{{0xC6336409, 0xC6336409}}
	defer func() { torIPs.ranges = nil }()
	s.SYN.OS, s.TCPMin, s.AppRTT = "linux", 0.3, []float64{300, 310, 320}
	if v := verdictOf(s); v == "bot" {
		t.Fatal("tor-only shopper labelled bot")
	}
}

func TestHardProofIsBot(t *testing.T) {
	for name, mut := range map[string]func(*Session){
		"webdriver":      func(s *Session) { s.JS["wd"] = true },
		"wrong challenge": func(s *Session) { s.ChallengeState = "wrong" },
		"no interaction": func(s *Session) { s.Behavior = map[string]any{"mv": 3.0} },
		"centre clicks":  func(s *Session) { s.Behavior["cc"] = 2.0 },
	} {
		s := human()
		mut(s)
		if v := verdictOf(s); v != "bot" {
			t.Errorf("%s: got %s", name, v)
		}
	}
}

func TestCachedOldClientIsNotPunished(t *testing.T) {
	s := human()
	s.ChallengeState = "ok" // what handleCollect stores for v=0 clients without an answer
	if v := verdictOf(s); v != "human" {
		t.Fatal(v)
	}
}

func TestChallengeIsFreshEachTime(t *testing.T) {
	a, _ := newChallenge()
	b, _ := newChallenge()
	if a == b {
		t.Fatal("challenge repeated")
	}
}

// A real office worker: VDI/RDP (software GL), window across two monitors, behind a corporate proxy.
func TestCorporateRemoteDesktopUserIsNotBot(t *testing.T) {
	s := human()
	s.UA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/155.0.0.0 Safari/537.36"
	s.JS["m"].(map[string]any)["ua"], s.SYN.OS = s.UA, "windows"
	s.JS["w"] = s.JS["m"]
	s.JS["gl"] = "ANGLE (Google, Vulkan 1.3.0 (SwiftShader Device (Subzero)))"
	s.JS["ow"], s.JS["sw"] = 3000.0, 1920.0
	s.TCPMin, s.AppRTT = 5, []float64{60, 61, 62}
	if v := verdictOf(s); v == "bot" {
		t.Fatal("remote-desktop office worker labelled bot")
	}
}

// A slow device, an extension or a script error must not make a person a bot on its own.
func TestLoneSoftChecksAreAtMostSuspect(t *testing.T) {
	for name, mut := range map[string]func(*Session){
		"bad_pow":           func(s *Session) { s.PowOK = false },
		"challenge_missing": func(s *Session) { s.ChallengeState = "missing" },
		"challenge_err":     func(s *Session) { s.ChallengeState = "err" },
	} {
		s := human()
		mut(s)
		if v := verdictOf(s); v != "suspect" {
			t.Errorf("%s alone: got %s, want suspect", name, v)
		}
	}
}

func TestSoftChecksPlusAnotherKindStillBot(t *testing.T) {
	s := human()
	s.PowOK = false
	s.JS["ow"], s.JS["sw"] = 2000.0, 1280.0
	s.SYN.OS, s.TCPMin, s.AppRTT = "linux", 0.3, []float64{60, 61, 62} // network kind
	if v := verdictOf(s); v != "bot" {
		t.Fatalf("got %s", v)
	}
	s = human()
	s.ChallengeState = "missing"
	s.Behavior = map[string]any{"ut": 3.0} // behaviour kind: only untrusted events (and no interaction proof)
	if v := verdictOf(s); v != "bot" {
		t.Fatalf("got %s", v)
	}
}
