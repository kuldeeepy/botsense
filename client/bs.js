// botsense storefront probe: all heavy work runs off the main thread or in idle time.
(() => {
  if (window.__bs) return;
  window.__bs = 1;
  const H = (document.currentScript || document.querySelector('script[data-host]'))?.dataset.host || 'https://bot.130-210-17-63.sslip.io:8443';
  const T0 = performance.now();
  const idle = (fn) => (window.requestIdleCallback ? requestIdleCallback(fn, { timeout: 3000 }) : setTimeout(fn, 1));
  const post = (p, d) => fetch(H + p, { method: 'POST', body: JSON.stringify(d), credentials: 'omit', keepalive: true });

  // ---- behaviour: cheap counters only, passive listeners ----
  const B = { mv: 0, co: 0, ut: 0, cl: 0, tp: 0, cc: 0, kd: 0, wh: 0, sc: 0, tc: 0, fi: -1, pt: '' };
  let lastMove = 0, lastMoveT = -1e9, iv = [], dirty = false, replay = false;
  const first = () => { if (B.fi < 0) B.fi = Math.round(performance.now() - T0); dirty = true; };
  // Every listener goes through add() so a paused store can take them all back off.
  const L = [];
  const add = (t, f, o) => { addEventListener(t, f, o); L.push([t, f, o]); };
  const on = (t, f) => add(t, f, { passive: true, capture: true });
  on('pointermove', (e) => {
    B.mv++; first();
    if (!e.isTrusted) B.ut++;
    if (e.getCoalescedEvents && e.getCoalescedEvents().length > 1) B.co++;
    if (!B.pt.includes(e.pointerType)) B.pt += e.pointerType[0] || '?';
    if (lastMove && iv.length < 200) iv.push(e.timeStamp - lastMove);
    lastMove = e.timeStamp; lastMoveT = e.timeStamp;
  });
  on('click', (e) => {
    if (!e.isTrusted) { if (!replay) B.ut++; return; } // replay: our own re-dispatched checkout click
    B.cl++; first();
    // A mouse click with no pointer movement in the previous second "teleported" there.
    if (e.pointerType === 'mouse' && e.timeStamp - lastMoveT > 1000) B.tp++;
    const r = e.target?.getBoundingClientRect?.();
    // Keyboard and assistive-tech clicks are centred by the browser and carry no pointerType; only real mouse clicks count.
    if (e.pointerType === 'mouse' && r && r.width > 4 && Math.abs(e.clientX - (r.left + r.width / 2)) < 1 && Math.abs(e.clientY - (r.top + r.height / 2)) < 1) B.cc++;
  });
  on('keydown', (e) => { if (!e.isTrusted) { B.ut++; return; } B.kd++; first(); });
  on('wheel', () => { B.wh++; first(); });
  on('scroll', () => { B.sc++; });
  on('touchstart', (e) => { if (!e.isTrusted) { B.ut++; return; } B.tc++; first(); });
  // Newsletter/account forms create customers, not carts, so the token rides in the tags field.
  add('submit', (e) => {
    const t = e.target?.querySelector?.('input[name="contact[tags]"]');
    if (t && window.__bsToken && !t.value.includes('bs-')) t.value = (t.value ? t.value + ',' : '') + 'bs-' + window.__bsToken;
  }, true);

  const behaviour = () => {
    const n = iv.length, m = n ? iv.reduce((a, b) => a + b, 0) / n : 0;
    const sd = n ? Math.sqrt(iv.reduce((a, b) => a + (b - m) ** 2, 0) / n) : 0;
    return { ...B, ivn: n, ivsd: Math.round(sd * 100) / 100 };
  };

  // ---- worker: proof of work, RTT pings, and an independent read of the environment ----
  const workerSrc = `
    const enc = new TextEncoder();
    async function pow(seed, bits) {
      for (let n = 0; n < 5e6; n++) {
        const h = new Uint8Array(await crypto.subtle.digest('SHA-256', enc.encode(seed + n)));
        let ok = true;
        for (let i = 0; i < bits; i++) if (h[i >> 3] & (0x80 >> (i & 7))) { ok = false; break; }
        if (ok) return String(n);
      }
      return '';
    }
    function env() {
      let gl = '';
      try {
        const c = new OffscreenCanvas(1, 1).getContext('webgl');
        const x = c && c.getExtension('WEBGL_debug_renderer_info');
        gl = c ? String(c.getParameter(x ? x.UNMASKED_RENDERER_WEBGL : c.RENDERER)) : '';
      } catch (e) {}
      return { ua: navigator.userAgent, plat: navigator.platform, hc: navigator.hardwareConcurrency,
               lang: (navigator.languages || []).join(','), tz: Intl.DateTimeFormat().resolvedOptions().timeZone, gl };
    }
    onmessage = async ({ data: { H, sid, seed, bits } }) => {
      for (let i = 0; i < 7; i++) {
        try { await fetch(H + '/p?sid=' + sid + '&i=' + i, { cache: 'no-store', credentials: 'omit' }); } catch (e) {}
      }
      postMessage({ nonce: await pow(seed, bits), w: env() });
      // Second, quieter batch once the page's own downloads are done: a busy line inflates only the first batch.
      await new Promise((r) => setTimeout(r, 6000));
      for (let i = 10; i < 15; i++) {
        try { await fetch(H + '/p?sid=' + sid + '&i=' + i, { cache: 'no-store', credentials: 'omit' }); } catch (e) {}
      }
      close();
    };`;

  const mainEnv = () => {
    let gl = '';
    try {
      const c = document.createElement('canvas').getContext('webgl');
      const x = c && c.getExtension('WEBGL_debug_renderer_info');
      gl = c ? String(c.getParameter(x ? x.UNMASKED_RENDERER_WEBGL : c.RENDERER)) : '';
    } catch (e) {}
    return { ua: navigator.userAgent, plat: navigator.platform, hc: navigator.hardwareConcurrency,
             lang: (navigator.languages || []).join(','), tz: Intl.DateTimeFormat().resolvedOptions().timeZone, gl };
  };

  // Real GPUs draw the same pixels twice; fingerprint spoofers that add noise do not.
  const canvasHash = () => {
    const c = document.createElement('canvas'); c.width = 180; c.height = 40;
    const x = c.getContext('2d');
    const g = x.createLinearGradient(0, 0, 180, 0); g.addColorStop(0, '#f60'); g.addColorStop(1, '#06c');
    x.fillStyle = g; x.fillRect(0, 0, 180, 40);
    x.font = '16px Arial'; x.fillStyle = '#fff'; x.fillText('Bot? 😀 ñ', 6, 26);
    const s = c.toDataURL(); let h = 2166136261;
    for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 16777619);
    return (h >>> 0).toString(36);
  };

  const cdpTrap = () => {
    // When DevTools Protocol's Runtime domain is enabled, console.debug serialises the error and reads .stack.
    let hit = false;
    try {
      const e = new Error();
      Object.defineProperty(e, 'stack', { configurable: false, get() { hit = true; return ''; } });
      console.debug(e);
    } catch (err) {}
    return hit;
  };

  const collect = async (sid, w, nonce) => {
    const s = screen, m = mainEnv(), c1 = canvasHash(), c2 = canvasHash();
    let uad = null;
    if (navigator.userAgentData) uad = { plat: navigator.userAgentData.platform, mobile: navigator.userAgentData.mobile };
    let np = false;
    try {
      if (window.Notification && navigator.permissions) {
        const p = await navigator.permissions.query({ name: 'notifications' });
        np = Notification.permission === 'denied' && p.state === 'prompt';
      }
    } catch (e) {}
    const js = {
      wd: navigator.webdriver === true, cdp: cdpTrap(), gl: m.gl, cs: c1 === c2, ch: c1, m, w, uad,
      mq: matchMedia(`(device-width: ${s.width}px) and (device-height: ${s.height}px)`).matches,
      ow: outerWidth, oh: outerHeight, sw: s.width, sh: s.height, iw: innerWidth, ih: innerHeight, pl: navigator.plugins ? navigator.plugins.length : null, np,
      dpr: devicePixelRatio,
    };
    // Per-session challenge from the server: needs a real layout engine to answer.
    let cr = '';
    try { cr = String(new Function(chSrc)()); } catch (e) { cr = /eval|content security/i.test(String(e)) ? 'csp' : 'err'; }
    window.__bsResult = await post('/c', { sid, nonce, js, cr, v: 2 }).then((x) => x.json());
  };

  let sid = '', chSrc = '';
  const flush = () => {
    if (!sid || !dirty) return;
    dirty = false;
    navigator.sendBeacon(H + '/b', JSON.stringify({ sid, b: behaviour() }));
  };

  // ---- cart token: attach as soon as a cart exists, and never let checkout start without it ----
  let token = '', tagged = '';
  const hasCart = () => /(^|; )cart=/.test(document.cookie);
  const tagCart = () => {
    if (!token || !hasCart() || tagged === token) return Promise.resolve();
    tagged = token;
    return _fetch('/cart/update.js', { method: 'POST', headers: { 'Content-Type': 'application/json' }, keepalive: true,
      body: JSON.stringify({ attributes: { _bs: token } }) }).catch(() => { tagged = ''; });
  };
  const _fetch = window.fetch.bind(window);
  const patched = window.fetch = function (input, init) {
    const p = _fetch(input, init);
    const u = String(input && input.url ? input.url : input);
    if (/\/cart\/(add|change|update)/.test(u) && !/attributes/.test(String(init && init.body))) p.then(() => tagCart());
    return p;
  };
  // Buy-it-now and express wallets skip the cart (so no token there): tell the server which session is buying what.
  const PAY = '.shopify-payment-button, shopify-accelerated-checkout, shopify-accelerated-checkout-cart, [data-shopify="payment-button"]';
  const intent = () => {
    const v = document.querySelector('form[action*="/cart/add"] [name="id"]');
    let vid = ''; try { vid = localStorage.getItem('_bsv') || ''; } catch (e) {}
    navigator.sendBeacon(H + '/bn', JSON.stringify({ sid, vid, variant: v ? v.value : '' }));
  };
  add('click', (e) => { if (e.isTrusted && e.target?.closest?.(PAY)) intent(); }, true);
  add('blur', () => setTimeout(() => { const a = document.activeElement; if (a && a.tagName === 'IFRAME' && a.closest(PAY)) intent(); }), true);
  const isCheckout = (el) => el && el.closest && el.closest('[name="checkout"], a[href*="/checkout"], button[form][name="checkout"]');
  add('click', (e) => {
    if (replay) return;
    const el = isCheckout(e.target);
    if (!el || !token || tagged === token) return;
    // Hold the click just long enough to tag the cart, then repeat the same click so the cart form's own
    // fields (notes, terms checkbox) and the theme's handlers still run; `replay` stops us holding it again.
    e.preventDefault(); e.stopImmediatePropagation();
    Promise.race([tagCart(), new Promise((r) => setTimeout(r, 1500))]).then(() => {
      replay = true;
      try { el.click(); } finally { replay = false; }
    });
  }, true);

  const start = async () => {
    let vid = '';
    try { vid = localStorage.getItem('_bsv') || (localStorage.setItem('_bsv', crypto.randomUUID()), localStorage.getItem('_bsv')); } catch (e) {}
    const s = await post('/s', { shop: window.Shopify?.shop || location.host, path: location.pathname + (/[?&]bench=/.test(location.search) ? location.search : ''), vid }).then((r) => r.json());
    if (s.paused) { // the merchant paused BotSense: take every hook back off and do nothing else
      L.forEach(([t, f, o]) => removeEventListener(t, f, o));
      if (window.fetch === patched) window.fetch = _fetch;
      return;
    }
    sid = s.sid; token = s.token; chSrc = s.ch || ''; window.__bsToken = token;
    tagCart();
    const w = new Worker(URL.createObjectURL(new Blob([workerSrc], { type: 'text/javascript' })));
    w.onmessage = ({ data }) => idle(() => collect(sid, data.w, data.nonce));
    w.postMessage({ H, sid, seed: s.seed, bits: s.bits });
    setInterval(flush, 5000);
    add('visibilitychange', () => document.visibilityState === 'hidden' && flush());
    add('pagehide', flush);
  };

  idle(() => start().catch(() => {}));
})();
