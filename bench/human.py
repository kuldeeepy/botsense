"""Show every page and checkout for visitors who started on a ?bench=human-* URL."""
import json, os, requests
E = dict(l.strip().split('=', 1) for l in open(os.path.join(os.path.dirname(__file__), '.env')) if '=' in l)
ss = requests.get(f"{E['DEBUG_URL']}/debug/sessions?key={E['DEBUG_KEY']}&n=500").json() or []
co = requests.get(f"{E['DEBUG_URL']}/debug/checkouts").json() or []
vids = {s['vid']: s['path'] for s in ss if ('bench=human' in s['path'] or 'bench=agent' in s['path']) and s['vid']}
sids = {}
for vid, tag in vids.items():
    print(f'\n=== {tag}')
    for s in reversed([s for s in ss if s['vid'] == vid]):
        sids[s['sid']] = tag
        js = s.get('js') or {}
        print(f"  {s['path'][:38]:38} {s['score']:3} {s['verdict']:7} {s['reasons']}")
        print(f"     ja4={s['ja4'][:30]} syn={s['syn'].get('os')} tcp={s['tcp_min_ms']} app_min={min(s['app_rtt_ms'] or [0]):.1f} dpr={js.get('dpr')} scr={js.get('sw')}x{js.get('sh')} win={js.get('ow')}x{js.get('oh')}")
        print(f"     beh={s.get('beh')}")
for c in co:
    if c.get('sid') in sids:
        print(f"CHECKOUT [{sids[c['sid']]}] {c['topic']}: {c['score']} {c['verdict']} {c['reasons']}")
if not vids:
    print('no human sessions yet')
