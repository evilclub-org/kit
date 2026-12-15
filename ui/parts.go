package ui

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"strings"
	"time"
)

// The small components with Go logic live in templates/parts.tmpl, parsed once on their own.
var parts = template.Must(template.New("parts").Funcs(template.FuncMap{
	"inc":  func(i int) int { return i + 1 },
	"dec":  func(i int) int { return i - 1 },
	"last": func(i, n int) bool { return i == n-1 },
}).ParseFS(kitFS, "templates/parts.tmpl"))

func part(name string, data any) template.HTML {
	var buf bytes.Buffer
	if err := parts.ExecuteTemplate(&buf, name, data); err != nil {
		return template.HTML(template.HTMLEscapeString("[" + name + ": " + err.Error() + "]"))
	}
	return template.HTML(buf.String())
}

// ---- chip ----

// Chip is a small status tag. Known states get their colour: open, always, ended, archived,
// admin, member, new, owed, paused. Any other word gets the plain outline. An optional label
// replaces the visible text: {{chip "open" "joined"}}.
func Chip(state string, label ...string) template.HTML {
	text := state
	if len(label) > 0 && label[0] != "" {
		text = label[0]
	}
	kind := "plain"
	switch strings.ToLower(state) {
	case "open", "new", "owed":
		kind = "hot"
	case "always", "admin":
		kind = "mauve"
	case "ended", "member", "paused":
		kind = "plain"
	case "archived", "offline", "banned":
		kind = "gone"
	}
	return part("chip", struct{ Kind, Text string }{kind, text})
}

// ---- copy line ----

// CopyLine is a command people will paste somewhere else, like "go get …": it reads as a
// "$ command" line and a click (or Enter) copies it.
// Long lines break only after "/", "@" or a space, never mid-word.
func CopyLine(text string) template.HTML {
	shown := template.HTMLEscapeString(text)
	for _, c := range []string{"/", "@"} {
		shown = strings.ReplaceAll(shown, c, c+"<wbr>")
	}
	return part("copyline", struct {
		Text  string
		Shown template.HTML
	}{text, template.HTML(shown)})
}

// ---- dot ----

// Dot is a health light: up/healthy/ok is green, down/unhealthy/failed is red,
// starting/slow is peach, anything else dim. It carries its state as text for screen readers.
func Dot(state string) template.HTML {
	kind := "idle"
	switch strings.ToLower(state) {
	case "up", "healthy", "ok", "running":
		kind = "up"
	case "down", "unhealthy", "failed", "error", "exited":
		kind = "down"
	case "starting", "slow", "restarting":
		kind = "warn"
	}
	return part("dot", struct{ Kind, State string }{kind, state})
}

// ---- logo ----

//go:embed templates/logo.txt
var logoText string

// Logo is the ASCII "evil club" banner, sized to fill its container. It is real text, hidden
// from screen readers, with the name next to it for them.
func Logo() template.HTML { return part("logo", LogoText()) }

// LogoText is the banner as plain text, for emails and terminals.
func LogoText() string { return strings.TrimRight(logoText, "\n") }

// ---- times ----

// Ago is a short relative time: "now", "4m ago", "3h ago", "yesterday", "5d ago", then the date.
func Ago(t time.Time) string {
	if t.IsZero() {
		return "never"
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 48*time.Hour:
		return "yesterday"
	case d < 14*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
	return t.Format("2006-01-02")
}
