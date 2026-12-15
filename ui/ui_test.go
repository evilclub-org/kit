package ui

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/evilclub-org/kit/evil"
)

func testSite(t *testing.T) *Site {
	t.Helper()
	pages := fstest.MapFS{
		"templates/home.html":   {Data: []byte(`{{define "main"}}<h1>{{.Data}}</h1>{{template "who" .}}{{end}}`)},
		"templates/_parts.html": {Data: []byte(`{{define "who"}}<p id="who">{{if .User.LoggedIn}}@{{.User.Handle}}{{else}}stranger{{end}}</p>{{end}}`)},
		"templates/broken.html": {Data: []byte(`{{define "main"}}{{.Data.Nope}}{{end}}`)},
	}
	s, err := New(Config{Base: "/events/chess/"}, pages, "templates/*.html")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func get(t *testing.T, h func(http.ResponseWriter, *http.Request), target string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("GET", target, nil)
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h(w, r)
	return w
}

func TestPagesAndPartials(t *testing.T) {
	s := testSite(t)
	if got := strings.Join(s.Pages(), ","); got != "broken,home" {
		t.Fatalf("pages = %q, want broken,home (partials are not pages)", got)
	}
}

func TestRenderAnonymousAndMember(t *testing.T) {
	s := testSite(t)
	render := func(w http.ResponseWriter, r *http.Request) {
		s.Render(w, r, "home", Page{Path: "~/events/chess", Data: "chess"})
	}

	anon := get(t, render, "/events/chess/?x=1", nil).Body.String()
	for _, want := range []string{
		"<h1>chess</h1>", `<p id="who">stranger</p>`,
		`href="/login?next=%2Fevents%2Fchess%2F%3Fx%3D1"`, // comes back to this page
		`/events/chess/_kit/kit.css?v=`,                   // assets under the base path, versioned
	} {
		if !strings.Contains(anon, want) {
			t.Errorf("anonymous page lacks %q", want)
		}
	}

	member := get(t, render, "/events/chess/", map[string]string{evil.HeaderHandle: "nyx"}).Body.String()
	if !strings.Contains(member, `<p id="who">@nyx</p>`) || !strings.Contains(member, `class="k-me" href="/me">@nyx</a>`) {
		t.Errorf("member page does not show @nyx:\n%s", member)
	}
	if strings.Contains(member, `href="/admin"`) {
		t.Error("a member is shown as admin")
	}

	admin := get(t, render, "/events/chess/", map[string]string{evil.HeaderHandle: "axolotl", evil.HeaderRole: "admin"}).Body.String()
	if !strings.Contains(admin, `href="/admin">admin</a>`) {
		t.Error("no admin link in the bar")
	}
}

func TestRenderEscapes(t *testing.T) {
	s := testSite(t)
	body := get(t, func(w http.ResponseWriter, r *http.Request) {
		s.Render(w, r, "home", Page{Data: `<script>alert(1)</script>`})
	}, "/", nil).Body.String()
	if strings.Contains(body, "<script>alert") {
		t.Fatal("page data was not escaped")
	}
}

func TestRenderErrorsAreWhole500s(t *testing.T) {
	s := testSite(t)
	w := get(t, func(w http.ResponseWriter, r *http.Request) { s.Render(w, r, "broken", Page{Data: 3}) }, "/", nil)
	if w.Code != 500 || strings.Contains(w.Body.String(), "<html") {
		t.Fatalf("broken page: code %d, body %q; want a plain 500", w.Code, w.Body.String())
	}
	w = get(t, func(w http.ResponseWriter, r *http.Request) { s.Render(w, r, "missing", Page{}) }, "/", nil)
	if w.Code != 500 {
		t.Fatalf("missing page: code %d", w.Code)
	}
}

func TestLayoutPiecesOnlyWhenSet(t *testing.T) {
	s := testSite(t)
	plain := get(t, func(w http.ResponseWriter, r *http.Request) { s.Render(w, r, "home", Page{}) }, "/", nil).Body.String()
	for _, absent := range []string{"k-subbar", `class="k-side"`, "k-status", "data-refresh"} {
		if strings.Contains(plain, absent) {
			t.Errorf("plain page has %q", absent)
		}
	}
	full := get(t, func(w http.ResponseWriter, r *http.Request) {
		s.Render(w, r, "home", Page{
			Sub: []Link{{Text: "play", Href: "/p"}, {Text: "bots", Href: "/b"}}, SubHere: "bots",
			Side: []Link{{Text: "members", Href: "/m", Key: "2", Badge: "3"}}, Current: "members",
			Status:  &Status{Text: "banned @x", Undo: "/undo/1", Synced: time.Date(2026, 12, 15, 22, 30, 0, 0, time.UTC)},
			Refresh: true,
		})
	}, "/", nil).Body.String()
	for _, want := range []string{
		`<a href="/b" aria-current="page">bots</a>`,
		`data-key="2"><span class="k-key">2</span> members <span class="k-badge">3</span>`,
		`banned @x <form method="post" action="/undo/1">`,
		">22:30</time>",
		`data-refresh="60"`,
	} {
		if !strings.Contains(full, want) {
			t.Errorf("full page lacks %q", want)
		}
	}
}

func TestAssetsCaching(t *testing.T) {
	s := testSite(t)
	mux := http.NewServeMux()
	s.Mount(mux)

	url := s.asset("kit.css")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "text/css") {
		t.Fatalf("GET %s: %d %s", url, w.Code, w.Header().Get("Content-Type"))
	}
	if !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("versioned asset not cached: %q", w.Header().Get("Cache-Control"))
	}

	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/events/chess/_kit/kit.css?v=old", nil))
	if w.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("stale version cached: %q", w.Header().Get("Cache-Control"))
	}
}

func TestErrorPage(t *testing.T) {
	s := testSite(t)
	w := get(t, func(w http.ResponseWriter, r *http.Request) {
		s.Error(w, r, 404, Page{Data: ErrorInfo{Suggest: &Link{Text: "chess", Href: "/events/chess"}}})
	}, "/events/chesss", nil)
	body := w.Body.String()
	if w.Code != 404 {
		t.Fatalf("code %d", w.Code)
	}
	for _, want := range []string{"no such page", "cd /events/chesss", "did you mean", "$ login", "<title>404 no such page"} {
		if !strings.Contains(body, want) && !strings.Contains(body, strings.ReplaceAll(want, "$ ", `<span class="k-dim">$</span> `)) {
			t.Errorf("404 page lacks %q", want)
		}
	}
	w = get(t, func(w http.ResponseWriter, r *http.Request) { s.Error(w, r, 418, Page{}) }, "/", nil)
	if w.Code != 418 || !strings.Contains(w.Body.String(), "i&#39;m a teapot") {
		t.Errorf("unknown code: %d, title missing", w.Code)
	}
}

func TestField(t *testing.T) {
	h := string(FieldHTML(Field{Name: "token", Type: "password", Value: "s3cret", Saved: true}))
	if strings.Contains(h, "s3cret") {
		t.Fatal("a saved secret was sent back to the page")
	}
	if !strings.Contains(h, `placeholder="saved, type to replace"`) {
		t.Error("saved secret does not say so")
	}

	h = string(FieldHTML(Field{Name: "handle", Value: `"><b>`, Err: "bad"}))
	for _, want := range []string{`for="f-handle"`, `id="f-handle"`, `aria-invalid="true"`, `aria-describedby="f-handle-note"`, `id="f-handle-note">bad`, `value="&#34;&gt;&lt;b&gt;"`} {
		if !strings.Contains(h, want) {
			t.Errorf("field lacks %q in %s", want, h)
		}
	}

	h = string(FieldHTML(Field{Name: "kind", Type: "select", Value: "b", Options: []Option{{Value: "a"}, {Value: "b", Text: "bee"}}}))
	if !strings.Contains(h, `<option value="b" selected>bee</option>`) || !strings.Contains(h, `<option value="a">a</option>`) {
		t.Errorf("select: %s", h)
	}
}

func TestChipAndDot(t *testing.T) {
	cases := map[string]string{"open": "k-chip-hot", "always": "k-chip-mauve", "archived": "k-chip-gone", "whatever": "k-chip-plain"}
	for state, class := range cases {
		if h := string(Chip(state)); !strings.Contains(h, class) || !strings.Contains(h, ">"+state+"<") {
			t.Errorf("chip %q = %s", state, h)
		}
	}
	if h := string(Chip("open", "joined")); !strings.Contains(h, "k-chip-hot") || !strings.Contains(h, ">joined<") {
		t.Errorf("chip with label = %s", h)
	}
	if h := string(Dot("unhealthy")); !strings.Contains(h, "k-dot-down") || !strings.Contains(h, `aria-label="unhealthy"`) {
		t.Errorf("dot = %s", h)
	}
}

func TestAgo(t *testing.T) {
	now := time.Now()
	cases := []struct {
		t    time.Time
		want string
	}{
		{time.Time{}, "never"},
		{now.Add(-10 * time.Second), "now"},
		{now.Add(-5 * time.Minute), "5m ago"},
		{now.Add(-3 * time.Hour), "3h ago"},
		{now.Add(-30 * time.Hour), "yesterday"},
		{now.Add(-5 * 24 * time.Hour), "5d ago"},
	}
	for _, c := range cases {
		if got := Ago(c.t); got != c.want {
			t.Errorf("Ago(%v) = %q, want %q", now.Sub(c.t), got, c.want)
		}
	}
	old := now.AddDate(0, -2, 0)
	if got := Ago(old); got != old.Format("2006-01-02") {
		t.Errorf("old = %q", got)
	}
}

func TestLogo(t *testing.T) {
	h := string(Logo())
	if !strings.Contains(h, `aria-hidden="true"`) || !strings.Contains(h, `<span class="k-sr">evil club</span>`) || strings.Count(h, "\n") != 7 {
		t.Errorf("logo: %s", h)
	}
}

func TestAvatar(t *testing.T) {
	for _, n := range AvatarNames() {
		h := string(Avatar(n, 48))
		if !strings.HasPrefix(h, `<svg class="k-avatar" width="48"`) || !strings.Contains(h, `aria-label="`+n+` axolotl"`) {
			t.Errorf("avatar %s: %.120s", n, h)
		}
		if !strings.Contains(h, AvatarPalettes[n]['B']) {
			t.Errorf("avatar %s lacks its body colour", n)
		}
	}
	if h := string(Avatar(`"><script>`, 0)); !strings.Contains(h, "pink axolotl") || strings.Contains(h, "<script") {
		t.Errorf("unknown avatar not pink: %.80s", h)
	}
}

func TestStaticErrorIsSelfContained(t *testing.T) {
	s := testSite(t)
	b, err := s.StaticError(502, ErrorInfo{})
	if err != nil {
		t.Fatal(err)
	}
	h := string(b)
	for _, absent := range []string{"<script", "_kit/", "ZgotmplZ", `class="k-prompt"`} {
		if strings.Contains(h, absent) {
			t.Errorf("static page contains %q", absent)
		}
	}
	for _, want := range []string{"<style>", "--peach: #f5a885", ".k-fold > summary", "this part is offline", `href="/login"`} {
		if !strings.Contains(h, want) {
			t.Errorf("static page lacks %q", want)
		}
	}
}

func TestHeadAndEffects(t *testing.T) {
	s := testSite(t)
	body := get(t, func(w http.ResponseWriter, r *http.Request) {
		s.Render(w, r, "home", Page{Fx: Fx{Fire: true, Axolotl: true}})
	}, "/events/chess/", nil).Body.String()
	eggs := get(t, func(w http.ResponseWriter, r *http.Request) {
		s.Render(w, r, "home", Page{Fx: Fx{Eggs: true, Text: true}})
	}, "/events/chess/", nil).Body.String()
	for _, want := range []string{
		`rel="manifest" href="/events/chess/_kit/manifest.webmanifest?v=`,
		`rel="icon" href="/events/chess/_kit/img/favicon.svg?v=`,
		`content="https://evilclub.org/events/chess/_kit/img/og.png?v=`,
		`og:url" content="https://evilclub.org/events/chess/"`,
		`fx/axolotl.js?v=`, `fx/fire.js?v=`, `data-fx="fire axolotl"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	for _, want := range []string{"fx/eggs.js", "fx/text.js", "fx/axolotl.js", `data-fx="text eggs"`} {
		if !strings.Contains(eggs, want) {
			t.Errorf("eggs and text page lacks %q", want)
		}
	}
	for _, off := range []string{"fx/stars.js", "fx/sound.js"} {
		if strings.Contains(body, off) {
			t.Errorf("%s loads though its effect is off", off)
		}
	}
	plain := get(t, func(w http.ResponseWriter, r *http.Request) { s.Render(w, r, "home", Page{}) }, "/", nil).Body.String()
	if strings.Contains(plain, "fx/") || strings.Contains(plain, "data-fx") {
		t.Error("effect scripts load with no effects on")
	}

	mux := http.NewServeMux()
	s.Mount(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/events/chess/_kit/manifest.webmanifest", nil))
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/manifest+json" {
		t.Errorf("manifest: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	for _, f := range []string{"img/icon-192.png", "img/icon-512.png", "img/favicon.svg", "fx/fire.js", "fx/stars.js", "fx/sound.js"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/events/chess/_kit/"+f, nil))
		if w.Code != 200 {
			t.Errorf("%s: %d", f, w.Code)
		}
	}
}

func TestFxBoxes(t *testing.T) {
	s := testSite(t)
	f := s.Funcs()
	axo := string(f["axolotl"].(func(...int) template.HTML)())
	if !strings.Contains(axo, `class="k-fxbox k-axobox" data-fx="axolotl" style="height:160px"`) || !strings.Contains(axo, `/events/chess/_kit/fx/axolotl.js?v=`) {
		t.Errorf("axolotl box: %s", axo)
	}
	sky := string(f["stars"].(func(...int) template.HTML)(300))
	if !strings.Contains(sky, `data-fx="stars" style="height:300px"`) {
		t.Errorf("sky: %s", sky)
	}
}

func TestSideHeadings(t *testing.T) {
	s := testSite(t)
	h, err := s.Part("side", Page{Side: []Link{{Text: "components"}, {Text: "forms", Href: "/forms", Key: "1"}}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(h), `<p class="k-side-h">components</p>`) || !strings.Contains(string(h), `href="/forms"`) {
		t.Errorf("side: %s", h)
	}
}

// Two apps at the root each serve the kit from their own path, so their versions never mix.
func TestKitPath(t *testing.T) {
	s := Must(New(Config{Kit: "/_kit/auth/"}, nil, ""))
	mux := http.NewServeMux()
	s.Mount(mux)

	w := httptest.NewRecorder()
	s.Error(w, httptest.NewRequest("GET", "/nope", nil), 404, Page{})
	if !strings.Contains(w.Body.String(), `href="/_kit/auth/kit.css?v=`) {
		t.Error("page doesn't link the kit at /_kit/auth/")
	}
	for path, code := range map[string]int{"/_kit/auth/kit.css": 200, "/_kit/kit.css": 404} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != code {
			t.Errorf("GET %s = %d, want %d", path, w.Code, code)
		}
	}
}
