package docs

import (
	"html/template"
	"net/http"

	"github.com/evilclub-org/kit/mail"
)

// pages: whole pages the kit draws, errors and email.
func pages() []Example {
	return []Example{
		{
			ID: "error", Title: "error pages",
			About: `<code>site.Error</code> draws 404, 401, 403, 500 and 502 in the club's look, with the
bar, so people can find their way back. Defaults are written for each code; pass a
<code>ui.ErrorInfo</code> to change the text or add a "did you mean". 410 is for archived events.
<br><br>When an app is down, Caddy can't ask it for a page, so <code>cmd/errpages</code> writes the same
pages as standalone files (CSS inline, no scripts) for Caddy's <code>handle_errors</code>. They can't
know who's visiting, so they always show <code>$ login</code>.`,
			Play: errorPreview,
			Go: `site.Error(w, r, http.StatusNotFound, ui.Page{
	Path: "~/events/chesss",
	Data: ui.ErrorInfo{Suggest: &ui.Link{Text: "chess", Href: "/events/chess"}},
})

// for Caddy, once per kit version:
//   go run github.com/evilclub-org/kit/cmd/errpages -out ../infra/caddy/errors`,
		},
		{
			ID: "mail", Title: "email layout",
			About: `<code>package mail</code>: the same look in an email. Tables and inline styles, because
email clients ignore most CSS, and no images, so nothing is blocked. One button for the one action,
with the link also written out. <code>Text()</code> gives the plain-text part to send alongside.`,
			File: "email",
			Go: `m := mail.Message{
	Subject: "log in to evil club",
	Paras:   []string{"Someone asked to log in as you@example.com.\nIf that was you, press the button."},
	Button:  &mail.Button{Text: "confirm-login", URL: link},
	Footer:  "The link works once, for 20 minutes. If it wasn't you, ignore this email.",
}
html, err := m.HTML()
text := m.Text()`,
			Data: func(*http.Request) any {
				h, _ := mail.Message{
					Subject: "log in to evil club",
					Paras:   []string{"Someone asked to log in as you@example.com.\nIf that was you, press the button."},
					Button:  &mail.Button{Text: "confirm-login", URL: "https://evilclub.org/login/confirm?t=example"},
					Footer:  "The link works once, for 20 minutes. If it wasn't you, ignore this email.",
				}.HTML()
				return h
			},
		},
	}
}

// errorPreview shows the error pages in a frame, so trying them doesn't leave this page.
var errorPreview = template.HTML(`<div class="d-play" data-frame="d-err"><span class="d-play-label">from an app</span>
  <button type="button" class="k-btn" aria-pressed="true" data-src="demo/404">404 + did you mean</button>
  <button type="button" class="k-btn" data-src="demo/403">403</button>
  <button type="button" class="k-btn" data-src="demo/410">410 archived</button>
  <button type="button" class="k-btn" data-src="demo/502">502</button>
</div>
<div class="d-play" data-frame="d-err"><span class="d-play-label">static, for Caddy</span>
  <button type="button" class="k-btn" data-src="demo/static/404">404.html</button>
  <button type="button" class="k-btn" data-src="demo/static/502">502.html</button>
  <button type="button" class="k-btn" data-src="demo/static/503">503.html</button>
</div>
<iframe class="d-frame" id="d-err" title="error page preview" src="demo/404" loading="lazy"></iframe>`)
