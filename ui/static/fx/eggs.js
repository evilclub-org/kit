// Easter eggs:
//   ↑ ↑ ↓ ↓ ← → ← → B A  shows a numbered axolotl sticker. The number is kept in this browser, and
//                         filled into any <input data-sticker> (the sign-up form sends it), so the
//                         club knows who to hand a real sticker to.
//   typing "axolotl"      makes every axolotl on the page jump for joy and wave.
// Needs fx/axolotl.js on the page for the sticker picture. EvilEggs.sticker() shows it on purpose.
(() => {
  'use strict';
  if (window.EvilEggs) return;
  const KONAMI = ['arrowup', 'arrowup', 'arrowdown', 'arrowdown', 'arrowleft', 'arrowright', 'arrowleft', 'arrowright', 'b', 'a'];
  const KEY = 'evilclub.sticker';
  let pos = 0, typed = '';

  function number() {
    let n = null;
    try { n = localStorage.getItem(KEY); } catch { /* storage blocked */ }
    if (!/^\d{4}$/.test(n || '')) {
      n = String(1 + Math.floor(Math.random() * 999)).padStart(4, '0');
      try { localStorage.setItem(KEY, n); } catch { /* storage blocked */ }
    }
    return n;
  }
  const fill = (n) => document.querySelectorAll('input[data-sticker]').forEach((i) => { i.value = n; });

  // a native dialog: it traps focus, Escape closes it, and focus returns where it was
  function sticker() {
    if (document.querySelector('dialog.k-sticker[open]')) return;
    const n = number();
    const d = document.createElement('dialog');
    d.className = 'k-sticker';
    d.setAttribute('aria-label', 'your sticker');
    const cv = document.createElement('canvas');
    cv.setAttribute('aria-hidden', 'true');
    const title = Object.assign(document.createElement('p'), { className: 'k-sticker-n', textContent: 'sticker #' + n });
    const note = Object.assign(document.createElement('p'), { className: 'k-dim', textContent: 'claim it at your first meetup.' });
    const ok = Object.assign(document.createElement('button'), { type: 'button', className: 'k-cmd', textContent: 'ok' });
    d.append(cv, title, note, ok);
    if (window.EvilAxolotl) window.EvilAxolotl.drawSticker(cv);
    else cv.remove();
    document.body.append(d);
    ok.addEventListener('click', () => d.close());
    d.addEventListener('click', (e) => { if (e.target === d) d.close(); }); // a click on the backdrop
    d.addEventListener('close', () => d.remove());
    d.showModal();
    ok.focus();
    fill(n);
    window.dispatchEvent(new CustomEvent('evil:sticker', { detail: { number: n } }));
    window.EvilSound && window.EvilSound.play('jingle');
  }

  document.addEventListener('keydown', (e) => {
    const el = e.target;
    if (e.metaKey || e.ctrlKey || e.altKey) return;
    if (el && (el.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(el.tagName)) && el.type !== 'range') return;
    const k = (e.key || '').toLowerCase();
    pos = k === KONAMI[pos] ? pos + 1 : (k === KONAMI[0] ? 1 : 0);
    if (pos === KONAMI.length) { pos = 0; sticker(); }
    if (k.length === 1) {
      typed = (typed + k).slice(-7);
      if (typed === 'axolotl') { typed = ''; window.dispatchEvent(new Event('evil:axolotl')); }
    }
  });

  // a sticker found on an earlier visit still goes with the form
  const start = () => { try { const n = localStorage.getItem(KEY); if (/^\d{4}$/.test(n || '')) fill(n); } catch { /* storage blocked */ } };
  window.EvilEggs = { sticker };
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
  else start();
})();
