"""A bot visits the store (headless Chrome), adds to cart, and we capture the session token it carried.
The lead then creates an order via the Admin API with that token, so the order goes through the real tagging path."""
import asyncio, json, os
from playwright.async_api import async_playwright
E = dict(l.strip().split('=', 1) for l in open(os.path.join(os.path.dirname(__file__), '.env')) if '=' in l)

async def main():
    async with async_playwright() as p:
        b = await p.chromium.launch(headless=True)
        pg = await (await b.new_context()).new_page()
        await pg.goto(E['STORE'] + '/password'); await pg.fill('input[type=password]', E['STORE_PASSWORD']); await pg.press('input[type=password]', 'Enter'); await pg.wait_for_load_state('load')
        await pg.goto(E['STORE'] + '/products/the-collection-snowboard-liquid?bench=order-demo-bot'); await pg.wait_for_timeout(6000)
        await pg.locator('form[action*="/cart/add"] [type=submit]').first.click(); await pg.wait_for_timeout(4000)
        cart = await pg.evaluate("fetch('/cart.js').then(r => r.json())")
        print(json.dumps({'token': await pg.evaluate('window.__bsToken'), 'cart_attributes': cart.get('attributes'), 'verdict': await pg.evaluate('window.__bsResult')}))
        await b.close()
asyncio.run(main())
