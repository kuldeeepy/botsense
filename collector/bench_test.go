package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type benchResp struct {
	Tag    string           `json:"tag"`
	Visits []map[string]any `json:"visits"`
	Final  struct {
		Verdict       string   `json:"verdict"`
		BlockEligible bool     `json:"block_eligible"`
		Reasons       []string `json:"reasons"`
	} `json:"final"`
}

func benchGet(t *testing.T, query, key string) (int, string, benchResp) {
	t.Helper()
	req := httptest.NewRequest("GET", "/bench/verdicts?"+query, nil)
	if key != "" {
		req.Header.Set("X-Bench-Key", key)
	}
	rr := httptest.NewRecorder()
	handleBenchVerdicts(rr, req)
	var out benchResp
	if rr.Code == 200 {
		if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
	}
	return rr.Code, rr.Body.String(), out
}

func benchSetup(t *testing.T) {
	t.Helper()
	t.Setenv("BS_BENCH_KEY", "k3y")
	store.mu.Lock()
	store.sessions, store.order, checkouts = map[string]*Session{}, nil, nil
	store.mu.Unlock()
	benchTags.Lock()
	benchTags.seen = map[string]bool{}
	benchTags.Unlock()
	t.Cleanup(func() {
		store.mu.Lock()
		store.sessions, store.order, checkouts = map[string]*Session{}, nil, nil
		store.mu.Unlock()
	})
}

func TestBenchAuthAndTag(t *testing.T) {
	benchSetup(t)
	t.Setenv("BS_BENCH_KEY", "")
	if c, _, _ := benchGet(t, "tag=a", ""); c != 404 {
		t.Fatalf("unset key: %d", c)
	}
	if c, _, _ := benchGet(t, "tag=a", ""); c != 404 {
		t.Fatalf("unset key and empty client key: %d", c)
	}
	t.Setenv("BS_BENCH_KEY", "k3y")
	if c, _, _ := benchGet(t, "tag=a", "nope"); c != 404 {
		t.Fatalf("wrong key: %d", c)
	}
	if c, _, _ := benchGet(t, "tag=a", ""); c != 404 {
		t.Fatalf("missing key: %d", c)
	}
	if c, _, _ := benchGet(t, "tag=Bad_Tag", "k3y"); c != 400 {
		t.Fatalf("bad tag: %d", c)
	}
	if c, _, _ := benchGet(t, "", "k3y"); c != 400 {
		t.Fatalf("empty tag: %d", c)
	}
	// a key in the URL is not accepted (it would leak into access logs)
	rr := httptest.NewRecorder()
	handleBenchVerdicts(rr, httptest.NewRequest("GET", "/bench/verdicts?tag=a&key=k3y", nil))
	if rr.Code != http.StatusNotFound {
		t.Fatalf("query key must be refused: %d", rr.Code)
	}
}

func TestBenchScopingFinalAndEligibility(t *testing.T) {
	benchSetup(t)
	now := time.Now()
	store.put(&Session{SID: "s1", Shop: "x.myshopify.com", Path: "/?bench=run-a&x=1", Created: now.Add(-3 * time.Second),
		IP: "9.9.9.9", UA: "HeadlessChrome", JS: map[string]any{"wd": true}, Collected: true, pingSent: map[int]time.Time{}})
	store.put(&Session{SID: "s2", Shop: "x.myshopify.com", Path: "/?bench=run-ab", Created: now, pingSent: map[int]time.Time{}})
	store.mu.Lock()
	checkouts = []checkoutLog{
		{At: now.Add(-2 * time.Second), Topic: "checkouts/create", Valid: true, Path: "/?bench=run-a", Verdict: "human", Score: 0, Token: "SECRET", SID: "s1", Shop: "x.myshopify.com"},
		{At: now.Add(-time.Second), Topic: "checkouts/create", Bench: "run-a", Verdict: "bot", Score: 100, Reasons: []string{"no_browser_token", "tokenless_burst_3_in_10m"}, Action: "would_block"},
		{At: now, Topic: "checkouts/create", Bench: "run-b", Verdict: "human"},
	}
	store.mu.Unlock()

	code, body, a := benchGet(t, "tag=run-a", "k3y")
	if code != 200 || a.Tag != "run-a" || len(a.Visits) != 3 {
		t.Fatalf("run-a: %d %s", code, body)
	}
	if a.Final.Verdict != "bot" || !a.Final.BlockEligible {
		t.Fatalf("final should be bot+eligible (webdriver page): %+v", a.Final)
	}
	var page, burst map[string]any
	for _, v := range a.Visits {
		switch {
		case v["kind"] == "page":
			page = v
		case v["action"] == "would_block":
			burst = v
		}
	}
	if page == nil || page["verdict"] != "bot" || page["block_eligible"] != true {
		t.Fatalf("webdriver page not eligible: %v", page)
	}
	if burst == nil || burst["verdict"] != "bot" || burst["block_eligible"] != false || burst["token_valid"] != false {
		t.Fatalf("tokenless burst must not be eligible: %v", burst)
	}
	// oldest first
	if a.Visits[0]["kind"] != "page" {
		t.Fatalf("order: %v", a.Visits)
	}

	_, _, b := benchGet(t, "tag=run-b", "k3y")
	if len(b.Visits) != 1 || b.Final.Verdict != "human" || b.Final.BlockEligible {
		t.Fatalf("run-b (note attribute only, not prefix match of run-a/run-ab): %+v", b)
	}
	_, _, ab := benchGet(t, "tag=run-ab", "k3y")
	if len(ab.Visits) != 1 || ab.Visits[0]["kind"] != "page" {
		t.Fatalf("run-ab: %+v", ab)
	}
	_, _, none := benchGet(t, "tag=other", "k3y")
	if len(none.Visits) != 0 || none.Final.Verdict != "unverified" || none.Final.BlockEligible {
		t.Fatalf("empty tag: %+v", none)
	}
}

func TestBenchNoSensitiveKeys(t *testing.T) {
	benchSetup(t)
	store.put(&Session{SID: "sidsecret", Shop: "x.myshopify.com", Path: "/?bench=t1", Created: time.Now(), IP: "1.2.3.4", UA: "UAUA", JA4: "ja4ja4", pingSent: map[int]time.Time{}})
	store.mu.Lock()
	checkouts = []checkoutLog{{At: time.Now(), Bench: "t1", Token: "tok", SID: "sidsecret", Verdict: "suspect", Shop: "x.myshopify.com"}}
	store.mu.Unlock()
	code, body, _ := benchGet(t, "tag=t1", "k3y")
	if code != 200 {
		t.Fatal(code)
	}
	for _, bad := range []string{"1.2.3.4", "UAUA", "ja4ja4", "sidsecret", "tok\"", "myshopify"} {
		if strings.Contains(body, bad) {
			t.Fatalf("leaked %q in %s", bad, body)
		}
	}
	var m map[string]any
	json.Unmarshal([]byte(body), &m)
	allowed := map[string]bool{"kind": true, "at": true, "path": true, "token_valid": true, "verdict": true, "score": true, "reasons": true, "block_eligible": true, "action": true}
	for _, v := range m["visits"].([]any) {
		for k := range v.(map[string]any) {
			if !allowed[k] {
				t.Fatalf("unexpected field %q", k)
			}
		}
	}
}

func TestBenchNoteAttributeSurvivesReloadJSON(t *testing.T) {
	b, _ := json.Marshal(checkoutLog{Bench: "abc"})
	var c checkoutLog
	json.Unmarshal(b, &c)
	if c.Bench != "abc" {
		t.Fatal("bench field not persisted")
	}
	if benchTagRe.MatchString("Abc") || !benchTagRe.MatchString("a-1") {
		t.Fatal("tag regexp")
	}
}
