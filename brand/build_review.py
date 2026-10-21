import re
from pathlib import Path

BASE = Path(__file__).parent

def inline(path):
    svg = (BASE / path).read_text()
    # strip the xml-ish width/height on the outer svg so our CSS size controls it
    svg = re.sub(r'<svg xmlns="[^"]+"', '<svg', svg)
    svg = re.sub(r'\swidth="[0-9.]+"\s+height="[0-9.]+"', '', svg, count=1)
    return svg

icons = [
    ("Cursor-Tag", "icon-1-cursor-tag.svg"),
    ("Notch", "icon-2-notch.svg"),
    ("Human→Synthetic", "icon-3-humansync.svg"),
]
lockups = [
    ("Cursor-Tag", "logo-1-cursor-tag-light.svg", "logo-1-cursor-tag-dark.svg"),
    ("Notch", "logo-2-notch-light.svg", "logo-2-notch-dark.svg"),
    ("Human→Synthetic", "logo-3-humansync-light.svg", "logo-3-humansync-dark.svg"),
]

sizes = [16, 32, 64, 200]

css = """
body{margin:0;font-family:Arial,sans-serif;background:#444;}
.panel{display:flex;gap:40px;padding:24px;}
.col{background:#fff;padding:20px;border-radius:8px;}
.col.dark{background:#0b0d10;}
h2{color:#eee;font-family:Arial;margin:16px 24px 4px;}
.row{display:flex;align-items:center;gap:28px;margin-bottom:14px;}
.cell{display:flex;flex-direction:column;align-items:center;gap:4px;}
.cell span{font-size:11px;color:#888;}
.col.light .cell span{color:#999}
.col.dark .cell span{color:#777}
.lockrow{margin:10px 0;}
.label{color:#ccc;font-family:Arial;font-size:13px;margin:4px 24px;}
"""

html = [f'<html><head><link rel="preconnect" href="https://fonts.googleapis.com"><link href="https://fonts.googleapis.com/css2?family=Space+Grotesk:wght@500;700&display=swap" rel="stylesheet"><style>{css}</style></head><body>']

html.append("<h2>Icon-only marks — 16 / 32 / 64 / 200 px, on white and on #0b0d10</h2>")
html.append('<div class="panel">')
for bgclass, color in [("light", "#0E1420"), ("dark", "#F6F7F9")]:
    html.append(f'<div class="col {bgclass}">')
    for name, fname in icons:
        html.append(f'<div class="label">{name}</div><div class="row">')
        for s in sizes:
            svg = inline(fname)
            html.append(f'<div class="cell" style="color:{color}"><div style="width:{s}px;height:{s}px">{svg}</div><span>{s}px</span></div>')
        html.append('</div>')
    html.append('</div>')
html.append('</div>')

html.append("<h2>Horizontal lockups — on white and on #0b0d10, at natural + small scale</h2>")
html.append('<div class="panel">')
for bgclass in ["light", "dark"]:
    html.append(f'<div class="col {bgclass}">')
    for name, light_f, dark_f in lockups:
        f = light_f if bgclass == "light" else dark_f
        svg = inline(f)
        html.append(f'<div class="label">{name}</div>')
        html.append(f'<div class="lockrow" style="width:300px">{svg}</div>')
        html.append(f'<div class="lockrow" style="width:120px">{svg}</div>')
    html.append('</div>')
html.append('</div>')

html.append("</body></html>")

(BASE / "review.html").write_text("\n".join(html))
print("wrote review.html")
