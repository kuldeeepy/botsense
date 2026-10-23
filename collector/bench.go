package main

import (
	"crypto/hmac"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"sync"
	"time"
)

// Bench endpoint: lets the public botsense-xplat test harness read the verdicts for its own test traffic.
// It is gated by the secret BS_BENCH_KEY (unset or wrong key answers 404 like any unknown path) and only
// returns visits explicitly tagged by the tester (`bench=<tag>` in the page URL or a `bench` cart note
// attribute). It never returns IPs, user agents, fingerprints, tokens, session ids or shop data.

var benchTagRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,79}$`)

const benchMaxItems = 500

type benchVisit struct {
	Kind          string   `json:"kind"`
	At            string   `json:"at"`
	Path          string   `json:"path"`
	TokenValid    bool     `json:"token_valid"`
	Verdict       string   `json:"verdict"`
	Score         int      `json:"score"`
	Reasons       []string `json:"reasons"`
	BlockEligible bool     `json:"block_eligible"`
	Action        string   `json:"action"`
	at            time.Time
}

type benchFinal struct {
	Verdict       string   `json:"verdict"`
	BlockEligible bool     `json:"block_eligible"`
	Reasons       []string `json:"reasons"`
}

var benchTags = struct {
	sync.Mutex
	reset time.Time
	seen  map[string]bool
}{seen: map[string]bool{}}

// benchTagAllowed caps distinct tags queried per minute per process.
func benchTagAllowed(tag string) bool {
	benchTags.Lock()
	defer benchTags.Unlock()
	if time.Since(benchTags.reset) > time.Minute {
		benchTags.reset, benchTags.seen = time.Now(), map[string]bool{}
	}
	if !benchTags.seen[tag] && len(benchTags.seen) >= 60 {
		return false
	}
	benchTags.seen[tag] = true
	return true
}

func pathHasBench(path, tag string) bool {
	i := 0
	for i < len(path) && path[i] != '?' {
		i++
	}
	if i >= len(path) {
		return false
	}
	q, _ := url.ParseQuery(path[i+1:])
	for _, v := range q["bench"] {
		if v == tag {
			return true
		}
	}
	return false
}

func benchRank(v string) int {
	switch v {
	case "bot":
		return 3
	case "suspect":
		return 2
	case "human":
		return 1
	}
	return 0
}

func handleBenchVerdicts(w http.ResponseWriter, r *http.Request) {
	want := os.Getenv("BS_BENCH_KEY")
	// Header only: a key in the URL would end up in access logs.
	got := r.Header.Get("X-Bench-Key")
	if want == "" || !hmac.Equal([]byte(got), []byte(want)) {
		http.Error(w, "", 404)
		return
	}
	tag := r.URL.Query().Get("tag")
	if !benchTagRe.MatchString(tag) {
		http.Error(w, "bad tag", 400)
		return
	}
	if !benchTagAllowed(tag) {
		http.Error(w, "", http.StatusTooManyRequests)
		return
	}
	var sess []*Session
	var cos []checkoutLog
	store.mu.Lock()
	for _, id := range store.order {
		if s := store.sessions[id]; s != nil && pathHasBench(s.Path, tag) {
			sess = append(sess, s)
		}
	}
	for _, c := range checkouts {
		if c.Bench == tag || pathHasBench(c.Path, tag) {
			c.Reasons = append([]string(nil), c.Reasons...)
			cos = append(cos, c)
		}
	}
	store.mu.Unlock()

	var items []benchVisit
	for _, s := range sess {
		score(s) // same refresh as handleDebug; takes store.mu itself
		store.mu.Lock()
		it := benchVisit{Kind: "page", at: s.Created, Path: s.Path, Verdict: s.Verdict, Score: s.Score,
			Reasons: append([]string(nil), s.Reasons...)}
		store.mu.Unlock()
		items = append(items, it)
	}
	for _, c := range cos {
		items = append(items, benchVisit{Kind: "checkout", at: c.At, Path: c.Path, TokenValid: c.Valid,
			Verdict: c.Verdict, Score: c.Score, Reasons: c.Reasons, Action: c.Action})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].at.Before(items[j].at) })
	if len(items) > benchMaxItems {
		items = items[len(items)-benchMaxItems:]
	}
	fin := benchFinal{Verdict: "unverified", Reasons: []string{}}
	seen := map[string]bool{}
	for i := range items {
		it := &items[i]
		it.At = it.at.UTC().Format(time.RFC3339)
		if it.Reasons == nil {
			it.Reasons = []string{}
		}
		it.BlockEligible = it.Verdict == "bot" && blockEligible(it.Reasons)
		if it.BlockEligible {
			fin.BlockEligible = true
		}
		if benchRank(it.Verdict) > benchRank(fin.Verdict) {
			fin.Verdict = it.Verdict
		}
		for _, rs := range it.Reasons {
			if !seen[rs] {
				seen[rs] = true
				fin.Reasons = append(fin.Reasons, rs)
			}
		}
	}
	if items == nil {
		items = []benchVisit{}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, map[string]any{"tag": tag, "visits": items, "final": fin})
}
