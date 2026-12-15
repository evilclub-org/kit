package docs

// Section is one page of the docs. Sections are grouped into categories in the sidebar.
type Section struct {
	ID, Name string
	Cat      string    // sidebar heading
	Lead     string    // one or two sentences under the title, and on the overview card
	IDs      []string  // its examples, in order
	Examples []Example // filled by sections()
}

// The categories, in sidebar order.
var cats = []string{"basics", "foundations", "layout", "components", "pages", "effects"}

func sections() []Section {
	list := []Section{
		{ID: "start", Name: "start here", Cat: "basics", Lead: "An app in one file, a page template, everything a page can set, and who's visiting.",
			IDs: []string{"setup", "pages", "page", "evil"}},

		{ID: "colours", Name: "colours", Cat: "foundations", Lead: "The dusk palette. Click to copy.",
			IDs: []string{"colors"}},
		{ID: "type", Name: "type", Cat: "foundations", Lead: "One monospace family, one weight, a small scale of sizes.",
			IDs: []string{"type", "fonts", "scale"}},
		{ID: "space", Name: "space and shape", Cat: "foundations", Lead: "A 4px grid, two corner radii, the sunken shadow and the column widths.",
			IDs: []string{"spacing"}},
		{ID: "brand", Name: "brand", Cat: "foundations", Lead: "The ASCII logo, the pixel wordmark, the axolotl avatar and the icons.",
			IDs: []string{"logo", "wordmark", "avatar", "icons"}},

		{ID: "layout", Name: "page layout", Cat: "layout", Lead: "The top bar, an event's sub-menu, the sidebar and the status bar with undo.",
			IDs: []string{"bar", "sub", "side", "status"}},

		{ID: "actions", Name: "actions", Cat: "components", Lead: "Buttons, two-click buttons for destructive actions, choices and shortcuts.",
			IDs: []string{"cmd", "alone", "btn", "confirm", "seg", "keys", "stick"}},
		{ID: "data", Name: "showing data", Cat: "components", Lead: "Chips, health dots, list rows, tables, number tiles, times and empty states.",
			IDs: []string{"chips", "dots", "rows", "table", "tiles", "times", "empty", "board"}},
		{ID: "forms", Name: "forms", Cat: "components", Lead: "Fields wired up for screen readers, sliders with words, lists to put in order, and a trap for bots.",
			IDs: []string{"fields", "slider", "rank", "form", "honeypot"}},
		{ID: "boxes", Name: "boxes", Cat: "components", Lead: "Panels, notes, folds, steps, questions, cards, code blocks and lines to copy.",
			IDs: []string{"boxes", "fold", "steps", "faq", "cards", "def", "code", "copy"}},

		{ID: "errors", Name: "error pages", Cat: "pages", Lead: "404, 403, 410, 500, 502 and 503, from an app or as static files for Caddy.",
			IDs: []string{"error"}},
		{ID: "email", Name: "email", Cat: "pages", Lead: "The same look in an inbox.",
			IDs: []string{"mail"}},

		{ID: "page-wide", Name: "page-wide", Cat: "effects", Lead: "Stars, fire and the axolotl behind a whole page, each switched on alone. Previewed here in a box.",
			IDs: []string{"fx-page"}},
		{ID: "stars", Name: "stars", Cat: "effects", Lead: "A twinkling pixel night sky, with the odd shooting star.",
			IDs: []string{"fx-stars"}},
		{ID: "fire", Name: "fire", Cat: "effects", Lead: "Doom-style pixel fire in the dusk colours.",
			IDs: []string{"fx-fire"}},
		{ID: "axolotl", Name: "axolotl", Cat: "effects", Lead: "The club axolotl: it wanders, sits, naps and stargazes. Click, drag, or ask it to do something.",
			IDs: []string{"fx-axolotl"}},
		{ID: "sounds", Name: "sounds", Cat: "effects", Lead: "Tiny 8-bit sounds made in the browser, with no audio files.",
			IDs: []string{"fx-sound"}},
		{ID: "text", Name: "text", Cat: "effects", Lead: "Text that types itself out, and words that scramble into other words.",
			IDs: []string{"typewriter", "scramble"}},
		{ID: "eggs", Name: "easter eggs", Cat: "effects", Lead: "The Konami code gives a numbered sticker; typing \"axolotl\" makes it jump.",
			IDs: []string{"konami"}},
	}

	byID := map[string]Example{}
	for _, ex := range examples() {
		byID[ex.ID] = ex
	}
	for i := range list {
		for _, id := range list[i].IDs {
			if ex, ok := byID[id]; ok {
				list[i].Examples = append(list[i].Examples, ex)
			}
		}
	}
	return list
}
