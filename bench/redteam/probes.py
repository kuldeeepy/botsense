#!/usr/bin/env python3
"""BotSense red-team live probes. Read-only/benign, rate-limited (<=4 req/s), hard budget, every request tagged bench=redteam-*.
Uses no secrets (stdlib only). Targets: the owner's collector only. Run: python3 bench/redteam/probes.py"""
import hashlib, hmac, base64, json, time, sys
import urllib.request, urllib.error

H443 = "https://bot.130-210-17-63.sslip.io"
H8443 = "https://bot.130-210-17-63.sslip.io:8443"
BUDGET, used = 40, 0
UA = "Mozilla/5.0 (X11; Linux x86_64) redteam-probe bench=redteam"

class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *a, **k):
        return None
OPENER = urllib.request.build_opener(NoRedirect)

def req(method, url, label, data=None, headers=None):
    global used
    if used >= BUDGET:
        sys.exit("budget exhausted")
    used += 1
    time.sleep(0.3)  # <= ~3 req/s
    h = dict(headers or {}); h.setdefault("User-Agent", UA)
    if data is not None and not isinstance(data, bytes):
        data = data.encode()
    r = urllib.request.Request(url, data=data, method=method, headers=h)
    try:
        try:
            resp = OPENER.open(r, timeout=10)
        except urllib.error.HTTPError as e:
            resp = e
        body = resp.read(300)
        keep = {k: v for k, v in resp.headers.items() if k.lower() in ("content-security-policy", "x-frame-options", "access-control-allow-origin", "server", "strict-transport-security", "content-type", "via")}
        print(f"[{used:02d}] {label}: {method} {url} -> {resp.status} {keep} body={body[:120]!r}")
        return resp
    except Exception as e:
        print(f"[{used:02d}] {label}: {method} {url} -> ERR {type(e).__name__}: {str(e)[:100]}")

B = "bench=redteam-probe"
# 1. which listener answers on 443 vs 8443 (health leaks)
req("GET", f"{H443}/healthz?{B}", "healthz-443")
req("GET", f"{H8443}/healthz?{B}", "healthz-8443")
req("GET", f"{H8443}/fp?{B}", "fp-oracle-8443")
# 2. internal-only debug routes must not be reachable from outside
for host in (H443, H8443):
    req("GET", f"{host}/debug/checkouts?{B}", "debug-checkouts")
    req("GET", f"{host}/debug/sessions?{B}&key=x", "debug-sessions")
# 3. app API without a session token
for p in ("summary", "settings", "flagged"):
    req("GET", f"{H443}/app/api/{p}?{B}", f"app-api-{p}-noauth")
req("POST", f"{H443}/app/api/settings?{B}", "settings-post-noauth", data='{"mode":"block","shadow":false}')
req("GET", f"{H443}/app/api/summary?{B}", "app-api-badjwt", headers={"Authorization": "Bearer a.b.c"})
# 4. embedded app page headers (frame-ancestors / CSP)
req("GET", f"{H443}/app?{B}", "app-home-headers")
# 5. webhooks: no HMAC, wrong HMAC, HMAC keyed with an EMPTY secret (would work only if SHOPIFY_SECRET were unset)
body = json.dumps({"id": 1, "tags": "", "bench": "redteam-probe"})
for path in ("wh/checkouts", "wh/compliance", "wh/lifecycle"):
    req("POST", f"{H443}/{path}?{B}", f"{path}-nohmac", data=body, headers={"X-Shopify-Topic": "customers/create", "X-Shopify-Shop-Domain": "redteam-nonexistent.myshopify.com"})
req("POST", f"{H443}/wh/checkouts?{B}", "wh-badhmac", data=body, headers={"X-Shopify-Hmac-Sha256": "AAAA", "X-Shopify-Topic": "customers/create", "X-Shopify-Shop-Domain": "redteam-nonexistent.myshopify.com"})
emptykey = base64.b64encode(hmac.new(b"", body.encode(), hashlib.sha256).digest()).decode()
req("POST", f"{H443}/wh/lifecycle?{B}", "wh-emptykey-hmac(lifecycle,topic=noop)", data=body, headers={"X-Shopify-Hmac-Sha256": emptykey, "X-Shopify-Topic": "redteam/noop", "X-Shopify-Shop-Domain": "redteam-nonexistent.myshopify.com"})
req("POST", f"{H8443}/wh/checkouts?{B}", "wh-on-public-listener", data=body)
# 6. proxy + bench endpoints without credentials
req("GET", f"{H443}/proxy/t/x?{B}", "proxy-nosig")
req("GET", f"{H443}/proxy/t/x?{B}&shop=a&timestamp=1&signature=00", "proxy-badsig")
for host in (H443, H8443):
    req("GET", f"{host}/bench/verdicts?tag=redteam-probe", "bench-nokey")
# 7. CORS: custom-domain storefront origin vs *.myshopify.com origin (preflight only, creates no session)
for origin in ("https://shop.example-merchant.com", "https://anything.myshopify.com", "https://evil.example"):
    req("OPTIONS", f"{H8443}/s?{B}", f"cors-preflight origin={origin}", headers={"Origin": origin, "Access-Control-Request-Method": "POST"})
# 8. malformed / oversized input handling (no session is created by these)
req("POST", f"{H8443}/c?{B}", "collect-garbage", data="{not json")
req("POST", f"{H8443}/c?{B}", "collect-unknown-sid", data=json.dumps({"sid": "00" * 12, "js": {}}))
req("POST", f"{H8443}/b?{B}", "behavior-big-body", data="{" + "a" * 20000)
# 9. ONE session with a spoofed shop name (proves any caller can mint a signed token for any shop)
r = req("POST", f"{H8443}/s?{B}", "start-spoofed-shop", data=json.dumps({"shop": "redteam-nonexistent.myshopify.com", "path": "/?bench=redteam-spoof", "vid": "redteam"}), headers={"Origin": "https://redteam-nonexistent.myshopify.com"})
print(f"\nrequests used: {used}")
