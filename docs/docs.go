// Package docs is the kit's own documentation, built with the kit. Every example is a template
// file in examples/: the page renders the file for the demo and prints the same file as the code,
// so the code shown is always the code that ran.
//
// The overview is at <base>/, each section at <base>/<section>.
//
// Run it with: go run ./cmd/kitdocs
package docs

import (
	"bytes"
	"embed"
	"html/template"
	"io/fs"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/evilclub-org/kit/evil"
	"github.com/evilclub-org/kit/ui"
)

//go:embed all:templates examples
var files embed.FS

// Example is one box on a docs page.
type Example struct {
	ID    string
	Title string
	About template.HTML // what it is and when to use it
	Go    string        // Go code to show, if any
	File  string        // examples/<File>.html, rendered and shown; "" for Go-only examples
	Play  template.HTML // docs-only controls or previews under the demo; not part of the code shown
	Data  func(r *http.Request) any
	Part  []partDemo // layout pieces rendered with Site.Part
}

type partDemo struct {
	Label string
	Name  string // bar, sub, side, status
	Page  ui.Page
}

// shown is an Example after rendering, as the template sees it.
type shown struct {
	Example
	Lines struct{ Src, Go int } // shown on the "show code" toggles
	Src   string
	Demo  template.HTML
	Parts []shownPart
	Err   string
}

type shownPart struct {
	Label string
	HTML  template.HTML
}

// Demos of layout pieces must not steal the page's own shortcuts, menu button or ids.
var (
	dataKey    = regexp.MustCompile(` data-key="[^"]*"`)
	sideToggle = regexp.MustCompile(`(?s)<button type="button" class="k-side-toggle".*?</button>\n?`)
)

// Handler serves the docs under base ("" for the root).
func Handler(base string) (http.Handler, error) {
	site, err := ui.New(ui.Config{
		Base: base,
		Nav:  []ui.Link{{Text: "kit", Href: base + "/"}, {Text: "source", Href: "https://github.com/evilclub-org/kit"}},
	}, files, "templates/*.html")
	if err != nil {
		return nil, err
	}
	secs := sections()
	byID := map[string]int{}
	for i, s := range secs {
		byID[s.ID] = i
	}

	mux := http.NewServeMux()
	site.Mount(mux)

	// The visitor is whoever Caddy says it is (anonymous when run locally). ?as= previews the
	// pages as a made-up member or admin; it changes only what is drawn.
	page := func(r *http.Request, current string) ui.Page {
		p := ui.Page{Title: "evil club kit", Path: "~/kit", Here: "kit", Side: side(base, secs), Current: current, Width: "wide"}
		switch r.URL.Query().Get("as") {
		case "member":
			p.User = evil.User{Handle: "nyx", Role: evil.RoleMember}
		case "admin":
			p.User = evil.User{Handle: "axolotl", Role: evil.RoleAdmin}
		}
		return p
	}

	mux.HandleFunc("GET "+base+"/{$}", func(w http.ResponseWriter, r *http.Request) {
		p := page(r, "overview")
		p.Status = &ui.Status{Synced: time.Now()}
		as := r.URL.Query().Get("as")
		if as == "" {
			as = "real"
		}
		p.Data = overview{Version: ui.Version, As: as, Real: evil.UserFrom(r), Base: base, Cats: catsOf(secs)}
		site.Render(w, r, "index", p)
	})

	mux.HandleFunc("GET "+base+"/{section}", func(w http.ResponseWriter, r *http.Request) {
		i, ok := byID[r.PathValue("section")]
		if !ok {
			notFound(site, base, w, r, page(r, ""))
			return
		}
		sec := secs[i]
		p := page(r, sec.Name)
		p.Title = sec.Name + " · evil club kit"
		p.Path = "~/kit/" + sec.ID
		p.Status = &ui.Status{Synced: time.Now()}
		v := sectionView{Section: sec, Base: base, Shown: renderAll(site, r, sec.Examples), Cats: catsOf(secs)}
		if i > 0 {
			v.Prev = &secs[i-1]
		}
		if i+1 < len(secs) {
			v.Next = &secs[i+1]
		}
		p.Data = v
		site.Render(w, r, "section", p)
	})

	// Error pages to preview in a frame; demos never post or navigate anywhere.
	mux.HandleFunc("GET "+base+"/demo/{code}", func(w http.ResponseWriter, r *http.Request) {
		p := page(r, "")
		p.Side, p.Width = nil, ""
		p.Path = "~/kit/demo/" + r.PathValue("code")
		switch r.PathValue("code") {
		case "404":
			p.Path = "~/events/chesss"
			p.Data = ui.ErrorInfo{Command: "cd /events/chesss", Suggest: &ui.Link{Text: "chess", Href: "/events/chess"}}
			site.Error(w, r, http.StatusNotFound, p)
		case "403":
			site.Error(w, r, http.StatusForbidden, p)
		case "410":
			site.Error(w, r, http.StatusGone, p)
		case "502":
			site.Error(w, r, http.StatusBadGateway, p)
		default:
			notFound(site, base, w, r, p)
		}
	})
	// The self-contained pages Caddy will serve, exactly as cmd/errpages writes them.
	mux.HandleFunc("GET "+base+"/demo/static/{code}", func(w http.ResponseWriter, r *http.Request) {
		code, _ := strconv.Atoi(r.PathValue("code"))
		if code < 400 || code > 599 {
			code = 404
		}
		b, err := site.StaticError(code, ui.ErrorInfo{})
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(code)
		w.Write(b)
	})
	// Everything else is a real 404, drawn by the kit.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { notFound(site, base, w, r, page(r, "")) })
	return mux, nil
}

func notFound(site *ui.Site, base string, w http.ResponseWriter, r *http.Request, p ui.Page) {
	p.Side, p.Width, p.Path = nil, "", "~"+r.URL.Path
	p.Data = ui.ErrorInfo{Suggest: &ui.Link{Text: "the kit docs", Href: base + "/"}, Links: []ui.Link{{Text: "cd ~/kit", Href: base + "/"}}}
	site.Error(w, r, http.StatusNotFound, p)
}

type overview struct {
	Version, As, Base string
	Real              evil.User
	Cats              []cat
}

type cat struct {
	Name     string
	Sections []Section
}

type sectionView struct {
	Section
	Cats       []cat // for search
	Base       string
	Shown      []shown
	Prev, Next *Section
}

func catsOf(secs []Section) []cat {
	var out []cat
	for _, c := range cats {
		k := cat{Name: c}
		for _, s := range secs {
			if s.Cat == c {
				k.Sections = append(k.Sections, s)
			}
		}
		out = append(out, k)
	}
	return out
}

// side is the sidebar: the overview, then each category as a heading with its sections.
// Sections get the keys 1–9 and 0 in order.
func side(base string, secs []Section) []ui.Link {
	links := []ui.Link{{Text: "overview", Href: base + "/", Key: "o"}}
	n := 0
	for _, c := range cats {
		links = append(links, ui.Link{Text: c})
		for _, s := range secs {
			if s.Cat != c {
				continue
			}
			l := ui.Link{Text: s.Name, Href: base + "/" + s.ID}
			if n < 10 {
				l.Key = strconv.Itoa((n + 1) % 10)
			}
			n++
			links = append(links, l)
		}
	}
	return links
}

func renderAll(site *ui.Site, r *http.Request, exs []Example) []shown {
	var out []shown
	for _, ex := range exs {
		out = append(out, renderOne(site, r, ex))
	}
	return out
}

func renderOne(site *ui.Site, r *http.Request, ex Example) shown {
	s := shown{Example: ex}
	if ex.Go != "" {
		s.Lines.Go = strings.Count(strings.TrimSpace(ex.Go), "\n") + 1
	}
	for _, p := range ex.Part {
		h, err := site.Part(p.Name, p.Page)
		if err != nil {
			s.Err = err.Error()
		}
		x := dataKey.ReplaceAllString(string(h), "")
		x = sideToggle.ReplaceAllString(x, "")
		h = template.HTML(strings.Replace(x, ` id="k-side"`, "", 1))
		s.Parts = append(s.Parts, shownPart{p.Label, h})
	}
	if ex.File == "" {
		return s
	}
	src, err := fs.ReadFile(files, "examples/"+ex.File+".html")
	if err != nil {
		s.Err = err.Error()
		return s
	}
	s.Src = strings.TrimSpace(string(src))
	s.Lines.Src = strings.Count(s.Src, "\n") + 1
	t, err := template.New(ex.File).Funcs(site.Funcs()).Parse(s.Src)
	if err != nil {
		s.Err = err.Error()
		return s
	}
	var data any
	if ex.Data != nil {
		data = ex.Data(r)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		s.Err = err.Error()
		return s
	}
	s.Demo = template.HTML(buf.String())
	return s
}
