package docs

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
	return w
}

// Every section page renders, every example on it works, and the overview links to it.
func TestEverySectionRenders(t *testing.T) {
	h, err := Handler("/kit")
	if err != nil {
		t.Fatal(err)
	}
	over := get(t, h, "GET", "/kit/").Body.String()
	if !strings.Contains(over, "/kit/_kit/kit.css?v=") {
		t.Error("overview does not load the kit's own CSS")
	}
	for _, s := range sections() {
		if len(s.Examples) == 0 {
			t.Errorf("section %s is empty", s.ID)
		}
		if len(s.Examples) != len(s.IDs) {
			t.Errorf("section %s lists an example ID that doesn't exist", s.ID)
		}
		if !strings.Contains(over, `href="/kit/`+s.ID+`"`) {
			t.Errorf("overview has no card for %s", s.ID)
		}
		w := get(t, h, "GET", "/kit/"+s.ID)
		body := w.Body.String()
		if w.Code != 200 {
			t.Fatalf("%s: %d", s.ID, w.Code)
		}
		for _, bad := range []string{"example failed", "ZgotmplZ"} {
			if strings.Contains(body, bad) {
				t.Errorf("%s contains %q", s.ID, bad)
			}
		}
		for _, ex := range s.Examples {
			if !strings.Contains(body, `id="`+ex.ID+`"`) {
				t.Errorf("%s: example %s missing", s.ID, ex.ID)
			}
			if !strings.Contains(over, `/kit/`+s.ID+`#`+ex.ID) {
				t.Errorf("overview search lacks %s", ex.ID)
			}
		}
	}
}

// Every file in examples/ is on some page, and no example is on two pages.
func TestEveryExampleFileUsedOnce(t *testing.T) {
	used := map[string]int{}
	ids := map[string]string{}
	for _, s := range sections() {
		for _, ex := range s.Examples {
			if ex.File != "" {
				used[ex.File+".html"]++
			}
			if prev, ok := ids[ex.ID]; ok {
				t.Errorf("example %s is on %s and %s", ex.ID, prev, s.ID)
			}
			ids[ex.ID] = s.ID
		}
	}
	files, _ := fs.Glob(files, "examples/*.html")
	for _, f := range files {
		if used[strings.TrimPrefix(f, "examples/")] == 0 {
			t.Errorf("%s is not on any page", f)
		}
	}
	for _, ex := range examples() {
		if _, ok := ids[ex.ID]; !ok {
			t.Errorf("example %s is not on any page", ex.ID)
		}
	}
}

// Effects stay in their boxes: the docs never switch on page-wide effects.
func TestEffectsStayInBoxes(t *testing.T) {
	h, _ := Handler("")
	for path, want := range map[string]string{
		"/stars":     `data-fx="stars"`,
		"/fire":      `data-fx="fire"`,
		"/axolotl":   `data-fx="axolotl"`,
		"/sounds":    "EvilSound.play",
		"/page-wide": `data-fx="stars fire axolotl" data-dim`,
	} {
		body := get(t, h, "GET", path+"?fx=stars,fire").Body.String()
		if !strings.Contains(body, want) {
			t.Errorf("%s lacks %q", path, want)
		}
		if strings.Contains(body, "k-fx-page") || strings.Contains(body, "<body class=\"k-body k-has-side k-has-status\" data-fx") {
			t.Errorf("%s turned on page-wide effects", path)
		}
	}
}

func TestDemoFlowsAndErrors(t *testing.T) {
	h, _ := Handler("")
	cases := []struct {
		method, path string
		code         int
		want         string
	}{
		{"GET", "/actions", 200, `data-confirm="really ban?"`},
		{"GET", "/errors", 200, `<iframe class="d-frame" id="d-err"`},
		{"GET", "/demo/404", 404, "did you mean"},
		{"GET", "/demo/502", 502, "this part is offline"},
		{"GET", "/demo/static/503", 503, "back soon"},
		{"GET", "/nope", 404, "no such page"},
		{"GET", "/?as=admin", 200, `href="/admin">admin</a>`},
	}
	for _, c := range cases {
		w := get(t, h, c.method, c.path)
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.want) {
			t.Errorf("%s %s: %d, want %d with %q", c.method, c.path, w.Code, c.code, c.want)
		}
	}
	if strings.Contains(get(t, h, "GET", "/").Body.String(), `href="/admin">admin</a>`) {
		t.Error("anonymous visitor shown as admin")
	}
}
