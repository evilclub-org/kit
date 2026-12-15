// Little 8-bit sounds, synthesized with Web Audio (no audio files).
//   EvilSound.play('click' | 'hover' | 'squeak' | 'tick' | 'slide' | 'glitch' | 'dun' | 'jingle' | 'submit', arg?)
// Sound only starts after the visitor's first click or key press (browsers require that).
// <body data-fx="sound"> also adds a click on every link and button, and a blip on command boxes.
(() => {
  'use strict';
  if (window.EvilSound) return;

  let ac = null;
  const ctx = () => {
    if (!ac) {
      const AC = window.AudioContext || window.webkitAudioContext;
      if (!AC) return null;
      ac = new AC();
    }
    if (ac.state === 'suspended') ac.resume();
    return ac;
  };

  // one short note: square/triangle wave with a quick attack and decay, optional pitch slide
  function note(freq, { at = 0, len = 0.08, type = 'square', vol = 0.06, to = null } = {}) {
    const a = ctx();
    if (!a) return;
    const t = a.currentTime + at;
    const o = a.createOscillator(), g = a.createGain();
    o.type = type;
    o.frequency.setValueAtTime(freq, t);
    if (to) o.frequency.exponentialRampToValueAtTime(to, t + len);
    g.gain.setValueAtTime(0, t);
    g.gain.linearRampToValueAtTime(vol, t + 0.005);
    g.gain.exponentialRampToValueAtTime(0.0001, t + len);
    o.connect(g).connect(a.destination);
    o.start(t);
    o.stop(t + len + 0.02);
  }

  const SOUNDS = {
    hover: () => note(1320, { len: 0.03, type: 'triangle', vol: 0.025 }),
    click: () => { note(660, { len: 0.05 }); note(990, { at: 0.04, len: 0.06 }); },
    tick: () => note(1760, { len: 0.025, type: 'triangle', vol: 0.03 }),
    slide: (v = 3) => note(330 * Math.pow(1.26, v - 1), { len: 0.06, type: 'triangle', vol: 0.045 }),
    squeak: () => note(700, { len: 0.12, type: 'triangle', vol: 0.06, to: 1600 }),
    glitch: () => [0, 1, 2, 3].forEach((i) => note(220 + Math.random() * 900, { at: i * 0.03, len: 0.03, vol: 0.03 })),
    dun: () => { note(196, { len: 0.18, type: 'triangle', vol: 0.07 }); note(147, { at: 0.12, len: 0.3, type: 'triangle', vol: 0.07 }); },
    jingle: () => [523, 659, 784, 1047, 784, 1047].forEach((f, i) => note(f, { at: i * 0.08, len: 0.1 })),
    thud: () => note(140, { len: 0.12, type: 'triangle', vol: 0.08, to: 70 }),
    submit: () => [392, 523, 659, 784].forEach((f, i) => note(f, { at: i * 0.07, len: 0.12 })),
  };

  function play(name, arg) {
    if (!SOUNDS[name] || matchMedia('(prefers-reduced-motion: reduce)').matches && name === 'glitch') return;
    try { SOUNDS[name](arg); } catch { /* audio unavailable */ }
  }
  window.EvilSound = { play };

  // generic sounds: clicks on links and buttons, a soft blip when hovering the big boxes
  if (!(document.body.dataset.fx || '').split(' ').includes('sound')) return;
  document.addEventListener('click', (e) => {
    const el = e.target.closest('a, button');
    if (el && !el.hasAttribute('data-sound')) play('click');
  });
  document.addEventListener('pointerover', (e) => {
    const el = e.target.closest('.k-cmd, .box');
    if (el && !el.contains(e.relatedTarget)) play('hover');
  });
})();
