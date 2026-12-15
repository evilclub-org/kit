// Pixel stars. Two ways to use it, each on its own:
//   page:  <body data-fx="stars">  a few dim stars behind the page; the sky fills in while a
//          page-wide axolotl stargazes (it sends "evil:stars" from <body>)
//   box:   <div data-fx="stars">   a full twinkling night sky inside that box, with shooting stars
(() => {
  'use strict';
  if (window.__evilStars) return; // the script may be included more than once
  window.__evilStars = true;
  const still = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const cell = () => (innerWidth < 640 ? 3 : 4); // same pixel size as the fire and the axolotl

  function sky(host, page) {
    const canvas = document.createElement('canvas');
    canvas.className = page ? 'k-fx-stars-page' : 'k-fx-layer';
    canvas.setAttribute('aria-hidden', 'true');
    host.prepend(canvas);
    const ctx = canvas.getContext('2d');
    // a box with data-dim starts dark like the page sky, and lights when told to
    let W, H, stars = [], level = page || host.hasAttribute('data-dim') ? 0 : 1, target = level, shoot = null;

    function resize() {
      const c = cell();
      const w = page ? innerWidth : host.clientWidth, h = page ? innerHeight : host.clientHeight;
      W = Math.max(1, Math.ceil(w / c));
      H = Math.max(1, Math.ceil(h / c));
      canvas.width = W; canvas.height = H;
      stars = Array.from({ length: Math.round((W * H) / (page ? 260 : 90)) }, (_, i) => ({
        x: Math.floor(Math.random() * W),
        y: Math.floor(Math.random() * H * 0.85),
        always: i % 3 === 0, // a third are always out
        phase: Math.random() * Math.PI * 2,
        speed: 0.6 + Math.random() * 1.6,
        big: Math.random() < 0.08,
      }));
    }

    function draw(t) {
      ctx.clearRect(0, 0, W, H);
      for (const s of stars) {
        const tw = still ? 1 : 0.55 + 0.45 * Math.sin(t * s.speed + s.phase);
        const a = (s.always ? 0.25 + 0.5 * level : level) * tw;
        if (a < 0.02) continue;
        ctx.fillStyle = `rgba(251, 251, 248, ${a})`;
        ctx.fillRect(s.x, s.y, 1, 1);
        if (s.big && a > 0.5) { // a little cross for the bright ones
          ctx.fillStyle = `rgba(251, 251, 248, ${a * 0.35})`;
          ctx.fillRect(s.x - 1, s.y, 1, 1); ctx.fillRect(s.x + 1, s.y, 1, 1);
          ctx.fillRect(s.x, s.y - 1, 1, 1); ctx.fillRect(s.x, s.y + 1, 1, 1);
        }
      }
      if (shoot) {
        for (let i = 0; i < 6; i++) {
          ctx.fillStyle = `rgba(251, 251, 248, ${(1 - i / 6) * level})`;
          ctx.fillRect(Math.round(shoot.x - i * 2), Math.round(shoot.y - i), 1, 1);
        }
      }
    }

    // "evil:stars" {on: true|false} lights or dims the sky. The page sky listens to the page
    // axolotl only; a box listens to whatever is inside it (its own axolotl, or a button).
    const light = (e) => {
      target = e.detail && e.detail.on ? 1 : 0;
      if (still) { level = target; draw(0); }
    };
    if (page) addEventListener('evil:stars', (e) => { if (e.target === document.body) light(e); });
    else host.addEventListener('evil:stars', light);
    addEventListener('resize', () => { resize(); draw(0); });
    resize();
    draw(0);
    if (still) return;

    let last = 0;
    (function frame(ts) {
      const t = ts / 1000, dt = last ? Math.min(0.1, t - last) : 0;
      last = t;
      level += (target - level) * Math.min(1, dt * 1.5);
      if (!shoot && level > 0.8 && Math.random() < dt * 0.25) shoot = { x: Math.random() * W * 0.6, y: Math.random() * H * 0.3 };
      if (shoot) { shoot.x += dt * 90; shoot.y += dt * 45; if (shoot.x > W || shoot.y > H) shoot = null; }
      draw(t);
      if (canvas.isConnected) requestAnimationFrame(frame); // stops when its box is removed
    })(0);
  }

  const start = () => {
    if ((document.body.dataset.fx || '').split(' ').includes('stars')) sky(document.body, true);
    document.querySelectorAll('.k-fxbox[data-fx~="stars"]').forEach((el) => sky(el, false));
  };
  // for boxes added later: EvilFx.stars(el)
  (window.EvilFx = window.EvilFx || {}).stars = (el) => sky(el, false);
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
  else start();
})();
