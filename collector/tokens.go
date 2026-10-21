package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// Shopify requires expiring offline tokens: a 1h access token plus a 90-day refresh token that rotates on every refresh.
type tokenSet struct {
	Access           string `json:"access_token"`
	ExpiresIn        int64  `json:"expires_in"`
	Refresh          string `json:"refresh_token"`
	RefreshExpiresIn int64  `json:"refresh_token_expires_in"`
}

// tokenEndpoint is swapped in tests.
var tokenEndpoint = func(shop string) string { return "https://" + shop + "/admin/oauth/access_token" }

func postToken(shop string, form url.Values) (tokenSet, error) {
	resp, err := (&http.Client{Timeout: 10 * time.Second}).PostForm(tokenEndpoint(shop), form)
	if err != nil {
		return tokenSet{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
	var ts tokenSet
	if json.Unmarshal(raw, &ts) != nil || ts.Access == "" {
		return tokenSet{}, fmt.Errorf("status %d: %s", resp.StatusCode, raw)
	}
	return ts, nil
}

func exchangeExpiringToken(shop, sessionToken string) (tokenSet, error) {
	return postToken(shop, url.Values{
		"client_id":            {clientID},
		"client_secret":        {os.Getenv("SHOPIFY_SECRET")},
		"grant_type":           {"urn:ietf:params:oauth:grant-type:token-exchange"},
		"subject_token":        {sessionToken},
		"subject_token_type":   {"urn:ietf:params:oauth:token-type:id_token"},
		"requested_token_type": {"urn:shopify:params:oauth:token-type:offline-access-token"},
		"expiring":             {"1"},
	})
}

func shopSetTokens(shop string, ts tokenSet) {
	acc, err1 := encrypt([]byte(ts.Access))
	ref, err2 := encrypt([]byte(ts.Refresh))
	if err1 != nil || err2 != nil {
		log.Printf("encrypt tokens for %s failed", shop)
		return
	}
	now := time.Now().Unix()
	shopsDB.mu.Lock()
	r := shopsDB.m[shop]
	if r == nil {
		r = &shopRec{TagOrders: true}
		shopsDB.m[shop] = r
	}
	r.Token, r.Refresh = base64.StdEncoding.EncodeToString(acc), base64.StdEncoding.EncodeToString(ref)
	r.Expires, r.RefreshExpires = now+ts.ExpiresIn, now+ts.RefreshExpiresIn
	saveShopsLocked()
	shopsDB.mu.Unlock()
}

var refreshMu sync.Mutex // one refresh at a time: refresh tokens rotate, so racing refreshes would waste one

// refreshOfflineToken renews an expiring access token server-side (no merchant session needed).
func refreshOfflineToken(shop string) (string, bool) {
	refreshMu.Lock()
	defer refreshMu.Unlock()
	r := shopGet(shop)
	if r == nil || r.Refresh == "" {
		return "", false
	}
	if r.Expires > time.Now().Unix()+300 { // another caller refreshed while we waited
		return decryptField(r.Token)
	}
	ref, ok := decryptField(r.Refresh)
	if !ok {
		return "", false
	}
	ts, err := postToken(shop, url.Values{
		"client_id":     {clientID},
		"client_secret": {os.Getenv("SHOPIFY_SECRET")},
		"grant_type":    {"refresh_token"},
		"refresh_token": {ref},
	})
	if err != nil {
		// Typically the 90-day refresh token lapsed; the next app open re-exchanges.
		log.Printf("refresh token for %s: %v", shop, strings.TrimSpace(err.Error()))
		return "", false
	}
	shopSetTokens(shop, ts)
	return ts.Access, true
}

func decryptField(b64 string) (string, bool) {
	enc, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", false
	}
	v, err := decrypt(enc)
	return string(v), err == nil
}

func base64Std(b []byte) string { return base64.StdEncoding.EncodeToString(b) }
