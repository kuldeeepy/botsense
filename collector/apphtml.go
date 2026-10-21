package main

// appHomeHTML is the embedded app's one page: App Bridge + Polaris web components, no build step.
// {{CLIENT_ID}} is substituted at serve time.
const appHomeHTML = `<!doctype html>
<html>
<head>
<meta charset="utf-8">
<meta name="shopify-api-key" content="{{CLIENT_ID}}">
<title>Botsense</title>
<script src="https://cdn.shopify.com/shopifycloud/app-bridge.js"></script>
<script src="https://cdn.shopify.com/shopifycloud/polaris.js"></script>
<style>
  body { font-family: -apple-system, system-ui, sans-serif; margin: 0; padding: 24px; color: #1a1a1a; }
  .card { border: 1px solid #e3e3e3; border-radius: 8px; padding: 16px; margin-bottom: 16px; }
  .counts { display: flex; gap: 16px; }
  .count { flex: 1; text-align: center; }
  .count .n { font-size: 28px; font-weight: 600; }
  .flag { border-bottom: 1px solid #eee; padding: 10px 0; font-size: 14px; }
  .flag .meta { color: #666; font-size: 12px; }
  .muted { color: #666; font-size: 14px; }
  a.button, button.toggle { display: inline-block; margin-top: 8px; }
</style>
</head>
<body>
  <h2>Botsense</h2>
  <p class="muted">Botsense never blocks shoppers. It labels orders so you decide what to do with them.</p>

  <div class="card">
    <strong>Turn on the Botsense app embed</strong>
    <p class="muted">Without this, the storefront probe doesn't run and nothing gets scored. (We can't check embed status from here — if counts below stay at zero, this is usually why.)</p>
    <a class="button" id="embed-link" target="_blank">Open theme editor</a>
  </div>

  <div class="card">
    <strong>Last 7 days</strong>
    <div class="counts" id="counts">
      <div class="count"><div class="n" id="n-human">-</div>human</div>
      <div class="count"><div class="n" id="n-suspect">-</div>suspect</div>
      <div class="count"><div class="n" id="n-bot">-</div>bot</div>
      <div class="count"><div class="n" id="n-unverified">-</div>unverified</div>
    </div>
  </div>

  <div class="card">
    <label><input type="checkbox" id="tag-toggle"> Tag flagged orders in Shopify admin</label>
  </div>

  <div class="card">
    <strong>Recently flagged</strong>
    <div id="flagged" class="muted">Loading…</div>
  </div>

<script>
async function main() {
  const shopify = window.shopify;
  const token = await shopify.idToken();
  const headers = { Authorization: "Bearer " + token };

  const res = await fetch("/app/api/summary", { headers });
  if (!res.ok) { document.getElementById("flagged").textContent = "Could not load summary."; return; }
  const s = await res.json();

  document.getElementById("n-human").textContent = s.human;
  document.getElementById("n-suspect").textContent = s.suspect;
  document.getElementById("n-bot").textContent = s.bot;
  document.getElementById("n-unverified").textContent = s.unverified;

  const tagToggle = document.getElementById("tag-toggle");
  tagToggle.checked = !!s.tag_orders;
  tagToggle.addEventListener("change", () => {
    fetch("/app/api/settings", {
      method: "POST",
      headers: Object.assign({ "Content-Type": "application/json" }, headers),
      body: JSON.stringify({ tag_orders: tagToggle.checked }),
    });
  });

  document.getElementById("embed-link").href = s.embed_url;

  const flaggedEl = document.getElementById("flagged");
  if (!s.flagged || s.flagged.length === 0) {
    flaggedEl.textContent = "Nothing flagged in the last 7 days.";
  } else {
    flaggedEl.innerHTML = s.flagged.map(f =>
      '<div class="flag"><div>' + f.verdict.toUpperCase() + ' — ' + f.type + '</div>' +
      '<div class="meta">' + new Date(f.at).toLocaleString() + '</div>' +
      '<div>' + f.reasons.join('. ') + '</div></div>'
    ).join("");
  }
}
main();
</script>
</body>
</html>`
