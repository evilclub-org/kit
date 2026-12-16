// Package ui is the evil club look, for Go apps: one page layout (top bar, optional sidebar and
// status bar), a stylesheet, a small script, and a few template helpers.
//
// Pages are html/template files. Each one defines "main" (and optionally "head" or "scripts");
// the kit wraps it in the layout:
//
//	//go:embed all:templates
//	var pages embed.FS
//
//	site := ui.Must(ui.New(ui.Config{Base: evil.Base()}, pages, "templates/*.html"))
//	site.Mount(mux) // serves the kit's CSS and JS under <base>/_kit/ (Config.Kit)
//	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
//		site.Render(w, r, "home", ui.Page{Path: "~/events/chess", Data: game})
//	})
//
// Most components are plain HTML with kit classes (k-cmd, k-rows, k-table …). Helpers exist only
// where Go adds something: field wiring, status chips, health dots, times. Run cmd/kitdocs to
// see every piece, with the code that made it.
package ui

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/evilclub-org/kit/evil"
)

// Version is the kit version, shown by kitdocs. Bump it with every tag.
const Version = "0.1.10"

//go:embed templates static
var kitFS embed.FS

// Config is set once per app.
type Config struct {
	Base  string // BASE_PATH, e.g. "/events/chess"; "" for an app at the root
	Name  string // brand text in the top bar; default "evil club"
	Home  string // where the brand links; default "/"
	Login string // login page; default "/login" (the current page is added as ?next=)
	Me    string // the account page the handle links to; default "/me"
	Admin string // where the admin chip next to an admin's handle links; default "/admin"
	Nav   []Link // right side of the top bar; default events, members and tools

	// Kit is where the kit's own files are served; default <Base>/_kit. Apps that share the
	// root need one each, so their kit versions never mix: auth, next to site, uses /_kit/auth.
	Kit string

	SiteURL     string // public origin for share previews; default "https://evilclub.org"
	Description string // share preview and search text; default the club's one-liner
}

// Link is one link in the top bar, an event's sub-menu or the sidebar. In the sidebar, a Link
// with no Href is a group heading.
type Link struct {
	Text  string
	Href  string
	Key   string // keyboard shortcut; kit.js binds it and the sidebar shows it
	Badge string // short peach note after the text, like a count: "3"
}

// Page is what a handler passes to Render, once per request.
type Page struct {
	Title   string    // browser tab; "" uses the brand name
	Path    string    // shown dim after the brand: "~/events/chess"
	User    evil.User // filled from the request headers when left empty
	Here    string    // Text of the current top-bar link ("events")
	Sub     []Link    // an event's own menu, under the top bar
	SubHere string    // Text of the current Sub link
	Side    []Link    // left sidebar, as in admin
	Current string    // Text of the current Side link
	Width   string    // "narrow" (forms), "" (reading), "wide" (tables, admin)
	Status  *Status   // bottom status bar; nil hides it
	Refresh bool      // reload every minute while the tab is visible and nothing is being typed
	Fx      Fx        // page-wide effects, each on its own; all off by default
	Data    any       // the page's own data: {{.Data}} in templates
}

// Status is the bottom bar: what just happened, undo next to it, and when the data was fetched.
type Status struct {
	Text   string    // "banned @x"
	Undo   string    // URL the undo button POSTs to; "" hides it
	Synced time.Time // zero hides "synced 22:30" and its refresh button
}

// Site renders an app's pages with the kit layout.
type Site struct {
	cfg     Config
	pages   map[string]*template.Template
	static  fs.FS
	version map[string]string // asset name → short content hash
}

// view is what the layout templates see: the Page, plus the site's config.
type view struct {
	Page
	Kit       *Config
	LoginHref string
	URL       string       // this page's public URL, for share previews
	FxList    string       // page-wide effects for <body data-fx>: "stars fire"
	Inline    template.CSS // set for static pages: the stylesheet goes inline and no script loads
}

// New parses every file matching glob in fsys as a page, named by its file name without
// ".html". Files whose names start with "_" are partials: they are parsed into every page.
// go:embed leaves such files out unless the pattern says so: //go:embed all:templates
func New(cfg Config, fsys fs.FS, glob string) (*Site, error) {
	cfg.Base = strings.TrimSuffix(cfg.Base, "/")
	if cfg.Kit == "" {
		cfg.Kit = cfg.Base + "/_kit"
	}
	cfg.Kit = strings.TrimSuffix(cfg.Kit, "/")
	if cfg.Name == "" {
		cfg.Name = "evil club"
	}
	if cfg.Home == "" {
		cfg.Home = "/"
	}
	if cfg.Login == "" {
		cfg.Login = "/login"
	}
	if cfg.Me == "" {
		cfg.Me = "/me"
	}
	if cfg.Admin == "" {
		cfg.Admin = "/admin"
	}
	if cfg.SiteURL == "" {
		cfg.SiteURL = "https://evilclub.org"
	}
	cfg.SiteURL = strings.TrimSuffix(cfg.SiteURL, "/")
	if cfg.Description == "" {
		cfg.Description = "a club for people who love to create, compete and connect. evil, as in kind."
	}
	if cfg.Nav == nil {
		cfg.Nav = []Link{{Text: "events", Href: "/events"}, {Text: "members", Href: "/members"}, {Text: "tools", Href: "/tools"}, {Text: "diary", Href: "/diary"}}
	}

	static, _ := fs.Sub(kitFS, "static")
	s := &Site{cfg: cfg, pages: map[string]*template.Template{}, static: static, version: map[string]string{}}
	if err := s.hashAssets(); err != nil {
		return nil, err
	}

	base, err := template.New("kit").Funcs(s.Funcs()).ParseFS(kitFS, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("kit templates: %w", err)
	}
	// The kit's own error page is a page like any other.
	ep, err := base.Clone()
	if err == nil {
		ep, err = ep.Parse(`{{define "main"}}{{template "kit/error" .}}{{end}}`)
	}
	if err != nil {
		return nil, err
	}
	s.pages[errorPage] = ep

	var files []string
	if fsys != nil && glob != "" {
		if files, err = fs.Glob(fsys, glob); err != nil {
			return nil, err
		}
	}
	var partials, pages []string
	for _, f := range files {
		if strings.HasPrefix(path.Base(f), "_") {
			partials = append(partials, f)
		} else {
			pages = append(pages, f)
		}
	}
	for _, f := range pages {
		t, err := base.Clone()
		if err != nil {
			return nil, err
		}
		if len(partials) > 0 {
			if t, err = t.ParseFS(fsys, partials...); err != nil {
				return nil, fmt.Errorf("partials: %w", err)
			}
		}
		if t, err = t.ParseFS(fsys, f); err != nil {
			return nil, fmt.Errorf("page %s: %w", f, err)
		}
		s.pages[strings.TrimSuffix(path.Base(f), ".html")] = t
	}
	return s, nil
}

// Must panics when New fails; for package-level setup.
func Must(s *Site, err error) *Site {
	if err != nil {
		panic(err)
	}
	return s
}

// Pages lists the page names, sorted.
func (s *Site) Pages() []string {
	var names []string
	for n := range s.pages {
		if n != errorPage {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names
}

// Render writes page name with status 200. See RenderStatus.
func (s *Site) Render(w http.ResponseWriter, r *http.Request, name string, p Page) {
	s.RenderStatus(w, r, http.StatusOK, name, p)
}

// RenderStatus writes page name inside the kit layout. It renders to a buffer first, so a
// template error becomes a plain 500 instead of half a page.
func (s *Site) RenderStatus(w http.ResponseWriter, r *http.Request, code int, name string, p Page) {
	t, ok := s.pages[name]
	if !ok {
		log.Printf("ui: no page %q", name)
		http.Error(w, "page missing", http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "kit/layout", s.view(r, p)); err != nil {
		log.Printf("ui: page %q: %v", name, err)
		http.Error(w, "page failed to render", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	w.Write(buf.Bytes())
}

func (s *Site) view(r *http.Request, p Page) view {
	if r != nil && p.User == (evil.User{}) {
		p.User = evil.UserFrom(r)
	}
	if p.Title == "" {
		p.Title = s.cfg.Name
	}
	v := view{Page: p, Kit: &s.cfg, LoginHref: s.cfg.Login, URL: s.cfg.SiteURL + s.cfg.Base + "/", FxList: p.Fx.list()}
	if r != nil && r.URL != nil {
		v.LoginHref += "?next=" + url.QueryEscape(r.URL.RequestURI())
		v.URL = s.cfg.SiteURL + r.URL.Path
	}
	return v
}

// Part renders one piece of the layout on its own: "bar", "sub", "side" or "status".
// The docs page uses it to show the layout pieces; tests can use it too.
func (s *Site) Part(name string, p Page) (template.HTML, error) {
	var buf bytes.Buffer
	err := s.pages[errorPage].ExecuteTemplate(&buf, "kit/"+name, s.view(nil, p))
	return template.HTML(buf.String()), err
}

// Href is the app's base path plus p: Href("/new") is "/events/chess/new".
func (s *Site) Href(p string) string { return s.cfg.Base + p }

// Funcs are the template helpers every page can use. Apps can add them to their own templates.
func (s *Site) Funcs() template.FuncMap {
	return template.FuncMap{
		"asset":    s.asset,
		"abs":      func(p string) string { return s.cfg.SiteURL + p },
		"avatar":   Avatar,
		"stars":    func(h ...int) template.HTML { return s.fxBox("stars", "k-starbox", 180, h) },
		"fire":     func(h ...int) template.HTML { return s.fxBox("fire", "k-firebox", 120, h) },
		"axolotl":  func(h ...int) template.HTML { return s.fxBox("axolotl", "k-axobox", 160, h) },
		"href":     s.Href,
		"chip":     Chip,
		"copyline": CopyLine,
		"honeypot": Honeypot,
		"dot":      Dot,
		"field":    FieldHTML,
		"logo":     Logo,
		"ago":      Ago,
		"clock":    func(t time.Time) string { return t.Format("15:04") },
		"date":     func(t time.Time) string { return t.Format("2006-01-02") },
		"keyed":    func(l Link) bool { return l.Key != "" },
	}
}
