package ui

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
)

// The default member picture: a 24×24 pixel axolotl bust, drawn as SVG on the server, so it
// needs no image file and no JavaScript. Letters are colour slots in AvatarPalettes.
var avatarRows = [24]string{
	"........................",
	"........................",
	".g....................g.",
	"gGg..................gGg",
	".gGg................gGg.",
	"..gGg..OOOOOOOOOO..gGg..",
	"...gGGOBBBBBBBBBBOGGg...",
	".....OBBBBBBBBBBBBO.....",
	"gGGGOBBBBBBBBBBBBBBOGGGg",
	".g.gOBBBBBBBBBBBBBBOg.g.",
	"....OBBWEBBBBBBEWBBO....",
	"..ggOBBEEBBBBBBEEBBOgg..",
	".gGGOBBBBBBBBBBBBBBOGGg.",
	"gG..OBCCBBmBBmBBCCBO..Gg",
	"....OBBBBBBmmBBBBBBO....",
	".....OBBBBBBBBBBBBO.....",
	"......OBBBBBBBBBBO......",
	".....OBBDBBBBBBDBBO.....",
	"....OBDBBLLLLLLBBDBO....",
	"....OBBBLLLLLLLLBBBO....",
	"...OBDBBBLLLLLLBBBDBO...",
	"...OBBBBLLLLLLLLBBBBO...",
	"..OBBDBBLLLLLLLLBBDBBO..",
	"..OBBBBDLLLLLLLLDBBBBO..",
}

// AvatarPalettes are the axolotl colourings a member can pick: O outline, B body, D spots,
// L belly, G/g gills, E eyes, W eye shine, C cheeks, m mouth.
var AvatarPalettes = map[string]map[byte]string{
	"pink": {'O': "#2a1f33", 'B': "#ffd3dc", 'D': "#f2a9bb", 'L': "#fff0f3", 'G': "#ff7a9a", 'g': "#d9506f", 'E': "#1a1426", 'W': "#ffffff", 'C': "#ff9fb3", 'm': "#2a1f33"},
	"dark": {'O': "#0c0a14", 'B': "#3a3452", 'D': "#2a2540", 'L': "#4c4568", 'G': "#9b5fc0", 'g': "#6d3f8f", 'E': "#ffb070", 'W': "#fff1c2", 'C': "#5f4d80", 'm': "#0c0a14"},
	"gold": {'O': "#2a1f10", 'B': "#f6d58a", 'D': "#e0b766", 'L': "#fbe8bd", 'G': "#f5a885", 'g': "#c97a55", 'E': "#1a1426", 'W': "#ffffff", 'C': "#f2b86e", 'm': "#2a1f10"},
}

// AvatarNames lists the palettes, sorted.
func AvatarNames() []string {
	var n []string
	for k := range AvatarPalettes {
		n = append(n, k)
	}
	sort.Strings(n)
	return n
}

var avatarCache = map[string]string{}

func init() {
	for name, pal := range AvatarPalettes {
		// one <path> per colour, with runs of same-colour pixels merged into one rectangle
		paths := map[string]*strings.Builder{}
		var order []string
		for y, row := range avatarRows {
			for x := 0; x < len(row); {
				ch := row[x]
				if ch == '.' {
					x++
					continue
				}
				w := 1
				for x+w < len(row) && row[x+w] == ch {
					w++
				}
				c := pal[ch]
				if paths[c] == nil {
					paths[c] = &strings.Builder{}
					order = append(order, c)
				}
				fmt.Fprintf(paths[c], "M%d %dh%dv1h-%dz", x, y, w, w)
				x += w
			}
		}
		var b strings.Builder
		for _, c := range order {
			fmt.Fprintf(&b, `<path fill="%s" d="%s"/>`, c, paths[c].String())
		}
		avatarCache[name] = b.String()
	}
}

// Avatar draws the axolotl bust in palette kind ("pink", "dark", "gold"; anything else is pink)
// at size CSS pixels. In templates: {{avatar "dark" 48}}.
func Avatar(kind string, size int) template.HTML {
	body, ok := avatarCache[kind]
	if !ok {
		kind, body = "pink", avatarCache["pink"]
	}
	if size <= 0 {
		size = 48
	}
	return template.HTML(fmt.Sprintf(`<svg class="k-avatar" width="%d" height="%d" viewBox="0 0 24 24" shape-rendering="crispEdges" role="img" aria-label="%s axolotl">%s</svg>`, size, size, kind, body))
}
