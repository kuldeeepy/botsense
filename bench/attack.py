"""Attacks on the collector itself. Each case states what must happen; the script prints PASS/FAIL."""
import base64, concurrent.futures as cf, hashlib, hmac, json, os, time
import requests
from curl_cffi import requests as cffi
import l1_l2

E = dict(l.strip().split('=', 1) for l in open(os.path.join(os.path.dirname(__file__), '.env')) if '=' in l)
COL, DBG, STORE = E['COLLECTOR'], E['DEBUG_URL'], E['STORE']
WEBHOOK = COL.replace(':8443', '') + '/wh/checkouts'
SHOP = 'chatbait-dev.myshopify.com'
MAC_UA = l1_l2.MAC_UA
results = []


def check(name, ok, detail=''):
    results.append((name, ok))
    print(f"{'PASS' if ok else 'FAIL'}  {name}  {detail}")


def forged_session(shop=SHOP, cr=None, v=2):
    """The strongest script forger: Chrome TLS (curl_cffi), UA matching its real OS, perfect JS fields and PoW."""
    s = cffi.Session(impersonate='chrome')
    s.headers['User-Agent'] = MAC_UA
    st = s.post(COL + '/s', data=json.dumps({'shop': shop, 'path': '/?bench=attack'})).json()
    for i in range(7):
        s.get(f"{COL}/p?sid={st['sid']}&i={i}")
    m = {'ua': MAC_UA, 'plat': 'MacIntel', 'hc': 10, 'lang': 'en-GB,en-US,en', 'tz': 'Asia/Calcutta',
         'gl': 'ANGLE (Apple, ANGLE Metal Renderer: Apple M4, Unspecified Version)'}
    js = {'wd': False, 'cdp': False, 'gl': m['gl'], 'cs': True, 'm': m, 'w': m, 'uad': {'plat': 'macOS', 'mobile': False},
          'mq': True, 'ow': 1470, 'oh': 835, 'sw': 1470, 'sh': 956, 'pl': 5, 'np': False}
    body = {'sid': st['sid'], 'nonce': l1_l2.pow_solve(st['seed'], st['bits']), 'js': js, 'v': v}
    if cr is not None:
        body['cr'] = cr
    r = s.post(COL + '/c', data=json.dumps(body)).json()
    return st, r


def checkout_with_token(token):
    """Cart-API bot that attaches a token to its cart before opening checkout."""
    s = requests.Session()
    s.headers['User-Agent'] = MAC_UA
    l1_l2.unlock(s)
    s.post(STORE + '/cart/add.js', json={'items': [{'id': l1_l2.VARIANT, 'quantity': 1}]})
    s.post(STORE + '/cart/update.js', json={'attributes': {'_bs': token}})
    s.get(STORE + '/checkout')
    return s.cookies.get('cart', '')


def latest_checkout_for(cart_prefix):
    time.sleep(8)
    cs = [c for c in requests.get(DBG + '/debug/checkouts').json() if c['topic'] == 'checkouts/create']
    return cs[-1] if cs else {}


# 1. Forger skips the challenge (claims the current client version).
_, r = forged_session(cr=None)
check('forger skipping the challenge -> bot', r.get('verdict') == 'bot', r)

# 2. Forger answers without a layout engine (Node/jsdom/Python give a wrong number).
_, r = forged_session(cr='123456')
check('forger with wrong challenge answer -> bot', r.get('verdict') == 'bot', r)

# 3. Token minted for another shop, used on ours.
st, _ = forged_session(shop='evil-store.myshopify.com', cr='1')
checkout_with_token(st['token'])
c = latest_checkout_for('')
check('token from another shop is rejected', c.get('token_valid') is False, (c.get('verdict'), c.get('reasons')))

# 4. One token reused across several carts.
st, _ = forged_session(cr='1')
for _ in range(3):
    checkout_with_token(st['token'])
c = latest_checkout_for('')
check('token reused on 3 carts -> bot with token_reused', any('token_reused' in x for x in c.get('reasons') or []), c.get('reasons'))

# 6. Oversized body.
r = requests.post(COL + '/c', data='{"sid":"x","js":' + '"a"' * 0 + '"' + 'A' * 1_000_000 + '"}', timeout=20)
check('1 MB body is refused', r.status_code in (400, 404, 413), r.status_code)

# 7. Forged Shopify webhook (no / wrong HMAC).
r1 = requests.post(WEBHOOK, data='{}', headers={'X-Shopify-Topic': 'checkouts/create'})
bad = base64.b64encode(hmac.new(b'wrong', b'{}', hashlib.sha256).digest()).decode()
r2 = requests.post(WEBHOOK, data='{}', headers={'X-Shopify-Topic': 'checkouts/create', 'X-Shopify-Hmac-Sha256': bad})
check('unsigned / wrongly signed webhook -> 401', r1.status_code == 401 and r2.status_code == 401, (r1.status_code, r2.status_code))

# 8. Forged app-proxy request.
r = requests.get(COL.replace(':8443', '') + '/proxy/t/1?shop=' + SHOP)
check('unsigned app-proxy request -> 401', r.status_code == 401, r.status_code)

# 9. Debug data is not on the internet.
r = requests.get(COL + '/debug/sessions?key=' + E['DEBUG_KEY'])
check('debug endpoint not public', r.status_code == 404, r.status_code)

# 10. A random website can't read our responses (CORS).
r = requests.post(COL + '/s', data='{}', headers={'Origin': 'https://evil.example'})
check('foreign origin gets no CORS grant', 'Access-Control-Allow-Origin' not in r.headers, dict(r.headers).get('Access-Control-Allow-Origin'))
r = requests.post(COL + '/s', data='{}', headers={'Origin': 'https://' + SHOP})
check('storefront origin gets CORS grant', r.headers.get('Access-Control-Allow-Origin') == 'https://' + SHOP)

# 11. Ping index abuse is ignored (no crash, no memory growth).
r = requests.get(COL + '/p?sid=nope&i=999999')
check('bogus ping ignored', r.status_code in (204, 429), r.status_code)

# 12. Flood of fake sessions from one address is throttled.
def start(_):
    return requests.post(COL + '/s', data='{}', timeout=10).status_code
with cf.ThreadPoolExecutor(20) as ex:
    codes = list(ex.map(start, range(400)))
check('session flood is rate limited (429)', codes.count(429) > 0, f'{codes.count(200)} ok, {codes.count(429)} throttled')


print(f"\n{sum(ok for _, ok in results)}/{len(results)} passed")
