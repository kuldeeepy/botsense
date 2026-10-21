"""Level 3 and 4 bots: real browser engines driven by automation, shopping all the way to checkout."""
import asyncio, json, os, sys, time
import requests

E = dict(l.strip().split('=', 1) for l in open(os.path.join(os.path.dirname(__file__), '.env')) if '=' in l)
STORE, PW, COL, KEY = E['STORE'], E['STORE_PASSWORD'], E['COLLECTOR'], E['DEBUG_KEY']
PRODUCT = '/products/the-collection-snowboard-liquid'


async def shop(page, tag, human_mouse=False):
    """Same journey every bot takes: unlock, browse, add to cart, open checkout."""
    await page.goto(STORE + '/password')
    await page.fill('input[type=password]', PW)
    await page.press('input[type=password]', 'Enter')
    await page.wait_for_load_state('load')
    await page.goto(f'{STORE}/?bench={tag}')
    await page.wait_for_timeout(6000)
    await page.goto(f'{STORE}{PRODUCT}?bench={tag}')
    await page.wait_for_timeout(5000)
    await click(page, page.locator('form[action*="/cart/add"] [type=submit]').first, human_mouse)
    await page.wait_for_timeout(3000)
    await page.goto(f'{STORE}/cart?bench={tag}')
    await page.wait_for_timeout(5000)
    await click(page, page.locator('[name=checkout]:visible').first, human_mouse)
    await page.wait_for_timeout(8000)


async def click(page, btn, human_mouse):
    if not human_mouse:
        return await btn.click()
    # Curved, jittered path with uneven timing, landing off-centre, instead of Playwright's single jump.
    import random
    await btn.scroll_into_view_if_needed()
    box = await btn.bounding_box()
    x, y = random.uniform(100, 600), random.uniform(100, 500)
    tx, ty = box['x'] + box['width'] * random.uniform(.3, .7), box['y'] + box['height'] * random.uniform(.3, .7)
    for i in range(1, 41):
        t = i / 40
        await page.mouse.move(x + (tx - x) * t + random.uniform(-3, 3), y + (ty - y) * (t ** 1.5) + random.uniform(-3, 3))
        await page.wait_for_timeout(random.randint(8, 30))
    await page.mouse.down(); await page.wait_for_timeout(random.randint(60, 140)); await page.mouse.up()


async def run_playwright(tag, lib='playwright', headless=True, channel=None, human_mouse=False, proxy=None, no_viewport=False):
    if lib == 'patchright':
        from patchright.async_api import async_playwright
    else:
        from playwright.async_api import async_playwright
    async with async_playwright() as p:
        b = await p.chromium.launch(headless=headless, channel=channel, proxy={'server': proxy} if proxy else None)
        page = await (await b.new_context(no_viewport=no_viewport)).new_page()
        await shop(page, tag, human_mouse)
        await b.close()


async def run_camoufox(tag, human_mouse=True):
    from camoufox.async_api import AsyncCamoufox
    async with AsyncCamoufox(headless=False, humanize=True) as b:
        page = await b.new_page()
        await shop(page, tag, human_mouse)


async def run_nodriver(tag):
    import nodriver as uc
    b = await uc.start(headless=False)
    p = await b.get(STORE + '/password')
    await p.sleep(2)
    inp = await p.select('input[type=password]')
    await inp.send_keys(PW)
    await (await p.select('button[type=submit]')).click()
    await p.sleep(3)
    p = await b.get(f'{STORE}/?bench={tag}')
    await p.sleep(6)
    p = await b.get(f'{STORE}{PRODUCT}?bench={tag}')
    await p.sleep(5)
    await (await p.select('form[action*="/cart/add"] [type=submit]')).click()
    await p.sleep(3)
    p = await b.get(f'{STORE}/cart?bench={tag}')
    await p.sleep(5)
    await (await p.select('[name=checkout]')).click()
    await p.sleep(8)
    b.stop()


def report(tag):
    time.sleep(6)
    ss = [s for s in requests.get(f'{E['DEBUG_URL']}/debug/sessions?key={KEY}&n=300').json() if f'bench={tag}' in s['path']]
    co = [c for c in requests.get(f'{E['DEBUG_URL']}/debug/checkouts').json() if f'bench={tag}' in (c.get('path') or '')]
    print(f'\n=== {tag}: {len(ss)} page sessions')
    for s in reversed(ss):
        print(f"  {s['path'][:45]:45} score={s['score']:3} {s['verdict']:7} {s['reasons']}")
    if ss:
        s = ss[0]
        print(f"  ja4={s['ja4']} syn={s['syn'].get('os')} tcp={s['tcp_min_ms']} app_min={min(s['app_rtt_ms'] or [0]):.1f} gl={(s.get('js') or {}).get('gl','')[:50]}")
    for c in co[-2:]:
        print(f"  CHECKOUT {c['topic']}: score={c['score']} {c['verdict']} {c['reasons']}")
    if not co:
        print('  CHECKOUT: no webhook matched (token missing or webhook not fired)')


BOTS = {
    'pw-headless': lambda t: run_playwright(t, headless=True),
    'pw-headful': lambda t: run_playwright(t, headless=False),
    'patchright': lambda t: run_playwright(t, lib='patchright', headless=False, channel='chrome'),
    'patchright-humanmouse': lambda t: run_playwright(t, lib='patchright', headless=False, channel='chrome', human_mouse=True),
    # Best effort L3/L4: real Chrome, no viewport emulation (screen stays consistent), human mouse everywhere.
    'patchright-stealth': lambda t: run_playwright(t, lib='patchright', headless=False, channel='chrome', human_mouse=True, no_viewport=True),
    'patchright-stealth-proxy': lambda t: run_playwright(t, lib='patchright', headless=False, channel='chrome', human_mouse=True, no_viewport=True, proxy='socks5://127.0.0.1:1080'),
    'nodriver': run_nodriver,
    'camoufox': run_camoufox,
}

if __name__ == '__main__':
    for name in sys.argv[1:] or BOTS:
        tag = f'{name}-{int(time.time()) % 100000}'
        try:
            asyncio.run(BOTS[name](tag))
        except Exception as e:
            print(f'{name} failed: {type(e).__name__}: {str(e)[:200]}')
        report(tag)
