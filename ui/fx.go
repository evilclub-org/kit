package ui

import (
	"fmt"
	"html/template"
	"strings"
)

// Fx switches page-wide effects on, one by one. Use them on pages for looking around (home,
// events, a portfolio), never on admin or forms. To show one inside a box instead, use the
// template helpers {{stars}}, {{fire}} and {{axolotl}}.
type Fx struct {
	Stars   bool // dim pixel stars behind the page; they fill in while the axolotl stargazes
	Fire    bool // pixel fire along the bottom of the screen
	Axolotl bool // the axolotl wanders along the bottom: click to hop, drag to carry
	Sound   bool // small 8-bit sounds on links and buttons, after the first click
	Text    bool // [data-type] types itself out on load; .k-scramble swaps words on hover
	Eggs    bool // the Konami code gives a numbered sticker; typing "axolotl" makes it jump
}

func (f Fx) list() string {
	var on []string
	for _, x := range []struct {
		on   bool
		name string
	}{{f.Stars, "stars"}, {f.Fire, "fire"}, {f.Axolotl, "axolotl"}, {f.Sound, "sound"}, {f.Text, "text"}, {f.Eggs, "eggs"}} {
		if x.on {
			on = append(on, x.name)
		}
	}
	return strings.Join(on, " ")
}

// fxBox is a box with one effect inside, and the script that runs it. The scripts load once
// however many boxes a page has. An optional height in CSS pixels overrides the default.
func (s *Site) fxBox(fx, class string, height int, h []int) template.HTML {
	if len(h) > 0 && h[0] > 0 {
		height = h[0]
	}
	// the stars and the fire are pictures; the axolotl's box holds a button, so it's a group
	role, label := "img", map[string]string{"axolotl": "the club axolotl", "stars": "a night sky", "fire": "a pixel fire"}[fx]
	if fx == "axolotl" {
		role = "group"
	}
	return template.HTML(fmt.Sprintf(`<div class="k-fxbox %s" data-fx="%s" style="height:%dpx" role="%s" aria-label="%s"></div><script src="%s" defer></script>`,
		class, fx, height, role, label, template.HTMLEscapeString(s.asset("fx/"+fx+".js"))))
}
