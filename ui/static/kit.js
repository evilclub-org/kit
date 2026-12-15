// evil club kit: the little the server can't do. Every page works without it.
//   data-confirm="text"  two-click buttons: the first click arms and shows the text, the second acts
//   data-key="u"         keyboard shortcut: clicks the element, or focuses it if it's a field
//   data-refresh="60"    on <body>: reload every N seconds while visible, and on focus when stale,
//                        unless something has been typed
//   pre.k-code[data-copy] adds a copy button
//   data-copy="text"     on anything else: a click copies the text, the element pops, and a
//                        note says what was copied (with a swatch when it's a colour)
//   .k-side-toggle       on phones, opens the sidebar as a sheet (key m)
//   range data-labels    the word for each step shows in its <output> as you slide
//   .k-rank              ↑/↓ move items in place (no reload) and a mouse can drag them
//   .k-def               a definition card: hover or focus shows it, a tap toggles it
//   Kit.copy(text), Kit.say(text)  for a page's own scripts
(() => {
  "use strict";
  const sound = (name, arg) => window.EvilSound && window.EvilSound.play(name, arg); // if fx/sound.js is on

  // ---- two-click buttons ----
  const ARM_MS = 4000;
  document.addEventListener("click", (e) => {
    const el = e.target.closest("[data-confirm]");
    if (!el) return;
    if (el.classList.contains("k-armed")) return; // second click: let it through
    e.preventDefault();
    e.stopImmediatePropagation();
    el.dataset.kitText = el.textContent;
    el.textContent = el.dataset.confirm;
    el.classList.add("k-armed");
    clearTimeout(el._kitTimer);
    el._kitTimer = setTimeout(() => disarm(el), ARM_MS);
  }, true);
  const disarm = (el) => {
    if (!el.classList.contains("k-armed")) return;
    el.classList.remove("k-armed");
    el.textContent = el.dataset.kitText;
  };
  document.addEventListener("focusout", (e) => {
    const el = e.target.closest && e.target.closest(".k-armed");
    if (el) setTimeout(() => disarm(el), 150); // after a click on it lands
  });

  // ---- keyboard shortcuts ----
  const typing = (el) => el && (el.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(el.tagName));
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && typing(document.activeElement)) { document.activeElement.blur(); return; }
    if (e.ctrlKey || e.metaKey || e.altKey || typing(e.target)) return;
    const el = document.querySelector(`[data-key="${CSS.escape(e.key)}"]`);
    if (!el) return;
    e.preventDefault();
    if (typing(el)) el.focus();
    else el.click();
  });

  // ---- auto refresh ----
  const every = Number(document.body.dataset.refresh) * 1000;
  if (every > 0) {
    let dirty = false, loaded = Date.now();
    document.addEventListener("input", () => { dirty = true; });
    const maybe = () => {
      if (dirty || document.hidden || typing(document.activeElement)) return;
      if (Date.now() - loaded >= every) location.reload();
    };
    setInterval(maybe, 5000);
    window.addEventListener("focus", maybe);
    document.addEventListener("visibilitychange", maybe);
  }

  // ---- notes: a short message above the status bar ----
  let note, noteTimer;
  const say = (text, colour) => {
    if (!note) {
      note = document.createElement("div");
      note.className = "k-note-pop";
      note.setAttribute("role", "status");
      document.body.append(note);
    }
    note.replaceChildren();
    if (colour) {
      const sw = document.createElement("span");
      sw.className = "k-note-swatch";
      sw.style.background = colour;
      note.append(sw);
    }
    note.append(text);
    note.classList.remove("k-show");
    void note.offsetWidth; // restart the animation
    note.classList.add("k-show");
    clearTimeout(noteTimer);
    noteTimer = setTimeout(() => note.classList.remove("k-show"), 2200);
  };

  // ---- copying ----
  // The clipboard API only exists on https and localhost; on http (a phone on the LAN) fall
  // back to selecting a hidden field.
  const copy = async (text) => {
    try { await navigator.clipboard.writeText(text); return true; } catch { /* fall back */ }
    const t = document.createElement("textarea");
    t.value = text;
    t.setAttribute("readonly", "");
    t.style.cssText = "position:fixed;top:0;left:0;opacity:0;font-size:16px";
    document.body.append(t);
    t.select();
    t.setSelectionRange(0, text.length);
    let ok = false;
    try { ok = document.execCommand("copy"); } catch { ok = false; }
    t.remove();
    return ok;
  };
  const isColour = (t) => /^#[0-9a-f]{3,8}$/i.test(t);
  const what = (t) => {
    const lines = t.split("\n").length;
    if (lines > 1) return `copied ${lines} lines`;
    return "copied " + (t.length > 44 ? t.slice(0, 43) + "…" : t);
  };
  const copied = async (el, text, label) => {
    const ok = await copy(text);
    if (!ok) { say("couldn't copy: select it and copy by hand"); return; }
    el.classList.remove("k-copied");
    void el.offsetWidth;
    el.classList.add("k-copied");
    clearTimeout(el._kitCopy);
    if (label) label.textContent = "copied ✓";
    el._kitCopy = setTimeout(() => {
      el.classList.remove("k-copied");
      if (label) label.textContent = label.dataset.kitText;
    }, 1400);
    say(what(text), isColour(text) ? text : "");
    sound("click");
  };
  document.addEventListener("click", (e) => {
    const el = e.target.closest("[data-copy]:not(pre)");
    if (!el || !el.dataset.copy) return;
    e.preventDefault();
    const label = el.querySelector(".k-copyline-act");
    if (label && !label.dataset.kitText) label.dataset.kitText = label.textContent;
    copied(el, el.dataset.copy, label);
  });

  // copy buttons on code
  for (const pre of document.querySelectorAll("pre.k-code[data-copy]")) {
    const text = pre.dataset.copy || pre.innerText;
    const b = document.createElement("button");
    b.type = "button";
    b.className = "k-btn k-code-copy";
    b.textContent = "copy";
    b.dataset.kitText = "copy";
    b.addEventListener("click", () => copied(pre, text, b));
    pre.append(b);
  }

  // ---- phone menu: the sidebar as a sheet under its button ----
  const toggle = document.querySelector(".k-side-toggle");
  const side = document.getElementById("k-side");
  if (toggle && side) {
    const set = (open) => {
      if (open && getComputedStyle(toggle).display === "none") return; // wide screen: always shown
      toggle.setAttribute("aria-expanded", String(open));
      side.classList.toggle("k-open", open);
      document.documentElement.classList.toggle("k-menu-open", open);
      if (open) {
        side.style.setProperty("--k-menu-top", toggle.getBoundingClientRect().bottom + "px");
        (side.querySelector("[aria-current]") || side.querySelector("a"))?.focus({ preventScroll: true });
      }
    };
    toggle.addEventListener("click", () => set(!side.classList.contains("k-open")));
    document.addEventListener("keydown", (e) => {
      if (e.key === "Escape" && side.classList.contains("k-open")) { set(false); toggle.focus(); }
    });
    document.addEventListener("click", (e) => {
      if (side.classList.contains("k-open") && !side.contains(e.target) && !toggle.contains(e.target)) set(false);
    });
    side.addEventListener("click", (e) => { if (e.target.closest("a")) set(false); });
    addEventListener("resize", () => { if (side.classList.contains("k-open")) set(false); });
  }

  // ---- slider words ----
  document.addEventListener("input", (e) => {
    const r = e.target;
    if (r.type !== "range" || !r.dataset.labels) return;
    const word = r.dataset.labels.split("|")[r.value - r.min] || r.value;
    const out = r.form ? r.form.querySelector(`output[for="${CSS.escape(r.id)}"]`) : null;
    if (out) out.textContent = word;
    r.setAttribute("aria-valuetext", word);
    sound("slide", r.value - r.min + 1);
  });

  // ---- rank lists ----
  for (const list of document.querySelectorAll(".k-rank")) {
    const live = list.parentElement.querySelector("[aria-live]");
    const items = () => [...list.querySelectorAll(".k-rank-item")];
    const renumber = () => items().forEach((li, i, all) => {
      li.querySelector(".k-rank-n").textContent = i + 1;
      const [up, down] = li.querySelectorAll(".k-rank-btn");
      up.value = i + ":up";
      down.value = i + ":down";
      up.disabled = i === 0;
      down.disabled = i === all.length - 1;
    });
    const announce = (li) => {
      if (live) live.textContent = `${li.querySelector(".k-rank-label").textContent} is now number ${items().indexOf(li) + 1}.`;
    };
    list.addEventListener("click", (e) => {
      const b = e.target.closest(".k-rank-btn");
      if (!b) return;
      e.preventDefault();
      const li = b.closest(".k-rank-item");
      const up = b.value.endsWith(":up");
      if (up && li.previousElementSibling) list.insertBefore(li, li.previousElementSibling);
      else if (!up && li.nextElementSibling) list.insertBefore(li.nextElementSibling, li);
      renumber();
      announce(li);
      sound("tick");
      const [bu, bd] = li.querySelectorAll(".k-rank-btn");
      (up ? (bu.disabled ? bd : bu) : (bd.disabled ? bu : bd)).focus();
    });
    let drag = null; // mouse only: touch uses the arrows, so scrolling still works
    list.addEventListener("pointerdown", (e) => {
      const li = e.target.closest(".k-rank-item");
      if (!li || e.target.closest("button") || e.button !== 0 || e.pointerType !== "mouse") return;
      drag = { li, id: e.pointerId };
      li.setPointerCapture(e.pointerId);
      li.classList.add("k-dragging");
    });
    list.addEventListener("pointermove", (e) => {
      if (!drag || e.pointerId !== drag.id) return;
      const before = items().find((o) => o !== drag.li && e.clientY < o.getBoundingClientRect().top + o.offsetHeight / 2) || null;
      if (before !== drag.li.nextElementSibling) { list.insertBefore(drag.li, before); renumber(); sound("tick"); }
    });
    const end = (e) => {
      if (!drag || e.pointerId !== drag.id) return;
      drag.li.classList.remove("k-dragging");
      announce(drag.li);
      drag = null;
    };
    list.addEventListener("pointerup", end);
    list.addEventListener("pointercancel", end);
  }

  // ---- definitions: hover and focus are CSS; this adds tap to toggle, Escape, and keeps the
  // card inside the screen ----
  const defs = document.querySelectorAll(".k-def");
  const fit = (d) => {
    const card = d.querySelector(".k-def-card");
    card.style.setProperty("--shift", "0px");
    const r = card.getBoundingClientRect(), pad = 8;
    const shift = r.left < pad ? pad - r.left : r.right > innerWidth - pad ? innerWidth - pad - r.right : 0;
    card.style.setProperty("--shift", shift + "px");
  };
  for (const d of defs) {
    d.addEventListener("mouseenter", () => { fit(d); sound("dun"); });
    d.addEventListener("focusin", () => fit(d));
    d.querySelector(".k-def-term").addEventListener("click", (e) => {
      e.stopPropagation();
      fit(d);
      d.classList.toggle("k-open");
    });
  }
  if (defs.length) {
    document.addEventListener("click", () => defs.forEach((d) => d.classList.remove("k-open")));
    document.addEventListener("keydown", (e) => { if (e.key === "Escape") defs.forEach((d) => d.classList.remove("k-open")); });
  }

  window.Kit = { copy, say };
})();
