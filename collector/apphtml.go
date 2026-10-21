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
  :root {
    --bs-text: #303030; --bs-muted: #616161; --bs-faint: #8A8A8A;
    --bs-line: #E3E3E3; --bs-soft: #F7F7F7;
    --bs-blue: #2451B5; --bs-blue-soft: #EEF2FB;
    --bs-human: #1F9D55; --bs-suspect: #D97706; --bs-bot: #DC2626; --bs-unknown: #C2C2C2;
    --bs-font: Inter, -apple-system, BlinkMacSystemFont, "San Francisco", "Segoe UI", Roboto, "Helvetica Neue", sans-serif;
  }
  body { margin: 0; font-family: var(--bs-font); color: var(--bs-text); font-size: 14px; line-height: 20px; }
  [hidden] { display: none !important; }
  .bs-sr { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0 0 0 0); white-space: nowrap; }
  .bs-muted { color: var(--bs-muted); margin: 0; }
  .bs-mark { color: var(--bs-blue); flex-shrink: 0; }
  .bs-tag { font: 500 12px/18px ui-monospace, SFMono-Regular, Menlo, monospace; background: var(--bs-soft); border: 1px solid var(--bs-line); border-radius: 6px; padding: 0 6px; white-space: nowrap; }
  a.bs-a, button.bs-linkbtn { color: var(--bs-blue); text-decoration: none; font: 500 13px/20px var(--bs-font); background: none; border: 0; padding: 0; cursor: pointer; }
  a.bs-a:hover, button.bs-linkbtn:hover { text-decoration: underline; }
  a:focus-visible, button:focus-visible { outline: 2px solid var(--bs-blue); outline-offset: 2px; border-radius: 4px; }
  .bs-stack { display: flex; flex-direction: column; gap: 16px; }

  /* status line */
  .bs-status { display: flex; align-items: center; gap: 8px; color: var(--bs-muted); font-size: 13px; padding: 0 4px; flex-wrap: wrap; }
  .bs-status strong { color: var(--bs-text); font-weight: 600; }
  .bs-live { width: 8px; height: 8px; border-radius: 50%; background: var(--bs-human); box-shadow: 0 0 0 3px rgba(31,157,85,.15); }

  /* summary */
  .bs-eyebrow { font-size: 12px; font-weight: 600; color: var(--bs-muted); letter-spacing: .02em; margin: 0 0 8px; }
  .bs-top { display: grid; grid-template-columns: 1fr 216px; gap: 32px; align-items: start; }
  .bs-story { font-size: 20px; line-height: 28px; font-weight: 500; margin: 0; letter-spacing: -.01em; max-width: 34em; }
  .bs-story strong { font-weight: 700; }
  .bs-lede { margin: 8px 0 0; color: var(--bs-muted); }
  .bs-bar { display: flex; gap: 2px; height: 12px; border-radius: 6px; overflow: hidden; margin: 24px 0 16px; background: var(--bs-soft); }
  .bs-bar span { min-width: 4px; }
  .bs-legend { display: grid; grid-template-columns: repeat(4, 1fr); gap: 16px; margin: 0; }
  .bs-legend div { margin: 0; }
  .bs-legend dt { display: flex; align-items: center; gap: 6px; font-size: 13px; color: var(--bs-muted); }
  .bs-legend dd { margin: 2px 0 0; font-size: 24px; line-height: 32px; font-weight: 650; letter-spacing: -.01em; }
  .bs-legend dd small { font-size: 13px; font-weight: 400; color: var(--bs-muted); margin-left: 6px; letter-spacing: 0; }
  .bs-dot { width: 8px; height: 8px; border-radius: 50%; flex-shrink: 0; }
  .bs-chart-title { font-size: 13px; color: var(--bs-muted); margin: 0 0 8px; }
  .bs-chart svg { display: block; width: 100%; height: 64px; }
  .bs-days { display: grid; grid-template-columns: repeat(7, 1fr); font-size: 11px; color: var(--bs-faint); text-align: center; margin-top: 4px; }
  .bs-days span:last-child { color: var(--bs-text); font-weight: 600; }
  .bs-insight { border-top: 1px solid var(--bs-line); margin-top: 20px; padding-top: 14px; color: var(--bs-muted); font-size: 13px; }
  .bs-insight strong { color: var(--bs-text); font-weight: 600; }

  /* empty state */
  .bs-empty { display: grid; grid-template-columns: 56px 1fr; gap: 20px; align-items: start; }
  .bs-badge-mark { width: 56px; height: 56px; border-radius: 14px; background: var(--bs-blue-soft); display: grid; place-items: center; }
  .bs-empty h2 { font-size: 18px; line-height: 24px; font-weight: 650; margin: 0 0 6px; }
  .bs-steps { list-style: none; margin: 20px 0 0; padding: 0; border-top: 1px solid var(--bs-line); }
  .bs-steps li { display: grid; grid-template-columns: 24px 1fr auto; gap: 12px; align-items: center; padding: 14px 0; border-bottom: 1px solid var(--bs-line); }
  .bs-steps li:last-child { border-bottom: 0; padding-bottom: 0; }
  .bs-num { width: 22px; height: 22px; border-radius: 50%; border: 1.5px dashed #B5B5B5; display: grid; place-items: center; font-size: 12px; font-weight: 600; color: var(--bs-muted); }
  .bs-num.done { border: 0; background: var(--bs-human); color: #fff; }
  .bs-step-title { font-weight: 600; }
  .bs-step-title.done { color: var(--bs-muted); font-weight: 500; }

  /* checklist */
  .bs-check-head { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
  .bs-check-head h2 { font-size: 14px; font-weight: 650; margin: 0; }
  .bs-x { background: none; border: 0; color: var(--bs-muted); width: 28px; height: 28px; border-radius: 6px; cursor: pointer; font-size: 18px; line-height: 1; }
  .bs-x:hover { background: var(--bs-soft); }

  /* needs a look */
  .bs-toolbar { display: flex; justify-content: space-between; align-items: center; gap: 12px; flex-wrap: wrap; margin-bottom: 8px; }
  .bs-tabs { display: inline-flex; background: var(--bs-soft); border: 1px solid var(--bs-line); border-radius: 10px; padding: 2px; }
  .bs-tabs button { font: 500 13px/20px var(--bs-font); color: var(--bs-muted); background: none; border: 0; border-radius: 8px; padding: 4px 12px; cursor: pointer; white-space: nowrap; }
  .bs-tabs button[aria-selected="true"] { background: #fff; color: var(--bs-text); font-weight: 600; box-shadow: 0 1px 2px rgba(0,0,0,.12); }
  .bs-tabs .bs-n { color: var(--bs-faint); font-weight: 500; margin-left: 4px; }
  .bs-filters { display: flex; gap: 8px; }
  .bs-filters select, .bs-filters input { font: 13px/20px var(--bs-font); color: var(--bs-text); height: 32px; box-sizing: border-box; border: 1px solid #8A8A8A; border-radius: 8px; background: #fff; padding: 0 10px; }
  .bs-filters input { width: 170px; }
  .bs-filters select:focus-visible, .bs-filters input:focus-visible { outline: 2px solid var(--bs-blue); outline-offset: 1px; }
  .bs-list { list-style: none; margin: 0; padding: 0; }
  .bs-row { display: grid; grid-template-columns: 64px minmax(0, 1fr) auto; gap: 4px 12px; padding: 12px 0; border-top: 1px solid var(--bs-line); align-items: start; }
  .bs-row:first-child { border-top: 0; }
  .bs-row-pill { padding-top: 1px; }
  .bs-row-title { display: flex; align-items: baseline; gap: 8px; min-width: 0; white-space: nowrap; }
  .bs-row-title b { font-weight: 600; }
  .bs-state { font-size: 13px; color: var(--bs-muted); overflow: hidden; text-overflow: ellipsis; }
  .bs-state.ok { color: #0C5132; }
  .bs-row-reason { display: flex; gap: 8px; align-items: baseline; margin-top: 2px; min-width: 0; color: var(--bs-muted); }
  .bs-row-reason > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; }
  .bs-row-reason button { flex-shrink: 0; }
  .bs-more-list { margin: 6px 0 0; padding: 0; list-style: none; color: var(--bs-muted); }
  .bs-more-list li { padding: 2px 0 2px 12px; border-left: 2px solid var(--bs-line); margin-top: 4px; }
  .bs-sub { list-style: none; margin: 8px 0 0; padding: 0; border-left: 2px solid var(--bs-line); }
  .bs-sub li { display: grid; grid-template-columns: 96px minmax(0, 1fr) auto; gap: 12px; padding: 3px 0 3px 12px; font-size: 13px; color: var(--bs-muted); white-space: nowrap; }
  .bs-sub li span:nth-child(2) { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--bs-text); }
  .bs-row-side { text-align: right; display: flex; flex-direction: column; align-items: flex-end; gap: 2px; white-space: nowrap; }
  .bs-time { color: var(--bs-muted); font-size: 13px; }
  .bs-list-foot { display: flex; align-items: center; justify-content: center; border-top: 1px solid var(--bs-line); padding-top: 12px; }
  .bs-list.bs-busy { opacity: .5; transition: opacity .15s; }
  .bs-allclear { display: flex; gap: 12px; align-items: center; color: var(--bs-muted); padding: 16px 0 4px; flex-wrap: wrap; }
  .bs-allclear .bs-ok { width: 28px; height: 28px; border-radius: 50%; background: #E8F5EE; color: var(--bs-human); display: grid; place-items: center; font-weight: 700; flex-shrink: 0; }

  /* what you can do */
  .bs-actions { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(3, 1fr); gap: 16px; }
  .bs-actions li { border: 1px solid var(--bs-line); border-radius: 10px; padding: 16px; display: flex; flex-direction: column; gap: 6px; }
  .bs-actions h3 { margin: 0; font-size: 14px; line-height: 20px; font-weight: 650; }
  .bs-actions p { margin: 0; color: var(--bs-muted); }
  .bs-actions .bs-a { margin-top: auto; padding-top: 6px; }
  .bs-plan-note { margin: 12px 0 0; color: var(--bs-muted); font-size: 13px; }

  /* settings */
  .bs-setting { display: grid; grid-template-columns: 1fr auto; gap: 24px; align-items: start; }
  .bs-setting-title { font-weight: 600; margin: 0 0 2px; }
  .bs-upgrade { margin-top: 16px; padding: 14px 16px; border-radius: 10px; background: var(--bs-blue-soft); display: flex; align-items: center; justify-content: space-between; gap: 16px; }
  .bs-upgrade p { margin: 0; }
  .bs-defs { margin: 0; display: grid; grid-template-columns: 140px 1fr; gap: 10px 16px; }
  .bs-defs dt { display: flex; align-items: center; gap: 8px; font-weight: 600; }
  .bs-defs dd { margin: 0; color: var(--bs-muted); }
  .bs-foot { display: flex; align-items: center; justify-content: center; gap: 8px; color: var(--bs-muted); font-size: 13px; padding: 8px 0 24px; text-align: center; }

  /* loading skeleton + error */
  .bs-sk { background: linear-gradient(90deg, #EFEFEF 0%, #F7F7F7 50%, #EFEFEF 100%); background-size: 200% 100%; border-radius: 6px; animation: bs-shimmer 1.4s ease-in-out infinite; }
  @keyframes bs-shimmer { from { background-position: 100% 0; } to { background-position: -100% 0; } }
  @media (prefers-reduced-motion: reduce) { .bs-sk { animation: none; } }
  .bs-sk-status { margin-left: 4px; }
  .bs-loading-line { display: flex; align-items: center; gap: 8px; color: var(--bs-muted); font-size: 13px; margin-top: 20px; }
  .bs-center { min-height: 100vh; min-height: 100dvh; display: flex; align-items: center; justify-content: center; padding: 24px 16px; box-sizing: border-box; }
  .bs-center-box { max-width: 360px; text-align: center; display: flex; flex-direction: column; align-items: center; gap: 8px; }
  .bs-center-box h1 { font-size: 18px; line-height: 24px; font-weight: 650; margin: 8px 0 0; }

  @media (max-width: 720px) {
    .bs-status, .bs-foot { padding-left: 16px; padding-right: 16px; }
    .bs-sk-status { margin-left: 16px; }
    .bs-chart { max-width: 320px; }
    .bs-top { grid-template-columns: 1fr; gap: 20px; }
    .bs-story { font-size: 18px; line-height: 26px; }
    .bs-legend { grid-template-columns: repeat(2, 1fr); }
    .bs-actions { grid-template-columns: 1fr; }
    .bs-row { grid-template-columns: 64px minmax(0, 1fr); gap: 4px 8px; }
    .bs-row-pill { grid-row: 1 / span 2; }
    .bs-row-main { grid-column: 2; }
    .bs-row-side { grid-column: 2; flex-direction: row; justify-content: flex-start; gap: 12px; text-align: left; }
    .bs-row-title { flex-wrap: wrap; white-space: normal; gap: 2px 8px; }
    .bs-row-reason { flex-wrap: wrap; gap: 2px 8px; }
    .bs-row-reason > span { white-space: normal; flex-basis: 100%; }
    .bs-toolbar { flex-direction: column; align-items: stretch; }
    .bs-tabs { display: flex; }
    .bs-tabs button { flex: 1; padding: 4px 6px; }
    .bs-filters input { flex: 1; width: auto; min-width: 0; }
    .bs-sub li { grid-template-columns: minmax(0, 1fr) auto; }
    .bs-sub li span:first-child { grid-column: 1 / -1; }
    .bs-setting { grid-template-columns: 1fr; gap: 12px; }
    .bs-empty { grid-template-columns: 1fr; gap: 12px; }
    .bs-steps li { grid-template-columns: 24px 1fr; }
    .bs-steps li > :last-child:not(:nth-child(2)) { grid-column: 2; justify-self: start; }
    .bs-upgrade { flex-direction: column; align-items: flex-start; }
    .bs-defs { grid-template-columns: 1fr; gap: 2px; }
    .bs-defs dd { margin-bottom: 10px; }
  }
</style>
</head>
<body>

<!-- One copy of the logo mark; every visible mark is a <use> of it so the mask id stays unique. -->
<svg width="0" height="0" style="position:absolute" aria-hidden="true" focusable="false">
  <defs>
    <mask id="bs-mark-cut"><rect width="64" height="64" fill="#fff"/><g transform="rotate(40 33 32)"><path d="M20.5 28.5a3.6 3.6 0 1 0 0.01 0Z" fill="#000"/></g><rect x="33" y="30" width="5" height="8" rx="1.6" fill="#000"/><rect x="42" y="30" width="5" height="8" rx="1.6" fill="#000"/></mask>
    <symbol id="bs-mark" viewBox="0 0 64 64"><g mask="url(#bs-mark-cut)"><g transform="rotate(40 33 32)" fill="currentColor"><path stroke="currentColor" stroke-width="3" stroke-linejoin="round" d="M24 15H49A8 8 0 0 1 57 23V41A8 8 0 0 1 49 49H24L9 35.5A4.6 4.6 0 0 1 9 28.5Z"/></g></g></symbol>
  </defs>
</svg>

<div id="bs-error" class="bs-center" hidden>
  <div class="bs-center-box" role="alert">
    <svg class="bs-mark" width="40" height="40" aria-hidden="true"><use href="#bs-mark"/></svg>
    <h1>Couldn't load <span data-name></span></h1>
    <p class="bs-muted" id="bs-error-text">Reopen the app from your Shopify admin.</p>
    <p class="bs-muted">Your store isn't affected: checkouts keep working as normal.</p>
    <div style="margin-top:8px"><s-button id="bs-retry">Try again</s-button></div>
  </div>
</div>

<div id="bs-root">
<s-page>

  <!-- Loading: a skeleton of the real layout, so nothing jumps when data arrives. -->
  <div id="bs-skeleton" class="bs-stack" aria-busy="true">
    <div class="bs-sk bs-sk-status" style="height:16px;width:240px"></div>
    <s-section>
      <div class="bs-sk" style="height:12px;width:80px"></div>
      <div class="bs-sk" style="height:22px;width:min(520px,90%);margin-top:12px"></div>
      <div class="bs-sk" style="height:22px;width:min(380px,70%);margin-top:8px"></div>
      <div class="bs-sk" style="height:12px;margin-top:28px"></div>
      <div class="bs-legend" style="margin-top:16px">
        <div><div class="bs-sk" style="height:12px;width:70%"></div><div class="bs-sk" style="height:24px;width:40%;margin-top:8px"></div></div>
        <div><div class="bs-sk" style="height:12px;width:70%"></div><div class="bs-sk" style="height:24px;width:40%;margin-top:8px"></div></div>
        <div><div class="bs-sk" style="height:12px;width:70%"></div><div class="bs-sk" style="height:24px;width:40%;margin-top:8px"></div></div>
        <div><div class="bs-sk" style="height:12px;width:70%"></div><div class="bs-sk" style="height:24px;width:40%;margin-top:8px"></div></div>
      </div>
      <div class="bs-loading-line" role="status">
        <s-spinner size="base" accessibility-label="Loading"></s-spinner>
        <span>Checking your store…</span>
      </div>
    </s-section>
    <s-section>
      <div class="bs-sk" style="height:14px;width:120px"></div>
      <div class="bs-sk" style="height:40px;margin-top:20px"></div>
      <div class="bs-sk" style="height:40px;margin-top:12px"></div>
      <div class="bs-sk" style="height:40px;margin-top:12px"></div>
    </s-section>
  </div>

  <div id="bs-content" class="bs-stack" hidden>

    <div id="bs-status" class="bs-status" hidden>
      <svg class="bs-mark" width="18" height="18" aria-hidden="true"><use href="#bs-mark"/></svg>
      <strong><span data-name></span> is on</strong>
      <span aria-hidden="true">·</span>
      <span id="bs-status-last"></span>
      <span id="bs-status-plan" hidden><s-badge>Free plan</s-badge></span>
    </div>

    <div id="bs-checklist" hidden>
      <s-section>
        <div class="bs-check-head">
          <h2>Finish setting up <span class="bs-muted" style="font-weight:400">· 1 of 2 done</span></h2>
          <button class="bs-x" id="bs-check-dismiss" aria-label="Hide setup steps">×</button>
        </div>
        <ol class="bs-steps" style="margin-top:12px">
          <li><span class="bs-num done" aria-hidden="true">✓</span><span class="bs-step-title done">App embed is on. Checks are coming in.</span></li>
          <li>
            <span class="bs-num" aria-hidden="true">2</span>
            <div><div class="bs-step-title">Turn on tags</div><p class="bs-muted">Flagged orders and customers get a tag, so you can filter them out in one click.</p></div>
            <s-button id="bs-check-tag-btn" variant="primary">Turn on</s-button>
          </li>
        </ol>
      </s-section>
    </div>

    <!-- Summary: one plain sentence, one proportion bar, bots per day. -->
    <s-section id="bs-summary" accessibility-label="This week">
      <p class="bs-eyebrow">THIS WEEK</p>
      <div class="bs-top">
        <div>
          <p class="bs-story" id="bs-story"></p>
          <p class="bs-lede" id="bs-story-sub"></p>
        </div>
        <figure class="bs-chart" style="margin:0">
          <figcaption class="bs-chart-title">Bots per day</figcaption>
          <div id="bs-chart"></div>
        </figure>
      </div>
      <div class="bs-bar" id="bs-bar" role="img"></div>
      <dl class="bs-legend" id="bs-legend"></dl>
      <p class="bs-insight" id="bs-insight" hidden></p>
    </s-section>

    <!-- Empty: what will appear here, and the one thing to do. -->
    <s-section id="bs-empty" hidden accessibility-label="Get started">
      <div class="bs-empty">
        <div class="bs-badge-mark"><svg class="bs-mark" width="32" height="32" aria-hidden="true"><use href="#bs-mark"/></svg></div>
        <div>
          <h2>No checkouts checked yet</h2>
          <p class="bs-muted">Once <span data-name></span> is switched on in your theme, every checkout, order and sign-up gets checked. This page then shows how many were real shoppers, how many were bots, and which ones need a look.</p>
          <ol class="bs-steps">
            <li>
              <span class="bs-num" aria-hidden="true">1</span>
              <div><div class="bs-step-title">Turn on the <span data-name></span> app embed</div><p class="bs-muted">One switch in your theme editor. Your store won't look any different.</p></div>
              <s-button id="bs-embed-btn" variant="primary">Open theme editor</s-button>
            </li>
            <li>
              <span class="bs-num" aria-hidden="true">2</span>
              <div><div class="bs-step-title">Nothing else to do</div><p class="bs-muted">Results show up here after your next checkout. Already turned it on? They're on the way.</p></div>
            </li>
          </ol>
        </div>
      </div>
    </s-section>

    <s-section id="bs-look" heading="Needs a look">
      <div class="bs-toolbar">
        <div class="bs-tabs" role="tablist" aria-label="Which items to show">
          <button role="tab" id="bs-tab-bot" data-verdict="bot" aria-selected="true" aria-controls="bs-list">Bots<span class="bs-n"></span></button>
          <button role="tab" id="bs-tab-suspect" data-verdict="suspect" aria-selected="false" aria-controls="bs-list">Not sure<span class="bs-n"></span></button>
          <button role="tab" id="bs-tab-all" data-verdict="all" aria-selected="false" aria-controls="bs-list">All<span class="bs-n"></span></button>
        </div>
        <div class="bs-filters">
          <label class="bs-sr" for="bs-days">Time range</label>
          <select id="bs-days"><option value="7">Last 7 days</option><option value="30">Last 30 days</option></select>
          <label class="bs-sr" for="bs-q">Find an order by number</label>
          <input id="bs-q" type="search" inputmode="numeric" placeholder="Order number" autocomplete="off">
        </div>
      </div>
      <ul class="bs-list" id="bs-list" role="tabpanel" aria-labelledby="bs-tab-bot"></ul>
      <div class="bs-allclear" id="bs-list-empty" role="status" hidden>
        <span class="bs-ok" aria-hidden="true">✓</span>
        <span id="bs-list-empty-text"></span>
        <button class="bs-linkbtn" id="bs-list-empty-btn" hidden></button>
      </div>
      <div class="bs-list-foot" id="bs-list-foot" hidden>
        <s-button id="bs-show-more" variant="secondary">Show more</s-button>
      </div>
    </s-section>

    <s-section heading="What you can do with the labels">
      <ul class="bs-actions">
        <li>
          <h3>Hold bot orders before you ship</h3>
          <p>Filter your orders by the tag <span class="bs-tag">botsense:bot</span>, or let Shopify Flow hold fulfilment when the tag is added.</p>
          <a class="bs-a" id="bs-orders-link" target="_top" href="#">Open orders →</a>
        </li>
        <li>
          <h3>Keep fake sign-ups out of your emails</h3>
          <p>When you pick who gets an email, leave out customers tagged <span class="bs-tag">botsense:bot</span>. Fewer fake contacts, lower email bills.</p>
          <a class="bs-a" id="bs-customers-link" target="_top" href="#">Open customers →</a>
        </li>
        <li>
          <h3>Check the "not sure" ones by hand</h3>
          <p><span class="bs-tag">botsense:suspect</span> means one warning sign, not proof. Glance at the order before you cancel anything.</p>
        </li>
      </ul>
      <p class="bs-plan-note" id="bs-actions-plan" hidden>Tags are added automatically on the Pro plan.</p>
    </s-section>

    <s-section heading="Settings">
      <div class="bs-setting">
        <div>
          <p class="bs-setting-title">Tag flagged orders and customers</p>
          <p class="bs-muted">Adds <span class="bs-tag">botsense:bot</span> or <span class="bs-tag">botsense:suspect</span> in your admin. It never changes a price, cancels or refunds anything. You decide what happens.</p>
        </div>
        <s-switch id="bs-tag-toggle" label="Tag flagged orders and customers" label-accessibility-visibility="exclusive"></s-switch>
      </div>
      <div id="bs-upgrade" class="bs-upgrade" hidden>
        <p><strong>Automatic labels are part of Pro.</strong> <span class="bs-muted">On Free you see every check here, but nothing gets tagged.</span></p>
        <s-button id="bs-upgrade-btn" variant="primary">See Pro plan</s-button>
      </div>
    </s-section>

    <s-section heading="What the labels mean">
      <dl class="bs-defs">
        <dt><span class="bs-dot" style="background:var(--bs-human)"></span>Real shopper</dt><dd>Browsed, moved and clicked like a person.</dd>
        <dt><span class="bs-dot" style="background:var(--bs-suspect)"></span>Not sure</dt><dd>One warning sign. Not enough to call it a bot, so worth a quick look.</dd>
        <dt><span class="bs-dot" style="background:var(--bs-bot)"></span>Bot</dt><dd>Clear proof, like a browser driven by software, or two warning signs at once.</dd>
        <dt><span class="bs-dot" style="background:var(--bs-unknown)"></span>Couldn't check</dt><dd>For example, someone followed a link straight to checkout. Never counted against them.</dd>
      </dl>
    </s-section>

    <div class="bs-foot">
      <svg class="bs-mark" width="16" height="16" aria-hidden="true"><use href="#bs-mark"/></svg>
      <span><span data-name></span> only labels. It never blocks, slows or cancels a checkout.</span>
    </div>
  </div>

</s-page>
</div>

<script>
const NAME = 'Botsense';
const PAGE_SIZE = 8;
const $ = (id) => document.getElementById(id);

document.title = NAME;
document.querySelector('s-page').setAttribute('heading', NAME);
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

async function saveTagOrders(on) {
  return fetch('/app/api/settings', {
    method: 'POST',
    headers: Object.assign({ 'Content-Type': 'application/json' }, await authHeaders()),
    body: JSON.stringify({ tag_orders: on }),
  });
}

function renderStatus(s) {
  if (s.total === 0) return;
  $('bs-status').hidden = false;
  $('bs-status-last').textContent = s.last_at ? 'last check ' + relativeTime(s.last_at).label : 'checking every checkout';
  $('bs-status-plan').hidden = s.plan === 'pro';
}

function renderChecklist(s) {
  // Embed pending is handled by the empty state; this card only covers Pro stores with tagging off.
  let dismissed = false;
  try { dismissed = localStorage.getItem('bs-checklist-dismissed') === '1'; } catch (e) {}
  const show = s.total > 0 && s.plan === 'pro' && !s.tag_orders && !dismissed;
  $('bs-checklist').hidden = !show;
  if (!show) return;
  $('bs-check-dismiss').addEventListener('click', () => {
    try { localStorage.setItem('bs-checklist-dismissed', '1'); } catch (e) {}
    $('bs-checklist').hidden = true;
  });
  $('bs-check-tag-btn').addEventListener('click', () => {
    saveTagOrders(true);
    $('bs-tag-toggle').checked = true;
    $('bs-checklist').hidden = true;
    s.tag_orders = true;
    renderSummary(s);
  });
}

function renderSummary(s) {
  if (s.total === 0) {
    $('bs-summary').hidden = true;
    $('bs-empty').hidden = false;
    $('bs-look').hidden = true;
    $('bs-embed-btn').addEventListener('click', () => window.open(s.embed_url, '_blank'));
    return;
  }
  let second;
  if (s.bot > 0 && s.suspect > 0) second = '<strong>' + fmt(s.bot) + '</strong> looked like ' + plural(s.bot, 'a bot', 'bots') + ' and we weren\'t sure about <strong>' + fmt(s.suspect) + '</strong>.';
  else if (s.bot > 0) second = '<strong>' + fmt(s.bot) + '</strong> looked like ' + plural(s.bot, 'a bot', 'bots') + '.';
  else if (s.suspect > 0) second = 'No clear bots, but we weren\'t sure about <strong>' + fmt(s.suspect) + '</strong>.';
  else second = 'None of them looked like bots.';
  $('bs-story').innerHTML = NAME + ' checked <strong>' + fmt(s.total) + '</strong> ' +
    plural(s.total, 'checkout or sign-up', 'checkouts and sign-ups') + '. ' + second;

  const flagged = s.bot + s.suspect;
  let sub;
  if (flagged === 0) sub = 'Nothing needed a label this week.';
  else if (s.plan !== 'pro') sub = 'They\'re listed below. Tagging them in your admin is part of Pro.';
  else if (s.tag_orders) sub = 'Each one was tagged in your admin for you. Nothing was blocked.';
  else sub = 'They\'re listed below. Tagging is off, so nothing was tagged in your admin.';
  $('bs-story-sub').textContent = sub;

  const parts = [
    { n: s.human, label: 'Real shoppers', color: 'var(--bs-human)' },
    { n: s.suspect, label: 'Not sure', color: 'var(--bs-suspect)' },
    { n: s.bot, label: 'Bots', color: 'var(--bs-bot)' },
    { n: s.unverified, label: 'Couldn\'t check', color: 'var(--bs-unknown)' },
  ];
  const pct = (n) => { const p = n / s.total * 100; return p > 0 && p < 1 ? '<1%' : Math.round(p) + '%'; };
  $('bs-bar').innerHTML = parts.filter(p => p.n > 0).map(p =>
    '<span style="flex:' + p.n + ' 1 0;background:' + p.color + '"></span>').join('');
  $('bs-bar').setAttribute('aria-label', 'Out of ' + fmt(s.total) + ': ' +
    parts.map(p => p.label.toLowerCase() + ' ' + pct(p.n)).join(', '));
  $('bs-legend').innerHTML = parts.map(p =>
    '<div><dt><span class="bs-dot" style="background:' + p.color + '"></span>' + p.label + '</dt>' +
    '<dd>' + fmt(p.n) + '<small>' + pct(p.n) + '</small></dd></div>').join('');

  renderChart(s.bots_by_day || [0, 0, 0, 0, 0, 0, 0]);

  const top = (s.top_reasons || [])[0];
  if (top && top.count >= 3) {
    $('bs-insight').innerHTML = 'Most common warning sign: <strong>' + escapeHTML(top.reason) + '</strong> (' +
      fmt(top.count) + plural(top.count, ' time', ' times') + ')';
    $('bs-insight').hidden = false;
  }
}

function renderChart(days) {
  const max = Math.max.apply(null, days.concat([1]));
  const W = 216, H = 64, slot = W / 7, bw = 16;
  const names = [];
  for (let i = 6; i >= 0; i--) {
    names.push(i === 0 ? 'Today' : new Date(Date.now() - i * 864e5).toLocaleDateString(undefined, { weekday: 'short' }));
  }
  const bars = days.map((v, i) => {
    const h = v > 0 ? Math.max(4, Math.round(v / max * (H - 4))) : 2;
    const fill = v > 0 ? 'var(--bs-bot)' : 'var(--bs-line)';
    return '<rect x="' + (i * slot + (slot - bw) / 2) + '" y="' + (H - h) + '" width="' + bw + '" height="' + h + '" rx="3" fill="' + fill + '"><title>' +
      names[i] + ': ' + v + plural(v, ' bot', ' bots') + '</title></rect>';
  }).join('');
  const desc = 'Bots per day, last 7 days: ' + names.map((n, i) => n + ' ' + days[i]).join(', ') + '.';
  $('bs-chart').innerHTML =
    '<svg viewBox="0 0 ' + W + ' ' + H + '" preserveAspectRatio="none" role="img" aria-label="' + escapeHTML(desc) + '">' + bars + '</svg>' +
    '<div class="bs-days" aria-hidden="true">' + names.map(n => '<span>' + escapeHTML(n.slice(0, 3) === 'Tod' ? 'Today' : n.slice(0, 3)) + '</span>').join('') + '</div>';
}

// ---- "Needs a look": server-paged, grouped rows ----
const list = { verdict: 'bot', days: 7, q: '', cursor: '', seq: 0, s: null, shopHost: '', uid: 0 };

function itemTitle(it) {
  if (it.type.startsWith('orders/')) return 'Order ' + (it.name || '');
  if (it.type.startsWith('customers/')) return 'Customer sign-up';
  if (it.type.startsWith('checkouts/')) return it.became_order ? 'Checkout that became an order' : 'Abandoned checkout';
  return 'Visit';
}

// Be honest about tags: Shopify can only tag orders and customers, never an abandoned checkout.
function tagState(it) {
  const s = list.s;
  if (it.type.startsWith('checkouts/')) return it.became_order ? ['', 'Tag goes on the order'] : ['', 'No order placed, so nothing to tag'];
  if (it.tagged) return ['ok', '✓ Tagged <span class="bs-tag">botsense:' + escapeHTML(it.verdict) + '</span>'];
  if (s.plan !== 'pro') return ['', 'Not tagged · Free plan'];
  if (!s.tag_orders) return ['', 'Not tagged · tagging is off'];
  return ['', 'Not tagged yet'];
}

function itemLink(it) {
  const id = it.id ? encodeURIComponent(it.id) : '';
  if (!id || !list.shopHost) return '';
  if (it.type.startsWith('orders/')) return '<a class="bs-a" target="_top" href="https://' + list.shopHost + '/admin/orders/' + id + '">View order</a>';
  if (it.type.startsWith('customers/')) return '<a class="bs-a" target="_top" href="https://' + list.shopHost + '/admin/customers/' + id + '">View customer</a>';
  return '';
}

function badge(v) {
  return v === 'bot' ? '<s-badge tone="critical">Bot</s-badge>' : '<s-badge tone="warning">Not sure</s-badge>';
}

function groupTitle(r) {
  const types = r.items.map(it => it.type.split('/')[0]);
  const same = types.every(t => t === types[0]);
  const noun = !same ? 'visits' : types[0] === 'orders' ? 'orders' : types[0] === 'customers' ? 'sign-ups' : 'checkouts';
  return r.count + ' ' + noun + ' from the same ' + (r.verdict === 'bot' ? 'bot' : 'visitor');
}

function groupState(r) {
  const taggable = r.items.filter(it => !it.type.startsWith('checkouts/'));
  if (taggable.length === 0) return ['', 'No orders placed, so nothing to tag'];
  const tagged = taggable.filter(it => it.tagged).length;
  if (tagged === taggable.length) return ['ok', '✓ All tagged'];
  if (tagged > 0) return ['', tagged + ' of ' + taggable.length + ' tagged'];
  return tagState(taggable[0]);
}

function span(ms) {
  const m = Math.max(1, Math.round(ms / 60000));
  return 'over ' + m + (m === 1 ? ' min' : ' mins');
}

function rowHTML(r) {
  const id = 'bs-x' + (++list.uid);
  const grouped = r.count > 1;
  const st = grouped ? groupState(r) : tagState(r);
  const t = relativeTime(r.at);
  const reasons = r.reasons && r.reasons.length ? r.reasons : ['Something about this visit didn\'t look like a normal shopper'];
  let toggle = '', extra = '';
  if (grouped) {
    toggle = '<button class="bs-linkbtn" aria-expanded="false" aria-controls="' + id + '" data-label="See all ' + r.count + '">See all ' + r.count + '</button>';
    extra = '<ul class="bs-sub" id="' + id + '" hidden>' + r.items.map(it =>
      '<li><span>' + escapeHTML(relativeTime(it.at).label) + '</span><span>' + escapeHTML(itemTitle(it)) +
        (it.type.startsWith('checkouts/') ? '' : ' · ' + tagState(it)[1]) + '</span>' + itemLink(it) + '</li>').join('') +
      (r.count > r.items.length ? '<li><span></span><span>…and ' + (r.count - r.items.length) + ' more</span></li>' : '') + '</ul>';
  } else if (reasons.length > 1) {
    const n = reasons.length - 1;
    toggle = '<button class="bs-linkbtn" aria-expanded="false" aria-controls="' + id + '" data-label="+' + n + ' more">+' + n + ' more</button>';
    extra = '<ul class="bs-more-list" id="' + id + '" hidden>' + reasons.slice(1).map(x => '<li>' + escapeHTML(x) + '</li>').join('') + '</ul>';
  }
  const side = grouped
    ? '<span class="bs-time" title="' + escapeHTML(t.full) + '">' + escapeHTML(t.label) + '</span><span class="bs-time">' + span(new Date(r.at) - new Date(r.since)) + '</span>'
    : '<span class="bs-time" title="' + escapeHTML(t.full) + '">' + escapeHTML(t.label) + '</span>' + itemLink(r);
  return '<li class="bs-row">' +
    '<div class="bs-row-pill">' + badge(r.verdict) + '</div>' +
    '<div class="bs-row-main">' +
      '<div class="bs-row-title"><b>' + escapeHTML(grouped ? groupTitle(r) : itemTitle(r)) + '</b><span class="bs-state ' + st[0] + '">' + st[1] + '</span></div>' +
      '<div class="bs-row-reason"><span title="' + escapeHTML(reasons[0]) + '">' + escapeHTML(reasons[0]) + '</span>' + toggle + '</div>' + extra +
    '</div>' +
    '<div class="bs-row-side">' + side + '</div>' +
  '</li>';
}

function listURL(append) {
  return '/app/api/flagged?verdict=' + list.verdict + '&days=' + list.days +
    (list.q ? '&q=' + encodeURIComponent(list.q) : '') + (append && list.cursor ? '&cursor=' + encodeURIComponent(list.cursor) : '');
}

async function loadList(append, prefetched) {
  const seq = ++list.seq;
  const ul = $('bs-list');
  if (!append) list.cursor = '';
  ul.classList.add('bs-busy');
  $('bs-show-more').loading = true;
  let page;
  try {
    const res = await (prefetched || fetch(listURL(append), { headers: await authHeaders() }));
    if (!res.ok) throw new Error(res.status);
    page = await res.json();
  } catch (e) {
    page = null;
  }
  if (seq !== list.seq) return; // a newer filter change won
  ul.classList.remove('bs-busy');
  $('bs-show-more').loading = false;
  if (!page) {
    if (!append) ul.innerHTML = '';
    listEmpty('We couldn\'t load this list.', 'Try again', () => loadList(append));
    return;
  }
  const c = page.counts || { bot: 0, suspect: 0 };
  [['bot', c.bot], ['suspect', c.suspect], ['all', c.bot + c.suspect]].forEach(([v, n]) => {
    $('bs-tab-' + v).querySelector('.bs-n').textContent = fmt(n);
  });
  const html = page.items.map(rowHTML).join('');
  if (append) ul.insertAdjacentHTML('beforeend', html); else ul.innerHTML = html;
  list.cursor = page.next_cursor || '';
  $('bs-list-foot').hidden = !list.cursor;
  $('bs-list-empty').hidden = true;
  if (!append && page.items.length === 0) {
    const range = list.days === 7 ? 'the last 7 days' : 'the last 30 days';
    if (list.q) listEmpty('No flagged order matches "' + list.q + '" in ' + range + '.');
    else if (c.bot + c.suspect === 0) listEmpty('Nothing needs a look in ' + range + '. Every checkout came from a real shopper.');
    else if (list.verdict === 'bot') listEmpty('No bots in ' + range + '.', 'See Not sure (' + fmt(c.suspect) + ')', () => setVerdict('suspect'));
    else listEmpty('Nothing in Not sure for ' + range + '.', 'See Bots (' + fmt(c.bot) + ')', () => setVerdict('bot'));
  }
}

function listEmpty(text, btnText, onClick) {
  $('bs-list-empty').hidden = false;
  $('bs-list-empty-text').textContent = text;
  const b = $('bs-list-empty-btn');
  b.hidden = !btnText;
  b.textContent = btnText || '';
  b.onclick = onClick || null;
}

function setVerdict(v) {
  list.verdict = v;
  document.querySelectorAll('.bs-tabs [role=tab]').forEach(b => b.setAttribute('aria-selected', String(b.dataset.verdict === v)));
  $('bs-list').setAttribute('aria-labelledby', 'bs-tab-' + v);
  loadList(false);
}

function initList(s, shopHost, prefetched) {
  list.s = s;
  list.shopHost = shopHost;
  document.querySelectorAll('.bs-tabs [role=tab]').forEach(b => b.addEventListener('click', () => setVerdict(b.dataset.verdict)));
  $('bs-days').addEventListener('change', (e) => { list.days = Number(e.target.value); loadList(false); });
  let debounce;
  $('bs-q').addEventListener('input', (e) => {
    clearTimeout(debounce);
    debounce = setTimeout(() => { list.q = e.target.value.trim().replace(/^#/, ''); loadList(false); }, 300);
  });
  $('bs-show-more').addEventListener('click', () => loadList(true));
  $('bs-list').addEventListener('click', (e) => {
    const b = e.target.closest('button[aria-controls]');
    if (!b) return;
    const open = b.getAttribute('aria-expanded') !== 'true';
    b.setAttribute('aria-expanded', String(open));
    $(b.getAttribute('aria-controls')).hidden = !open;
    b.textContent = open ? 'Show less' : b.dataset.label;
  });
  return loadList(false, prefetched);
}

function renderActions(s, shopHost) {
  $('bs-orders-link').href = 'https://' + shopHost + '/admin/orders';
  $('bs-customers-link').href = 'https://' + shopHost + '/admin/customers';
  $('bs-actions-plan').hidden = s.plan === 'pro';
}

function renderSettings(s) {
  const toggle = $('bs-tag-toggle');
  toggle.labelAccessibilityVisibility = 'exclusive'; // the visible title sits beside it already
  toggle.checked = !!s.tag_orders;
  // Tagging is the Pro feature; Free stores see the verdicts and an upgrade path instead.
  if (s.plan !== 'pro') {
    toggle.checked = false;
    toggle.disabled = true;
    $('bs-upgrade').hidden = false;
    $('bs-upgrade-btn').addEventListener('click', () => { window.open(s.upgrade_url, '_top'); });
  }
  toggle.addEventListener('change', (e) => {
    saveTagOrders(e.target.checked);
    s.tag_orders = e.target.checked;
    if (s.total > 0) renderSummary(s);
  });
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
  const headers = { Authorization: 'Bearer ' + token };
  // Fetch the first page of the list alongside the summary, so the page appears in one go.
  const listReq = fetch(listURL(false), { headers: headers });
  let res;
  try {
    res = await fetch('/app/api/summary', { headers: headers });
  } catch (e) {
    showError('We couldn\'t reach ' + NAME + '. Check your connection and try again.');
    return;
  }
  if (res.status === 401) { showError(); return; }
  if (!res.ok) { showError('Something went wrong on our side. Try again in a minute.'); return; }
  const s = await res.json();
  if (s.total == null) s.total = s.human + s.suspect + s.bot + s.unverified;
  let shopHost = '';
  try { shopHost = new URL(s.embed_url).host; } catch (e) {}

  renderStatus(s);
  renderChecklist(s);
  renderSummary(s);
  renderActions(s, shopHost);
  renderSettings(s);
  if (s.total > 0) await initList(s, shopHost, listReq);

  $('bs-skeleton').hidden = true;
  $('bs-content').hidden = false;
}

main();
</script>
</body>
</html>`
