package docs

import (
	"html/template"
)

// basics: setting up an app, its pages, and who is visiting.
func basics() []Example {
	return []Example{
		{
			ID: "setup", Title: "an app in one file",
			About: `Import the kit, give it your page templates, and render pages with <code>site.Render</code>.
The kit wraps every page in the layout: top bar, optional sub-menu, sidebar and status bar. It also
serves its own CSS and JS from <code>&lt;base&gt;/_kit/</code>, with a content hash in the URL so a
new kit version shows up at once. <code>evil.Run</code> adds <code>/healthz</code>, the
<code>-healthcheck</code> flag and a clean shutdown.`,
			Go: `package main

import (
	"embed"
	"net/http"

	"github.com/evilclub-org/kit/evil"
	"github.com/evilclub-org/kit/ui"
)

//go:embed all:templates
var pages embed.FS

func main() {
	site := ui.Must(ui.New(ui.Config{Base: evil.Base()}, pages, "templates/*.html"))

	mux := http.NewServeMux()
	site.Mount(mux) // the kit's CSS and JS
	mux.HandleFunc("GET "+evil.Base()+"/{$}", func(w http.ResponseWriter, r *http.Request) {
		site.Render(w, r, "home", ui.Page{
			Path: "~/events/chess",
			Here: "events",
			Data: loadGames(), // {{.Data}} in the template
		})
	})
	evil.Run(mux) // PORT, /healthz, -healthcheck, SIGTERM
}`,
		},
		{
			ID: "pages", Title: "a page template",
			About: `A page is a file in your templates folder that defines <code>main</code>. It can also
define <code>head</code> (extra CSS) and <code>scripts</code>. Its name is the file name:
<code>templates/home.html</code> is <code>"home"</code>. Files starting with <code>_</code> are partials,
shared by every page. The page sees the whole <code>ui.Page</code>: <code>.Data</code> is yours,
<code>.User</code> is the visitor.`,
			Go: `{{/* templates/home.html */}}
{{define "main"}}
<h1>chess</h1>
<p class="k-lead">play bots made by our members, or write your own</p>
{{if .User.LoggedIn}}
  <a class="k-cmd k-primary" href="{{href "/new"}}">new-game</a>
{{else}}
  <p class="k-dim">log in to play.</p>
{{end}}
{{range .Data}} … {{end}}
{{end}}`,
		},
		{
			ID: "page", Title: "ui.Page: everything a page can set",
			About: `One struct per request. Leave anything empty that you don't need: the bar is always
there; the sub-menu, sidebar and status bar appear only when set. <code>User</code> fills itself from
the request headers. <code>Width</code> picks the column: <code>narrow</code> for forms (30rem), the
default for reading (52rem), <code>wide</code> for tables and admin.`,
			Go: `ui.Page{
	Title:   "chess · evil club",  // tab title; default "evil club"
	Path:    "~/events/chess",     // dim, after the brand
	Here:    "events",             // highlights a top-bar link
	Sub:     chessMenu,            // []ui.Link under the bar
	SubHere: "play",
	Side:    adminSections,        // []ui.Link on the left
	Current: "members",
	Width:   "wide",               // "narrow", "" or "wide"
	Status:  &ui.Status{Text: "banned @x", Undo: "/admin/undo/41", Synced: time.Now()},
	Refresh: true,                 // reload every minute while visible
	Data:    anything,
}`,
		},
		{
			ID: "evil", Title: "package evil",
			About: template.HTML(`Who's visiting and where the app lives. Identity comes only from the
<code>X-Evil-Handle</code> and <code>X-Evil-Role</code> headers, which Caddy sets after asking auth and
strips from browsers. That's only safe while the app is reachable through Caddy alone: use
<code>expose</code> in compose, never <code>ports</code>.`),
			Go: `u := evil.UserFrom(r)   // evil.User{Handle: "nyx", Role: "member"}; zero = anonymous
u.LoggedIn()            // false for anonymous visitors
u.IsAdmin()             // club admins; event organizers live in each event

evil.Base()             // BASE_PATH without the trailing slash: "/events/chess"
evil.Env("FEED_EVERY", "1h")
evil.Run(mux)           // serves on PORT with /healthz; "-healthcheck" checks it and exits

// compose:
//   healthcheck: { test: ["CMD", "/app", "-healthcheck"] }`,
		},
	}
}
