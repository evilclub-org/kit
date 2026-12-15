package docs

import (
	"fmt"
	"net/http"

	"github.com/evilclub-org/kit/ui"
)

// foundations: colours, type, space and the brand.
func foundations() []Example {
	return []Example{
		{
			ID: "colors", Title: "colours",
			About: `The dusk palette, as CSS variables. Click a swatch to copy its hex value, or a name
to copy <code>var(--name)</code>. In CSS an app adds, use the variables, not the hex values, so a
palette change reaches every app. Peach is the one accent: the main action, open things, errors to
look at.`,
			File: "colors",
			Data: func(*http.Request) any { return palette() },
		},
		{
			ID: "type", Title: "type",
			About: `Monospace everything, 15px. One <code>h1</code> per page, a dim <code>k-lead</code> under
it. <code>k-prompt</code> puts a mauve <code>$</code> in front: use it as a heading for lists, written as
the command that would print them.`,
			File: "type",
		},
		{
			ID: "logo", Title: "logo",
			About: `The ASCII banner, as real text, so it shows even with images blocked and in emails.
It fills its container exactly; put it in a box as wide as you want it. Screen readers hear "evil club".`,
			File: "logo",
		},
		{
			ID: "wordmark", Title: "wordmark",
			About: `The pixel "evil club", as SVG, for places where the ASCII logo is too wide or too
big: small headers, printed things. It scales without blurring.`,
			File: "wordmark",
		},
		{
			ID: "avatar", Title: "axolotl avatar",
			About: `The default member picture: a 24×24 pixel axolotl bust in pink, dark or gold. It is
drawn as SVG by Go, so it needs no image file and no script, and stays sharp at any size. Unknown
names fall back to pink. <code>ui.AvatarNames()</code> lists the colours for a picker.`,
			File: "avatar",
			Go: `{{avatar .Data.Avatar 48}}   // in a template
ui.Avatar("dark", 96)        // in Go: template.HTML`,
			Data: func(*http.Request) any { return ui.AvatarNames() },
		},
		{
			ID: "icons", Title: "icons and share preview",
			About: `Every page gets these by itself: the pixel favicon, the home-screen icons and a web
manifest (so "add to home screen" looks right), and the share preview that chat apps show for a link.
Set <code>Config.SiteURL</code> so the preview links point at the real site.`,
			File: "icons",
		},
		{ID: "fonts", Title: "font", File: "fonts",
			About: `The system's own monospace: SF Mono on Apple devices, Consolas on Windows, the usual
fallbacks elsewhere. No web fonts, so nothing to download and no flash of the wrong font. It's
<code>var(--mono)</code> in CSS.`,
			Data: func(*http.Request) any { return monoStack }},
		{ID: "scale", Title: "sizes", File: "scale",
			About: `Every size the kit uses, as a CSS variable. Body text is 15px with a 1.7 line height;
headings use 1.4. On phones, inputs are 16px, or iOS zooms in when you tap them. Click a name to copy
it.`,
			Data: func(*http.Request) any { return typeScale }},
		{ID: "spacing", Title: "spacing, corners, widths", File: "space",
			About: `Space comes in steps of a 4px grid: use the steps, not odd numbers in between.
Boxes and inputs have 6px corners, chips and small buttons 4px. Inputs and code blocks are sunken
with an inner shadow. Layout switches at 40rem (phones: bigger touch targets, 16px inputs) and 48rem
(the sidebar moves to the top). Click a name to copy it.`,
			Data: func(*http.Request) any { return spaceData }},
	}
}

type token struct{ Var, Hex, Use string }

type swatch struct {
	token
	Ink string // text colour that reads on top of Hex
}

// palette is the colours with a readable ink for each, and the whole set as CSS to paste.
func palette() any {
	var out []swatch
	css := ":root {\n"
	for _, t := range tokens {
		var r, g, b int
		fmt.Sscanf(t.Hex, "#%02x%02x%02x", &r, &g, &b)
		ink := "#eceae3"
		if 0.299*float64(r)+0.587*float64(g)+0.114*float64(b) > 150 {
			ink = "#1e1f34"
		}
		out = append(out, swatch{t, ink})
		css += fmt.Sprintf("  %s: %s;\n", t.Var, t.Hex)
	}
	return struct {
		Swatches []swatch
		CSS      string
	}{out, css + "}"}
}

var tokens = []token{
	{"--bg", "#292b47", "page"},
	{"--box", "#23243d", "raised boxes, buttons"},
	{"--sunk", "#1e1f34", "inputs, code"},
	{"--line", "#3f4168", "borders and rules"},
	{"--fg", "#eceae3", "text"},
	{"--copy", "#cbc8d9", "long text"},
	{"--dim", "#9d9ab6", "secondary text"},
	{"--peach", "#f5a885", "the accent"},
	{"--mauve", "#b37385", "hover, the $"},
	{"--good", "#8fd18f", "health: up"},
	{"--bad", "#e8879b", "health: down"},
	{"--shade", "#545480", "the logo's second shadow"},
}

const monoStack = `ui-monospace, "SF Mono", "JetBrains Mono", Menlo, Consolas, "Liberation Mono", monospace`

type sizeToken struct{ Var, Px, Use, Sample string }

var typeScale = []sizeToken{
	{"--fs-h1", "22px", "page title (h1), tile numbers", "events"},
	{"--fs-h2", "18px", "section title (h2)", "ls ~/events"},
	{"--fs", "15px", "body text", "play bots made by our members"},
	{"--fs-ui", "14px", "top bar, menus, tables", "events  members  $ login"},
	{"--fs-small", "13px", "small text, small buttons, hints", "No password. We email you a link."},
	{"--fs-label", "12px", "column heads, tile labels", "last seen"},
	{"--input-touch", "16px", "inputs on phones (iOS zoom)", "you@example.com"},
}

var spaceData = struct{ Space, Shape []sizeToken }{
	Space: []sizeToken{
		{Var: "--s1", Px: "4px"}, {Var: "--s2", Px: "8px"}, {Var: "--s3", Px: "12px"}, {Var: "--s4", Px: "16px"},
		{Var: "--s5", Px: "24px"}, {Var: "--s6", Px: "32px"}, {Var: "--s7", Px: "48px"}, {Var: "--s8", Px: "64px"},
	},
	Shape: []sizeToken{
		{Var: "--radius", Px: "6px", Use: "boxes, inputs, command buttons"},
		{Var: "--radius-s", Px: "4px", Use: "chips, small buttons"},
		{Var: "--sunken", Px: "inset", Use: "inputs and code blocks"},
		{Var: "--w-narrow", Px: "30rem", Use: "forms (Width: \"narrow\")"},
		{Var: "--w-normal", Px: "52rem", Use: "reading (the default)"},
	},
}
