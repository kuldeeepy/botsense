package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func fakeShopifyTokens(t *testing.T) (calls *[]string) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		seen = append(seen, r.Form.Get("grant_type")+"|"+r.Form.Get("expiring")+"|"+r.Form.Get("refresh_token"))
		switch r.Form.Get("grant_type") {
		case "refresh_token":
			if r.Form.Get("refresh_token") != "ref-1" {
				w.WriteHeader(400)
				w.Write([]byte(`{"error":"invalid_grant"}`))
				return
			}
			w.Write([]byte(`{"access_token":"acc-2","expires_in":3600,"refresh_token":"ref-2","refresh_token_expires_in":7776000}`))
		default:
			w.Write([]byte(`{"access_token":"acc-1","expires_in":3600,"refresh_token":"ref-1","refresh_token_expires_in":7776000}`))
		}
	}))
	t.Cleanup(srv.Close)
	old := tokenEndpoint
	tokenEndpoint = func(string) string { return srv.URL }
	t.Cleanup(func() { tokenEndpoint = old })
	dir := t.TempDir()
	shopsDB.mu.Lock()
	shopsDB.m, shopsDB.path = map[string]*shopRec{}, dir+"/shops.json"
	shopsDB.mu.Unlock()
	os.Setenv("BS_SECRET", "test-secret")
	return &seen
}

func TestExchangeRequestsExpiringTokenAndStoresBoth(t *testing.T) {
	calls := fakeShopifyTokens(t)
	ensureOfflineToken("a.myshopify.com", "session-jwt")
	if len(*calls) != 1 || (*calls)[0] != "urn:ietf:params:oauth:grant-type:token-exchange|1|" {
		t.Fatalf("exchange request wrong: %v", *calls)
	}
	tok, ok := offlineToken("a.myshopify.com")
	r := shopGet("a.myshopify.com")
	if !ok || tok != "acc-1" || r.Expires == 0 || r.Refresh == "" {
		t.Fatalf("not stored: %q %v %+v", tok, ok, r)
	}
}

func TestExpiredAccessTokenRefreshesAndRotates(t *testing.T) {
	calls := fakeShopifyTokens(t)
	ensureOfflineToken("a.myshopify.com", "session-jwt")
	shopsDB.mu.Lock()
	shopsDB.m["a.myshopify.com"].Expires = time.Now().Unix() - 10
	shopsDB.mu.Unlock()
	tok, ok := offlineToken("a.myshopify.com")
	if !ok || tok != "acc-2" {
		t.Fatalf("refresh failed: %q %v (calls %v)", tok, ok, *calls)
	}
	if got, _ := decryptField(shopGet("a.myshopify.com").Refresh); got != "ref-2" {
		t.Fatalf("rotated refresh token not saved: %q", got)
	}
}

func TestLegacyNonExpiringTokenIsReplacedOnAppOpen(t *testing.T) {
	calls := fakeShopifyTokens(t)
	shopSetToken("a.myshopify.com", "legacy") // Expires == 0
	ensureOfflineToken("a.myshopify.com", "session-jwt")
	if tok, _ := offlineToken("a.myshopify.com"); tok != "acc-1" || len(*calls) != 1 {
		t.Fatalf("legacy token not replaced: %q calls=%v", tok, *calls)
	}
}

func TestRefreshFailureReturnsNoToken(t *testing.T) {
	fakeShopifyTokens(t)
	ensureOfflineToken("a.myshopify.com", "session-jwt")
	shopsDB.mu.Lock()
	r := shopsDB.m["a.myshopify.com"]
	r.Expires = time.Now().Unix() - 10
	enc, _ := encrypt([]byte("revoked"))
	r.Refresh = b64(enc)
	shopsDB.mu.Unlock()
	if _, ok := offlineToken("a.myshopify.com"); ok {
		t.Fatal("expected no token after failed refresh")
	}
}

func b64(b []byte) string { return base64Std(b) }
