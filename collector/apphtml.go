package main

// appHomeHTML is the embedded app's one page: App Bridge + Polaris web components, no build step.
// {{CLIENT_ID}} is substituted at serve time. The product name lives in one place: NAME in the script.
// No backticks below: the page is a Go raw string, so JS uses plain string concatenation.
const appHomeHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="shopify-api-key" content="{{CLIENT_ID}}">
<title></title>
<script src="https://cdn.shopify.com/shopifycloud/app-bridge.js"></script>
<script src="https://cdn.shopify.com/shopifycloud/polaris.js"></script>
<style>
  [hidden] { display: none !important; }
  body { margin: 0; }
  .bs-why { display: block; min-width: 22ch; }
  .bs-nowrap { white-space: nowrap; }
  .bs-hero-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 16px; flex-wrap: wrap; }
  .bs-hero h2 { margin: 0; font-size: 22px; line-height: 28px; font-weight: 700; color: #303030; letter-spacing: -.01em; }
  .bs-sub { margin: 4px 0 0; font-size: 13px; line-height: 20px; color: #616161; }
  .bs-status { display: flex; align-items: center; gap: 12px; }
  .bs-tiles { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; margin-top: 16px; }
  @media (max-width: 899px) { .bs-tiles { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
  @media (max-width: 519px) { .bs-tiles { grid-template-columns: 1fr; } }
  .bs-tile { border: 1px solid #e3e3e3; border-radius: 12px; padding: 16px; min-width: 0; background: #fff; }
  .bs-lbl { display: flex; align-items: center; gap: 8px; font-size: 13px; line-height: 20px; color: #616161; }
  .bs-dot { width: 8px; height: 8px; border-radius: 50%; flex-shrink: 0; }
  .bs-num { margin-top: 8px; font-size: 36px; line-height: 1.1; font-weight: 700; color: #303030; font-variant-numeric: tabular-nums; }
  .bs-cap { margin-top: 4px; font-size: 12px; line-height: 16px; color: #616161; }
  .bs-bars { display: flex; align-items: flex-end; gap: 8px; height: 56px; margin-top: 8px; }
  .bs-bar { width: 14px; border-radius: 3px; background: #d72c0d; opacity: .85; }
  .bs-bar.zero { background: #b5b5b5; opacity: 1; height: 2px; }
  .bs-bar.today { opacity: 1; }
  .bs-days { display: flex; gap: 8px; margin-top: 4px; font-size: 11px; line-height: 14px; color: #616161; }
  .bs-days span { width: 14px; text-align: center; }
  .bs-zero { margin-top: 8px; font-size: 13px; line-height: 20px; color: #616161; min-height: 56px; }
  .bs-foot { margin: 12px 0 0; font-size: 12px; line-height: 16px; color: #616161; }
  .bs-set-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 16px; }
  .bs-set h2 { margin: 0; font-size: 16px; line-height: 24px; font-weight: 650; color: #303030; }
  .bs-saved { font-size: 13px; line-height: 20px; color: #0c5132; min-height: 20px; }
  .bs-opts { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; margin: 16px 0 0; padding: 0; border: 0; min-width: 0; }
  @media (max-width: 759px) { .bs-opts { grid-template-columns: 1fr; } }
  .bs-opt { display: block; position: relative; cursor: pointer; min-width: 0; }
  .bs-opt input { position: absolute; opacity: 0; width: 1px; height: 1px; }
  .bs-box { height: 100%; box-sizing: border-box; border: 1px solid #e3e3e3; border-radius: 12px; padding: 16px; background: #fff; display: flex; flex-direction: column; gap: 4px; }
  .bs-opt:hover .bs-box { background: #fafafa; }
  .bs-opt.on .bs-box { border-color: #303030; box-shadow: inset 0 0 0 1px #303030; background: #f7f7f7; }
  .bs-opt input:focus-visible + .bs-box { outline: 2px solid #005bd3; outline-offset: 2px; }
  .bs-ot { display: flex; align-items: center; gap: 8px; font-size: 15px; line-height: 20px; font-weight: 600; color: #303030; padding-right: 40px; min-height: 20px; }
  .bs-check { width: 16px; height: 16px; border-radius: 50%; border: 1px solid #8a8a8a; flex-shrink: 0; display: inline-block; position: relative; }
  .bs-opt.on .bs-check { background: #303030; border-color: #303030; }
  .bs-opt.on .bs-check::after { content: ""; position: absolute; left: 4px; top: 2px; width: 4px; height: 7px; border: solid #fff; border-width: 0 2px 2px 0; transform: rotate(45deg); }
  .bs-od { font-size: 13px; line-height: 18px; color: #616161; margin: 0; }
  .bs-pro { position: absolute; top: 14px; right: 14px; font-size: 12px; line-height: 20px; font-weight: 550; padding: 0 8px; border-radius: 8px; background: #ece9fe; color: #3b2c8f; }
  .bs-opt.locked { cursor: default; }
  .bs-opt.locked .bs-in { opacity: .65; }
  .bs-up-row { margin-top: 8px; }
  .bs-panel { display: flex; flex-wrap: wrap; align-items: flex-start; gap: 12px 16px; margin-top: 12px; padding: 12px; border: 1px solid #e3e3e3; border-radius: 8px; background: #fafafa; }
  .bs-panel > div { flex: 1 1 260px; min-width: 0; }
  .bs-divider { flex: 0 0 1px; align-self: stretch; background: #e3e3e3; }
  @media (max-width: 639px) { .bs-divider { display: none; } }
  .bs-center { min-height: 100vh; display: flex; align-items: center; justify-content: center; padding: 24px 16px; box-sizing: border-box; text-align: center; }
  @media (max-width: 600px) { .bs-why { min-width: 0; } }
</style>
</head>
<body>

<div id="bs-error" class="bs-center" hidden>
  <s-stack gap="small" alignItems="center" accessibilityRole="alert">
    <s-heading>Couldn't load <span data-name></span></s-heading>
    <s-text color="subdued" id="bs-error-text">Reopen the app from your Shopify admin.</s-text>
    <s-text color="subdued">Your store isn't affected. Checkouts keep working as normal.</s-text>
    <s-button id="bs-retry" variant="primary">Try again</s-button>
  </s-stack>
</div>

<div id="bs-root">
<s-page heading="BotSense" inline-size="base">

  <s-banner slot="supplemental-start" id="bs-strip-probe" tone="warning" hidden>
    BotSense can't see your storefront yet. Turn on the BotSense app embed.
    <s-button slot="secondary-actions" variant="secondary" id="bs-embed-link" target="_blank" href="#">Turn on app embed</s-button>
  </s-banner>
  <s-banner slot="supplemental-start" id="bs-strip-tags" tone="info" hidden>
    Tagging is off, so bot orders and sign-ups are not tagged in your Shopify admin.
    <s-button slot="secondary-actions" variant="secondary" id="bs-tags-on">Turn on tagging</s-button>
  </s-banner>

  <s-section id="bs-loading" accessibilityLabel="Loading">
    <s-stack alignItems="center" padding="large"><s-spinner accessibilityLabel="Loading"></s-spinner></s-stack>
  </s-section>

  <!-- a) hero -->
  <s-section id="bs-hero" hidden>
    <div class="bs-hero">
      <div class="bs-hero-head">
        <div>
          <h2 id="bs-headline"></h2>
          <p class="bs-sub" id="bs-next"></p>
        </div>
        <div class="bs-status">
          <s-badge id="bs-mode-badge" tone="neutral"></s-badge>
          <s-link id="bs-change" href="#bs-respond">Change</s-link>
        </div>
      </div>
      <div id="bs-numbers" hidden>
        <div class="bs-tiles">
          <div class="bs-tile"><div class="bs-lbl"><span class="bs-dot" style="background:#d72c0d" aria-hidden="true"></span>Bot orders</div><div class="bs-num" id="bs-n-orders">0</div><div class="bs-cap">held, tagged or flagged</div></div>
          <div class="bs-tile"><div class="bs-lbl"><span class="bs-dot" style="background:#b98900" aria-hidden="true"></span>Fake sign-ups</div><div class="bs-num" id="bs-n-signups">0</div><div class="bs-cap">kept off your lists</div></div>
          <div class="bs-tile"><div class="bs-lbl"><span class="bs-dot" style="background:#008060" aria-hidden="true"></span>Real shoppers</div><div class="bs-num" id="bs-n-real">0</div><div class="bs-cap" id="bs-real-cap"></div></div>
          <div class="bs-tile"><div class="bs-lbl">Last 7 days</div><div id="bs-trend"></div><div class="bs-cap">Bot orders and fake sign-ups per day</div></div>
        </div>
        <p class="bs-foot" id="bs-unsure" hidden></p>
      </div>
    </div>
  </s-section>

  <!-- b) needs your attention -->
  <s-section id="bs-attn" heading="Needs your attention" padding="none" hidden>
    <s-table id="bs-table">
      <s-table-header-row>
        <s-table-header listSlot="primary">Order or sign-up</s-table-header>
        <s-table-header listSlot="inline">Label</s-table-header>
        <s-table-header listSlot="secondary">Why</s-table-header>
        <s-table-header listSlot="labeled">What BotSense did</s-table-header>
        <s-table-header listSlot="labeled">When</s-table-header>
      </s-table-header-row>
      <s-table-body id="bs-rows"></s-table-body>
    </s-table>
    <s-stack id="bs-more" alignItems="center" padding="small" hidden>
      <s-button id="bs-more-btn" variant="tertiary"></s-button>
      <s-text color="subdued" id="bs-more-note" hidden></s-text>
    </s-stack>
    <s-empty-state id="bs-attn-empty" heading="All clear" hidden>
      <s-text slot="subheading">No bot orders or fake sign-ups need a look. They will show up here if any arrive.</s-text>
    </s-empty-state>
  </s-section>

  <s-section id="bs-empty" hidden>
    <s-empty-state heading="Nothing checked yet">
      <s-text slot="subheading">Once BotSense is switched on in your theme, it checks every checkout, order and sign-up. Results appear here after your next checkout.</s-text>
    </s-empty-state>
  </s-section>

  <!-- c) how BotSense responds -->
  <s-section id="bs-respond" hidden>
    <div class="bs-set">
      <div class="bs-set-head">
        <div>
          <h2>How BotSense responds</h2>
          <p class="bs-sub">Pick what BotSense does when it is sure a visitor is a bot.</p>
        </div>
        <div aria-live="polite" role="status"><span class="bs-saved" id="bs-saved"></span></div>
      </div>
      <s-banner id="bs-err" tone="critical" hidden></s-banner>
      <fieldset class="bs-opts">
        <legend style="position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0)">How BotSense responds to bots</legend>
        <label class="bs-opt" data-v="label"><input type="radio" name="bs-mode" value="label"><div class="bs-box"><div class="bs-in"><div class="bs-ot"><span class="bs-check" aria-hidden="true"></span>Label only</div><p class="bs-od">Free. Adds a tag to bot orders and sign-ups so you can decide.</p></div></div></label>
        <label class="bs-opt" data-v="hold"><input type="radio" name="bs-mode" value="hold"><div class="bs-box"><span class="bs-pro">Pro</span><div class="bs-in"><div class="bs-ot"><span class="bs-check" aria-hidden="true"></span>Hold bot orders</div><p class="bs-od">Pauses fulfillment on orders from proven bots until you release them.</p></div><div class="bs-up-row"><s-button class="bs-up" variant="secondary" hidden>Upgrade to Pro</s-button></div></div></label>
        <label class="bs-opt" data-v="block"><input type="radio" name="bs-mode" value="block"><div class="bs-box"><span class="bs-pro">Pro</span><div class="bs-in"><div class="bs-ot"><span class="bs-check" aria-hidden="true"></span>Also block bots at checkout</div><p class="bs-od">Stops proven bots before they can order.</p></div><div class="bs-up-row"><s-button class="bs-up" variant="secondary" hidden>Upgrade to Pro</s-button></div></div></label>
      </fieldset>
      <div class="bs-panel">
        <div><s-switch id="bs-shadow" label="Test first (recommended)" details="While on, BotSense only shows what it would do. Nothing is held or blocked."></s-switch></div>
        <span class="bs-divider" aria-hidden="true"></span>
        <div><s-checkbox id="bs-tag" label="Tag bot orders and sign-ups in my admin" details="Adds a tag such as botsense:bot. BotSense never cancels or refunds anything."></s-checkbox></div>
      </div>
    </div>
  </s-section>

  <s-stack id="bs-footer" direction="inline" justifyContent="center" gap="large" padding="base" hidden>
    <s-link href="https://botsense.vercel.app/support" target="_blank">Help and support</s-link>
    <s-link href="https://botsense.vercel.app/privacy-policy.html" target="_blank">Privacy</s-link>
  </s-stack>

</s-page>
</div>

<script>
const NAME = 'BotSense';
const SHOW_FIRST = 5;
const $ = (id) => document.getElementById(id);

document.title = NAME;
document.querySelectorAll('[data-name]').forEach((el) => { el.textContent = NAME; });

function escapeHTML(s) {
  return String(s).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
}
function fmt(n) { return Number(n || 0).toLocaleString(); }
function plural(n, one, many) { return n === 1 ? one : many; }

function relativeTime(iso) {
  const d = new Date(iso);
  const mins = Math.round((Date.now() - d.getTime()) / 60000);
  let label;
  if (mins < 1) label = 'just now';
  else if (mins < 60) label = mins + (mins === 1 ? ' min ago' : ' mins ago');
  else if (mins < 24 * 60) { const h = Math.round(mins / 60); label = h + (h === 1 ? ' hour ago' : ' hours ago'); }
  else if (mins < 48 * 60) label = 'yesterday';
  else label = d.toLocaleDateString(undefined, { weekday: 'short', month: 'short', day: 'numeric' });
  return { label: label, full: d.toLocaleString() };
}

// Session tokens live about a minute, so every call asks App Bridge for a fresh one.
async function authHeaders() {
  return { Authorization: 'Bearer ' + await window.shopify.idToken() };
}

async function saveSettings(body) {
  return fetch('/app/api/settings', {
    method: 'POST',
    headers: Object.assign({ 'Content-Type': 'application/json' }, await authHeaders()),
    body: JSON.stringify(body),
  });
}

// ---- a) hero ----
function modeLabel(cur) {
  if (cur.mode === 'hold') return cur.shadow ? 'Holding bot orders · test mode' : 'Holding bot orders';
  if (cur.mode === 'block') return cur.shadow ? 'Blocking at checkout · test mode' : 'Blocking at checkout';
  return 'Label only';
}

function trend(days) {
  const max = Math.max.apply(null, days.concat([1]));
  const names = [];
  for (let i = 6; i >= 0; i--) names.push(new Date(Date.now() - i * 864e5).toLocaleDateString(undefined, { weekday: 'short' }));
  const bars = days.map((v, i) => '<div class="bs-bar' + (v ? '' : ' zero') + (i === 6 ? ' today' : '') + '" title="' + escapeHTML(names[i] + ': ' + v + ' caught') + '"' +
    (v ? ' style="height:' + Math.max(6, Math.round(v / max * 56)) + 'px"' : '') + '></div>').join('');
  const desc = 'Bot orders and fake sign-ups per day, last 7 days: ' + names.map((n, i) => n + ' ' + days[i]).join(', ') + '.';
  return '<div class="bs-bars" role="img" aria-label="' + escapeHTML(desc) + '">' + bars + '</div>' +
    '<div class="bs-days" aria-hidden="true">' + names.map(n => '<span>' + escapeHTML(n.charAt(0)) + '</span>').join('') + '</div>';
}

function renderHero(s, cur) {
  const attn = s.attention_total || 0;
  const has = s.total > 0;
  $('bs-headline').textContent = has ? (s.headline || 'No bot orders or fake sign-ups this week.') : 'BotSense is waiting for its first checkout.';
  $('bs-next').textContent = !has ? 'Nothing has been checked yet.'
    : attn > 0 ? 'Take a look at the ' + fmt(attn) + ' ' + plural(attn, 'item', 'items') + ' below.'
    : 'You do not need to do anything right now.';
  $('bs-numbers').hidden = !has;
  if (!has) return;
  $('bs-n-orders').textContent = fmt(s.bot_orders);
  $('bs-n-signups').textContent = fmt(s.fake_signups);
  $('bs-n-real').textContent = fmt(s.human);
  const p = s.human / s.total * 100;
  $('bs-real-cap').textContent = (p > 0 && p < 1 ? 'Less than 1' : Math.round(p)) + '% of the visitors we checked';
  const days = s.caught_by_day || [0, 0, 0, 0, 0, 0, 0];
  $('bs-trend').innerHTML = days.some(v => v > 0) ? trend(days) : '<div class="bs-zero">Nothing caught yet. That is a good week.</div>';
  const unsure = (s.suspect || 0) + (s.unverified || 0);
  $('bs-unsure').hidden = unsure === 0;
  $('bs-unsure').textContent = fmt(unsure) + ' more ' + plural(unsure, 'visitor', 'visitors') + ' we weren\'t sure about. They are labeled Not sure.';
}

function renderStrips(s, cur) {
  $('bs-strip-probe').hidden = s.probe_running !== false;
  $('bs-embed-link').setAttribute('href', s.embed_url);
  $('bs-strip-tags').hidden = cur.tag;
  $('bs-mode-badge').textContent = modeLabel(cur);
}

// ---- b) needs your attention ----
function attnLink(it, host) {
  const id = it.id ? encodeURIComponent(it.id) : '';
  const base = it.kind === 'order' ? '/admin/orders/' : '/admin/customers/';
  const title = it.kind === 'order' ? 'Order' + (it.name ? ' ' + it.name : '') : 'Sign-up';
  if (!id || !host) return '<s-text type="strong">' + escapeHTML(title) + '</s-text>';
  return '<s-link target="_top" href="https://' + host + base + id + '">' + escapeHTML(title) + '</s-link>';
}

const DID_TONE = { held: 'success', tagged: 'success', would_hold: 'neutral', hold_failed: 'warning', none: 'neutral' };

function attnRow(it, host) {
  const t = relativeTime(it.at);
  const label = it.verdict === 'bot' ? '<s-badge tone="critical">Bot</s-badge>' : '<s-badge tone="warning">Not sure</s-badge>';
  return '<s-table-row>' +
    '<s-table-cell>' + attnLink(it, host) + '</s-table-cell>' +
    '<s-table-cell>' + label + '</s-table-cell>' +
    '<s-table-cell><span class="bs-why" title="' + escapeHTML(it.reason) + '">' + escapeHTML(it.reason) + '</span></s-table-cell>' +
    '<s-table-cell><s-badge tone="' + (DID_TONE[it.outcome] || 'neutral') + '">' + escapeHTML(it.did) + '</s-badge></s-table-cell>' +
    '<s-table-cell><span class="bs-nowrap" title="' + escapeHTML(t.full) + '">' + escapeHTML(t.label) + '</span></s-table-cell></s-table-row>';
}

function renderAttention(s, host) {
  const items = s.attention || [];
  let shown = SHOW_FIRST;
  const draw = () => {
    $('bs-rows').innerHTML = items.slice(0, shown).map(it => attnRow(it, host)).join('');
    const hidden = items.length - Math.min(shown, items.length);
    const older = (s.attention_total || items.length) - items.length;
    $('bs-more-btn').hidden = hidden <= 0;
    $('bs-more-btn').textContent = 'Show ' + hidden + ' more';
    $('bs-more-note').hidden = !(hidden <= 0 && older > 0);
    $('bs-more-note').textContent = 'Plus ' + fmt(older) + ' older ' + plural(older, 'item', 'items') + '. Filter your Shopify admin by the botsense tags to see them all.';
    $('bs-more').hidden = hidden <= 0 && older <= 0;
  };
  $('bs-more-btn').addEventListener('click', () => { shown = items.length; draw(); });
  draw();
  $('bs-table').hidden = items.length === 0;
  $('bs-attn-empty').hidden = items.length > 0;
}

// ---- c) how BotSense responds ----
function renderSettings(s, cur) {
  const pro = s.plan === 'pro';
  const radios = document.querySelectorAll('input[name=bs-mode]');
  const shadow = $('bs-shadow'), tag = $('bs-tag'), saved = $('bs-saved'), err = $('bs-err');
  const paint = () => {
    radios.forEach(r => { r.checked = r.value === cur.mode; r.closest('.bs-opt').classList.toggle('on', r.checked); });
    shadow.checked = cur.shadow;
    tag.checked = cur.tag;
    $('bs-mode-badge').textContent = modeLabel(cur);
  };
  const fail = (msg) => { saved.textContent = ''; err.textContent = msg; err.hidden = false; };
  const save = async (body, apply) => {
    err.hidden = true;
    saved.textContent = 'Saving...';
    let res;
    try { res = await saveSettings(body); } catch (e) { res = { ok: false }; }
    if (res.ok) { apply(); saved.textContent = 'Saved'; }
    else {
      let msg = 'Could not save. Try again.';
      try { msg = (await res.json()).error || msg; } catch (e) {}
      fail(msg);
    }
    paint();
    renderStrips(s, cur);
  };
  // Pro options on Free are dimmed and never call the API; the upgrade button is the way forward.
  document.querySelectorAll('.bs-up').forEach(b => { b.hidden = pro; b.addEventListener('click', () => { window.open(s.upgrade_url, '_top'); }); });
  shadow.disabled = !pro;
  radios.forEach(r => {
    const card = r.closest('.bs-opt');
    if (r.value !== 'label' && !pro) {
      r.disabled = true;
      card.classList.add('locked');
      card.addEventListener('click', (e) => { if (!e.target.closest('.bs-up')) fail('Holding and blocking are part of Pro. Upgrade to turn them on.'); });
    }
    r.addEventListener('change', () => {
      if (!r.checked || r.value === cur.mode) return;
      if (r.value !== 'label' && !pro) { paint(); fail('Holding and blocking are part of Pro. Upgrade to turn them on.'); return; }
      save({ mode: r.value }, () => { cur.mode = r.value; });
    });
  });
  shadow.addEventListener('change', (e) => { const on = e.currentTarget.checked; save({ shadow: on }, () => { cur.shadow = on; }); });
  tag.addEventListener('change', (e) => { const on = e.currentTarget.checked; save({ tag_orders: on }, () => { cur.tag = on; }); });
  $('bs-tags-on').addEventListener('click', () => save({ tag_orders: true }, () => { cur.tag = true; }));
  $('bs-change').addEventListener('click', (e) => { e.preventDefault(); $('bs-respond').scrollIntoView({ behavior: 'smooth', block: 'start' }); });
  paint();
}

function showError(text) {
  if (text) $('bs-error-text').textContent = text;
  $('bs-root').hidden = true;
  $('bs-error').hidden = false;
}
$('bs-retry').addEventListener('click', () => location.reload());

async function main() {
  let token;
  try {
    token = await window.shopify.idToken();
  } catch (e) {
    showError();
    return;
  }
  let res;
  try {
    res = await fetch('/app/api/summary', { headers: { Authorization: 'Bearer ' + token } });
  } catch (e) {
    showError('We couldn\'t reach ' + NAME + '. Check your connection and try again.');
    return;
  }
  if (res.status === 401) { showError(); return; }
  if (!res.ok) { showError('Something went wrong on our side. Try again in a minute.'); return; }
  const s = await res.json();
  if (s.total == null) s.total = s.human + s.suspect + s.bot + s.unverified;
  let host = '';
  try { host = new URL(s.embed_url).host; } catch (e) {}
  const cur = { mode: s.mode || 'label', shadow: s.shadow !== false, tag: !!s.tag_orders };

  renderHero(s, cur);
  renderSettings(s, cur);
  renderStrips(s, cur);
  const empty = s.total === 0;
  $('bs-empty').hidden = !empty;
  $('bs-attn').hidden = empty;
  if (!empty) renderAttention(s, host);

  $('bs-loading').hidden = true;
  $('bs-hero').hidden = false;
  $('bs-respond').hidden = false;
  $('bs-footer').hidden = false;
}

main();
</script>
</body>
</html>`
