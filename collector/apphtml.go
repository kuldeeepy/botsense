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
  :root { --ink: #303030; --mute: #616161; --line: #e3e3e3; --line-soft: #e8e8e8; --ring: #005bd3; }
  .bs-why { display: block; min-width: 22ch; }
  .bs-when { display: block; text-align: right; white-space: nowrap; font-variant-numeric: tabular-nums; }
  .bs-center { min-height: 100vh; display: flex; align-items: center; justify-content: center; padding: 24px 16px; box-sizing: border-box; text-align: center; }
  .bs-errcard { max-width: 560px; margin: 48px auto 0; padding: 32px 24px; border: 1px solid var(--line); border-radius: 12px; background: #fff; box-sizing: border-box; text-align: center; }
  @media (max-width: 600px) { .bs-why { min-width: 0; } }

  /* tabs */
  .bs-tabs { position: relative; display: flex; gap: 4px; border-bottom: 1px solid var(--line); margin-bottom: 16px; }
  .bs-tab { background: none; border: 0; padding: 10px 12px; font: inherit; font-size: 14px; line-height: 20px; font-weight: 550; color: var(--mute); cursor: pointer; border-radius: 8px 8px 0 0; transition: color 120ms ease, background 120ms ease; }
  .bs-tab:hover { color: var(--ink); background: #f7f7f7; }
  .bs-tab[aria-selected="true"] { color: var(--ink); }
  .bs-tab:focus-visible { outline: 3px solid var(--ring); outline-offset: -3px; }
  .bs-ink { position: absolute; left: 0; bottom: -1px; height: 2px; width: 0; background: var(--ink); transition: transform 150ms ease, width 150ms ease; }
  .bs-view { display: flex; flex-direction: column; gap: 16px; }

  .bs-ghost { display: flex; align-items: center; justify-content: center; gap: 6px; width: 100%; min-height: 44px; background: #fff; border: 0; border-top: 1px solid var(--line); border-radius: 0 0 12px 12px; font: inherit; font-size: 13px; font-weight: 550; color: var(--mute); cursor: pointer; transition: background 120ms ease, color 120ms ease; }
  .bs-ghost:hover { background: #fafafa; color: var(--ink); }
  .bs-ghost:focus-visible { outline: 3px solid var(--ring); outline-offset: -3px; }
  .bs-ghost svg, .bs-linkbtn svg { width: 12px; height: 12px; stroke: currentColor; fill: none; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round; transition: transform 120ms ease; }
  .bs-ghost.open svg { transform: rotate(180deg); }
  .bs-ext { display: inline-block; width: 12px; height: 12px; margin-left: 4px; vertical-align: -1px; stroke: var(--mute); fill: none; stroke-width: 1.6; stroke-linecap: round; stroke-linejoin: round; opacity: 0; transition: opacity 120ms ease; }
  s-table-cell:hover .bs-ext, s-table-cell:focus-within .bs-ext { opacity: 1; }
  .bs-empty { display: flex; flex-direction: column; align-items: center; text-align: center; gap: 4px; padding: 32px 16px 40px; }
  .bs-empty svg { width: 28px; height: 28px; stroke: #008060; fill: none; stroke-width: 1.5; stroke-linecap: round; stroke-linejoin: round; margin-bottom: 8px; }
  .bs-empty strong { font-size: 14px; line-height: 20px; font-weight: 600; color: var(--ink); }
  .bs-empty span { font-size: 13px; line-height: 20px; color: var(--mute); }

  /* hero */
  .bs-hero-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 16px; flex-wrap: wrap; }
  .bs-hero h2 { margin: 0; font-size: 22px; line-height: 28px; font-weight: 700; color: var(--ink); letter-spacing: -.01em; }
  .bs-sub { margin: 4px 0 0; font-size: 13px; line-height: 20px; color: var(--mute); }
  .bs-status { display: flex; align-items: center; gap: 12px; min-height: 22px; }
  .bs-on { display: inline-flex; align-items: center; gap: 6px; font-size: 13px; line-height: 20px; color: var(--ink); }
  .bs-dot { width: 8px; height: 8px; border-radius: 50%; flex-shrink: 0; }
  .bs-on .bs-dot { background: #008060; }
  .bs-on.off .bs-dot { background: #8a8a8a; }
  .bs-linkbtn { background: none; border: 0; padding: 0; margin: 0; font: inherit; font-size: 13px; line-height: 20px; color: var(--mute); text-decoration: underline; text-underline-offset: 3px; cursor: pointer; border-radius: 4px; }
  .bs-linkbtn:hover { color: var(--ink); }
  .bs-linkbtn:focus-visible { outline: 3px solid var(--ring); outline-offset: 2px; }
  .bs-tiles { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; margin-top: 16px; }
  @media (max-width: 899px) { .bs-tiles { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
  @media (max-width: 519px) { .bs-tiles { grid-template-columns: 1fr; } }
  .bs-tile { border: 1px solid var(--line-soft); border-radius: 12px; padding: 16px; min-width: 0; background: #fff; transition: box-shadow 120ms ease; }
  .bs-tile:hover { box-shadow: 0 1px 3px rgba(0,0,0,.08); }
  .bs-lbl { display: flex; align-items: center; gap: 8px; font-size: 13px; line-height: 20px; color: var(--mute); }
  .bs-num { margin-top: 8px; font-size: 36px; line-height: 1.1; font-weight: 700; letter-spacing: -.01em; color: var(--ink); font-variant-numeric: tabular-nums; }
  .bs-cap { margin-top: 4px; font-size: 12px; line-height: 16px; color: var(--mute); }
  #bs-numbers.paused { opacity: .55; }
  .bs-bars { display: flex; align-items: flex-end; gap: 8px; height: 56px; margin-top: 8px; }
  .bs-bar { position: relative; width: 14px; border-radius: 4px 4px 0 0; background: #d72c0d; opacity: .7; outline: none; }
  .bs-bar.today { opacity: 1; }
  .bs-bar.zero { background: #b5b5b5; opacity: 1; height: 2px; border-radius: 1px; }
  .bs-bar::after { content: attr(data-tip); position: absolute; bottom: calc(100% + 6px); left: 50%; transform: translateX(-50%); background: var(--ink); color: #fff; font-size: 11px; line-height: 16px; padding: 2px 6px; border-radius: 6px; white-space: nowrap; opacity: 0; pointer-events: none; transition: opacity 120ms ease; z-index: 2; }
  .bs-bar:hover::after, .bs-bar:focus-visible::after { opacity: 1; }
  .bs-bar:focus-visible { outline: 2px solid var(--ring); outline-offset: 2px; }
  .bs-days { display: flex; gap: 8px; margin-top: 4px; font-size: 11px; line-height: 14px; color: var(--mute); }
  .bs-days span { width: 14px; text-align: center; }
  .bs-zero { margin-top: 8px; font-size: 13px; line-height: 20px; color: var(--mute); min-height: 56px; }
  .bs-foot { margin: 12px 0 0; font-size: 12px; line-height: 16px; color: var(--mute); }

  /* protection */
  .bs-set-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 16px; }
  .bs-set h2 { margin: 0; font-size: 16px; line-height: 24px; font-weight: 650; color: var(--ink); }
  .bs-saved { display: inline-flex; align-items: center; gap: 4px; font-size: 13px; line-height: 20px; color: #0c5132; min-height: 20px; opacity: 0; transition: opacity 200ms ease; }
  .bs-saved.in { opacity: 1; }
  .bs-saved svg { width: 14px; height: 14px; stroke: currentColor; fill: none; stroke-width: 2; stroke-linecap: round; stroke-linejoin: round; }
  .bs-opts { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; margin: 16px 0 0; padding: 0; border: 0; min-width: 0; }
  @media (max-width: 759px) { .bs-opts { grid-template-columns: 1fr; } }
  .bs-opt { display: block; position: relative; cursor: pointer; min-width: 0; }
  .bs-opt input { position: absolute; opacity: 0; width: 1px; height: 1px; }
  .bs-box { height: 100%; box-sizing: border-box; border: 1px solid var(--line); border-radius: 12px; padding: 16px; background: #fff; display: flex; flex-direction: column; gap: 4px; transition: border-color 120ms ease, background 120ms ease, box-shadow 120ms ease; }
  .bs-opt:hover .bs-box { border-color: #8a8a8a; box-shadow: inset 0 0 0 .5px #8a8a8a; }
  .bs-opt.on .bs-box, .bs-opt.on:hover .bs-box { border-color: var(--ink); box-shadow: inset 0 0 0 1px var(--ink); background: #f7f7f7; }
  .bs-opt input:focus-visible + .bs-box { outline: 3px solid var(--ring); outline-offset: 2px; }
  .bs-top { display: flex; align-items: center; justify-content: space-between; min-height: 22px; }
  .bs-ico { width: 20px; height: 20px; stroke: var(--mute); fill: none; stroke-width: 1.5; stroke-linecap: round; stroke-linejoin: round; transition: stroke 120ms ease; }
  .bs-opt.on .bs-ico { stroke: var(--ink); }
  .bs-tick { position: absolute; top: -8px; left: -8px; width: 20px; height: 20px; border-radius: 50%; background: var(--ink); display: none; align-items: center; justify-content: center; z-index: 1; }
  .bs-opt.on .bs-tick { display: flex; }
  .bs-tick svg { width: 12px; height: 12px; stroke: #fff; fill: none; stroke-width: 2.2; stroke-linecap: round; stroke-linejoin: round; }
  .bs-ot { margin-top: 8px; font-size: 15px; line-height: 20px; font-weight: 600; color: var(--ink); }
  .bs-od { font-size: 13px; line-height: 18px; color: var(--mute); margin: 0; }
  .bs-pro { display: inline-flex; align-items: center; gap: 4px; font-size: 12px; line-height: 18px; font-weight: 550; padding: 0 8px; border-radius: 999px; border: 1px solid #c9c9c9; color: var(--mute); background: #fff; }
  .bs-pro svg { width: 10px; height: 10px; stroke: currentColor; fill: none; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round; }
  .bs-opt.locked { cursor: default; }
  .bs-opt.locked .bs-in { opacity: .65; }
  .bs-up-row { margin-top: 8px; }
  .bs-set.paused .bs-opts { opacity: .55; }
  .bs-panel { margin-top: 16px; border: 1px solid var(--line); border-radius: 8px; background: #fafafa; }
  .bs-row { padding: 12px 16px; }
  .bs-row + .bs-row { border-top: 1px solid var(--line); }
  .bs-pause { display: flex; justify-content: space-between; align-items: center; gap: 16px; flex-wrap: wrap; }
  .bs-pause h2 { margin: 0; font-size: 16px; line-height: 24px; font-weight: 650; color: var(--ink); }

  /* overview polish */
  .bs-hero { padding: 24px; }
  .bs-hero h2 { font-size: 24px; line-height: 32px; }
  .bs-hero .bs-sub { font-size: 14px; max-width: 60ch; margin-top: 4px; }
  .bs-hr { border-top: 1px solid var(--line-soft); margin: 20px 0 0; }
  .bs-tiles { margin-top: 20px; }
  .bs-pill { display: inline-flex; align-items: center; gap: 6px; min-height: 24px; padding: 0 10px; border: 1px solid var(--line); border-radius: 999px; background: #fafafa; font: inherit; font-size: 13px; line-height: 20px; font-weight: 550; color: var(--ink); cursor: pointer; transition: background 120ms ease, border-color 120ms ease; }
  .bs-pill:hover { background: #f1f1f1; border-color: #c9c9c9; }
  .bs-pill:focus-visible { outline: 3px solid var(--ring); outline-offset: 2px; }
  .bs-pill svg { width: 14px; height: 14px; stroke: var(--mute); fill: none; stroke-width: 1.6; stroke-linecap: round; stroke-linejoin: round; }
  .bs-linkbtn { display: inline-flex; align-items: center; gap: 4px; }
  .bs-th { display: flex; align-items: center; gap: 12px; min-height: 32px; font-size: 13px; line-height: 20px; color: var(--mute); }
  .bs-ib { width: 32px; height: 32px; border-radius: 8px; display: flex; align-items: center; justify-content: center; flex-shrink: 0; }
  .bs-ib svg { width: 20px; height: 20px; fill: none; stroke: currentColor; stroke-width: 1.5; stroke-linecap: round; stroke-linejoin: round; }
  .bs-ib.red { background: #fdecea; color: #d72c0d; }
  .bs-ib.amber { background: #fff4e0; color: #b98900; }
  .bs-ib.green { background: #e6f4ef; color: #008060; }
  .bs-ib.grey { background: #f1f1f1; color: var(--mute); }
  .bs-num { margin-top: 12px; }
  .bs-cmp { display: flex; align-items: center; gap: 4px; margin-top: 8px; min-height: 16px; font-size: 12px; line-height: 16px; color: var(--mute); }
  .bs-cmp.up { color: #b3361e; }
  .bs-cmp svg { width: 12px; height: 12px; stroke: currentColor; fill: none; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round; }
  .bs-chart { position: relative; margin-top: 8px; padding-top: 16px; }
  .bs-gmax { position: absolute; top: 8px; left: 0; right: 0; border-top: 1px dashed #ececec; }
  .bs-gmax span { position: absolute; top: -16px; left: 0; font-size: 11px; line-height: 14px; color: #8a8a8a; background: #fff; padding-right: 4px; }
  .bs-chart .bs-bars { margin-top: 0; border-bottom: 1px solid #d9d9d9; height: 57px; }
  .bs-bar.today::before { content: ""; position: absolute; top: -8px; left: 50%; width: 4px; height: 4px; margin-left: -2px; border-radius: 50%; background: #d72c0d; }
  .bs-days { color: #8a8a8a; margin-top: 4px; }
  .bs-info { display: flex; align-items: flex-start; gap: 8px; margin-top: 16px; padding: 8px 12px; border-radius: 8px; background: #f7f7f7; font-size: 13px; line-height: 20px; color: var(--mute); }
  .bs-info svg { width: 16px; height: 16px; flex-shrink: 0; margin-top: 2px; stroke: currentColor; fill: none; stroke-width: 1.6; stroke-linecap: round; stroke-linejoin: round; }
  @media (max-width: 519px) { .bs-hero { padding: 16px; } .bs-hero h2 { font-size: 20px; line-height: 28px; } }

  /* skeleton: same radii and paddings as the real thing */
  .sk { background: #ececec; border-radius: 6px; position: relative; overflow: hidden; }
  .sk::after { content: ""; position: absolute; inset: 0; background: linear-gradient(90deg, transparent, rgba(255,255,255,.65), transparent); transform: translateX(-100%); animation: bs-sweep 1.4s linear infinite; }
  @keyframes bs-sweep { to { transform: translateX(100%); } }
  .sk-row { display: flex; gap: 16px; align-items: center; padding: 12px 16px; border-top: 1px solid var(--line); }
  .sk-opt { border: 1px solid var(--line); border-radius: 12px; padding: 16px; display: flex; flex-direction: column; gap: 8px; }
  @media (prefers-reduced-motion: reduce) {
    .sk::after { animation: none; display: none; }
    .bs-ink, .bs-tab, .bs-tile, .bs-box, .bs-ico, .bs-saved, .bs-bar::after { transition: none; }
  }
</style>
</head>
<body>

<div id="bs-error" class="bs-center" style="align-items:flex-start" hidden>
  <s-stack gap="small" alignItems="center" accessibilityRole="alert" class="bs-errcard">
    <s-heading>Couldn't load <span data-name></span></s-heading>
    <s-text color="subdued" id="bs-error-text">Reopen the app from your Shopify admin.</s-text>
    <s-text color="subdued">Your store isn't affected. Checkouts keep working as normal.</s-text>
    <s-button id="bs-retry" variant="primary">Try again</s-button>
  </s-stack>
</div>

<div id="bs-root">
<s-page heading="BotSense" inline-size="base" aria-busy="true">

  <s-banner slot="supplemental-start" id="bs-strip-probe" tone="warning" hidden>
    BotSense can't see your storefront yet. Turn on the BotSense app embed.
    <s-button slot="secondary-actions" variant="secondary" id="bs-embed-link" target="_blank" href="#">Turn on app embed</s-button>
  </s-banner>
  <s-banner slot="supplemental-start" id="bs-strip-tags" tone="info" hidden>
    Tagging is off, so bot orders and sign-ups are not tagged in your Shopify admin.
    <s-button slot="secondary-actions" variant="secondary" id="bs-tags-on">Turn on tagging</s-button>
  </s-banner>
  <s-banner slot="supplemental-start" id="bs-strip-paused" tone="warning" heading="BotSense is paused" hidden>
    Nothing is being checked or changed. To turn it off completely, also disable the BotSense app embed in your theme (Online Store &gt; Themes &gt; Customize &gt; App embeds).
    <s-button slot="secondary-actions" variant="secondary" id="bs-resume-banner">Turn BotSense back on</s-button>
  </s-banner>

  <div class="bs-tabs" role="tablist" aria-label="BotSense views">
    <button type="button" class="bs-tab" role="tab" id="tabbtn-overview" aria-controls="tab-overview" aria-selected="true" tabindex="0" data-tab="overview">Overview</button>
    <button type="button" class="bs-tab" role="tab" id="tabbtn-protection" aria-controls="tab-protection" aria-selected="false" tabindex="-1" data-tab="protection">Protection</button>
    <span class="bs-ink" id="bs-ink" aria-hidden="true"></span>
  </div>

  <div id="bs-loading">
    <span role="status" style="position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0)">Loading</span>
    <s-section padding="none">
      <div class="bs-hero">
        <div class="sk" style="height:32px;width:60%"></div>
        <div class="sk" style="height:14px;width:40%;margin-top:8px"></div>
        <div class="bs-hr"></div>
        <div class="bs-tiles">
          <div class="bs-tile"><div class="bs-th"><div class="sk" style="width:32px;height:32px;border-radius:8px"></div><div class="sk" style="height:13px;width:50%"></div></div><div class="sk" style="height:40px;width:45%;margin-top:12px"></div><div class="sk" style="height:12px;width:70%;margin-top:8px"></div><div class="sk" style="height:12px;width:55%;margin-top:12px"></div></div>
          <div class="bs-tile"><div class="bs-th"><div class="sk" style="width:32px;height:32px;border-radius:8px"></div><div class="sk" style="height:13px;width:50%"></div></div><div class="sk" style="height:40px;width:45%;margin-top:12px"></div><div class="sk" style="height:12px;width:70%;margin-top:8px"></div><div class="sk" style="height:12px;width:55%;margin-top:12px"></div></div>
          <div class="bs-tile"><div class="bs-th"><div class="sk" style="width:32px;height:32px;border-radius:8px"></div><div class="sk" style="height:13px;width:50%"></div></div><div class="sk" style="height:40px;width:45%;margin-top:12px"></div><div class="sk" style="height:12px;width:70%;margin-top:8px"></div><div class="sk" style="height:12px;width:55%;margin-top:12px"></div></div>
          <div class="bs-tile"><div class="bs-th"><div class="sk" style="height:13px;width:40%"></div></div><div class="bs-chart"><div class="bs-bars"><div class="sk" style="width:14px;height:20px"></div><div class="sk" style="width:14px;height:34px"></div><div class="sk" style="width:14px;height:12px"></div><div class="sk" style="width:14px;height:44px"></div><div class="sk" style="width:14px;height:26px"></div><div class="sk" style="width:14px;height:8px"></div><div class="sk" style="width:14px;height:36px"></div></div></div><div class="sk" style="height:12px;width:80%;margin-top:20px"></div></div>
        </div>
      </div>
    </s-section>
    <div style="height:16px"></div>
    <s-section padding="none">
      <div style="padding:16px"><div class="sk" style="height:16px;width:180px"></div></div>
      <div class="sk-row"><div class="sk" style="height:14px;width:12%"></div><div class="sk" style="height:22px;width:8%"></div><div class="sk" style="height:14px;width:34%"></div><div class="sk" style="height:22px;width:16%"></div><div class="sk" style="height:14px;width:10%"></div></div>
      <div class="sk-row"><div class="sk" style="height:14px;width:10%"></div><div class="sk" style="height:22px;width:8%"></div><div class="sk" style="height:14px;width:38%"></div><div class="sk" style="height:22px;width:12%"></div><div class="sk" style="height:14px;width:12%"></div></div>
      <div class="sk-row"><div class="sk" style="height:14px;width:12%"></div><div class="sk" style="height:22px;width:8%"></div><div class="sk" style="height:14px;width:30%"></div><div class="sk" style="height:22px;width:18%"></div><div class="sk" style="height:14px;width:9%"></div></div>
      <div class="sk-row"><div class="sk" style="height:14px;width:9%"></div><div class="sk" style="height:22px;width:8%"></div><div class="sk" style="height:14px;width:36%"></div><div class="sk" style="height:22px;width:14%"></div><div class="sk" style="height:14px;width:11%"></div></div>
      <div class="sk-row"><div class="sk" style="height:14px;width:11%"></div><div class="sk" style="height:22px;width:8%"></div><div class="sk" style="height:14px;width:32%"></div><div class="sk" style="height:22px;width:15%"></div><div class="sk" style="height:14px;width:10%"></div></div>
    </s-section>
  </div>

  <div id="tab-overview" class="bs-view" role="tabpanel" aria-labelledby="tabbtn-overview" hidden>

  <s-section id="bs-hero" padding="none" hidden>
    <div class="bs-hero">
      <div class="bs-hero-head">
        <div>
          <h2 id="bs-headline"></h2>
          <p class="bs-sub" id="bs-next"></p>
        </div>
        <div class="bs-status">
          <span class="bs-on" id="bs-state"><span class="bs-dot" aria-hidden="true"></span><span id="bs-state-txt">On</span></span>
          <button type="button" class="bs-pill" id="bs-mode-badge"><svg id="bs-mode-ico" viewBox="0 0 20 20" aria-hidden="true"></svg><span id="bs-mode-text"></span></button>
          <button type="button" class="bs-linkbtn" id="bs-change">Change<svg viewBox="0 0 12 12" aria-hidden="true"><path d="M4.5 2.5 8 6l-3.5 3.5"/></svg></button>
        </div>
      </div>
      <div id="bs-numbers" hidden>
        <div class="bs-hr"></div>
        <div class="bs-tiles">
          <div class="bs-tile"><div class="bs-th"><span class="bs-ib red"><svg viewBox="0 0 20 20" aria-hidden="true"><rect x="4" y="7" width="12" height="9" rx="2.5"/><path d="M10 7V4.5"/><circle cx="10" cy="3.5" r="1"/><path d="M7.5 11v.5M12.5 11v.5M8 14h4"/></svg></span>Bot orders</div><div class="bs-num" id="bs-n-orders">0</div><div class="bs-cap">flagged this week</div><div class="bs-cmp" id="bs-c-orders"></div></div>
          <div class="bs-tile"><div class="bs-th"><span class="bs-ib amber"><svg viewBox="0 0 20 20" aria-hidden="true"><circle cx="8" cy="7" r="3"/><path d="M2.5 16.5c.6-3 2.8-4.5 5.5-4.5s4.9 1.5 5.5 4.5"/><path d="m14.5 6 3 3m0-3-3 3"/></svg></span>Fake sign-ups</div><div class="bs-num" id="bs-n-signups">0</div><div class="bs-cap">kept off your lists</div><div class="bs-cmp" id="bs-c-signups"></div></div>
          <div class="bs-tile"><div class="bs-th"><span class="bs-ib green"><svg viewBox="0 0 20 20" aria-hidden="true"><path d="M10 2.5 16.5 5v5c0 3.5-2.6 6.2-6.5 7.5C6.1 16.2 3.5 13.5 3.5 10V5L10 2.5Z"/><path d="m7.2 10 2 2 3.6-3.8"/></svg></span>Real shoppers</div><div class="bs-num" id="bs-n-real">0</div><div class="bs-cap" id="bs-real-cap"></div><div class="bs-cmp"></div></div>
          <div class="bs-tile"><div class="bs-th">Last 7 days</div><div id="bs-trend"></div><div class="bs-cap" style="margin-top:8px">Caught per day, last 7 days</div></div>
        </div>
        <p class="bs-info" id="bs-unsure" hidden><svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="6"/><path d="M8 7.2V11M8 5v.2"/></svg><span id="bs-unsure-txt"></span></p>
      </div>
    </div>
  </s-section>

  <s-section id="bs-attn" heading="Needs your attention" padding="none" hidden>
    <s-badge slot="accessory" tone="neutral" id="bs-count">0</s-badge>
    <s-text slot="supplemental" color="subdued">Last 7 days</s-text>
    <s-table id="bs-table">
      <s-table-header-row>
        <s-table-header listSlot="primary">Order or sign-up</s-table-header>
        <s-table-header listSlot="inline">Label</s-table-header>
        <s-table-header listSlot="secondary">Why flagged</s-table-header>
        <s-table-header listSlot="labeled">What happened</s-table-header>
        <s-table-header listSlot="labeled" format="numeric">When</s-table-header>
      </s-table-header-row>
      <s-table-body id="bs-rows"></s-table-body>
    </s-table>
    <div id="bs-more" hidden>
      <button type="button" class="bs-ghost" id="bs-more-btn"><span id="bs-more-txt"></span><svg viewBox="0 0 12 12" aria-hidden="true"><path d="M2.5 4.5 6 8l3.5-3.5"/></svg></button>
      <p class="bs-sub" id="bs-more-note" style="padding:8px 16px 12px;text-align:center" hidden></p>
    </div>
    <div class="bs-empty" id="bs-attn-empty" hidden><svg viewBox="0 0 28 28" aria-hidden="true"><path d="M14 3.5 23 7v7c0 5-3.6 8.6-9 10.5C8.6 22.6 5 19 5 14V7l9-3.5Z"/><path d="m10 14 3 3 5-5.5"/></svg><strong>Nothing needs your attention</strong><span>If a bot order or fake sign-up shows up, it will appear here.</span></div>
  </s-section>

  <s-section id="bs-empty" hidden>
    <s-empty-state heading="Nothing checked yet">
      <s-text slot="subheading">Once BotSense is switched on in your theme, it checks every checkout, order and sign-up. Results appear here after your next checkout.</s-text>
    </s-empty-state>
  </s-section>

  </div>

  <div id="tab-protection" class="bs-view" role="tabpanel" aria-labelledby="tabbtn-protection" hidden>

  <s-section id="respond-card" hidden>
    <div class="bs-set">
      <div class="bs-set-head">
        <div>
          <h2>Protection</h2>
          <p class="bs-sub">Choose how BotSense responds when it is sure a visitor is a bot.</p>
          <p class="bs-sub" id="bs-pause-note" hidden>BotSense is paused. Turn it back on to change these settings.</p>
        </div>
        <div aria-live="polite" role="status"><span class="bs-saved" id="bs-saved"></span></div>
      </div>
      <s-banner id="bs-err" tone="critical" hidden></s-banner>
      <fieldset class="bs-opts" role="radiogroup">
        <legend style="position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0)">How BotSense responds to bots</legend>
        <label class="bs-opt" data-v="label"><input type="radio" name="bs-mode" value="label"><div class="bs-box"><span class="bs-tick" aria-hidden="true"><svg viewBox="0 0 12 12"><path d="M2.5 6.5 5 9l4.5-5.5"/></svg></span><div class="bs-in"><div class="bs-top"><svg class="bs-ico" viewBox="0 0 20 20" aria-hidden="true"><path d="M3.5 3.5h6l7 7-6 6-7-7z"/><circle cx="7" cy="7" r="1"/></svg></div><div class="bs-ot">Label</div><p class="bs-od">Flags bots in your orders and sign-ups. You decide what happens next.</p></div></div></label>
        <label class="bs-opt" data-v="hold"><input type="radio" name="bs-mode" value="hold"><div class="bs-box"><span class="bs-tick" aria-hidden="true"><svg viewBox="0 0 12 12"><path d="M2.5 6.5 5 9l4.5-5.5"/></svg></span><div class="bs-in"><div class="bs-top"><svg class="bs-ico" viewBox="0 0 20 20" aria-hidden="true"><rect x="5" y="4" width="3.5" height="12" rx="1"/><rect x="11.5" y="4" width="3.5" height="12" rx="1"/></svg><span class="bs-pro"><svg viewBox="0 0 10 10" aria-hidden="true"><rect x="1.5" y="4.5" width="7" height="4.5" rx="1"/><path d="M3 4.5V3a2 2 0 0 1 4 0v1.5"/></svg>Pro</span></div><div class="bs-ot">Hold orders</div><p class="bs-od">Orders from proven bots pause before fulfillment, ready for your review.</p></div><div class="bs-up-row"><s-button class="bs-up" variant="secondary" hidden>Upgrade to Pro</s-button></div></div></label>
        <label class="bs-opt" data-v="block"><input type="radio" name="bs-mode" value="block"><div class="bs-box"><span class="bs-tick" aria-hidden="true"><svg viewBox="0 0 12 12"><path d="M2.5 6.5 5 9l4.5-5.5"/></svg></span><div class="bs-in"><div class="bs-top"><svg class="bs-ico" viewBox="0 0 20 20" aria-hidden="true"><path d="M10 2.5 16.5 5v5c0 3.5-2.6 6.2-6.5 7.5C6.1 16.2 3.5 13.5 3.5 10V5L10 2.5Z"/></svg><span class="bs-pro"><svg viewBox="0 0 10 10" aria-hidden="true"><rect x="1.5" y="4.5" width="7" height="4.5" rx="1"/><path d="M3 4.5V3a2 2 0 0 1 4 0v1.5"/></svg>Pro</span></div><div class="bs-ot">Block at checkout</div><p class="bs-od">Stops proven bots before they can place an order.</p></div><div class="bs-up-row"><s-button class="bs-up" variant="secondary" hidden>Upgrade to Pro</s-button></div></div></label>
      </fieldset>
      <div class="bs-panel">
        <div class="bs-row"><s-switch id="bs-shadow" label="Preview mode" details="See exactly what BotSense would hold or block, without changing a single order."></s-switch></div>
        <div class="bs-row"><s-checkbox id="bs-tag" label="Tag in Shopify admin" details="Adds botsense:bot or botsense:suspect to flagged orders and customers. BotSense never cancels or refunds anything."></s-checkbox></div>
      </div>
    </div>
  </s-section>

  <s-section id="bs-pause-card">
    <div class="bs-pause">
      <div>
        <h2>Pause BotSense</h2>
        <p class="bs-sub" id="bs-pause-sub">Take a break from checking, tagging and protection. Your settings are kept.</p>
      </div>
      <s-button id="bs-pause-btn" variant="secondary">Pause BotSense</s-button>
    </div>
  </s-section>

  </div>

  <s-stack id="bs-footer" direction="inline" justifyContent="center" gap="large" padding="base" hidden>
    <s-link href="https://botsense.vercel.app/support" target="_blank">Help and support</s-link>
    <s-link href="https://botsense.vercel.app/privacy-policy.html" target="_blank">Privacy</s-link>
  </s-stack>

  <s-modal id="bs-modal" heading="Confirm" size="small-100" accessibilityLabel="Confirm this change">
    <s-stack gap="small">
      <s-text id="bs-modal-body"></s-text>
      <s-text color="subdued" id="bs-modal-extra" hidden>Turn off completely: also disable the BotSense app embed in your theme (Online Store &gt; Themes &gt; Customize &gt; App embeds).</s-text>
    </s-stack>
    <s-button slot="secondary-actions" variant="secondary" commandFor="bs-modal" command="--hide">Cancel</s-button>
    <s-button slot="primary-action" variant="primary" id="bs-modal-ok">Confirm</s-button>
  </s-modal>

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

// ---- hero ----
const MODE_ICO = {
  label: '<path d="M3.5 3.5h6l7 7-6 6-7-7z"/><circle cx="7" cy="7" r="1"/>',
  hold: '<rect x="5" y="4" width="3.5" height="12" rx="1"/><rect x="11.5" y="4" width="3.5" height="12" rx="1"/>',
  block: '<path d="M10 2.5 16.5 5v5c0 3.5-2.6 6.2-6.5 7.5C6.1 16.2 3.5 13.5 3.5 10V5L10 2.5Z"/>',
};
function modeLabel(cur) {
  if (cur.mode === 'hold') return cur.shadow ? 'Holding orders · Preview' : 'Holding orders';
  if (cur.mode === 'block') return cur.shadow ? 'Blocking at checkout · Preview' : 'Blocking at checkout';
  return 'Labels only';
}

function trend(days) {
  const max = Math.max.apply(null, days.concat([1]));
  const names = [];
  for (let i = 6; i >= 0; i--) names.push(new Date(Date.now() - i * 864e5).toLocaleDateString(undefined, { weekday: 'short', day: 'numeric', month: 'short' }));
  const bars = days.map((v, i) => {
    const tip = names[i] + ': ' + v + ' caught';
    return '<div class="bs-bar' + (v ? '' : ' zero') + (i === 6 && v ? ' today' : '') + '" tabindex="0" role="img" aria-label="' + escapeHTML(tip) + '" data-tip="' + escapeHTML(tip) + '"' +
      (v ? ' style="height:' + Math.max(6, Math.round(v / max * 48)) + 'px"' : '') + '></div>';
  }).join('');
  const ini = days.map((v, i) => '<span>' + escapeHTML(names[i].charAt(0)) + '</span>').join('');
  return '<div class="bs-chart"><div class="bs-gmax" aria-hidden="true"><span>' + fmt(max) + '</span></div><div class="bs-bars">' + bars + '</div></div>' +
    '<div class="bs-days" aria-hidden="true">' + ini + '</div>';
}

// "+2 vs last week": quiet, and red-ish only when bots went up. Nothing is shown when both weeks are zero.
const ARROW_UP = '<path d="M6 9.5v-7M3 5.5l3-3 3 3"/>', ARROW_DOWN = '<path d="M6 2.5v7M3 6.5l3 3 3-3"/>', ARROW_FLAT = '<path d="M2.5 6h7"/>';
function compare(el, now, prev) {
  if (!now && !prev) { el.innerHTML = ''; el.className = 'bs-cmp'; return; }
  const d = now - prev;
  el.className = 'bs-cmp' + (d > 0 ? ' up' : '');
  const text = d === 0 ? 'same as last week' : (d > 0 ? '+' : '-') + Math.abs(d) + ' vs last week';
  el.innerHTML = '<svg viewBox="0 0 12 12" aria-hidden="true">' + (d > 0 ? ARROW_UP : d < 0 ? ARROW_DOWN : ARROW_FLAT) + '</svg>' + escapeHTML(text);
}

function renderHero(s, cur) {
  const has = s.total > 0;
  if (cur.paused) {
    $('bs-headline').textContent = 'BotSense is paused';
    $('bs-next').textContent = 'Nothing is being checked or changed.';
  } else if (!has) {
    $('bs-headline').textContent = 'BotSense is waiting for its first checkout';
    $('bs-next').textContent = 'Nothing has been checked yet.';
  } else {
    $('bs-headline').textContent = s.headline || 'No bot orders this week';
    $('bs-next').textContent = s.support || '';
  }
  $('bs-numbers').hidden = !has;
  if (!has) return;
  $('bs-n-orders').textContent = fmt(s.bot_orders);
  $('bs-n-signups').textContent = fmt(s.fake_signups);
  $('bs-n-real').textContent = fmt(s.human);
  const p = s.human / s.total * 100;
  compare($('bs-c-orders'), s.bot_orders || 0, s.prev_bot_orders || 0);
  compare($('bs-c-signups'), s.fake_signups || 0, s.prev_fake_signups || 0);
  $('bs-real-cap').textContent = (p > 0 && p < 1 ? 'Less than 1' : Math.round(p)) + '% of visitors checked';
  const days = s.caught_by_day || [0, 0, 0, 0, 0, 0, 0];
  $('bs-trend').innerHTML = days.some(v => v > 0) ? trend(days) : '<div class="bs-zero" style="margin-top:8px;min-height:75px">Nothing caught yet. That is a good week.</div>';
  const unsure = (s.suspect || 0) + (s.unverified || 0);
  $('bs-unsure').hidden = unsure === 0;
  $('bs-unsure-txt').textContent = fmt(unsure) + ' ' + plural(unsure, 'visitor looked', 'visitors looked') + ' uncertain and ' + plural(unsure, 'was', 'were') + ' labeled Not sure. BotSense never holds or blocks them.';
}

// Everything that depends on settings is painted from cur only. Painting never saves anything.
const ui = { painting: false };
function renderStrips(s, cur) {
  const p = !!cur.paused, pro = s.plan === 'pro';
  ui.painting = true;
  $('bs-strip-paused').hidden = !p;
  $('bs-strip-probe').hidden = p || s.probe_running !== false;
  $('bs-embed-link').setAttribute('href', s.embed_url);
  $('bs-strip-tags').hidden = p || cur.tag;
  $('bs-mode-text').textContent = modeLabel(cur);
  $('bs-mode-ico').innerHTML = MODE_ICO[cur.mode] || MODE_ICO.label;
  $('bs-state').classList.toggle('off', p);
  $('bs-state-txt').textContent = p ? 'Paused' : 'On';
  $('bs-numbers').classList.toggle('paused', p);
  $('bs-pause-btn').textContent = p ? 'Turn BotSense back on' : 'Pause BotSense';
  $('bs-pause-btn').setAttribute('variant', p ? 'primary' : 'secondary');
  $('bs-pause-sub').textContent = p ? 'BotSense is paused. Nothing is checked, tagged, held or blocked.' : 'Take a break from checking, tagging and protection. Your settings are kept.';
  document.querySelector('.bs-set').classList.toggle('paused', p);
  $('bs-pause-note').hidden = !p;
  document.querySelectorAll('input[name=bs-mode]').forEach(r => {
    r.disabled = p || (r.value !== 'label' && !pro);
    r.checked = r.value === cur.mode;
    r.closest('.bs-opt').classList.toggle('on', r.checked);
  });
  $('bs-shadow').disabled = p || !pro;
  $('bs-shadow').checked = cur.shadow;
  $('bs-tag').disabled = p;
  $('bs-tag').checked = cur.tag;
  setTimeout(() => { ui.painting = false; }, 0);
}

// ---- needs your attention ----
function attnLink(it, host) {
  const id = it.id ? encodeURIComponent(it.id) : '';
  const base = it.kind === 'order' ? '/admin/orders/' : '/admin/customers/';
  const title = it.kind === 'order' ? 'Order' + (it.name ? ' ' + it.name : '') : 'Sign-up';
  if (!id || !host) return '<s-text type="strong">' + escapeHTML(title) + '</s-text>';
  return '<s-link target="_top" href="https://' + host + base + id + '">' + escapeHTML(title) + '</s-link>' +
    '<svg class="bs-ext" viewBox="0 0 12 12" aria-hidden="true"><path d="M5 2.5H3a.5.5 0 0 0-.5.5v6a.5.5 0 0 0 .5.5h6a.5.5 0 0 0 .5-.5V7M7 2.5h2.5V5M9.5 2.5 5.5 6.5"/></svg>';
}

const DID_TONE = { held: 'success', tagged: 'success', would_hold: 'neutral', hold_failed: 'warning', none: 'neutral' };
const DID_ICON = { held: 'complete', tagged: 'complete', would_hold: 'view', hold_failed: 'alert-circle', none: 'minus' };

function attnRow(it, host) {
  const t = relativeTime(it.at);
  const label = it.verdict === 'bot' ? '<s-badge tone="critical">Bot</s-badge>' : '<s-badge tone="warning">Not sure</s-badge>';
  return '<s-table-row>' +
    '<s-table-cell>' + attnLink(it, host) + '</s-table-cell>' +
    '<s-table-cell>' + label + '</s-table-cell>' +
    '<s-table-cell><span class="bs-why" title="' + escapeHTML(it.reason) + '">' + escapeHTML(it.reason) + '</span></s-table-cell>' +
    '<s-table-cell><s-badge size="base" tone="' + (DID_TONE[it.outcome] || 'neutral') + '" icon="' + (DID_ICON[it.outcome] || 'minus') + '">' + escapeHTML(it.did) + '</s-badge></s-table-cell>' +
    '<s-table-cell><span class="bs-when" title="' + escapeHTML(t.full) + '">' + escapeHTML(t.label) + '</span></s-table-cell></s-table-row>';
}

const attn = { open: false, s: null, host: '' };
function initAttention() {
  $('bs-more-btn').addEventListener('click', () => { attn.open = !attn.open; renderAttention(attn.s, attn.host, true); });
}
function renderAttention(s, host, keep) {
  const items = s.attention || [];
  attn.s = s; attn.host = host;
  const open = attn.open;
  const draw = () => {
    const shown = open ? items : items.slice(0, SHOW_FIRST);
    $('bs-rows').innerHTML = shown.map(it => attnRow(it, host)).join('');
    const extra = items.length - SHOW_FIRST;
    const older = (s.attention_total || items.length) - items.length;
    $('bs-more-btn').hidden = extra <= 0;
    $('bs-more-btn').classList.toggle('open', open);
    $('bs-more-btn').setAttribute('aria-expanded', String(open));
    $('bs-more-txt').textContent = open ? 'Show fewer' : 'Show ' + extra + ' more';
    $('bs-count').textContent = fmt(s.attention_total || items.length);
    $('bs-more-note').hidden = !(open && older > 0);
    $('bs-more-note').textContent = 'Plus ' + fmt(older) + ' older ' + plural(older, 'item', 'items') + '. Filter your Shopify admin by the botsense tags to see them all.';
    $('bs-more').hidden = extra <= 0 && older <= 0;
  };
  draw();
  $('bs-table').hidden = items.length === 0;
  $('bs-count').hidden = items.length === 0;
  $('bs-attn-empty').hidden = items.length > 0;
}

// ---- protection: every consequential change asks first ----
const CONFIRM = {
  hold: ['Hold bot orders?', 'Orders from proven bots will pause before fulfillment so you can review them. Preview mode stays on until you turn it off.', false],
  block: ['Block bots at checkout?', 'Visitors BotSense is certain are bots will be stopped before they can place an order. Keep preview mode on until you have reviewed what it would stop.', true],
  label: ['Switch to labels only?', 'BotSense will stop holding orders and blocking checkouts. Bots will only be tagged.', false],
  live: ['Turn off preview mode?', 'BotSense will start holding or blocking for real. You can switch preview back on at any time.', true],
  pause: ['Pause BotSense?', 'While paused nothing is checked, tagged, held or blocked, and your storefront is not measured. You can turn it back on any time.', false],
};
const ask = { confirmed: false, run: null, revert: null };

function openConfirm(key, run, revert) {
  const c = CONFIRM[key], modal = $('bs-modal'), ok = $('bs-modal-ok');
  ask.confirmed = false; ask.run = run; ask.revert = revert;
  modal.setAttribute('heading', c[0]);
  $('bs-modal-body').textContent = c[1];
  $('bs-modal-extra').hidden = key !== 'pause';
  if (c[2]) ok.setAttribute('tone', 'critical'); else ok.removeAttribute('tone');
  ok.textContent = 'Confirm';
  modal.showOverlay();
}

function renderSettings(s, cur) {
  const pro = s.plan === 'pro';
  const radios = document.querySelectorAll('input[name=bs-mode]');
  const shadow = $('bs-shadow'), tag = $('bs-tag'), saved = $('bs-saved'), err = $('bs-err');
  const repaint = () => paintAll();
  let fade;
  const say = (ok) => {
    clearTimeout(fade);
    if (!ok) { saved.textContent = 'Saving...'; saved.classList.add('in'); return; }
    saved.innerHTML = '<svg viewBox="0 0 14 14" aria-hidden="true"><path d="M2.5 7.5 5.5 10.5 11.5 3.5"/></svg>Saved';
    saved.classList.add('in');
    fade = setTimeout(() => { saved.classList.remove('in'); setTimeout(() => { saved.textContent = ''; }, 250); }, 2000);
  };
  const fail = (msg) => { saved.classList.remove('in'); saved.textContent = ''; err.textContent = msg; err.hidden = false; };
  const save = async (body, apply) => {
    err.hidden = true;
    say(false);
    let res;
    try { res = await saveSettings(body); } catch (e) { res = { ok: false }; }
    const ok = !!res.ok;
    if (ok) { apply(); say(true); await refresh(); }
    else {
      let msg = 'Could not save. Try again.';
      try { msg = (await res.json()).error || msg; } catch (e) {}
      fail(msg);
    }
    if (!ok) repaint();
    return ok;
  };
  // Pro options on Free are dimmed and never call the API; the upgrade button is the way forward.
  document.querySelectorAll('.bs-up').forEach(b => { b.hidden = pro; b.addEventListener('click', () => { window.open(s.upgrade_url, '_top'); }); });
  const proMsg = 'Holding and blocking are part of Pro. Upgrade to turn them on.';
  radios.forEach(r => {
    const card = r.closest('.bs-opt');
    if (r.value !== 'label' && !pro) {
      card.classList.add('locked');
      card.addEventListener('click', (e) => { if (!e.target.closest('.bs-up')) fail(proMsg); });
    }
    r.addEventListener('change', () => {
      if (ui.painting || cur.paused || !r.checked || r.value === cur.mode) return;
      if (r.value !== 'label' && !pro) { repaint(); fail(proMsg); return; }
      const v = r.value;
      openConfirm(v, () => save({ mode: v }, () => { cur.mode = v; }), repaint);
    });
  });
  shadow.addEventListener('change', (e) => {
    if (ui.painting || cur.paused) return;
    const on = e.currentTarget.checked;
    if (on) { save({ shadow: true }, () => { cur.shadow = true; }); return; }
    openConfirm('live', () => save({ shadow: false }, () => { cur.shadow = false; }), repaint);
  });
  tag.addEventListener('change', (e) => { if (ui.painting || cur.paused) return; const on = e.currentTarget.checked; save({ tag_orders: on }, () => { cur.tag = on; }); });
  $('bs-tags-on').addEventListener('click', () => save({ tag_orders: true }, () => { cur.tag = true; }));

  // one confirm button, one cancel path: closing the modal any other way restores the previous selection
  $('bs-modal-ok').addEventListener('click', () => { ask.confirmed = true; $('bs-modal').hideOverlay(); const run = ask.run; if (run) run(); });
  $('bs-modal').addEventListener('afterhide', () => { if (!ask.confirmed && ask.revert) ask.revert(); ask.run = null; ask.revert = null; });

  // pause and resume send only the paused flag
  const resume = async () => { if (await save({ paused: false }, () => { cur.paused = false; })) location.reload(); };
  $('bs-pause-btn').addEventListener('click', () => {
    if (cur.paused) { resume(); return; }
    openConfirm('pause', () => save({ paused: true }, () => { cur.paused = true; }), repaint);
  });
  $('bs-resume-banner').addEventListener('click', resume);
}

// ---- one source of truth: state.s is the last server summary, state.cur the settings painted from it ----
const state = { s: null, cur: null, at: 0 };
function paintAll() {
  const s = state.s, cur = state.cur;
  let host = '';
  try { host = new URL(s.embed_url).host; } catch (e) {}
  renderHero(s, cur);
  renderStrips(s, cur);
  const empty = s.total === 0;
  $('bs-empty').hidden = !empty;
  $('bs-attn').hidden = empty;
  if (!empty) renderAttention(s, host);
  $('bs-loading').hidden = true;
  document.querySelector('s-page').removeAttribute('aria-busy');
  $('bs-hero').hidden = false;
  $('respond-card').hidden = false;
  $('bs-footer').hidden = false;
  state.at = Date.now();
}
// Pull the server's view again and repaint. Keeps the old screen if the call fails.
async function refresh() {
  const fresh = await fetchSummary();
  if (!fresh || !state.s) return false;
  Object.keys(state.s).forEach(k => { delete state.s[k]; });
  Object.assign(state.s, fresh);
  Object.assign(state.cur, curFrom(fresh));
  paintAll();
  return true;
}
document.addEventListener('visibilitychange', () => { if (!document.hidden && tabs.loaded && Date.now() - state.at > 5000) refresh(); });

// ---- two views (the iframe cannot scroll, so no scrolling anywhere) ----
const tabs = { cur: 'overview', loaded: false };
function moveInk() {
  const b = document.querySelector('.bs-tab[aria-selected="true"]'), ink = $('bs-ink');
  if (!b || !b.offsetWidth) return;
  ink.style.width = b.offsetWidth + 'px';
  ink.style.transform = 'translateX(' + b.offsetLeft + 'px)';
}
function showTab(name, focusOption) {
  tabs.cur = name;
  document.querySelectorAll('.bs-tab').forEach(b => {
    const on = b.dataset.tab === name;
    b.setAttribute('aria-selected', String(on));
    b.tabIndex = on ? 0 : -1;
  });
  moveInk();
  if (tabs.loaded) {
    $('tab-overview').hidden = name !== 'overview';
    $('tab-protection').hidden = name !== 'protection';
  }
  try { sessionStorage.setItem('bs-tab', name); } catch (e) {}
  if (name === 'overview' && tabs.loaded && state.s && Date.now() - state.at > 2000) refresh();
  if (focusOption && tabs.loaded) {
    const card = $('respond-card');
    const sel = card.querySelector('input[name=bs-mode]:checked:not(:disabled)') || card.querySelector('input[name=bs-mode]:not(:disabled)');
    (sel || $('tabbtn-protection')).focus({ preventScroll: true });
  }
}
function initTabs() {
  let start = 'overview';
  try { if (sessionStorage.getItem('bs-tab') === 'protection') start = 'protection'; } catch (e) {}
  if (location.hash === '#protection') start = 'protection';
  const btns = Array.from(document.querySelectorAll('.bs-tab'));
  btns.forEach((b, i) => {
    b.addEventListener('click', () => showTab(b.dataset.tab));
    b.addEventListener('keydown', (e) => {
      const k = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: btns.length - 1 }[e.key];
      if (k === undefined) return;
      e.preventDefault();
      const t = btns[(k + btns.length) % btns.length];
      showTab(t.dataset.tab);
      t.focus();
    });
  });
  const go = () => showTab('protection', true);
  $('bs-change').addEventListener('click', go);
  $('bs-mode-badge').addEventListener('click', go);
  window.addEventListener('resize', moveInk);
  showTab(start);
  setTimeout(moveInk, 50);
}
initTabs();

function showError(text) {
  if (text) $('bs-error-text').textContent = text;
  $('bs-root').hidden = true;
  $('bs-error').hidden = false;
}
$('bs-retry').addEventListener('click', () => location.reload());

// One place that turns a server summary into what the page paints, so the first load,
// every save and every return to Overview all show the same truth.
function normalize(s) {
  if (s.total == null) s.total = s.human + s.suspect + s.bot + s.unverified;
  return s;
}
function curFrom(s) { return { mode: s.mode || 'label', shadow: s.shadow !== false, tag: !!s.tag_orders, paused: !!s.paused }; }
async function fetchSummary() {
  try {
    const res = await fetch('/app/api/summary', { headers: await authHeaders(), cache: 'no-store' });
    return res.ok ? normalize(await res.json()) : null;
  } catch (e) { return null; }
}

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
    res = await fetch('/app/api/summary', { headers: { Authorization: 'Bearer ' + token }, cache: 'no-store' });
  } catch (e) {
    showError('We couldn\'t reach ' + NAME + '. Check your connection and try again.');
    return;
  }
  if (res.status === 401) { showError(); return; }
  if (!res.ok) { showError('Something went wrong on our side. Try again in a minute.'); return; }
  const s = normalize(await res.json());
  const cur = curFrom(s);
  state.s = s; state.cur = cur;
  initAttention();
  renderSettings(s, cur);
  paintAll();

  $('bs-loading').hidden = true;
  document.querySelector('s-page').removeAttribute('aria-busy');
  $('bs-hero').hidden = false;
  $('respond-card').hidden = false;
  $('bs-footer').hidden = false;
  tabs.loaded = true;
  showTab(tabs.cur);
}

main();
</script>
</body>
</html>`
