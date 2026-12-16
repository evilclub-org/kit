package docs

import (
	"net/http"
	"time"

	"github.com/evilclub-org/kit/ui"
)

// components: actions, data, forms and boxes.
func components() []Example {
	return append([]Example{
		{
			ID: "cmd", Title: "command buttons",
			About: `The main button, written as the command it runs; CSS adds the <code>$</code>. Works on
<code>&lt;a&gt;</code> and <code>&lt;button&gt;</code>. Use <code>k-primary</code> for the one main action
of a page, and only one.`,
			File: "cmd",
		},
		{
			ID: "alone", Title: "a button on its own",
			About: `When a page's whole point is one button, centre it with <code>k-solo</code> and give it room.
Under a form, <code>k-submit</code> makes the one submit button full width, so it reads as the end of the form.`,
			File: "alone",
		},
		{
			ID: "btn", Title: "small buttons",
			About: `For rows, tables and bars, where a command box would be too loud.
<code>k-hot</code> is for undo and other "look here" actions.`,
			File: "btn",
		},
		{
			ID: "confirm", Title: "two-click buttons",
			About: `For destructive actions, instead of a dialog. Add <code>data-confirm</code>: the first
click arms the button and shows that text, the second click goes through. It disarms after 4 seconds
or when focus leaves. Without JS it's a plain button, so pair it with undo. Try it: it really posts.`,
			File: "confirm",
		},
		{
			ID: "seg", Title: "choose one",
			About: `A row of buttons where one is picked, marked with <code>aria-pressed</code>. Here they
are links that change the URL, so the choice survives a reload and needs no JS.`,
			File: "seg",
			Data: func(r *http.Request) any {
				if to := r.URL.Query().Get("to"); to != "" {
					return to
				}
				return "event"
			},
		},
		{
			ID: "keys", Title: "keyboard shortcuts",
			About: `Add <code>data-key</code> to anything: kit.js clicks it when the key is pressed, or
focuses it if it's a field. Keys are ignored while typing; <kbd>esc</kbd> leaves a field. List a page's
keys with <code>k-keys</code> so people can find them. Try <kbd>/</kbd> and <kbd>g</kbd>.`,
			File: "keys",
		},
		{
			ID: "chips", Title: "chips",
			About: `Status words in a box. <code>{{chip "open"}}</code> picks the colour from the word:
open/new/owed are peach, always/admin mauve, archived/offline/banned dashed, anything else outlined.
A second argument changes the text but keeps the colour.`,
			File: "chips",
		},
		{
			ID: "dots", Title: "health dots",
			About: `<code>{{dot "up"}}</code>: green for up/healthy/ok, red for down/unhealthy/failed, peach
for starting/slow, dim for anything else. The state is read out to screen readers, but still show it
as text: colour alone isn't enough.`,
			File: "dots",
			Data: func(*http.Request) any { return apps },
		},
		{
			ID: "rows", Title: "list rows",
			About: `The <code>ls -l</code> list: events, members, entries. A row is a link, or a div
when it has buttons: then its <code>k-row-link</code> covers the whole row, so a click anywhere opens
it, and the buttons in <code>k-end</code> stay clickable. Children sit side by side and wrap on
phones. <code>k-grow</code> takes the spare room, <code>k-w8</code>/<code>12</code>/<code>16</code> fix
a column's width in characters. A row's main action is a <code>k-cmd</code>; use
<code>k-btn</code> for the rest. Add <code>k-tight</code> to the list for admin density. Always
have an <code>else</code>.`,
			File: "rows",
			Data: func(*http.Request) any { return events },
		},
		{
			ID: "table", Title: "tables",
			About: `For real tables with a header, mostly in admin. Wrap in <code>k-scroll</code> so wide
tables scroll on phones instead of widening the page. <code>k-num</code> right-aligns numbers,
<code>k-end</code> holds buttons, <code>k-faded</code> dims a row (banned, undone).`,
			File: "table",
			Data: func(*http.Request) any { return people },
		},
		{
			ID: "tiles", Title: "number tiles",
			About: `A few big numbers at the top of an overview. <code>k-hot</code> marks one that needs
someone to act; make that one a link to where they act.`,
			File: "tiles",
			Data: func(*http.Request) any { return struct{ Members, Events, Owed int }{41, 2, 2} },
		},
		{
			ID: "times", Title: "times",
			About: `<code>ago</code> for recent things, <code>date</code> for days, <code>clock</code> for
"synced 22:30". The zero time is "never", not "0001-01-01". Times show in the server's zone: set
<code>TZ</code> and import <code>time/tzdata</code>.`,
			File: "times",
			Data: func(*http.Request) any {
				now := time.Now()
				return struct{ Seen, Joined, Now, Never time.Time }{now.Add(-17 * time.Minute), now.AddDate(0, -2, 0), now, time.Time{}}
			},
		},
		{
			ID: "empty", Title: "empty states",
			About: `Never an empty box. Say what isn't there, in the list's own words.`,
			File:  "empty",
		},
		{
			ID: "fields", Title: "fields",
			About: `Build a <code>ui.Field</code> in Go, where the value and the error come from anyway,
and render it with <code>{{field .}}</code>. It wires the label, hint and error to the input for screen
readers. Secrets are never sent back: set <code>Saved</code> and the empty field says
"saved, type to replace". Inputs are 16px on phones so iOS doesn't zoom.`,
			File: "fields",
			Go: `data := struct{ Email, Handle, Token, Kind, Bio, Agree ui.Field }{
	Email:  ui.Field{Name: "email", Type: "email", Value: form.Email, Autocomplete: "email",
		Hint: "No password. We email you a one-time link."},
	Handle: ui.Field{Name: "handle", Value: "Nyx!", Err: "letters, digits and - only"},
	Token:  ui.Field{Name: "token", Label: "ntfy token", Type: "password", Saved: true},
	Kind:   ui.Field{Name: "kind", Type: "select", Value: "quest", Options: []ui.Option{
		{Value: "dated"}, {Value: "quest", Text: "always open (quest)"}}},
	Bio:    ui.Field{Name: "bio", Type: "textarea", Rows: 3, Hint: "280 characters"},
	Agree:  ui.Field{Name: "public", Label: "show on the members page", Type: "checkbox", Value: "on"},
}`,
			Data: func(*http.Request) any { return fieldsDemo() },
		},
		{
			ID: "form", Title: "form layout",
			About: `<code>k-form</code> stacks fields; add <code>k-cols</code> to flow them into columns
that wrap on phones, and <code>k-span</code> for a full-width line. <code>k-panel</code> gives the form
a box. For a group of choices use a plain <code>fieldset</code> and <code>legend</code>.`,
			File: "form",
			Data: func(*http.Request) any {
				return struct{ Name, Kind, Organizers ui.Field }{
					ui.Field{Name: "name", Placeholder: "hackathon"},
					ui.Field{Name: "kind", Type: "select", Options: []ui.Option{{Value: "dated"}, {Value: "quest", Text: "always open (quest)"}}},
					ui.Field{Name: "organizers", Placeholder: "@handle, @handle"},
				}
			},
		},
		{
			ID: "boxes", Title: "panels and notes",
			About: `<code>k-panel</code> is a raised box for forms and groups. <code>k-note</code> is
dashed, for messages ("sent."), hints and "did you mean"; as a link it lights up on hover.`,
			File: "boxes",
		},
		{
			ID: "fold", Title: "collapsible",
			About: `A plain <code>&lt;details&gt;</code> with <code>k-fold</code>: no JS, works everywhere,
keyboard and screen readers included. Put a short summary on the closed line, so people can decide
without opening it. <code>k-plain</code> drops the box. This page's examples and code use it.`,
			File: "fold",
		},
		{
			ID: "code", Title: "code blocks",
			About: `<code>pre.k-code</code> for commands and snippets. Add <code>data-copy</code> for a
copy button. Every code box on this page is one.`,
			File: "code",
		},
		{ID: "copy", Title: "click to copy", File: "copy",
			About: `<code>{{copyline "…"}}</code> is a command people will paste somewhere else: a click
copies it. Any element can copy on click with <code>data-copy="text"</code>. Either way the thing
pops, and a note above the status bar says what was copied (with a swatch when it's a colour), so
nobody has to wonder whether it worked. It also works on plain http, where browsers have no
clipboard API, as on a phone on the home network. A page's own script can do the same with
<code>Kit.copy(text)</code> and <code>Kit.say("text")</code>.`},
	}, exStick, exBoard, exSlider, exRank, exHoneypot, exSteps, exFaq, exCards, exDef)
}

// ---- components ported from the sign-up form and the input gallery ----

var exSlider = Example{ID: "slider", Title: "slider with words", File: "slider",
	About: `A <code>Field</code> with <code>Type: "range"</code> and a word for each step. The word
shows next to the label as you slide, screen readers hear the word instead of the number, and the
two ends are written under it. With sounds on, it plays a rising note per step. On phones the thumb
is bigger.`,
	Go: `ui.Field{Name: "evilness", Label: "how evil are you?", Type: "range", Value: "3",
	Labels: []string{"i return shopping carts", "i hold doors open", "i fix typos in other people's READMEs",
		"i plant trees at 3am", "i open source everything"}}`,
	Data: func(*http.Request) any {
		return ui.Field{Name: "evilness", Label: "how evil are you?", Type: "range", Value: "3", Labels: evilLevels}
	},
}

var evilLevels = []string{"i return shopping carts", "i hold doors open", "i fix typos in other people's READMEs", "i plant trees at 3am", "i open source everything"}

var exRank = Example{ID: "rank", Title: "put in order", File: "rank",
	About: `A <code>Field</code> with <code>Type: "rank"</code>: the options in their current order,
with ↑ and ↓ on each. With JS they move in place, a mouse can drag, and screen readers hear the new
position. Without JS each arrow posts the form, and <code>ui.Move</code> gives the new order, so
it works either way. The form posts the values in order under the field's name.`,
	Go: `// render
ui.Field{Name: "day", Label: "preferred day", Hint: "top = favourite", Type: "rank", Options: days}

// handle the post
if ui.Moved(r, "day") { // an arrow without JS: show the form again in the new order
	order := ui.Move(r.Form["day"], r.FormValue("day-move"))
	…
}`,
	Data: func(*http.Request) any {
		return ui.Field{Name: "day", Label: "preferred day for the first meeting", Hint: "top = favourite", Type: "rank",
			Options: []ui.Option{{Value: "wed-18", Text: "Wednesday 6 PM"}, {Value: "thu-13", Text: "Thursday 1 PM"}, {Value: "fri-18", Text: "Friday 6 PM"}}}
	},
}

var exHoneypot = Example{ID: "honeypot", Title: "a trap for bots", File: "honeypot",
	About: `<code>{{honeypot}}</code> adds a field that people never see and screen readers skip. Bots
fill in every field they find, so <code>ui.Bot(r)</code> tells you to quietly drop the post. Put it
in every public form; it costs nothing and needs no CAPTCHA.`,
	Go: `if ui.Bot(r) {
	http.Redirect(w, r, "/thanks", http.StatusSeeOther) // look normal, save nothing
	return
}`,
}

var exStick = Example{ID: "stick", Title: "actions that stay in reach", File: "stick",
	About: `<code>k-actions k-stick</code> pins a row of buttons to the bottom of the screen while a
long page scrolls past, above the status bar: the vote buttons under two long previews, say.`,
}

var exBoard = Example{ID: "board", Title: "leaderboard", File: "board",
	About: `<code>k-board</code> is a ranked list: place, what, and a score on the right. First place
is peach.`,
	Data: func(*http.Request) any {
		return []struct {
			N         int
			Title, By string
			Score     string
		}{{1, "the evil volume slider", "nyx", "1 284"}, {2, "a password field that judges you", "mo", "1 190"}, {3, "date picker, but a maze", "kai", "1 102"}}
	},
}

var exSteps = Example{ID: "steps", Title: "steps", File: "steps",
	About: `Numbered collapsible steps, each with how long it takes, for tutorials like "start here".
They're <code>k-fold</code> boxes with <code>k-step</code>, so they work without JS.`,
}

var exFaq = Example{ID: "faq", Title: "questions", File: "faq",
	About: `<code>k-faq</code>: questions that open to their answers, with a line between each.`,
}

var exCards = Example{ID: "cards", Title: "cards", File: "cards",
	About: `<code>k-card</code>s in a <code>k-grid</code>: as many columns as fit, at least 20rem each,
one on phones. The top is <code>k-card-media</code>, 2 by 1, for a picture or a preview; long
descriptions are cut after four lines.`,
	Data: func(*http.Request) any {
		return []struct {
			Title, By, Desc, URL, Kind string
			Rank                       int
		}{
			{"the evil volume slider", "nyx", "drag the axolotl up a hill to turn the volume up. it slides back down when you let go.", "#cards", "pink", 1},
			{"a password field that judges you", "mo", "every key you press gets a comment. some of them are kind.", "#cards", "dark", 0},
			{"date picker, but a maze", "kai", "walk to your birthday.", "#cards", "gold", 0},
		}
	},
}

var exDef = Example{ID: "def", Title: "a word and its meaning", File: "def",
	About: `<code>k-def</code>: hovering, focusing or tapping the word shows its definition above it,
moved over if it would leave the screen. Escape or a tap elsewhere closes it. It's in the core, so it
works on any page.`,
}

var apps = []struct{ Name, State string }{
	{"caddy", "healthy"}, {"auth", "healthy"}, {"site", "starting"}, {"ev-chess", "unhealthy"}, {"ev-input", "archived"},
}

var events = []struct {
	Status, When, Name, Text, Href string
	Join                           bool
}{
	{"open", "2027-01-10", "chess", "play bots made by our members, or write your own", "#rows", true},
	{"ended", "2026-11-20", "input", "the input gallery: evil input fields, voted on with Elo", "#rows", false},
	{"always", "→ sticker", "website", "make your own website and put it on your profile", "#rows", true},
}

var people = func() []struct {
	Handle, Role string
	Joined       time.Time
	Entries      int
	Banned       bool
} {
	t := time.Date(2026, 9, 14, 0, 0, 0, 0, time.UTC)
	return []struct {
		Handle, Role string
		Joined       time.Time
		Entries      int
		Banned       bool
	}{
		{"axolotl", "admin", t, 12, false},
		{"nyx", "member", t.AddDate(0, 1, 3), 3, false},
		{"mallory", "banned", t.AddDate(0, 2, 0), 0, true},
	}
}()

func fieldsDemo() any {
	return struct{ Email, Handle, Token, Kind, Bio, Agree ui.Field }{
		Email: ui.Field{Name: "email", Type: "email", Autocomplete: "email", Placeholder: "you@example.com",
			Hint: "No password. We email you a one-time link."},
		Handle: ui.Field{Name: "handle", Value: "Nyx!", Err: "letters, digits and - only"},
		Token:  ui.Field{Name: "token", Label: "ntfy token", Type: "password", Saved: true},
		Kind: ui.Field{Name: "kind", Type: "select", Value: "quest", Options: []ui.Option{
			{Value: "dated"}, {Value: "quest", Text: "always open (quest)"}}},
		Bio:   ui.Field{Name: "bio", Type: "textarea", Rows: 3, Hint: "280 characters"},
		Agree: ui.Field{Name: "public", Label: "show on the members page", Type: "checkbox", Value: "on"},
	}
}
