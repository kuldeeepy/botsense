#!/usr/bin/env python3
"""Local preview harness for the Botsense app home (collector/apphtml.go).

Serves the real app-home HTML (extracted straight from the Go const) with a
stubbed `shopify.idToken()`, a fake /app/api/summary and a fake /app/api/flagged
(same grouping + paging rules as listFlagged in app.go), so we can screenshot it
with Playwright without a real Shopify session. Not used in production.

Fixtures: empty / typical / busy / free, plus two states: loading (summary never
answers) and error (summary returns 401).
"""
import base64
import http.server
import json
import random
import re
import sys
import threading
import time
from datetime import datetime, timedelta, timezone
from pathlib import Path
from urllib.parse import parse_qs, urlparse

ROOT = Path(__file__).resolve().parent.parent
APPHTML_GO = ROOT / "collector" / "apphtml.go"

NOW = datetime.now(timezone.utc)


def ago(**delta):
    return NOW - timedelta(**delta)


def iso(dt):
    return dt.strftime("%Y-%m-%dT%H:%M:%SZ")


def entry(when, topic, verdict, reasons, id=None, name="", sid="", valid=True, tagged=False, became_order=False):
    """One logged webhook verdict, the shape checkoutLog has after plainReason()."""
    return {"at": when, "type": topic, "id": id, "name": name, "verdict": verdict, "reasons": reasons,
            "sid": sid, "valid": valid, "tagged": tagged, "became_order": became_order}


R = {
    "no_click": "Got to checkout without a single click, tap or key press",
    "webdriver": "The browser is being remote-controlled by software",
    "no_token": "Checked out without ever opening your store's pages",
    "burst": "Several checkouts in a row skipped your store's pages",
    "centre": "Clicked the exact centre of buttons, which people never do",
    "velocity": "Lots of visits from the same address in a short time",
    "headless": "An invisible browser that bots use, with no screen",
    "tls": "Its connection didn't match the browser it claimed to be",
    "proxy": "Its traffic was routed through another computer first",
    "metronome": "The mouse moved in perfectly even, machine-like steps",
}


def typical_entries(tagged):
    return [
        entry(ago(minutes=3), "orders/create", "bot", [R["no_click"], R["webdriver"]], 6778361466070, "#1042", "s1", tagged=tagged),
        entry(ago(hours=5), "checkouts/create", "suspect", [R["centre"]], None, sid="s2"),
        entry(ago(hours=19), "customers/create", "bot", [R["no_token"]], 31324161212509, valid=False, tagged=tagged),
        entry(ago(days=1, hours=6), "checkouts/create", "suspect", [R["velocity"]], None, sid="s4", became_order=True),
        entry(ago(days=2, hours=3), "orders/create", "suspect", [R["velocity"]], 6778361466071, "#1039", "s5", tagged=tagged),
        entry(ago(days=3, hours=1), "orders/create", "bot", [R["headless"], R["tls"]], 6778361466072, "#1031", "s6", tagged=tagged),
        entry(ago(days=4), "customers/create", "suspect", [R["metronome"]], 31324161212510, sid="s7", tagged=tagged),
        entry(ago(days=5, hours=8), "checkouts/create", "suspect", [R["proxy"]], None, sid="s8"),
        entry(ago(days=6), "orders/create", "suspect", [R["centre"]], 6778361466073, "#1022", "s9", tagged=tagged),
    ]


def busy_entries():
    rnd = random.Random(7)
    out = []
    # A tokenless bot burst: 14 checkouts in ~9 minutes, 40 mins ago.
    for i in range(14):
        out.append(entry(ago(minutes=40 + i * 0.7), "checkouts/create", "bot", [R["no_token"], R["burst"]], valid=False))
    # One visitor placing 4 orders inside 8 minutes, 3 hours ago.
    for i in range(4):
        out.append(entry(ago(hours=3, minutes=i * 2), "orders/create", "bot", [R["webdriver"], R["headless"]],
                         6778361466200 + i, "#%d" % (5210 - i), "sid-repeat"))
    # Everything else: singles spread over 7 days, mixed topics and verdicts.
    kinds = [("orders/create", "bot", ["webdriver"]), ("checkouts/create", "suspect", ["centre"]),
             ("customers/create", "bot", ["no_token"]), ("orders/create", "suspect", ["tls"]),
             ("orders/create", "bot", ["headless", "no_click"]), ("checkouts/create", "bot", ["metronome", "proxy"]),
             ("customers/create", "suspect", ["velocity"]), ("orders/create", "suspect", ["proxy"])]
    order_no = 5180
    for i in range(42):
        topic, verdict, rs = kinds[i % len(kinds)]
        when = ago(hours=4 + i * 3.6, minutes=rnd.randint(0, 50))
        name, id_ = "", None
        if topic == "orders/create":
            name, id_ = "#%d" % order_no, 6778361466300 + i
            order_no -= 3
        elif topic == "customers/create":
            id_ = 31324161212600 + i
        out.append(entry(when, topic, verdict, [R[r] for r in rs], id_, name, "single-%d" % i,
                         valid=topic != "customers/create", became_order=(topic == "checkouts/create" and i % 3 == 0)))
    # Older ones so "Last 30 days" shows more.
    for i in range(10):
        out.append(entry(ago(days=9 + i * 2), "orders/create", "bot" if i % 2 else "suspect", [R["tls"]],
                         6778361466400 + i, "#%d" % (4900 - i * 7), "old-%d" % i))
    return out


def fixture(raw, human, unverified, plan, tag_orders, store):
    """Build the summary from raw entries, the way buildSummary does, so counts always agree."""
    week = [e for e in raw if e["at"] > ago(days=7)]
    bot = sum(1 for e in week if e["verdict"] == "bot")
    suspect = sum(1 for e in week if e["verdict"] == "suspect")
    by_day = [0] * 7
    reasons = {}
    for e in week:
        d = int((NOW - e["at"]).total_seconds() // 86400)
        if e["verdict"] == "bot" and 0 <= d < 7:
            by_day[6 - d] += 1
        for r in e["reasons"]:
            reasons[r] = reasons.get(r, 0) + 1
    top = sorted(reasons.items(), key=lambda kv: (-kv[1], kv[0]))[:3]
    newest = sorted(week, key=lambda e: e["at"], reverse=True)
    total = human + suspect + bot + unverified
    return {
        "summary": {
            "human": human, "suspect": suspect, "bot": bot, "unverified": unverified,
            "bot_signups": sum(1 for e in week if e["type"].startswith("customers/")),
            "flagged": [public(e) for e in newest[:5]],
            "embed_url": "https://%s.myshopify.com/admin/themes/current/editor?context=apps&activateAppId=x/probe" % store,
            "tag_orders": tag_orders, "has_token": True, "plan": plan,
            "upgrade_url": "https://admin.shopify.com/store/%s/charges/botsense/pricing_plans" % store,
            "total": total, "bots_by_day": by_day, "flagged_total": len(week),
            "last_at": iso(ago(minutes=2)) if total else None,
            "top_reasons": [{"reason": r, "count": n} for r, n in top],
        },
        "raw": raw,
    }


def public(e):
    return {k: (iso(v) if k == "at" else v) for k, v in e.items() if k not in ("sid", "valid")}


FIXTURES = {
    "empty": fixture([], 0, 0, "pro", True, "empty-store"),
    "typical": fixture(typical_entries(True), 142, 12, "pro", True, "typical-store"),
    "busy": fixture(busy_entries(), 2840, 203, "pro", False, "busy-store"),
    "free": fixture(typical_entries(False), 142, 12, "free", True, "free-store"),
}
STATES = ("loading", "error")  # not fixtures: the summary call hangs / returns 401


def list_flagged(raw, verdict, days, q, cursor):
    """Python mirror of listFlagged in collector/app.go (20 rows a page, bursts grouped)."""
    cut = ago(days=days)
    before = NOW + timedelta(hours=1)
    if cursor:
        before = datetime.fromtimestamp(int(base64.urlsafe_b64decode(cursor + "==").decode()) / 1e9, timezone.utc)
    q = q.strip().lstrip("#")
    counts = {"bot": 0, "suspect": 0}
    rows, next_cursor, full, last = [], "", False, None
    for e in sorted(raw, key=lambda e: e["at"], reverse=True):
        if e["at"] < cut:
            continue
        if q and e["name"].lstrip("#") != q and str(e["id"]) != q:
            continue
        counts[e["verdict"]] += 1
        if full or e["at"] >= before or (verdict != "all" and e["verdict"] != verdict):
            continue
        tokenless = not e["valid"] and not e["sid"]
        if rows and last and (last["at"] - e["at"]) <= timedelta(minutes=10) and \
                ((e["sid"] and e["sid"] == last["sid"]) or (tokenless and last["tokenless"])):
            row = rows[-1]
            if row["count"] == 1:
                row["items"] = [dict(row["_item"])]
                row["group"] = "burst" if tokenless else "visitor"
            row["count"] += 1
            row["since"] = iso(e["at"])
            if e["verdict"] == "bot":
                row["verdict"] = "bot"
            if len(row["items"]) < 50:
                row["items"].append(public(e))
        elif len(rows) == 20:
            next_cursor = base64.urlsafe_b64encode(str(int(last["at"].timestamp() * 1e9)).encode()).decode().rstrip("=")
            full = True
            continue
        else:
            item = public(e)
            rows.append(dict(item, count=1, since=item["at"], _item=item))
        last = {"at": e["at"], "sid": e["sid"], "tokenless": tokenless}
    for r in rows:
        r.pop("_item", None)
    return {"items": rows, "next_cursor": next_cursor, "counts": counts}


def load_app_html():
    src = APPHTML_GO.read_text()
    m = re.search(r"const appHomeHTML = `(.*)`\n$", src, re.S) or re.search(r"const appHomeHTML = `(.*)`", src, re.S)
    html = m.group(1).replace("{{CLIENT_ID}}", "preview-client-id")
    shim = '<script>\nwindow.shopify = window.shopify || {};\nwindow.shopify.idToken = async () => "preview-token";\n</script>\n'
    return html.replace("<script>\nconst NAME", shim + "<script>\nconst NAME")


class Handler(http.server.BaseHTTPRequestHandler):
    def log_message(self, fmt, *args):
        pass

    def send_json(self, obj, status=200):
        body = json.dumps(obj).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        url = urlparse(self.path)
        qs = {k: v[0] for k, v in parse_qs(url.query).items()}
        name = self.server.fixture
        if url.path == "/app/api/summary":
            if name == "loading":
                time.sleep(60)
            if name in STATES:
                return self.send_json({}, 401)
            return self.send_json(FIXTURES[name]["summary"])
        if url.path == "/app/api/flagged":
            if name in STATES:
                return self.send_json({}, 401)
            days = 30 if qs.get("days") == "30" else 7
            return self.send_json(list_flagged(FIXTURES[name]["raw"], qs.get("verdict", "bot"), days,
                                               qs.get("q", ""), qs.get("cursor", "")))
        if url.path.startswith("/app"):
            body = self.server.html.encode()
            self.send_response(200)
            self.send_header("Content-Type", "text/html; charset=utf-8")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)
            return
        self.send_response(404)
        self.end_headers()

    def do_POST(self):
        self.send_response(204)
        self.end_headers()


def serve(fixture_name, port):
    httpd = http.server.ThreadingHTTPServer(("127.0.0.1", port), Handler)
    httpd.daemon_threads = True
    httpd.html = load_app_html()
    httpd.fixture = fixture_name
    threading.Thread(target=httpd.serve_forever, daemon=True).start()
    return httpd


if __name__ == "__main__":
    name = sys.argv[1] if len(sys.argv) > 1 else "typical"
    port = int(sys.argv[2]) if len(sys.argv) > 2 else 8765
    serve(name, port)
    print(f"serving {name} on http://127.0.0.1:{port}/app/")
    try:
        threading.Event().wait()
    except KeyboardInterrupt:
        pass
