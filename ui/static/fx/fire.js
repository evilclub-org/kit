// Pixel fire: the classic "Doom fire" cellular automaton, in dusk colours. Each cell holds a heat
// index into a palette; heat spreads upward, drifts sideways and decays. Two ways to use it:
//   page:  <body data-fx="fire">  along the bottom of the screen
//   box:   <div class="k-fxbox" data-fx="fire">  along the bottom of that box ({{fire}})
(() => {
  'use strict';
  if (window.__evilFire) return;
  window.__evilFire = true;
  const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const cell = () => (innerWidth < 640 ? 3 : 4); // same pixel size as the stars and the axolotl
  const MAX = 36;

  // The dusk palette in bands, coolest to hottest: slate-violet, mauve, peach, warm, paper.
  // Heat 0 is empty; the coolest band fades in so the flame tips blend into the night.
  const BANDS = [[6, '545480'], [12, 'b37385'], [18, 'f5a885'], [23, 'ffc79e'], [MAX + 1, 'fbfbf8']];
  const PAL = Array.from({ length: MAX + 1 }, (_, i) => {
    if (i === 0) return [0, 0, 0, 0];
    const n = parseInt(BANDS.find(([upTo]) => i < upTo)[1], 16);
    const a = i < 6 ? Math.round((i / 6) * 200) : 255;
    return [(n >> 16) & 255, (n >> 8) & 255, n & 255, a];
  });

  function fire(host, page) {
    const canvas = document.createElement('canvas');
    canvas.className = page ? 'k-fx-fire-page' : 'k-fx-layer k-fx-fire-box';
    canvas.setAttribute('aria-hidden', 'true');
    host.appendChild(canvas);
    const ctx = canvas.getContext('2d');
    let W = 0, H = 0, CELL = cell(), DECAY = 7, heat, img;
    let power = Math.max(0, Math.min(1.6, parseFloat(host.dataset && host.dataset.heat) || 1));
    if (!page) host.addEventListener('evil:fire', (e) => { power = Math.max(0, Math.min(1.6, +e.detail.heat || 0)); });
    const width = () => (page ? innerWidth : host.clientWidth);

    function step() {
      // feed the bottom row; a few cooler columns give the flames texture
      const base = (H - 1) * W;
      // host.dataset.heat (0–1) is how strong the fire burns; "evil:fire" {heat} changes it
      const hot = Math.round(22 * power), cool = Math.round(10 * power);
      for (let x = 0; x < W; x++) heat[base + x] = Math.random() < 0.75 ? hot : cool;
      for (let x = 0; x < W; x++) {
        for (let y = 1; y < H; y++) {
          const src = y * W + x;
          const p = heat[src];
          if (p === 0) { heat[src - W] = 0; continue; }
          const r = (Math.random() * 3) | 0; // sideways drift: -1, 0, +1
          const d = (Math.random() * DECAY) | 0;
          let dst = src - W - r + 1;
          if (dst < 0) dst = 0;
          heat[dst] = p > d ? p - d : 0;
        }
      }
    }
    function draw() {
      const data = img.data;
      for (let i = 0; i < heat.length; i++) {
        const c = PAL[heat[i]], j = i * 4;
        data[j] = c[0]; data[j + 1] = c[1]; data[j + 2] = c[2]; data[j + 3] = c[3];
      }
      ctx.putImageData(img, 0, 0);
    }
    function resize() {
      CELL = cell();
      DECAY = 0.4 + 1.3 * CELL; // higher = shorter flames; scaled so flames stay ~36px tall
      W = Math.max(1, Math.ceil(width() / CELL)); // 0 when loaded in a hidden tab
      H = Math.max(10, Math.ceil(canvas.clientHeight / CELL));
      canvas.width = W; canvas.height = H;
      heat = new Uint8Array(W * H);
      img = ctx.createImageData(W, H);
      if (reduce) { for (let i = 0; i < 80; i++) step(); draw(); }
    }

    let timer;
    addEventListener('resize', () => { clearTimeout(timer); timer = setTimeout(resize, 120); });
    resize();
    if (reduce) return; // one still frame of embers is enough

    let last = 0;
    (function frame(ts) {
      if (ts - last >= 33) { // ~30 fps is plenty for fire
        last = ts;
        if (W !== Math.max(1, Math.ceil(width() / cell()))) resize();
        step();
        draw();
      }
      if (canvas.isConnected) requestAnimationFrame(frame); // stops when its box is removed
    })(0);
  }

  const start = () => {
    if ((document.body.dataset.fx || '').split(' ').includes('fire')) fire(document.body, true);
    document.querySelectorAll('.k-fxbox[data-fx~="fire"]').forEach((el) => fire(el, false));
  };
  // for boxes added later: EvilFx.fire(el)
  (window.EvilFx = window.EvilFx || {}).fire = (el) => fire(el, false);
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
  else start();
})();
