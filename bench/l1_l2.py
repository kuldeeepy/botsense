"""Level 1 and 2 bots: scripts that never run the storefront's JavaScript."""
import hashlib, json, os, re, sys, time
import requests
from curl_cffi import requests as cffi

E = dict(l.strip().split('=', 1) for l in open(os.path.join(os.path.dirname(__file__), '.env')) if '=' in l)
STORE, PW, COL = E['STORE'], E['STORE_PASSWORD'], E['COLLECTOR']
VARIANT = 67783614660701
WIN_UA = 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/141.0.0.0 Safari/537.36'
MAC_UA = 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/141.0.0.0 Safari/537.36'


def unlock(s):
    s.get(STORE + '/password')
    s.post(STORE + '/password', data={'form_type': 'storefront_password', 'utf8': '✓', 'password': PW})


def l1_cart_api():
    """The 'James James' bot: add to cart and open checkout straight through Shopify's cart API."""
    s = requests.Session()
    s.headers['User-Agent'] = WIN_UA
    unlock(s)
    r = s.post(STORE + '/cart/add.js', json={'items': [{'id': VARIANT, 'quantity': 1}]})
    r2 = s.get(STORE + '/checkout', allow_redirects=True)
    return {'add': r.status_code, 'checkout': r2.status_code, 'url': r2.url[:80]}


def l2_form_filler():
    """Download pages, follow links (including the honeypot), and submit the newsletter form without JS."""
    s = requests.Session()
    s.headers['User-Agent'] = WIN_UA
    unlock(s)
    html = s.get(STORE + '/').text
    links = sorted(set(re.findall(r'href="(/[^"#]*)"', html)))
    hits = [l for l in links if l.startswith('/apps/bs/')]
    for l in links[:15]:
        s.get(STORE + l)
    email = f'l2bot+{int(time.time())}@example.com'
    r = s.post(STORE + '/contact', data={'form_type': 'customer', 'utf8': '✓', 'contact[email]': email,
                                          'contact[tags]': 'newsletter'})
    return {'links_followed': min(len(links), 15), 'honeypot_links': hits, 'newsletter': r.status_code, 'email': email}


def pow_solve(seed, bits):
    n = 0
    while True:
        h = hashlib.sha256(f'{seed}{n}'.encode()).digest()
        if int.from_bytes(h, 'big') >> (256 - bits) == 0:
            return str(n)
        n += 1


def l1_protocol_forger(ua, impersonate, label, perfect_js):
    """An attacker who reverse-engineered our probe and replays its protocol from a script."""
    s = cffi.Session(impersonate=impersonate) if impersonate else requests.Session()
    s.headers['User-Agent'] = ua
    st = s.post(COL + '/s', data=json.dumps({'shop': 'chatbait-dev.myshopify.com', 'path': '/?bench=' + label})).json()
    for i in range(7):
        s.get(f"{COL}/p?sid={st['sid']}&i={i}")
    m = {'ua': ua, 'plat': 'MacIntel', 'hc': 8, 'lang': 'en-US,en', 'tz': 'Asia/Calcutta',
         'gl': 'ANGLE (Apple, ANGLE Metal Renderer: Apple M4, Unspecified Version)'}
    js = {'wd': False, 'cdp': False, 'gl': m['gl'], 'cs': True, 'm': m, 'w': m, 'uad': {'plat': 'macOS', 'mobile': False},
          'mq': True, 'ow': 1470, 'oh': 900, 'pl': 5, 'np': False} if perfect_js else {}
    nonce = pow_solve(st['seed'], st['bits']) if perfect_js else ''
    r = s.post(COL + '/c', data=json.dumps({'sid': st['sid'], 'nonce': nonce, 'js': js})).json()
    return {k: r.get(k) for k in ('score', 'verdict', 'reasons')}


if __name__ == '__main__':
    which = sys.argv[1:] or ['cart', 'form', 'forge-naive', 'forge-cffi-win', 'forge-cffi-mac']
    out = {}
    if 'cart' in which: out['L1 cart API bot'] = l1_cart_api()
    if 'form' in which: out['L2 form filler'] = l2_form_filler()
    if 'forge-naive' in which: out['L1 forger: python requests, lazy'] = l1_protocol_forger(WIN_UA, None, 'forge-naive', False)
    if 'forge-cffi-win' in which: out['L1 forger: curl_cffi Chrome TLS, Windows UA, perfect JS+PoW'] = l1_protocol_forger(WIN_UA, 'chrome', 'forge-cffi-win', True)
    if 'forge-cffi-mac' in which: out['L1 forger: curl_cffi Chrome TLS, Mac UA (matches host), perfect JS+PoW'] = l1_protocol_forger(MAC_UA, 'chrome', 'forge-cffi-mac', True)
    print(json.dumps(out, indent=2))
