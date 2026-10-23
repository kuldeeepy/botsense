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
    --bs-ink: #0A0A0A; --bs-text: #262626; --bs-muted: #737373; --bs-faint: #A3A3A3;
    --bs-line: #E5E5E5; --bs-line-2: #F0F0F0; --bs-soft: #FAFAFA; --bs-panel: #FFFFFF;
    --bs-blue: #2451B5;
    --bs-human: #16A34A; --bs-suspect: #D97706; --bs-bot: #DC2626; --bs-unknown: #A3A3A3;
    --bs-font: Inter, -apple-system, BlinkMacSystemFont, "San Francisco", "Segoe UI", Roboto, "Helvetica Neue", sans-serif;
    --bs-mono: ui-monospace, "SF Mono", SFMono-Regular, Menlo, Consolas, monospace;
  }
  body { margin: 0; font-family: var(--bs-font); color: var(--bs-text); font-size: 14px; line-height: 20px; -webkit-font-smoothing: antialiased; }
  [hidden] { display: none !important; }
  .bs-sr { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0 0 0 0); white-space: nowrap; }
  .bs-muted { color: var(--bs-muted); margin: 0; }
  .bs-mark { color: var(--bs-blue); flex-shrink: 0; }
  .bs-tag { font: 500 11px/18px var(--bs-mono); color: var(--bs-text); background: var(--bs-soft); border: 1px solid var(--bs-line); border-radius: 4px; padding: 0 5px; white-space: nowrap; }
  a.bs-a, button.bs-linkbtn { color: var(--bs-ink); text-decoration: underline; text-decoration-color: var(--bs-line); text-underline-offset: 3px; font: 500 13px/20px var(--bs-font); background: none; border: 0; padding: 0; cursor: pointer; white-space: nowrap; }
  a.bs-a:hover, button.bs-linkbtn:hover { text-decoration-color: var(--bs-ink); }
  a:focus-visible, button:focus-visible { outline: 2px solid var(--bs-blue); outline-offset: 2px; border-radius: 4px; }
  .bs-stack { display: flex; flex-direction: column; gap: 16px; }
  .bs-grid2 { display: grid; grid-template-columns: minmax(0, 1.4fr) minmax(0, 1fr); gap: 16px; }
  .bs-grid2.even { grid-template-columns: repeat(2, minmax(0, 1fr)); }

  /* panels: hairline border, a small caps header, no shadow */
  .bs-panel { background: var(--bs-panel); border: 1px solid var(--bs-line); border-radius: 8px; overflow: hidden; }
  .bs-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; min-height: 44px; padding: 0 16px; border-bottom: 1px solid var(--bs-line); }
  .bs-label { display: flex; align-items: center; gap: 8px; margin: 0; font: 500 11px/16px var(--bs-mono); letter-spacing: .06em; text-transform: uppercase; color: var(--bs-muted); }
  .bs-label svg { width: 14px; height: 14px; stroke: currentColor; fill: none; stroke-width: 1.6; stroke-linecap: round; stroke-linejoin: round; }
  .bs-body { padding: 16px; }
  .bs-note { margin: 0; padding: 12px 16px; border-top: 1px solid var(--bs-line-2); color: var(--bs-muted); font-size: 13px; }

  /* status line */
  .bs-status { display: flex; align-items: center; gap: 8px; color: var(--bs-muted); font-size: 13px; flex-wrap: wrap; }
  .bs-status strong { color: var(--bs-ink); font-weight: 600; }
  .bs-live { width: 7px; height: 7px; border-radius: 50%; background: var(--bs-human); box-shadow: 0 0 0 3px rgba(22,163,74,.14); }
  .bs-chip { font: 500 11px/18px var(--bs-mono); letter-spacing: .04em; text-transform: uppercase; color: var(--bs-muted); border: 1px solid var(--bs-line); border-radius: 4px; padding: 0 6px; background: var(--bs-panel); }

  /* stat strip */
  .bs-stats { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); margin: 0; }
  .bs-stats > div { padding: 18px 20px 20px; border-left: 1px solid var(--bs-line-2); min-width: 0; }
  .bs-stats > div:first-child { border-left: 0; }
  .bs-stats dt { display: flex; align-items: center; gap: 6px; font-size: 13px; color: var(--bs-muted); white-space: nowrap; }
  .bs-stats dd { margin: 6px 0 0; font-size: 28px; line-height: 34px; font-weight: 600; letter-spacing: -.02em; color: var(--bs-ink); font-variant-numeric: tabular-nums; }
  .bs-stats dd small { font-size: 13px; font-weight: 400; letter-spacing: 0; color: var(--bs-muted); margin-left: 6px; }
  .bs-dot { width: 7px; height: 7px; border-radius: 50%; flex-shrink: 0; display: inline-block; }

  /* bots per day */
  .bs-chart { position: relative; height: 132px; margin: 4px 0 0 28px; display: grid; grid-template-columns: repeat(7, 1fr); align-items: end; gap: 0 10px;
    background: linear-gradient(var(--bs-line-2) 1px, transparent 1px) 0 0 / 100% 50%; border-bottom: 1px solid var(--bs-line); }
  .bs-chart .bs-col { height: 100%; display: flex; align-items: flex-end; justify-content: center; }
  .bs-chart .bs-col span { width: min(28px, 100%); background: var(--bs-ink); border-radius: 2px 2px 0 0; min-height: 2px; }
  .bs-chart .bs-col.zero span { background: var(--bs-line); }
  .bs-yax { position: absolute; left: -28px; top: 0; bottom: 0; width: 22px; display: flex; flex-direction: column; justify-content: space-between; text-align: right; font: 10px/1 var(--bs-mono); color: var(--bs-faint); transform: translateY(-5px); }
  .bs-yax span:last-child { transform: translateY(5px); }
  .bs-days { display: grid; grid-template-columns: repeat(7, 1fr); gap: 0 10px; margin: 8px 0 0 28px; font: 10px/14px var(--bs-mono); letter-spacing: .04em; text-transform: uppercase; color: var(--bs-faint); text-align: center; }
  .bs-days span:last-child { color: var(--bs-ink); }

  /* top warning signs */
  .bs-reasons { list-style: none; margin: 0; padding: 4px 16px; }
  .bs-reasons li { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 16px; align-items: baseline; padding: 10px 0; border-top: 1px solid var(--bs-line-2); }
  .bs-reasons li:first-child { border-top: 0; }
  .bs-reasons b { font-weight: 400; color: var(--bs-text); }
  .bs-reasons span { font: 12px/20px var(--bs-mono); color: var(--bs-muted); font-variant-numeric: tabular-nums; }
  .bs-reasons-empty { padding: 24px 16px; color: var(--bs-muted); margin: 0; }

  /* empty state + checklist */
  .bs-steps { list-style: none; margin: 0; padding: 0; }
  .bs-steps li { display: grid; grid-template-columns: 22px 1fr auto; gap: 14px; align-items: center; padding: 14px 16px; border-top: 1px solid var(--bs-line-2); }
  .bs-steps li:first-child { border-top: 0; }
  .bs-num { width: 22px; height: 22px; border-radius: 50%; border: 1px solid var(--bs-line); display: grid; place-items: center; font: 500 11px/1 var(--bs-mono); color: var(--bs-muted); }
  .bs-num.done { border-color: var(--bs-ink); background: var(--bs-ink); color: #fff; }
  .bs-step-title { font-weight: 500; color: var(--bs-ink); }
  .bs-step-title.done { color: var(--bs-muted); font-weight: 400; }
  .bs-intro { padding: 20px 16px 16px; border-bottom: 1px solid var(--bs-line-2); }
  .bs-intro h2 { font-size: 16px; line-height: 24px; font-weight: 600; color: var(--bs-ink); margin: 0 0 4px; letter-spacing: -.01em; }
  .bs-x { background: none; border: 0; color: var(--bs-muted); width: 28px; height: 28px; border-radius: 6px; cursor: pointer; font-size: 18px; line-height: 1; margin-right: -6px; }
  .bs-x:hover { background: var(--bs-soft); color: var(--bs-ink); }

  /* needs a look: underline tabs + filters in the header, then a table */
  .bs-look-head { align-items: stretch; flex-wrap: wrap; padding-right: 12px; }
  .bs-tabs { display: flex; gap: 20px; }
  .bs-tabs button { font: 500 13px/20px var(--bs-font); color: var(--bs-muted); background: none; border: 0; padding: 12px 0 11px; margin-bottom: -1px; border-bottom: 1px solid transparent; cursor: pointer; white-space: nowrap; display: flex; align-items: center; gap: 6px; }
  .bs-tabs button:hover { color: var(--bs-ink); }
  .bs-tabs button[aria-selected="true"] { color: var(--bs-ink); border-bottom-color: var(--bs-ink); }
  .bs-tabs .bs-n { font: 500 11px/16px var(--bs-mono); color: var(--bs-muted); background: var(--bs-soft); border: 1px solid var(--bs-line); border-radius: 4px; padding: 0 5px; }
  .bs-filters { display: flex; gap: 8px; align-items: center; padding: 6px 0; }
  .bs-filters select, .bs-filters input { font: 13px/20px var(--bs-font); color: var(--bs-text); height: 30px; box-sizing: border-box; border: 1px solid var(--bs-line); border-radius: 6px; background: var(--bs-panel); padding: 0 10px; }
  .bs-filters select:hover, .bs-filters input:hover { border-color: #D4D4D4; }
  .bs-filters input { width: 180px; padding-left: 30px; background: var(--bs-panel) url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='14' height='14' fill='none' stroke='%23A3A3A3' stroke-width='1.6' stroke-linecap='round'%3E%3Ccircle cx='6' cy='6' r='4.5'/%3E%3Cpath d='M9.5 9.5 13 13'/%3E%3C/svg%3E") no-repeat 10px center; }
  .bs-filters select:focus-visible, .bs-filters input:focus-visible { outline: 2px solid var(--bs-blue); outline-offset: 1px; }
  .bs-cols { display: grid; grid-template-columns: 104px minmax(0, 1fr) 200px 96px; gap: 16px; }
  .bs-thead { padding: 8px 16px; background: var(--bs-soft); border-bottom: 1px solid var(--bs-line); font: 500 11px/16px var(--bs-mono); letter-spacing: .06em; text-transform: uppercase; color: var(--bs-faint); }
  .bs-thead span:last-child { text-align: right; }
  .bs-list { list-style: none; margin: 0; padding: 0; }
  .bs-row { padding: 12px 16px; border-top: 1px solid var(--bs-line-2); align-items: start; }
  .bs-row:first-child { border-top: 0; }
  .bs-row:hover { background: var(--bs-soft); }
  .bs-verdict { display: flex; align-items: center; gap: 8px; font-weight: 500; color: var(--bs-ink); white-space: nowrap; }
  .bs-row-title { font-weight: 500; color: var(--bs-ink); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .bs-row-reason { display: flex; gap: 10px; align-items: baseline; margin-top: 2px; min-width: 0; color: var(--bs-muted); font-size: 13px; }
  .bs-row-reason > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; }
  .bs-row-reason button { flex-shrink: 0; font-size: 12px; color: var(--bs-muted); }
  .bs-state { font-size: 13px; color: var(--bs-muted); display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
  .bs-state.ok { color: var(--bs-ink); }
  .bs-more-list { margin: 8px 0 0; padding: 0; list-style: none; color: var(--bs-muted); font-size: 13px; }
  .bs-more-list li { padding: 2px 0 2px 12px; border-left: 1px solid var(--bs-line); margin-top: 2px; }
  .bs-sub { list-style: none; margin: 8px 0 0; padding: 0; border-left: 1px solid var(--bs-line); }
  .bs-sub li { display: grid; grid-template-columns: 92px minmax(0, 1fr) auto; gap: 12px; padding: 3px 0 3px 12px; font-size: 13px; color: var(--bs-muted); white-space: nowrap; }
  .bs-sub li span:first-child { font: 12px/20px var(--bs-mono); }
  .bs-sub li span:nth-child(2) { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--bs-text); }
  .bs-row-side { text-align: right; display: flex; flex-direction: column; align-items: flex-end; gap: 2px; white-space: nowrap; }
  .bs-time { color: var(--bs-muted); font-size: 13px; }
  .bs-time + .bs-time { font-size: 12px; color: var(--bs-faint); }
  .bs-list-foot { display: flex; align-items: center; justify-content: center; border-top: 1px solid var(--bs-line-2); padding: 12px; }
  .bs-list.bs-busy { opacity: .5; transition: opacity .15s; }
  .bs-allclear { display: flex; gap: 10px; align-items: center; justify-content: center; color: var(--bs-muted); padding: 40px 16px; flex-wrap: wrap; text-align: center; }
  .bs-allclear .bs-ok { width: 22px; height: 22px; border-radius: 50%; border: 1px solid var(--bs-line); color: var(--bs-human); display: grid; place-items: center; font-size: 12px; flex-shrink: 0; }

  /* rows inside smaller panels */
  .bs-rows { list-style: none; margin: 0; padding: 0; }
  .bs-rows > li { padding: 14px 16px; border-top: 1px solid var(--bs-line-2); display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 4px 16px; align-items: start; }
  .bs-rows > li:first-child { border-top: 0; }
  .bs-rows h3 { margin: 0; font-size: 14px; line-height: 20px; font-weight: 500; color: var(--bs-ink); }
  .bs-rows p { margin: 2px 0 0; color: var(--bs-muted); font-size: 13px; }
  .bs-defs > li { grid-template-columns: 124px minmax(0, 1fr); }
  .bs-defs dt, .bs-defs .bs-def { display: flex; align-items: center; gap: 8px; font-weight: 500; color: var(--bs-ink); }
  .bs-defs p { margin: 0; }

  /* settings */
  .bs-setting { display: grid; grid-template-columns: 1fr auto; gap: 24px; align-items: center; padding: 16px; }
  .bs-setting-title { font-weight: 500; color: var(--bs-ink); margin: 0 0 2px; }
  .bs-setting .bs-muted { font-size: 13px; }
  .bs-upgrade { margin: 0 16px 16px; padding: 12px 14px; border: 1px solid var(--bs-line); border-radius: 6px; background: var(--bs-soft); display: flex; align-items: center; justify-content: space-between; gap: 16px; font-size: 13px; }
  .bs-upgrade p { margin: 0; }
  .bs-upgrade strong { color: var(--bs-ink); font-weight: 500; }
  .bs-foot { display: flex; align-items: center; justify-content: center; gap: 8px; color: var(--bs-faint); font-size: 12px; padding: 8px 0 24px; text-align: center; }

  /* loading skeleton + error */
  .bs-sk { background: linear-gradient(90deg, #F0F0F0 0%, #F7F7F7 50%, #F0F0F0 100%); background-size: 200% 100%; border-radius: 4px; animation: bs-shimmer 1.4s ease-in-out infinite; }
  @keyframes bs-shimmer { from { background-position: 100% 0; } to { background-position: -100% 0; } }
  @media (prefers-reduced-motion: reduce) { .bs-sk { animation: none; } }
  .bs-loading-line { display: flex; align-items: center; justify-content: center; gap: 8px; color: var(--bs-muted); font-size: 13px; padding: 12px; border-top: 1px solid var(--bs-line-2); }
  .bs-center { min-height: 100vh; min-height: 100dvh; display: flex; align-items: center; justify-content: center; padding: 24px 16px; box-sizing: border-box; }
  .bs-center-box { max-width: 360px; text-align: center; display: flex; flex-direction: column; align-items: center; gap: 8px; }
  .bs-center-box h1 { font-size: 16px; line-height: 24px; font-weight: 600; color: var(--bs-ink); margin: 8px 0 0; }

  @media (max-width: 900px) {
    .bs-grid2, .bs-grid2.even { grid-template-columns: 1fr; }
    .bs-stats { grid-template-columns: repeat(3, minmax(0, 1fr)); }
    .bs-stats > div:nth-child(4) { border-left: 0; }
    .bs-stats > div:nth-child(n+4) { border-top: 1px solid var(--bs-line-2); }
  }
  @media (max-width: 720px) {
    .bs-status, .bs-foot { padding-left: 16px; padding-right: 16px; }
    .bs-panel { border-radius: 0; border-left: 0; border-right: 0; }
    .bs-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .bs-stats > div { border-left: 0; border-top: 1px solid var(--bs-line-2); }
    .bs-stats > div:first-child { grid-column: 1 / -1; border-top: 0; }
    .bs-stats > div:nth-child(odd):not(:first-child) { border-left: 1px solid var(--bs-line-2); }
    .bs-thead { display: none; }
    .bs-cols.bs-row { grid-template-columns: minmax(0, 1fr) auto; gap: 4px 12px; }
    .bs-row .bs-verdict { grid-column: 1; }
    .bs-row .bs-row-side { grid-column: 2; grid-row: 1; }
    .bs-row .bs-row-main, .bs-row .bs-state { grid-column: 1 / -1; }
    .bs-row-title { white-space: normal; }
    .bs-row-reason { flex-wrap: wrap; gap: 2px 8px; }
    .bs-row-reason > span { white-space: normal; flex-basis: 100%; }
    .bs-look-head { flex-direction: column; align-items: stretch; padding-right: 16px; }
    .bs-filters { padding: 0 0 10px; }
    .bs-filters input { flex: 1; width: auto; min-width: 0; }
    .bs-sub li { grid-template-columns: minmax(0, 1fr) auto; }
    .bs-sub li span:first-child { grid-column: 1 / -1; }
    .bs-setting { grid-template-columns: 1fr; gap: 12px; }
    .bs-steps li { grid-template-columns: 22px 1fr; }
    .bs-steps li > :last-child:not(:nth-child(2)) { grid-column: 2; justify-self: start; }
    .bs-upgrade { flex-direction: column; align-items: flex-start; }
    .bs-defs > li { grid-template-columns: 1fr; }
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
    <div class="bs-sk" style="height:16px;width:240px"></div>
    <div class="bs-panel">
      <div class="bs-stats">
        <div><div class="bs-sk" style="height:12px;width:60%"></div><div class="bs-sk" style="height:28px;width:45%;margin-top:10px"></div></div>
        <div><div class="bs-sk" style="height:12px;width:60%"></div><div class="bs-sk" style="height:28px;width:45%;margin-top:10px"></div></div>
        <div><div class="bs-sk" style="height:12px;width:60%"></div><div class="bs-sk" style="height:28px;width:45%;margin-top:10px"></div></div>
        <div><div class="bs-sk" style="height:12px;width:60%"></div><div class="bs-sk" style="height:28px;width:45%;margin-top:10px"></div></div>
        <div><div class="bs-sk" style="height:12px;width:60%"></div><div class="bs-sk" style="height:28px;width:45%;margin-top:10px"></div></div>
      </div>
      <div class="bs-loading-line" role="status">
        <s-spinner size="base" accessibility-label="Loading"></s-spinner>
        <span>Checking your store…</span>
      </div>
    </div>
    <div class="bs-panel">
      <div class="bs-head"><div class="bs-sk" style="height:12px;width:120px"></div></div>
      <div class="bs-body">
        <div class="bs-sk" style="height:36px"></div>
        <div class="bs-sk" style="height:36px;margin-top:12px"></div>
        <div class="bs-sk" style="height:36px;margin-top:12px"></div>
      </div>
    </div>
  </div>

  <div id="bs-content" class="bs-stack" hidden>

    <div id="bs-status" class="bs-status" hidden>
      <span class="bs-live" aria-hidden="true"></span>
      <strong><span data-name></span> is on</strong>
      <span aria-hidden="true">·</span>
      <span id="bs-status-last"></span>
      <span id="bs-status-plan" class="bs-chip" hidden>Free plan</span>
      <span id="bs-status-probe" class="bs-chip" hidden>Script not running</span>
    </div>

    <div id="bs-checklist" class="bs-panel" hidden>
      <div class="bs-head">
        <p class="bs-label"><svg viewBox="0 0 16 16"><path d="M3 8.5 6.5 12 13 4.5"/></svg>Finish setting up · 1 of 2 done</p>
        <button class="bs-x" id="bs-check-dismiss" aria-label="Hide setup steps">×</button>
      </div>
      <ol class="bs-steps">
        <li><span class="bs-num done" aria-hidden="true">✓</span><span class="bs-step-title done">App embed is on. Checks are coming in.</span></li>
        <li>
          <span class="bs-num" aria-hidden="true">2</span>
          <div><div class="bs-step-title">Turn on tags</div><p class="bs-muted">Flagged orders and customers get a tag, so you can filter them out in one click.</p></div>
          <s-button id="bs-check-tag-btn" variant="primary">Turn on</s-button>
        </li>
      </ol>
    </div>

    <!-- Summary: five numbers, one plain line under them. -->
    <section id="bs-summary" class="bs-panel" aria-label="Last 7 days">
      <dl class="bs-stats" id="bs-legend"></dl>
      <p class="bs-note" id="bs-story-sub"></p>
    </section>

    <div id="bs-trends" class="bs-grid2">
      <section class="bs-panel" aria-labelledby="bs-chart-label">
        <div class="bs-head"><p class="bs-label" id="bs-chart-label"><svg viewBox="0 0 16 16"><path d="M2.5 13.5h11M4.5 11V8M8 11V4.5M11.5 11V6.5"/></svg>Bots per day</p><span class="bs-chip">7 days</span></div>
        <div class="bs-body" id="bs-chart"></div>
      </section>
      <section class="bs-panel" aria-labelledby="bs-reasons-label">
        <div class="bs-head"><p class="bs-label" id="bs-reasons-label"><svg viewBox="0 0 16 16"><path d="M8 2.5 14 13H2Z"/><path d="M8 6.5v3M8 11.3v.2"/></svg>Top warning signs</p></div>
        <ul class="bs-reasons" id="bs-reasons"></ul>
      </section>
    </div>

    <!-- Empty: what will appear here, and the one thing to do. -->
    <section id="bs-empty" class="bs-panel" hidden aria-labelledby="bs-empty-title">
      <div class="bs-intro">
        <h2 id="bs-empty-title">No checkouts checked yet</h2>
        <p class="bs-muted">Once <span data-name></span> is switched on in your theme, every checkout, order and sign-up gets checked. This page then shows how many were real shoppers, how many were bots, and which ones need a look.</p>
      </div>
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
    </section>

    <section id="bs-look" class="bs-panel" aria-label="Needs a look">
      <div class="bs-head bs-look-head">
        <div class="bs-tabs" role="tablist" aria-label="Which items to show">
          <button role="tab" id="bs-tab-bot" data-verdict="bot" aria-selected="true" aria-controls="bs-list">Bots<span class="bs-n"></span></button>
          <button role="tab" id="bs-tab-suspect" data-verdict="suspect" aria-selected="false" aria-controls="bs-list">Not sure<span class="bs-n"></span></button>
          <button role="tab" id="bs-tab-all" data-verdict="all" aria-selected="false" aria-controls="bs-list">All flagged<span class="bs-n"></span></button>
        </div>
        <div class="bs-filters">
          <label class="bs-sr" for="bs-q">Find an order by number</label>
          <input id="bs-q" type="search" inputmode="numeric" placeholder="Order number" autocomplete="off">
          <label class="bs-sr" for="bs-days">Time range</label>
          <select id="bs-days"><option value="7">Last 7 days</option><option value="30">Last 30 days</option></select>
        </div>
      </div>
      <div class="bs-cols bs-thead" aria-hidden="true"><span>Label</span><span>What happened</span><span>Tag in your admin</span><span>When</span></div>
      <ul class="bs-list" id="bs-list" role="tabpanel" aria-labelledby="bs-tab-bot"></ul>
      <div class="bs-allclear" id="bs-list-empty" role="status" hidden>
        <span class="bs-ok" aria-hidden="true">✓</span>
        <span id="bs-list-empty-text"></span>
        <button class="bs-linkbtn" id="bs-list-empty-btn" hidden></button>
      </div>
      <div class="bs-list-foot" id="bs-list-foot" hidden>
        <s-button id="bs-show-more" variant="secondary">Show more</s-button>
      </div>
    </section>

    <section class="bs-panel" aria-labelledby="bs-settings-label">
      <div class="bs-head"><p class="bs-label" id="bs-settings-label"><svg viewBox="0 0 16 16"><path d="M2.5 5h7M12.5 5h1M2.5 11h1M6.5 11h7"/><circle cx="11" cy="5" r="1.5"/><circle cx="5" cy="11" r="1.5"/></svg>Settings</p></div>
      <div class="bs-setting">
        <div>
          <p class="bs-setting-title">Tag flagged orders and customers</p>
          <p class="bs-muted">Adds <span class="bs-tag">botsense:bot</span> or <span class="bs-tag">botsense:suspect</span> in your admin. It never changes a price, cancels or refunds anything. You decide what happens.</p>
        </div>
        <s-switch id="bs-tag-toggle" label="Tag flagged orders and customers" label-accessibility-visibility="exclusive"></s-switch>
      </div>
    </section>

    <section class="bs-panel" aria-labelledby="bs-prev-label">
      <div class="bs-head"><p class="bs-label" id="bs-prev-label">Prevention (Pro)</p></div>
      <div class="bs-setting">
        <div>
          <p class="bs-setting-title">What to do about clear-proof bots</p>
          <p class="bs-muted">Only orders with hard proof (a remote-controlled browser, for example) are ever held or blocked. Tags and labels stay free.</p>
        </div>
        <select id="bs-mode" aria-label="Prevention mode">
          <option value="label">Label only</option>
          <option value="hold">Hold fulfilment</option>
          <option value="block">Hold and block checkout</option>
        </select>
      </div>
      <div class="bs-setting">
        <div>
          <p class="bs-setting-title">Shadow mode</p>
          <p class="bs-muted">While on, nothing is held or blocked. We only list below what we would have done. If a hold is ever wrong, release it from the order's fulfilment section in your Shopify admin.</p>
        </div>
        <s-switch id="bs-shadow-toggle" label="Shadow mode" label-accessibility-visibility="exclusive"></s-switch>
      </div>
      <p class="bs-note" id="bs-prev-error" role="alert" hidden></p>
      <div id="bs-upgrade" class="bs-upgrade" hidden>
        <p><strong>Prevention is part of Pro.</strong> <span class="bs-muted">Free keeps every label, tag and the dashboard.</span></p>
        <s-button id="bs-upgrade-btn" variant="primary">See Pro plan</s-button>
      </div>
      <ul class="bs-rows" id="bs-decisions"></ul>
    </section>

    <div class="bs-grid2 even">
      <section class="bs-panel" aria-labelledby="bs-use-label">
        <div class="bs-head"><p class="bs-label" id="bs-use-label"><svg viewBox="0 0 16 16"><path d="M8.5 2.5h5v5l-6 6-5-5Z"/><circle cx="11" cy="5" r=".8"/></svg>Using the tags</p></div>
        <ul class="bs-rows">
          <li>
            <div><h3>Hold bot orders before you ship</h3><p>Filter orders by <span class="bs-tag">botsense:bot</span>, or let Shopify Flow hold fulfilment when the tag is added.</p></div>
            <a class="bs-a" id="bs-orders-link" target="_top" href="#">Orders →</a>
          </li>
          <li>
            <div><h3>Keep fake sign-ups out of your emails</h3><p>Leave out customers tagged <span class="bs-tag">botsense:bot</span> when you send. Fewer fake contacts, lower email bills.</p></div>
            <a class="bs-a" id="bs-customers-link" target="_top" href="#">Customers →</a>
          </li>
          <li>
            <div><h3>Check the "not sure" ones by hand</h3><p><span class="bs-tag">botsense:suspect</span> means one warning sign, not proof. Glance at the order before you cancel anything.</p></div>
          </li>
        </ul>
        <p class="bs-note" id="bs-actions-plan" hidden>Tags are added automatically on the Pro plan.</p>
      </section>
      <section class="bs-panel" aria-labelledby="bs-defs-label">
        <div class="bs-head"><p class="bs-label" id="bs-defs-label"><svg viewBox="0 0 16 16"><circle cx="8" cy="8" r="5.5"/><path d="M8 7.5v3.5M8 5v.2"/></svg>What the labels mean</p></div>
        <ul class="bs-rows bs-defs">
          <li><span class="bs-def"><span class="bs-dot" style="background:var(--bs-human)"></span>Real shopper</span><p class="bs-muted">Browsed, moved and clicked like a person.</p></li>
          <li><span class="bs-def"><span class="bs-dot" style="background:var(--bs-suspect)"></span>Not sure</span><p class="bs-muted">One warning sign. Not enough to call it a bot, so worth a quick look.</p></li>
          <li><span class="bs-def"><span class="bs-dot" style="background:var(--bs-bot)"></span>Bot</span><p class="bs-muted">Clear proof, like a browser driven by software, or two warning signs at once.</p></li>
          <li><span class="bs-def"><span class="bs-dot" style="background:var(--bs-unknown)"></span>Couldn't check</span><p class="bs-muted">For example, someone followed a link straight to checkout. Never counted against them.</p></li>
        </ul>
      </section>
    </div>

    <div class="bs-foot">
      <svg class="bs-mark" width="14" height="14" aria-hidden="true"><use href="#bs-mark"/></svg>
      <span><span data-name></span> labels for free. Holding and blocking are Pro, off until you turn off shadow mode, and never touch a shopper without hard proof.</span>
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

async function saveSettings(body) {
  return fetch('/app/api/settings', {
    method: 'POST',
    headers: Object.assign({ 'Content-Type': 'application/json' }, await authHeaders()),
    body: JSON.stringify(body),
  });
}
const saveTagOrders = (on) => saveSettings({ tag_orders: on });

function renderStatus(s) {
  if (s.total === 0) return;
  $('bs-status').hidden = false;
  $('bs-status-last').textContent = s.last_at ? 'last check ' + relativeTime(s.last_at).label : 'checking every checkout';
  $('bs-status-plan').hidden = s.plan === 'pro';
  $('bs-status-probe').hidden = s.probe_running !== false;
}

function renderChecklist(s) {
  // Embed pending is handled by the empty state; this card only covers Pro stores with tagging off.
  let dismissed = false;
  try { dismissed = localStorage.getItem('bs-checklist-dismissed') === '1'; } catch (e) {}
  const show = s.total > 0 && !s.tag_orders && !dismissed;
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
    $('bs-trends').hidden = true;
    $('bs-empty').hidden = false;
    $('bs-look').hidden = true;
    $('bs-embed-btn').addEventListener('click', () => window.open(s.embed_url, '_blank'));
    return;
  }
  const flagged = s.bot + s.suspect;
  let sub;
  if (flagged === 0) sub = 'Last 7 days. Nothing needed a label.';
  else if (s.tag_orders) sub = 'Last 7 days. Flagged orders and sign-ups were tagged in your admin.' + (s.mode === 'label' || s.shadow ? ' Nothing was blocked.' : '');
  else sub = 'Last 7 days. Tagging is off, so nothing was tagged in your admin.' + (s.mode === 'label' || s.shadow ? ' Nothing was blocked.' : '');
  if (s.probe_running === false) sub += ' Heads up: our script has not run on your storefront in 24 hours (is the app embed switched on?), so checkouts without a visit cannot be checked and are not flagged.';
  $('bs-story-sub').textContent = sub;

  const pct = (n) => { const p = n / s.total * 100; return p > 0 && p < 1 ? '<1%' : Math.round(p) + '%'; };
  const parts = [
    { n: s.total, label: 'Checked' },
    { n: s.bot, label: 'Bots', color: 'var(--bs-bot)' },
    { n: s.suspect, label: 'Not sure', color: 'var(--bs-suspect)' },
    { n: s.human, label: 'Real shoppers', color: 'var(--bs-human)' },
    { n: s.unverified, label: 'Couldn\'t check', color: 'var(--bs-unknown)' },
  ];
  $('bs-legend').innerHTML = parts.map((p, i) =>
    '<div><dt>' + (p.color ? '<span class="bs-dot" style="background:' + p.color + '"></span>' : '') + p.label + '</dt>' +
    '<dd>' + fmt(p.n) + (i ? '<small>' + pct(p.n) + '</small>' : '') + '</dd></div>').join('');

  renderChart(s.bots_by_day || [0, 0, 0, 0, 0, 0, 0]);

  const reasons = (s.top_reasons || []).slice(0, 4);
  $('bs-reasons').innerHTML = reasons.length
    ? reasons.map(r => '<li><b>' + escapeHTML(r.reason) + '</b><span>' + fmt(r.count) + '×</span></li>').join('')
    : '<li class="bs-reasons-empty">No warning signs this week.</li>';
}

function renderChart(days) {
  const max = Math.max.apply(null, days.concat([1]));
  const top = max <= 4 ? max : Math.ceil(max / 2) * 2; // even top so the midline is a whole number
  const names = [];
  for (let i = 6; i >= 0; i--) {
    names.push(i === 0 ? 'Today' : new Date(Date.now() - i * 864e5).toLocaleDateString(undefined, { weekday: 'short' }));
  }
  const desc = 'Bots per day, last 7 days: ' + names.map((n, i) => n + ' ' + days[i]).join(', ') + '.';
  $('bs-chart').innerHTML =
    '<div class="bs-chart" role="img" aria-label="' + escapeHTML(desc) + '">' +
      '<div class="bs-yax" aria-hidden="true"><span>' + top + '</span><span>' + (top % 2 ? '' : top / 2) + '</span><span>0</span></div>' +
      days.map((v, i) => '<div class="bs-col' + (v ? '' : ' zero') + '" title="' + escapeHTML(names[i] + ': ' + v + plural(v, ' bot', ' bots')) + '">' +
        '<span style="height:' + (v ? Math.max(3, v / top * 100) : 0) + '%"></span></div>').join('') +
    '</div>' +
    '<div class="bs-days" aria-hidden="true">' + names.map(n => '<span>' + escapeHTML(n === 'Today' ? 'Today' : n.slice(0, 3)) + '</span>').join('') + '</div>';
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
  if (it.type.startsWith('checkouts/')) return it.became_order ? ['', 'Tagged on the order'] : ['', 'No order, nothing to tag'];
  if (it.tagged) return ['ok', '<span class="bs-tag">botsense:' + escapeHTML(it.verdict) + '</span>'];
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
  return v === 'bot' ? '<span class="bs-verdict"><span class="bs-dot" style="background:var(--bs-bot)"></span>Bot</span>'
    : '<span class="bs-verdict"><span class="bs-dot" style="background:var(--bs-suspect)"></span>Not sure</span>';
}

function groupTitle(r) {
  const types = r.items.map(it => it.type.split('/')[0]);
  const same = types.every(t => t === types[0]);
  const noun = !same ? 'visits' : types[0] === 'orders' ? 'orders' : types[0] === 'customers' ? 'sign-ups' : 'checkouts';
  return r.count + ' ' + noun + ' from the same ' + (r.verdict === 'bot' ? 'bot' : 'visitor');
}

function groupState(r) {
  const taggable = r.items.filter(it => !it.type.startsWith('checkouts/'));
  if (taggable.length === 0) return ['', 'No orders, nothing to tag'];
  const tagged = taggable.filter(it => it.tagged).length;
  if (tagged === taggable.length) return ['ok', 'All tagged <span class="bs-tag">botsense:' + escapeHTML(r.verdict) + '</span>'];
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
  return '<li class="bs-row bs-cols">' +
    badge(r.verdict) +
    '<div class="bs-row-main">' +
      '<div class="bs-row-title">' + escapeHTML(grouped ? groupTitle(r) : itemTitle(r)) + '</div>' +
      '<div class="bs-row-reason"><span title="' + escapeHTML(reasons[0]) + '">' + escapeHTML(reasons[0]) + '</span>' + toggle + '</div>' + extra +
    '</div>' +
    '<div class="bs-state ' + st[0] + '">' + st[1] + '</div>' +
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
  $('bs-actions-plan').hidden = true;
}

function renderSettings(s) {
  const toggle = $('bs-tag-toggle');
  toggle.labelAccessibilityVisibility = 'exclusive'; // the visible title sits beside it already
  toggle.checked = !!s.tag_orders;
  toggle.addEventListener('change', (e) => {
    saveTagOrders(e.target.checked);
    s.tag_orders = e.target.checked;
    if (s.total > 0) renderSummary(s);
  });
}

const DECISION_TEXT = {
  would_hold: 'Would have held fulfilment', held: 'Held fulfilment (release it in the order\'s fulfilment section)',
  hold_failed: 'Tried to hold fulfilment but could not', would_block: 'Would have blocked checkout',
};

function renderPrevention(s) {
  const mode = $('bs-mode'), shadow = $('bs-shadow-toggle'), err = $('bs-prev-error');
  mode.value = s.mode || 'label';
  shadow.checked = s.shadow !== false;
  const pro = s.plan === 'pro';
  mode.disabled = !pro;
  shadow.disabled = !pro;
  $('bs-upgrade').hidden = pro;
  if (!pro) $('bs-upgrade-btn').addEventListener('click', () => { window.open(s.upgrade_url, '_top'); });
  const save = async (body, revert) => {
    err.hidden = true;
    let res;
    try { res = await saveSettings(body); } catch (e) { res = { ok: false }; }
    if (!res.ok) {
      let msg = 'Could not save. Try again.';
      try { msg = (await res.json()).error || msg; } catch (e) {}
      err.textContent = msg; err.hidden = false; revert();
    }
  };
  mode.addEventListener('change', () => save({ mode: mode.value }, () => { mode.value = s.mode || 'label'; }));
  shadow.addEventListener('change', () => save({ shadow: shadow.checked }, () => { shadow.checked = s.shadow !== false; }));
  const ul = $('bs-decisions');
  ul.innerHTML = (s.decisions || []).map(d =>
    '<li><div><h3>' + escapeHTML(DECISION_TEXT[d.action] || d.action) + (d.name ? ' \u00b7 order ' + escapeHTML(d.name) : '') + '</h3><p>' +
    escapeHTML(d.reason || '') + ' \u00b7 ' + escapeHTML(relativeTime(d.at).label) + '</p></div></li>').join('');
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
  renderPrevention(s);
  if (s.total > 0) await initList(s, shopHost, listReq);

  $('bs-skeleton').hidden = true;
  $('bs-content').hidden = false;
}

main();
</script>
</body>
</html>`
