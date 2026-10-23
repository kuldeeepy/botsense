(function () {
  // Single place to change the product name once branding is final.
  // NOTE: also update <title> and the meta tags in index.html / privacy-policy.html,
  // since those must be correct without JS for SEO.
  var PRODUCT_NAME = 'Botsense';
  document.querySelectorAll('.pname').forEach(function (el) { el.textContent = PRODUCT_NAME; });

  // Mobile nav toggle
  var toggle = document.querySelector('.nav-toggle');
  var overlay = document.querySelector('.nav-overlay');
  if (toggle && overlay) {
    toggle.addEventListener('click', function () {
      var open = toggle.getAttribute('aria-expanded') === 'true';
      toggle.setAttribute('aria-expanded', String(!open));
      overlay.classList.toggle('open', !open);
      document.body.style.overflow = !open ? 'hidden' : '';
    });
    overlay.querySelectorAll('a').forEach(function (a) {
      a.addEventListener('click', function () {
        toggle.setAttribute('aria-expanded', 'false');
        overlay.classList.remove('open');
        document.body.style.overflow = '';
      });
    });
  }

  // Scroll reveal
  var prefersReduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  var revealEls = document.querySelectorAll('.reveal');
  if (prefersReduced || !('IntersectionObserver' in window)) {
    revealEls.forEach(function (el) { el.classList.add('in-view'); });
  } else {
    var io = new IntersectionObserver(function (entries) {
      entries.forEach(function (entry) {
        if (entry.isIntersecting) {
          entry.target.classList.add('in-view');
          io.unobserve(entry.target);
        }
      });
    }, { threshold: 0.15 });
    revealEls.forEach(function (el) { io.observe(el); });
  }

  // Hero "live" verdict stream: rows slide in one by one.
  var stream = document.querySelector('[data-live-stream]');
  if (stream) {
    var streamRows = stream.querySelectorAll('.verdict-row');
    var playStream = function () {
      streamRows.forEach(function (row, i) {
        setTimeout(function () { row.classList.add('in'); }, i * 160);
      });
    };
    if (prefersReduced || !('IntersectionObserver' in window)) {
      streamRows.forEach(function (row) { row.classList.add('in'); });
    } else {
      var streamIo = new IntersectionObserver(function (entries) {
        entries.forEach(function (entry) {
          if (entry.isIntersecting) {
            playStream();
            streamIo.unobserve(entry.target);
          }
        });
      }, { threshold: 0.2 });
      streamIo.observe(stream);
    }
  }

  // Tagline word-by-word activation
  var taglineEl = document.querySelector('[data-tagline-words]');
  if (taglineEl) {
    var text = taglineEl.textContent.trim();
    taglineEl.innerHTML = text.split(/\s+/).map(function (w) {
      return '<span class="word">' + w + '</span>';
    }).join(' ');
    var words = taglineEl.querySelectorAll('.word');
    if (prefersReduced || !('IntersectionObserver' in window)) {
      words.forEach(function (w) { w.classList.add('active'); });
    } else {
      var wordIo = new IntersectionObserver(function (entries) {
        entries.forEach(function (entry) {
          if (entry.isIntersecting) {
            words.forEach(function (w, i) {
              setTimeout(function () { w.classList.add('active'); }, i * 45);
            });
            wordIo.unobserve(entry.target);
          }
        });
      }, { threshold: 0.5 });
      wordIo.observe(taglineEl);
    }
  }
})();

// Connect-store form: normalise the store address to its handle, validate it,
// then send the merchant to Shopify's install page. No requests are made here.
(function () {
  var CLIENT_ID = '5106b920a85e17f5bf3fc7ad48c04956';
  var HANDLE = /^[a-z0-9](?:[a-z0-9-]{0,253}[a-z0-9])?$/;

  // Accepts "my-store", "my-store.myshopify.com", "https://my-store.myshopify.com/...",
  // or "https://admin.shopify.com/store/my-store/...". Returns the bare handle.
  function normaliseHandle(raw) {
    var s = String(raw || '').trim().toLowerCase().replace(/^https?:\/\//, '');
    var m = s.match(/^admin\.shopify\.com\/store\/([^\/?#]*)/);
    if (m) return m[1];
    m = s.match(/^([^\/?#]*)\.myshopify\.com(?:[\/?#]|$)/);
    if (m) return m[1];
    return s.split(/[\/?#]/)[0];
  }

  function wire(form) {
    var input = form.querySelector('input[name="shop"]');
    var error = form.querySelector('.connect-error');
    if (!input || !error) return;

    function fail(message) {
      input.setAttribute('aria-invalid', 'true');
      error.textContent = message;
      input.focus();
    }

    input.addEventListener('input', function () {
      input.setAttribute('aria-invalid', 'false');
      error.textContent = '';
    });

    form.addEventListener('submit', function (e) {
      e.preventDefault();
      var handle = normaliseHandle(input.value);
      if (!handle) return fail('Enter your store address, for example my-store.');
      if (!HANDLE.test(handle)) {
        return fail('That does not look like a store address. Use the letters, numbers and hyphens in your store name, for example my-store.');
      }
      window.location.assign('https://admin.shopify.com/store/' + handle + '/oauth/install?client_id=' + CLIENT_ID);
    });
  }

  document.querySelectorAll('form[data-connect]').forEach(wire);
})();
