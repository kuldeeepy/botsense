"""Cross-platform CI journey using Playwright. Used for Chrome, Edge, and (fallback) Firefox.

Usage: python journey_playwright.py <tag> <channel> [proxy]
  channel: chrome | msedge | firefox (firefox uses Playwright's own Firefox build, not Playwright "channel")
  proxy:   optional proxy server, e.g. socks5://127.0.0.1:9050
"""
import asyncio, os, random, sys

STORE = 'https://chatbait-dev.myshopify.com'
PRODUCT = '/products/the-collection-snowboard-liquid'
PW = os.environ['STORE_PASSWORD']


async def click(page, btn):
    await btn.scroll_into_view_if_needed()
    box = await btn.bounding_box()
    x, y = random.uniform(100, 600), random.uniform(100, 500)
    tx, ty = box['x'] + box['width'] * random.uniform(.3, .7), box['y'] + box['height'] * random.uniform(.3, .7)
    for i in range(1, 41):
        t = i / 40
        await page.mouse.move(x + (tx - x) * t + random.uniform(-3, 3), y + (ty - y) * (t ** 1.5) + random.uniform(-3, 3))
        await page.wait_for_timeout(random.randint(8, 30))
    await page.mouse.down(); await page.wait_for_timeout(random.randint(60, 140)); await page.mouse.up()


async def shop(page, tag):
    await page.goto(STORE + '/password')
    await page.fill('input[type=password]', PW)
    await page.press('input[type=password]', 'Enter')
    await page.wait_for_load_state('load')
    await page.goto(f'{STORE}/?bench={tag}')
    await page.wait_for_timeout(6000)
    await page.goto(f'{STORE}{PRODUCT}?bench={tag}')
    await page.wait_for_timeout(5000)
    await click(page, page.locator('form[action*="/cart/add"] [type=submit]').first)
    await page.wait_for_timeout(3000)
    await page.goto(f'{STORE}/cart?bench={tag}')
    await page.wait_for_timeout(5000)
    await click(page, page.locator('[name=checkout]:visible').first)
    await page.wait_for_timeout(8000)


async def main():
    tag = sys.argv[1]
    channel = sys.argv[2]
    proxy = sys.argv[3] if len(sys.argv) > 3 else None
    from playwright.async_api import async_playwright
    async with async_playwright() as p:
        launch_kwargs = {'headless': False, 'proxy': {'server': proxy} if proxy else None}
        if channel == 'firefox':
            browser_type = p.firefox
        else:
            browser_type = p.chromium
            launch_kwargs['channel'] = channel
        b = await browser_type.launch(**launch_kwargs)
        page = await (await b.new_context()).new_page()
        await shop(page, tag)
        await b.close()
    print(f'OK tag={tag}')


if __name__ == '__main__':
    try:
        asyncio.run(main())
    except Exception as e:
        print(f'FAILED tag={sys.argv[1] if len(sys.argv) > 1 else "?"}: {type(e).__name__}: {str(e)[:300]}')
        sys.exit(1)
