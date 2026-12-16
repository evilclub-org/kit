# evil club kit

The evil club look as a Go module. Every club app (the site, auth and each event) imports it, so they all share one top bar, one stylesheet and one way of knowing who's visiting. Standard library only, and everything is embedded in your binary.

![The docs overview](.github/screens/overview.png)

<p>
<img src=".github/screens/slider.png" width="49%" alt="A slider that names each step">
<img src=".github/screens/axolotl.png" width="49%" alt="The club axolotl in a box">
</p>

## Try it

```bash
go run ./cmd/kitdocs
```

Then open http://localhost:8080. The docs show every component with a live demo and the code that draws it, and they're built with the kit itself.

They're online at [evilclub.org/tools/kit](https://evilclub.org/tools/kit/), from this repo's `Dockerfile`.

## Use it

```bash
go get github.com/evilclub-org/kit
```

```go
//go:embed all:templates
var pages embed.FS

func main() {
	site := ui.Must(ui.New(ui.Config{Base: evil.Base()}, pages, "templates/*.html"))
	mux := http.NewServeMux()
	site.Mount(mux)
	mux.HandleFunc("GET "+evil.Base()+"/{$}", func(w http.ResponseWriter, r *http.Request) {
		site.Render(w, r, "home", ui.Page{Path: "~/events/chess"})
	})
	evil.Run(mux)
}
```

```html
{{define "main"}}
<h1>chess</h1>
<a class="k-cmd k-primary" href="{{href "/new"}}">new-game</a>
{{end}}
```

Write `all:templates` in the embed line: without `all:`, Go skips the `_partials.html` files.

## What's inside

| Package | What |
|---|---|
| `ui` | Page layout (bar, sidebar, status bar with undo), `kit.css`, a small optional `kit.js`, form fields, error pages, and effects: stars, fire, the axolotl, sounds, text effects, easter eggs |
| `evil` | The visitor from Caddy's headers, `BASE_PATH`, and `evil.Run` (PORT, `/healthz`, `-healthcheck`, clean shutdown) |
| `mail` | The same look in an email, plus a plain-text version |
| `cmd/errpages` | Writes standalone error pages for Caddy's `handle_errors` |
| `docs`, `cmd/kitdocs` | The docs |

- **Most components are plain HTML with `k-` classes.** Go helpers exist only where Go adds something, such as `{{field}}`, which wires up the label, hint and error and never sends a saved secret back.
- **Effects stay in boxes** (`{{stars}}`, `{{fire}}`, `{{axolotl}}`), unless a homepage-style page turns them on page-wide through `Page.Fx`. Only the scripts a page uses get loaded.
- **Pages work without JavaScript.**
- **Assets are served at `<base>/_kit/`** with a content hash, so they can be cached for a year.

## Who's visiting

`evil.UserFrom(r)` reads `X-Evil-Handle` and `X-Evil-Role`. Caddy sets these after asking auth, and first strips any copy the browser sent. So apps must only be reachable through Caddy: use `expose` in compose, never `ports`.

## Settings

| Variable | Default | What |
|---|---|---|
| `PORT` | `8080` | the port `evil.Run` listens on |
| `BASE_PATH` | `""` | where Caddy routes the app, e.g. `/events/chess` |

Everything else goes in `ui.Config`: `Name`, `Home`, `Login`, `Me`, `Nav`, `SiteURL` and `Description`. Each has a club default.

## Versions

Each app pins the kit in its `go.mod`, so an archived event keeps the look it was built with. To update an app, run `go get github.com/evilclub-org/kit@vX.Y.Z` and rebuild it.

## Adding a component

1. Add its CSS to `ui/static/kit.css`. Add a Go helper in `ui/` only if it needs Go logic.
2. Add `docs/examples/<name>.html` (rendered as the demo and printed as the code), an entry in `docs/ex_<category>.go`, and its ID in `docs/sections.go`. A test fails if an example isn't shown exactly once or doesn't render.
3. Bump `ui.Version` and tag a release.

## Files

```
evil/            visitor, Base, Run, Healthcheck
ui/ui.go         Config, Page, Site: New, Render, Part, Funcs
ui/assets.go     /_kit/ files with content-hashed URLs
ui/fx.go         page-wide effects and the effect boxes
ui/forms.go      fields (text … slider, rank), Move, Honeypot
ui/parts.go      chip, dot, copy line, logo, ago
ui/errors.go     error pages
ui/avatar.go     the axolotl avatar as SVG
ui/static/       kit.css, kit.js, fx/*.js, icons and images
ui/templates/    the page shell and the parts
mail/            email layout, HTML and text
docs/            the docs: sections.go lists the pages, ex_*.go the examples,
                 examples/*.html the demos
cmd/             kitdocs (runs the docs), errpages (writes Caddy's error pages)
```
