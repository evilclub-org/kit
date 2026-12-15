package ui

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strings"
)

const errorPage = "kit:error"

// ErrorInfo fills the kit's error page. Leave fields empty for the defaults of the code.
type ErrorInfo struct {
	Code    int
	Title   string // "no such page"
	Text    string // one or two plain sentences
	Command string // the dim "$ …" line above the title; default "cd <path>"
	Suggest *Link  // "did you mean ›" box
	Links   []Link // ways out; default home, events, members
}

var errorDefaults = map[int][2]string{
	http.StatusNotFound:            {"no such page", "Nothing lives here. It may have moved, or the link has a typo."},
	http.StatusUnauthorized:        {"log in first", "This page is for members. Log in, and you'll come straight back here."},
	http.StatusForbidden:           {"not for you", "You're logged in, but this page is for someone else, like an event's organizers or club admins."},
	http.StatusInternalServerError: {"something broke", "That's on us. It's been logged; try again in a minute."},
	http.StatusBadGateway:          {"this part is offline", "The app behind this page isn't answering. It's probably restarting; try again in a minute."},
	http.StatusServiceUnavailable:  {"back soon", "This part is down for maintenance. Try again in a few minutes."},
	http.StatusGone:                {"archived", "This event has ended and was taken offline. Its results stay on the members' pages."},
}

// Error writes the kit's error page with status code. p supplies the bar (Path, User);
// p.Data may be an ErrorInfo to change the text.
func (s *Site) Error(w http.ResponseWriter, r *http.Request, code int, p Page) {
	info, _ := p.Data.(ErrorInfo)
	if info.Command == "" && r != nil {
		info.Command = "cd " + r.URL.Path
	}
	s.RenderStatus(w, r, code, errorPage, s.errorPage(code, info, p))
}

// StaticError renders the error page as one self-contained file: the stylesheet inline, no
// scripts, the visitor shown as anonymous. Caddy serves these when an app is down, so they
// can't depend on any app. cmd/errpages writes them out.
func (s *Site) StaticError(code int, info ErrorInfo) ([]byte, error) {
	css, err := fs.ReadFile(s.static, "kit.css")
	if err != nil {
		return nil, err
	}
	v := s.view(nil, s.errorPage(code, info, Page{}))
	v.Inline = template.CSS(css)
	var buf bytes.Buffer
	err = s.pages[errorPage].ExecuteTemplate(&buf, "kit/layout", v)
	return buf.Bytes(), err
}

func (s *Site) errorPage(code int, info ErrorInfo, p Page) Page {
	info.Code = code
	if d, ok := errorDefaults[code]; ok {
		if info.Title == "" {
			info.Title = d[0]
		}
		if info.Text == "" {
			info.Text = d[1]
		}
	}
	if info.Title == "" {
		info.Title = strings.ToLower(http.StatusText(code))
	}
	if info.Links == nil {
		info.Links = []Link{{Text: "cd ~", Href: s.cfg.Home}, {Text: "ls events", Href: "/events"}, {Text: "ls members", Href: "/members"}}
	}
	if p.Title == "" {
		p.Title = fmt.Sprintf("%d %s · %s", code, info.Title, s.cfg.Name)
	}
	if p.Width == "" {
		p.Width = "normal"
	}
	p.Data = info
	return p
}
