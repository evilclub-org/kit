package ui

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

// Field is one form field with its label, hint and error, wired together for screen readers.
// Build it in Go, where the value and the error come from anyway, and render it with
// {{field .Data.Email}}.
type Field struct {
	Name         string // form name; the id is "f-<name>"
	Label        string // visible label; defaults to Name
	Type         string // text (default), email, password, search, number, date, url, textarea, select, checkbox, range, rank
	Value        string // current value; never set for secrets, use Saved
	Placeholder  string
	Hint         string   // dim help under the field
	Err          string   // shown in peach, and marks the field invalid
	Options      []Option // for select; for rank, the items in their current order
	Required     bool
	Saved        bool     // a secret is stored: the empty field says "saved, type to replace"
	Autocomplete string   // e.g. "email", "current-password", "off"
	Key          string   // keyboard shortcut that focuses the field, e.g. "/"
	Rows         int      // textarea height; default 4
	Min, Max     int      // range: the ends; Value is the current step
	Labels       []string // range: a word for each step from Min to Max, shown as you slide
}

// RangeLabel is the word for the slider's current step ("" without Labels).
func (f Field) RangeLabel() string {
	v, _ := strconv.Atoi(f.Value)
	if i := v - f.Min; i >= 0 && i < len(f.Labels) {
		return f.Labels[i]
	}
	return f.Value
}

// LabelList is Labels joined for the page's script.
func (f Field) LabelList() string { return strings.Join(f.Labels, "|") }

// Option is one choice in a select.
type Option struct {
	Value, Text string
	Selected    bool
}

// FieldHTML renders f. In templates it is {{field .}}.
func FieldHTML(f Field) template.HTML {
	if f.Label == "" {
		f.Label = f.Name
	}
	if f.Type == "" {
		f.Type = "text"
	}
	if f.Rows == 0 {
		f.Rows = 4
	}
	if f.Type == "range" {
		if f.Max <= f.Min { // no ends given: one step per word, or 1 to 5
			f.Min, f.Max = 1, 5
			if len(f.Labels) > 1 {
				f.Max = len(f.Labels)
			}
		}
		if f.Value == "" {
			f.Value = strconv.Itoa((f.Min + f.Max + 1) / 2)
		}
	}
	if f.Saved {
		f.Value = ""
		if f.Placeholder == "" {
			f.Placeholder = "saved, type to replace"
		}
	}
	for i := range f.Options {
		if f.Options[i].Text == "" {
			f.Options[i].Text = f.Options[i].Value
		}
		if f.Value != "" && f.Options[i].Value == f.Value {
			f.Options[i].Selected = true
		}
	}
	return part("field", struct {
		Field
		ID string
	}{f, "f-" + f.Name})
}

// Move applies a rank field's "↑"/"↓" press when the page has no JS: the form posts the items in
// their order plus <name>-move="<index>:up|down"; this returns the new order. Anything odd leaves
// the order as it was.
//
//	days = ui.Move(r.Form["day"], r.FormValue("day-move"))
func Move(order []string, move string) []string {
	out := append([]string(nil), order...)
	at, dir, ok := strings.Cut(move, ":")
	i, err := strconv.Atoi(at)
	if !ok || err != nil || i < 0 || i >= len(out) {
		return out
	}
	j := i - 1
	if dir == "down" {
		j = i + 1
	} else if dir != "up" {
		return out
	}
	if j >= 0 && j < len(out) {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// Moved reports whether the form was posted by a rank field's ↑/↓ rather than its real submit.
func Moved(r *http.Request, name string) bool { return r.FormValue(name+"-move") != "" }

// honeypotName is a field people never see. Bots fill in every field, so Bot catches them.
const honeypotName = "website"

// Honeypot is a hidden field that only bots fill in; put {{honeypot}} in a public form and check
// Bot(r) before saving.
func Honeypot() template.HTML {
	return template.HTML(`<div class="k-sr" aria-hidden="true"><label for="f-` + honeypotName + `">leave this empty</label><input id="f-` + honeypotName + `" name="` + honeypotName + `" type="text" tabindex="-1" autocomplete="off"></div>`)
}

// Bot reports whether a posted form filled in the honeypot.
func Bot(r *http.Request) bool { return r.FormValue(honeypotName) != "" }
