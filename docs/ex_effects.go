package docs

import "html/template"

// effects: stars, fire, the axolotl, sounds, text effects and easter eggs. Every demo stays in
// its box: the controls under it talk only to that box.
func effects() []Example {
	return []Example{fxPage, fxStars, fxFire, fxAxolotl, fxSound, fxType, fxScramble, fxEggs}
}

// play is a row of demo controls: each button sends one command to the box above it.
func play(label string, cmds ...[2]string) template.HTML {
	h := `<div class="d-play"><span class="d-play-label">` + template.HTMLEscapeString(label) + `</span>`
	for _, c := range cmds {
		h += `<button type="button" class="k-btn" data-do="` + template.HTMLEscapeString(c[0]) + `">` + template.HTMLEscapeString(c[1]) + `</button>`
	}
	return template.HTML(h + `</div>`)
}

var fxPage = Example{ID: "fx-page", Title: "behind a whole page",
	About: `Each effect has its own switch in <code>ui.Page.Fx</code>, and only the scripts for the ones
you turn on are loaded. Page-wide, the stars stay dim behind the text and fill in while the axolotl
stargazes, the fire burns along the bottom of the screen, and the axolotl walks above it. Use them on
pages for looking around (home, events, a portfolio), never on admin or forms. The box below is a
small page with them switched on; the buttons change only the box.`,
	Go: `site.Render(w, r, "home", ui.Page{
	Fx: ui.Fx{Stars: true, Fire: true, Axolotl: true, Sound: true},
})`,
	Play: template.HTML(`<div class="k-fxbox d-mini" data-fx="stars fire axolotl" data-dim style="height:300px" aria-label="a small page with the effects on">
  <div class="d-mini-page">
    <p class="d-mini-bar">evil club <span class="k-dim">~/events</span></p>
    <p class="d-mini-h">events</p>
    <p class="k-prompt k-small">ls ~/events</p>
    <p class="k-small k-copy">chess <span class="k-chip k-chip-hot">open</span> &nbsp; input gallery <span class="k-chip k-chip-gone">archived</span></p>
  </div>
</div>
<div class="d-play"><span class="d-play-label">switch on</span>
  <button type="button" class="k-btn" aria-pressed="true" data-mini="stars">stars</button>
  <button type="button" class="k-btn" aria-pressed="true" data-mini="fire">fire</button>
  <button type="button" class="k-btn" aria-pressed="true" data-mini="axolotl">axolotl</button>
</div>` + string(play("ask it to", [2]string{"axolotl:stars", "stargaze"}, [2]string{"axolotl:hop", "hop"}, [2]string{"axolotl:walk", "walk"}))),
}

var fxStars = Example{ID: "fx-stars", Title: "stars in a box", File: "stars",
	About: `<code>{{stars}}</code> is a box with a full pixel sky, twinkling, with the odd shooting star;
<code>{{stars 240}}</code> sets its height. A box with <code>data-dim</code> starts dark like the page
sky. Anything inside can light or dim it with an <code>evil:stars</code> event: its axolotl does when it
stargazes, and a page's own script can too.`,
	Play: play("try", [2]string{"stars:off", "dim, like a page"}, [2]string{"stars:on", "full sky"}),
	Go:   `box.dispatchEvent(new CustomEvent("evil:stars", {detail: {on: true}}))`,
}

var fxFire = Example{ID: "fx-fire", Title: "fire in a box", File: "fire",
	About: `<code>{{fire}}</code> burns along the bottom of its box at 30 frames a second; with reduced
motion it's one still frame of embers. <code>data-heat</code> on the box (0 to 1.5) sets how hard it
burns, and an <code>evil:fire</code> event changes that live.`,
	Play: play("heat", [2]string{"fire:0", "out"}, [2]string{"fire:0.45", "embers"}, [2]string{"fire:1", "normal"}, [2]string{"fire:1.5", "roaring"}),
	Go:   `box.dispatchEvent(new CustomEvent("evil:fire", {detail: {heat: 1.5}}))`,
}

var fxAxolotl = Example{ID: "fx-axolotl", Title: "the axolotl in a box", File: "axolotl",
	About: `<code>{{axolotl}}</code> puts the club axolotl in a box, and it never leaves it. It wanders,
sits, drinks coffee, types, reads, naps, roasts marshmallows and stargazes on its own. Click it to make
it hop, drag it around, and it waves when your cursor comes close. Type "axolotl" anywhere on the page
and every axolotl jumps for joy. A page's own script can ask it for something with an
<code>evil:axolotl-do</code> event.`,
	Play: play("ask it to", [2]string{"axolotl:hop", "hop"}, [2]string{"axolotl:wave", "wave"}, [2]string{"axolotl:walk", "walk"},
		[2]string{"axolotl:sit", "sit"}, [2]string{"axolotl:coffee", "coffee"}, [2]string{"axolotl:type", "type"},
		[2]string{"axolotl:read", "read"}, [2]string{"axolotl:roast", "roast"}, [2]string{"axolotl:sleep", "nap"}),
	Go: `box.dispatchEvent(new CustomEvent("evil:axolotl-do", {detail: "wave"}))`,
}

var fxSound = Example{ID: "fx-sound", Title: "sounds", File: "sound",
	About: `Each button plays one sound. Browsers allow sound only after the first click on a page. With
<code>Fx.Sound</code>, every link and button on the page clicks and command boxes blip on hover. Without
it, a page can still play one on purpose with <code>EvilSound.play("squeak")</code>, if it loads
<code>fx/sound.js</code>. A copy also clicks, when sound is loaded.`,
}

var fxType = Example{ID: "typewriter", Title: "typewriter", File: "typewriter",
	About: `With <code>Fx.Text</code>, any <code>data-type</code> block types itself out in about a
second when the page loads, and ends on a blinking cursor. Words inside it keep working. Without JS
or with reduced motion the text is just there. <code>EvilText.type(el)</code> replays it.`,
	Play: play("try", [2]string{"text:type", "type it again"}),
}

var fxScramble = Example{ID: "scramble", Title: "scramble", File: "scramble",
	About: `With <code>Fx.Text</code>, a <code>k-scramble</code> word glitches into its
<code>data-alt</code> on hover, focus or tap, and back when you leave.`,
}

var fxEggs = Example{ID: "konami", Title: "Konami sticker and \"axolotl\"", File: "eggs",
	About: `With <code>Fx.Eggs</code>, pressing <kbd>↑</kbd> <kbd>↑</kbd> <kbd>↓</kbd> <kbd>↓</kbd>
<kbd>←</kbd> <kbd>→</kbd> <kbd>←</kbd> <kbd>→</kbd> <kbd>b</kbd> <kbd>a</kbd> shows a numbered axolotl
sticker. The number stays in this browser and is filled into any <code>&lt;input data-sticker&gt;</code>,
so the sign-up form sends it and the club knows who to hand a real sticker to. Typing "axolotl"
anywhere makes every axolotl on the page jump for joy. Try both here: the axolotl below listens.`,
	Go: `ui.Page{Fx: ui.Fx{Axolotl: true, Eggs: true}}`,
	Play: template.HTML(`<div class="k-fxbox k-axobox" data-fx="axolotl" style="height:140px" role="group" aria-label="the club axolotl"></div>`) +
		play("or just", [2]string{"eggs:sticker", "show the sticker"}),
}
