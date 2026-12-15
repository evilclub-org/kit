// The Evil Club axolotl. It wanders the bottom of the page and, when idle, sits, drinks coffee,
// types, reads, stargazes (the sky fills with stars), roasts a marshmallow, naps, or waves at
// your cursor. Click it and it hops; drag it to carry it around and drop it.
//
// Sprites are strings of pixels (facing right), stacked as layers per pose, drawn on the same
// pixel grid as the fire and stars. Two ways to use it, each on its own:
//   page:  <body data-fx="axolotl">  it wanders along the bottom of the screen
//   box:   {{axolotl}}  it lives inside that box and never leaves it
(() => {
  'use strict';
  if (window.__evilAxolotl) return; // the script may be included more than once
  window.__evilAxolotl = true;

  const PAD = 8;    // empty columns on each side for props
  const SKY = 8;    // empty rows above for stars, steam and z's
  const BW = 26;    // body width in pixels
  const FW = BW + 2 * PAD, FH = SKY + 12; // frame size; local row 11 is the ground

  // dusk palette, shared with the fire and stars:
  // o ink, r gills, e eyes/mouth, g slate (fin, props), w paper (mug, screen, pages), y toasted, s steam
  const COLORS = { o: '#eceae3', r: '#b37385', e: '#121211', g: '#545480', w: '#fbfbf8', y: '#f5a885', s: '#8d8aa6' };

  /* ---------- parts ---------- */

  const TAIL = {
    up: ['gg......', 'ggo.....', '.goo....', '..ooo...', '...oooo.'],
    flat: ['........', 'gg......', 'ggoo....', '.gooooo.'],
  };
  const BODY = ['..oooooooooo', '.ooooooooooo', 'oooooooooooo', '.oooooooooo.'];
  // a round head, face turned toward you: two eyes side by side, a small mouth between them
  const HEAD = {
    front: ['...oooo..', '..oooooo.', '.oooooooo', '.ooeooeoo', '.oooooooo', '.oooeeooo', '..oooooo.'],
    up:    ['...oooo..', '..oooooo.', '.ooeooeoo', '.oooooooo', '.oooeeooo', '.oooooooo', '..oooooo.'],
    sleep: ['...oooo..', '..oooooo.', '.oooooooo', '.oooooooo', '.oeeoeeoo', '.oooooooo', '..oooooo.'],
  };
  const head = (name, blink) => (blink && name !== 'sleep' ? HEAD[name].map((r) => (r.includes('eooe') ? r.replace(/e/g, 'o') : r)) : HEAD[name]);
  // three frilly fronds per side, drawn behind the head; two frames so they sway
  const GILLS = {
    a: ['...r.r.....r.', '....rr....r..', 'r.r..r...rr.r', '.rr......r...', '..rrr........', '.r..rr.......'],
    b: ['....r.r....r.', '....rr.....r.', '.r.r.r...rr.r', 'r.rr.....r...', '..rrr........', 'r...rr.......'],
  };
  const LEGS = {
    stand: ['.oo.......oo..', '.ooo......ooo.'],
    stepA: ['.oo.......oo..', '.ooo..........'],
    stepB: ['.oo.......ooo.', '...........ooo'],
    tuck:  ['ooooo....oooo.'],
    dangle: ['.oo.......oo..', '..o........o..'],
  };
  // front leg reaching out under the chin: [rows, dx, dy] from the shoulder
  const ARM = {
    forward: [['oooooo'], 0, 0],
    tap: [['oooo.', '....o'], 0, -1],
    lift: [['oooooo'], 0, 0],
    sip: [['....o', '...o.', 'ooo..'], 0, -2],
    waveUp: [['....o', '...o.', '..o..', 'oo...'], 1, -3],
    waveDown: [['oooooo'], 0, 0],
    stick: [['......g', '.....g.', '....g..', 'ooog...'], 0, -3],
  };
  const MUG = ['yyyy.', 'yyyy.y', 'yyyy.y', 'yyyy.'];
  const STEAM = [['..s', '.s.', '..s'], ['.s.', '..s', '.s.']];
  const LAPTOP = (t) => {
    const lines = ['wgwwg', 'wggww', 'wwggw', 'wgggw', 'wwwww'];
    return ['ggggggg', ...[0, 1, 2].map((i) => `g${lines[(t + i) % lines.length]}g`), 'ggggggg', '.gggggggg'];
  };
  const BOOK = (t) => [t % 6 < 5 ? 'wwww.wwww' : 'wwwwwwww.', 'wssw.wssw', 'wwsw.wsws', 'wssw.wwsw', 'ggggggggg'];
  const MARSH = [['ww', 'ww'], ['wy', 'yw'], ['yy', 'yy']];
  const STAR = [['.s.', 'sws', '.s.'], ['...', '.w.', '...'], ['...', '.s.', '...'], ['...', '...', '...']];
  const STARS = [[17, -6], [23, -8], [28, -4], [12, -7]];
  const Z = ['ssss', '..s.', '.s..', 'ssss'];
  const ZS = [[22, -1], [24, -4], [27, -7]];

  /* ---------- poses: [x, y, rows] layers in body coordinates ---------- */

  const gills = (t, dy = 0) => [10, -1 + dy, t % 2 ? GILLS.b : GILLS.a];
  const arm = (name, y) => (name ? [[19 + ARM[name][1], y + ARM[name][2], ARM[name][0]]] : []);
  const standing = (legs, t, a, b) => [
    [0, 3, TAIL.up], gills(t), [5, 6, BODY], [5, 10, LEGS[legs]], [14, 2, head('front', b)], ...arm(a, 9),
  ];
  const sitting = (t, h = 'front', a = null, b = false) => [
    [0, 5, TAIL.flat], gills(t, 1), [5, 7, BODY], [5, 11, LEGS.tuck], [14, 3, head(h, b)], ...arm(a, 10),
  ];

  const POSES = {
    stand: (t, legs, b) => standing(legs, Math.floor(t / 6), null, b),
    sit: (t, _, b) => sitting(Math.floor(t / 8), 'front', null, b),
    coffee: (t, _, b) => t % 40 < 28
      ? [...sitting(Math.floor(t / 8), 'front', 'lift', b), [25, 6, MUG], [25, 2, STEAM[Math.floor(t / 4) % 2]]]
      : [...sitting(0, 'front', 'sip', b), [23, 3, MUG]],
    type: (t, _, b) => [...sitting(Math.floor(t / 8), 'front', Math.floor(t / 2) % 2 ? 'forward' : 'tap', b), [25, 5, LAPTOP(Math.floor(t / 3))]],
    read: (t, _, b) => [...sitting(0, 'front', 'forward', b), [25, 4, BOOK(Math.floor(t / 4))]],
    stars: (t, _, b) => [...sitting(Math.floor(t / 10), 'up', null, b), ...STARS.map(([x, y], i) => [x, y, STAR[(Math.floor(t / 3) + i * 2) % STAR.length]])],
    roast: (t, _, b) => [...sitting(Math.floor(t / 8), 'front', 'stick', b), [25, 5, MARSH[Math.min(2, Math.floor(t / 50))]]],
    sleep: (t) => [[0, 6, TAIL.flat], gills(0, 3), [5, 8, BODY], [14, 5, HEAD.sleep],
      ...ZS.filter((_, i) => (i + Math.floor(t / 6)) % 3 !== 0).map(([x, y]) => [x, y, Z])],
    wave: (t, _, b) => standing('stand', 0, Math.floor(t / 4) % 2 ? 'waveUp' : 'waveDown', b),
  };

  // idle activities: length in ticks (a tick is 50ms)
  const ACTS = {
    sit: [60, 120], coffee: [100, 160], type: [100, 180], read: [100, 180],
    stars: [140, 220], sleep: [160, 260], roast: [120, 160], wave: [24, 24],
  };
  const RANDOM_ACTS = ['sit', 'coffee', 'type', 'read', 'stars', 'sleep', 'roast'];

  /* ---------- drawing ---------- */

  function frame({ pose = 'stand', t = 0, legs = 'stand', facing = 1, blink = false }) {
    const g = Array.from({ length: FH }, () => Array(FW).fill('.'));
    for (const [x, y, rows] of POSES[pose](t, legs, blink)) {
      rows.forEach((row, dy) => [...row].forEach((c, dx) => {
        const gx = PAD + x + dx, gy = SKY + y + dy;
        if (c !== '.' && gx >= 0 && gx < FW && gy >= 0 && gy < FH) g[gy][gx] = c;
      }));
    }
    return facing < 0 ? g.map((r) => r.reverse()) : g;
  }

  function paint(ctx, g, sticker) {
    ctx.clearRect(0, 0, ctx.canvas.width, ctx.canvas.height);
    const off = sticker ? 2 : 0;
    if (sticker) { // die-cut border
      ctx.fillStyle = COLORS.w;
      g.forEach((row, y) => row.forEach((c, x) => { if (c !== '.') ctx.fillRect(x + off - 2, y + off - 2, 5, 5); }));
      ctx.fillStyle = '#292b47';
      g.forEach((row, y) => row.forEach((c, x) => { if (c !== '.') ctx.fillRect(x + off - 1, y + off - 1, 3, 3); }));
    }
    g.forEach((row, y) => row.forEach((c, x) => {
      if (c === '.') return;
      ctx.fillStyle = COLORS[c];
      ctx.fillRect(x + off, y + off, 1, 1);
    }));
  }

  // The Konami sticker: the axolotl with its coffee, die-cut.
  function drawSticker(canvas) {
    const g = frame({ pose: 'coffee', t: 2 }).slice(SKY - 4);
    canvas.width = FW + 4; canvas.height = g.length + 4;
    paint(canvas.getContext('2d'), g, true);
  }
  window.EvilAxolotl = { drawSticker, frame, paint, FW, FH };

  /* ---------- behaviour ---------- */

  const still = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const scale = () => (innerWidth < 640 ? 3 : 4); // keep in step with fire.js and stars.js
  const rand = (a, b) => a + Math.random() * (b - a);
  const pick = (xs) => xs[Math.floor(Math.random() * xs.length)];
  const play = (n) => window.EvilSound && window.EvilSound.play(n);
  const GRAVITY = 1.2; // px per tick, per tick

  // host is <body> (page) or its box; everything below is measured inside it
  function spawn(host, page) {
    let S = scale();
    const el = document.createElement('button');
    el.type = 'button';
    el.className = page ? 'axolotl' : 'axolotl k-fx-axo-tank';
    el.setAttribute('aria-label', 'Pet the axolotl');
    el.setAttribute('data-sound', '');
    const cv = document.createElement('canvas');
    cv.width = FW; cv.height = FH;
    el.append(cv);
    host.append(el);
    const ctx = cv.getContext('2d');
    const size = () => {
      S = scale();
      cv.style.width = FW * S + 'px';
      cv.style.height = FH * S + 'px';
    };
    size();

    const box = () => (page ? { left: 0, bottom: innerHeight, width: innerWidth, height: innerHeight } : host.getBoundingClientRect());
    const maxX = () => Math.max(0, box().width - BW * S);
    const FLOOR = () => parseFloat(getComputedStyle(el).bottom) || 0;

    // x: left edge of the body in px; y: px above the floor; act: {name, start, end}
    const s = { x: Math.min(box().width * 0.2, maxX()), y: 0, vy: 0, held: false, dir: 1, target: null, step: 0,
                tick: 0, act: null, blink: false, waved: -Infinity, rest: 0 };

    // stargazing lights the sky of whatever it lives in: the page, or its own box
    const starsOn = (on) => host.dispatchEvent(new CustomEvent('evil:stars', { bubbles: true, detail: { on } }));
    function startAct(name) {
      const [a, b] = ACTS[name];
      s.act = { name, start: s.tick, end: s.tick + Math.round(rand(a, b)) };
      if (name === 'stars') starsOn(true);
    }
    function stopAct() {
      if (s.act && s.act.name === 'stars') starsOn(false);
      s.act = null;
    }
    function walkTo(x) {
      s.target = Math.round(Math.max(0, Math.min(maxX(), x)) / S) * S; // land on the pixel grid
      s.dir = s.target > s.x ? 1 : -1;
    }
    function choose() {
      if (s.tick < s.rest) return; // stays put for a while after being dropped
      if (Math.random() < 0.35) walkTo(rand(0, maxX()));
      else startAct(pick(RANDOM_ACTS));
    }
    function hop(v = 5) { stopAct(); s.target = null; s.vy = v; }

    function draw() {
      let pose = 'stand', t = 0;
      if (s.act && !s.held && s.y === 0) { pose = s.act.name; t = s.tick - s.act.start; }
      const legs = s.held || s.y > 0 ? 'dangle' : s.target !== null ? (s.step % 2 ? 'stepA' : 'stepB') : 'stand';
      paint(ctx, frame({ pose, t, legs, facing: s.dir, blink: s.blink }));
      const x = Math.round(s.x / S) * S;
      el.style.transform = `translate(${x - PAD * S}px, ${-Math.round(s.y)}px)`;
    }

    if (still) {
      s.act = { name: 'sit', start: 0, end: Infinity };
      draw();
      addEventListener('resize', () => { size(); draw(); });
      return;
    }

    const timer = setInterval(() => {
      if (!el.isConnected) { clearInterval(timer); return; } // its box was removed
      s.tick++;
      if (s.held) { draw(); return; }
      if (s.y > 0 || s.vy > 0) { // in the air: jumping or dropped
        s.vy -= GRAVITY;
        s.y = Math.max(0, s.y + s.vy);
        if (s.y === 0) {
          if (s.vy < -6) { el.classList.add('land'); setTimeout(() => el.classList.remove('land'), 160); play('thud'); }
          s.vy = 0;
        }
      } else if (s.target !== null) {
        s.x += 2 * s.dir;
        if (s.tick % 4 === 0) s.step++;
        if ((s.dir > 0 && s.x >= s.target) || (s.dir < 0 && s.x <= s.target)) { s.x = s.target; s.target = null; }
      } else if (s.act) {
        if (s.tick >= s.act.end) stopAct();
      } else if (s.tick % 50 === 0) choose();
      if (s.tick % 80 === 0) { s.blink = true; setTimeout(() => { s.blink = false; }, 150); }
      draw();
    }, 50);

    // "evil:axolotl-do" on its box asks for one thing: hop, wave, or any act (sit, coffee, …)
    if (!page) host.addEventListener('evil:axolotl-do', (e) => {
      if (s.held) return;
      const what = e.detail;
      if (what === 'hop') { hop(); play('squeak'); return; }
      if (what === 'walk') { stopAct(); walkTo(s.x > maxX() / 2 ? rand(0, maxX() / 3) : rand(maxX() * 2 / 3, maxX())); return; }
      if (!ACTS[what]) return;
      stopAct(); s.target = null; s.rest = s.tick + 40;
      startAct(what);
    });

    // waves when the cursor comes near, at most every 15 s
    addEventListener('pointermove', (e) => {
      if (!el.isConnected) return;
      if (s.held || s.y > 0 || s.target !== null || (s.act && s.act.name !== 'sit') || s.tick - s.waved < 300) return;
      const r = cv.getBoundingClientRect();
      const cx = r.left + r.width / 2, cy = r.top + r.height * 0.7;
      const d = Math.hypot(e.clientX - cx, e.clientY - cy);
      if (d > 180 || d < 40) return;
      s.dir = e.clientX > cx ? 1 : -1;
      s.waved = s.tick;
      stopAct();
      startAct('wave');
    }, { passive: true });

    // drag and drop: pick it up, carry it around its home, let go and it falls back down. A click hops.
    let grab = null; // { dx, dy, sx, sy, moved }
    el.addEventListener('pointerdown', (e) => {
      if (e.button !== 0) return;
      const r = el.getBoundingClientRect();
      grab = { dx: e.clientX - (r.left + PAD * S), dy: r.bottom - e.clientY, sx: e.clientX, sy: e.clientY, moved: false };
      el.setPointerCapture(e.pointerId);
    });
    el.addEventListener('pointermove', (e) => {
      if (!grab) return;
      if (!grab.moved) {
        if (Math.hypot(e.clientX - grab.sx, e.clientY - grab.sy) < 5) return;
        grab.moved = true;
        s.held = true; s.target = null; s.vy = 0;
        stopAct();
        el.classList.add('held');
        play('squeak');
      }
      const b = box();
      const x = Math.min(Math.max(e.clientX - grab.dx - b.left, 0), maxX());
      if (Math.abs(x - s.x) > 1) s.dir = x > s.x ? 1 : -1;
      s.x = x;
      s.y = Math.min(Math.max(b.bottom - FLOOR() - e.clientY - grab.dy, 0), Math.max(0, b.height - FLOOR() - FH * S));
      draw();
    });
    const release = () => {
      if (!grab) return;
      if (grab.moved) { s.held = false; s.rest = s.tick + 60; el.classList.remove('held'); }
      else { hop(); play('squeak'); }
      grab = null;
    };
    el.addEventListener('pointerup', release);
    el.addEventListener('pointercancel', release);
    el.addEventListener('click', (e) => { if (e.detail === 0) { hop(); play('squeak'); } }); // keyboard Enter/Space

    // type "axolotl" anywhere and it jumps for joy and waves
    addEventListener('evil:axolotl', () => {
      if (s.held || !el.isConnected) return;
      hop(9);
      play('jingle');
      setTimeout(() => { if (!s.held) startAct('wave'); }, 900);
    });

    addEventListener('resize', () => { size(); s.x = Math.min(s.x, maxX()); });
    draw();
  }

  const start = () => {
    if ((document.body.dataset.fx || '').split(' ').includes('axolotl')) spawn(document.body, true);
    document.querySelectorAll('.k-fxbox[data-fx~="axolotl"]').forEach((el) => spawn(el, false));
  };
  // for boxes added later: EvilFx.axolotl(el)
  (window.EvilFx = window.EvilFx || {}).axolotl = (el) => spawn(el, false);
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
  else start();
})();
