#!/usr/bin/env python3
"""Screenshot the app-home preview (see apphome_preview.py) at 1280px and 390px for each fixture and state."""
import sys
import time
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from apphome_preview import FIXTURES, STATES, serve  # noqa: E402

from playwright.sync_api import sync_playwright  # noqa: E402

OUT = Path(__file__).resolve().parent.parent / "brand" / "dashboard"
OUT.mkdir(parents=True, exist_ok=True)

WIDTHS = {"desktop": 1280, "mobile": 390}
READY = {"loading": "#bs-skeleton", "error": "#bs-error:not([hidden])"}


def shot(page, name):
    out_path = OUT / f"{name}.png"
    page.screenshot(path=str(out_path), full_page=True)
    print("wrote", out_path)


def main():
    only = sys.argv[1:]
    port = 8766
    with sync_playwright() as p:
        browser = p.chromium.launch()
        for name in [n for n in list(FIXTURES) + list(STATES) if not only or n in only]:
            httpd = serve(name, port)
            try:
                page = browser.new_page()
                for label, width in WIDTHS.items():
                    page.set_viewport_size({"width": width, "height": 900})
                    page.goto(f"http://127.0.0.1:{port}/app/", wait_until="domcontentloaded")
                    page.wait_for_selector(READY.get(name, "#bs-content:not([hidden])"), timeout=15000)
                    time.sleep(1.0)
                    shot(page, f"{name}-{label}")
                # Busy store: prove grouping + paging (All tab, open the burst, load page 2).
                if name == "busy":
                    page.set_viewport_size({"width": 1280, "height": 900})
                    page.goto(f"http://127.0.0.1:{port}/app/", wait_until="domcontentloaded")
                    page.wait_for_selector("#bs-content:not([hidden])")
                    page.click("#bs-tab-all")
                    page.wait_for_timeout(600)
                    page.click("#bs-list .bs-row button[aria-controls]")
                    page.click("#bs-show-more")
                    page.wait_for_timeout(800)
                    shot(page, "busy-all-expanded-desktop")
                page.close()
            finally:
                httpd.shutdown()
            port += 1
        browser.close()


if __name__ == "__main__":
    main()
