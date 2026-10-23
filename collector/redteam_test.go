package main

// Red-team proof-of-concept tests. Each test asserts the DESIRED behaviour, so a FAILING test is a confirmed flaw.
// Gated: the normal `go test ./...` skips them. Run: cd collector && REDTEAM=1 go test -run RedTeam ./...
// See bench/redteam/FINDINGS.md. Fixed findings moved to regress_test.go as TestRegress...; the two left here (RT-05, RT-09) are open.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func skipRT(t *testing.T) {
	t.Helper()
	if os.Getenv("REDTEAM") == "" {
		t.Skip("red-team proof of concept; set REDTEAM=1")
	}
}

func rtCheckout(t *testing.T, topic, shop string, id int, cart, landing, source string, attrs map[string]string) checkoutLog {
	t.Helper()
	na := []map[string]string{}
	for k, v := range attrs {
		na = append(na, map[string]string{"name": k, "value": v})
	}
	body, _ := json.Marshal(map[string]any{"id": id, "cart_token": cart, "landing_site": landing, "source_name": source,
		"note_attributes": na, "line_items": []map[string]any{{"variant_id": 4242}}, "name": "#" + strconv.Itoa(id)})
	postWebhook(t, topic, shop, string(body))
	return checkouts[len(checkouts)-1]
}

var (
	rtBox  = regexp.MustCompile(`box-sizing:(content|border)-box;display:block;width:(\d+)px;padding:(\d+)px;border:(\d+)px solid #000;margin-left:calc\((\d+)px \+ (\d+)%\);transform:scale\(([0-9.]+)\)'.*?\*4\)\*(\d+)\+\w+\.offsetWidth\*(\d+)\+`)
	rtSalt = regexp.MustCompile(`\^(\d+)\)>>>0`)
)

// rtSolve answers the layout challenge with arithmetic only: no browser, no layout engine.
func rtSolve(src string) string {
	total := 0
	for _, m := range rtBox.FindAllStringSubmatch(src, -1) {
		w, p, b, mpx, mpc := atoi(m[2]), atoi(m[3]), atoi(m[4]), atoi(m[5]), atoi(m[6])
		scale, _ := strconv.ParseFloat(m[7], 64)
		k1, k2 := atoi(m[8]), atoi(m[9])
		ow := w
		if m[1] == "content" {
			ow = w + 2*p + 2*b
		}
		total += int(float64(ow)*scale*4)*k1 + ow*k2 + mpx + mpc*400/100
	}
	salt := atoi(rtSalt.FindStringSubmatch(src)[1])
	return fmt.Sprint(uint32(total ^ salt))
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

// RT-05: the 'needs a real layout engine' challenge is plain arithmetic once you read the generated source.
func TestRedTeamLayoutChallengeSolvableWithoutBrowser(t *testing.T) {
	skipRT(t)
	solved := 0
	const n = 200
	for i := 0; i < n; i++ {
		src, ans := newChallenge()
		if rtSolve(src) == ans {
			solved++
		}
	}
	if solved > 0 {
		t.Fatalf("regex+arithmetic solver answered %d/%d challenges correctly without any browser", solved, n)
	}
}

// RT-09: any valid-signature token can be put on any cart; the first cart it is seen on is accepted, so a bot token
// attached to somebody else's order holds THEIR order in live mode (needs a way to set a cart attribute remotely).
func TestRedTeamTokenNotBoundToCartOwner(t *testing.T) {
	skipRT(t)
	setup(t, "pro")
	shop := "bind.myshopify.com"
	addShop(shop, shopRec{TagOrders: true, Mode: modeHold, Shadow: fbool(false)})
	holds := 0
	adminGQL = func(_, _, q string, _ map[string]any) (map[string]any, error) {
		if strings.Contains(q, "fulfillmentOrderHold") {
			holds++
		}
		return map[string]any{"order": map[string]any{"fulfillmentOrders": map[string]any{"nodes": []any{map[string]any{
			"id": "gid://shopify/FulfillmentOrder/1", "status": "OPEN", "supportedActions": []any{map[string]any{"action": "HOLD"}}}}}}}, nil
	}
	sendTagMutation = func(string, string, string, string) bool { return true }
	atk := human()
	atk.Shop, atk.IP = shop, "198.51.100.200" // attacker's own session, own IP
	atk.JS["wd"] = true
	store.put(atk)
	tok := signToken(atk.SID, shop)
	// victim: different IP, different cart; the only link is the attribute value the attacker managed to plant
	rtCheckout(t, "orders/create", shop, 77, "victim-cart", "/", "web", map[string]string{"_bs": tok})
	if holds > 0 {
		t.Fatalf("the victim's order was held (%d holds) on the strength of a token minted by a different client/IP", holds)
	}
}

var _ = http.StatusOK
