"""Shop and check out while the collector is DOWN: the store must behave as if botsense didn't exist."""
import asyncio, os, time
from playwright.async_api import async_playwright
E = dict(l.strip().split('=', 1) for l in open(os.path.join(os.path.dirname(__file__), '.env')) if '=' in l)

async def main():
    async with async_playwright() as p:
        b = await p.chromium.launch(channel='chrome', headless=False)
        pg = await (await b.new_context()).new_page()
        errors = []
        pg.on('pageerror', lambda e: errors.append(str(e)[:120]))
        await pg.goto(E['STORE'] + '/password'); await pg.fill('input[type=password]', E['STORE_PASSWORD']); await pg.press('input[type=password]', 'Enter'); await pg.wait_for_load_state('load')
        t = time.time(); await pg.goto(E['STORE'] + '/products/the-collection-snowboard-liquid?bench=failopen'); await pg.wait_for_load_state('load'); load = time.time() - t
        await pg.wait_for_timeout(2000)
        await pg.locator('form[action*="/cart/add"] [type=submit]').first.click(); await pg.wait_for_timeout(2500)
        t = time.time(); await pg.locator('[name=checkout]:visible').first.click(); await pg.wait_for_url('**/checkouts/**', timeout=20000); co = time.time() - t
        print(f'page load {load:.2f}s | checkout click -> checkout page {co:.2f}s | page errors: {errors or "none"}')
        await b.close()
asyncio.run(main())
