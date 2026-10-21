"""Cross-platform CI journey using Selenium. Used for stock Firefox (geckodriver) and Safari (safaridriver).

Usage: python journey_selenium.py <tag> <browser> [proxy]
  browser: firefox | safari
  proxy:   optional proxy server, e.g. socks5://127.0.0.1:9050 (firefox only)
"""
import os, random, sys, time
from selenium.webdriver.common.action_chains import ActionChains
from selenium.webdriver.common.by import By
from selenium.webdriver.support.ui import WebDriverWait
from selenium.webdriver.support import expected_conditions as EC

STORE = 'https://chatbait-dev.myshopify.com'
PRODUCT = '/products/the-collection-snowboard-liquid'
PW = os.environ['STORE_PASSWORD']


def human_click(driver, el):
    try:
        actions = ActionChains(driver)
        actions.move_to_element(el)
        for _ in range(6):
            actions.move_by_offset(random.randint(-4, 4), random.randint(-4, 4))
            actions.pause(random.uniform(0.01, 0.03))
        actions.pause(random.uniform(0.05, 0.12))
        actions.click()
        actions.perform()
    except Exception:
        el.click()


def shop(driver, tag):
    driver.get(STORE + '/password')
    pw_input = WebDriverWait(driver, 20).until(EC.presence_of_element_located((By.CSS_SELECTOR, 'input[type=password]')))
    pw_input.send_keys(PW)
    pw_input.submit()
    time.sleep(2)
    driver.get(f'{STORE}/?bench={tag}')
    time.sleep(6)
    driver.get(f'{STORE}{PRODUCT}?bench={tag}')
    time.sleep(5)
    add_btn = WebDriverWait(driver, 20).until(
        EC.element_to_be_clickable((By.CSS_SELECTOR, 'form[action*="/cart/add"] [type=submit]')))
    print('step: add to cart', flush=True)
    human_click(driver, add_btn)
    time.sleep(3)
    driver.get(f'{STORE}/cart?bench={tag}')
    time.sleep(5)
    # The theme also has a hidden checkout button in the cart drawer; use the visible one on the cart page.
    checkout_btn = WebDriverWait(driver, 20).until(
        lambda d: next((b for b in d.find_elements(By.CSS_SELECTOR, '[name=checkout]') if b.is_displayed() and b.is_enabled()), False))
    print('step: checkout', flush=True)
    human_click(driver, checkout_btn)
    time.sleep(8)


def make_firefox_driver(proxy):
    from selenium import webdriver
    from selenium.webdriver.firefox.options import Options
    opts = Options()
    if proxy:
        host, port = proxy.split('://')[1].split(':')
        opts.set_preference('network.proxy.type', 1)
        opts.set_preference('network.proxy.socks', host)
        opts.set_preference('network.proxy.socks_port', int(port))
        opts.set_preference('network.proxy.socks_version', 5)
    return webdriver.Firefox(options=opts)


def make_safari_driver():
    from selenium import webdriver
    return webdriver.Safari()


def main():
    tag = sys.argv[1]
    browser = sys.argv[2]
    proxy = sys.argv[3] if len(sys.argv) > 3 else None
    if browser == 'firefox':
        driver = make_firefox_driver(proxy)
    elif browser == 'safari':
        driver = make_safari_driver()
    else:
        raise SystemExit(f'unknown browser {browser}')
    try:
        shop(driver, tag)
        print(f'OK tag={tag}')
    finally:
        driver.quit()


if __name__ == '__main__':
    try:
        main()
    except Exception as e:
        print(f'FAILED tag={sys.argv[1] if len(sys.argv) > 1 else "?"}: {type(e).__name__}: {str(e)[:300]}')
        sys.exit(1)
