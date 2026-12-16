// Text effects, for pages to look at (homepage-style), each opt-in by markup:
//   <div data-type>…</div>            types its text out quickly on load, ending on a blinking cursor
//   <span class="k-scramble" data-alt="conquer">connect</span>
//                                      scrambles into data-alt on hover, focus or tap, and back
// Without JS, or with reduced motion, the text is simply there. EvilText.type(el) replays a block.
(() => {
  'use strict';
  if (window.EvilText) return;
  const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const sound = (n) => window.EvilSound && window.EvilSound.play(n);

  // ---- typewriter ----
  function type(box) {
    if (box._kitTyping) cancelAnimationFrame(box._kitTyping);
    if (!box._kitText) { // remember the text once, so a replay starts from the real thing
      const walker = document.createTreeWalker(box, NodeFilter.SHOW_TEXT, {
        acceptNode: (n) => (n.parentElement.closest('.k-def-card') || !n.nodeValue.trim() ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT),
      });
      const nodes = [];
      while (walker.nextNode()) nodes.push(walker.currentNode);
      box._kitText = { nodes, texts: nodes.map((n) => n.nodeValue) };
    }
    const { nodes, texts } = box._kitText;
    const cursor = box.querySelector('.k-cursor') || Object.assign(document.createElement('span'), { className: 'k-cursor' });
    cursor.setAttribute('aria-hidden', 'true');
    const finish = () => { nodes.forEach((n, i) => { n.nodeValue = texts[i]; }); (nodes[nodes.length - 1] || box).after(cursor); box.style.minHeight = ''; };
    if (reduce || !nodes.length) return finish();

    box.style.minHeight = box.offsetHeight + 'px'; // no layout jump while typing
    nodes.forEach((n) => { n.nodeValue = ''; });
    const total = texts.reduce((a, t) => a + t.length, 0);
    const perFrame = Math.max(2, Math.ceil(total / 70)); // the whole block in about 1.2 s
    let i = 0, done = 0;
    const frame = () => {
      let budget = perFrame;
      while (budget > 0 && i < nodes.length) {
        const take = Math.min(budget, texts[i].length - done);
        done += take;
        budget -= take;
        nodes[i].nodeValue = texts[i].slice(0, done);
        nodes[i].after(cursor);
        if (done >= texts[i].length) { i++; done = 0; }
      }
      if (i < nodes.length) box._kitTyping = requestAnimationFrame(frame);
      else finish();
    };
    box._kitTyping = requestAnimationFrame(frame);
  }

  // ---- scramble ----
  const GLYPHS = '!<>-_\\/[]{}=+*^?#';
  // It edits its own text node rather than textContent, so the typewriter, which keeps that node,
  // still finds it; and it reads the word before the typewriter blanks it (see start).
  function scramble(el) {
    if (el._kitScramble) return;
    el._kitScramble = true;
    const original = el.textContent.trim();
    const alt = el.dataset.alt;
    const node = [...el.childNodes].find((n) => n.nodeType === 3) || el.appendChild(document.createTextNode(''));
    const set = (s) => { node.nodeValue = s; };
    let timer = null;
    const to = (target) => {
      clearInterval(timer);
      el.classList.toggle('k-alt', target === alt);
      if (reduce) { set(target); return; }
      const total = 12;
      let frame = 0;
      timer = setInterval(() => {
        frame++;
        let out = '';
        for (let i = 0; i < target.length; i++) {
          out += frame >= (total * (i + 1)) / target.length ? target[i] : GLYPHS[(Math.random() * GLYPHS.length) | 0];
        }
        set(out);
        if (frame >= total) clearInterval(timer);
      }, 30);
    };
    if (!el.hasAttribute('tabindex')) el.tabIndex = 0;
    el.addEventListener('mouseenter', () => { to(alt); sound('glitch'); });
    el.addEventListener('focus', () => to(alt));
    el.addEventListener('mouseleave', () => to(original));
    el.addEventListener('blur', () => to(original));
    el.addEventListener('click', () => to(el.classList.contains('k-alt') ? original : alt));
  }

  const start = () => {
    document.querySelectorAll('.k-scramble[data-alt]').forEach(scramble); // first: typing blanks the words
    document.querySelectorAll('[data-type]').forEach(type);
  };
  window.EvilText = { type, scramble };
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
  else start();
})();
