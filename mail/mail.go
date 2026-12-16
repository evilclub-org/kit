// Package mail is the evil club email layout: the dusk palette, the ASCII banner and monospace
// text, plus a plain-text version of the same message. Email clients ignore most CSS, so the HTML
// is tables and inline styles, with no images and no external files.
//
//	m := mail.Message{
//		Subject: "log in to evil club",
//		Paras:   []string{"Someone asked to log in as you@example.com. If that was you, press the button."},
//		Button:  &mail.Button{Text: "confirm-login", URL: link},
//		Footer:  "The link works once, for 20 minutes. If it wasn't you, ignore this email.",
//	}
//	html, err := m.HTML()
//	text := m.Text()
//
// Sending is left to each app (SMTP or an API), since only auth and site send mail.
package mail

import (
	"bytes"
	"html/template"
	"regexp"
	"strings"

	"github.com/evilclub-org/kit/ui"
)

// Message is one email.
type Message struct {
	Subject   string
	Preheader string   // the preview line inboxes show; default Subject
	Paras     []string // plain-text paragraphs before the button; line breaks are kept; [text](link) becomes a link
	Button    *Button  // one main action, like the magic link
	After     []string // paragraphs after the button
	Signoff   string   // default "the axolotl"
	NoSignoff bool     // the text signs itself (a letter): no sign-off line
	Footer    string   // small dim line: why they got this, how to stop it; [text](link) works
	SiteURL   string   // default "https://evilclub.org"

	// A paragraph that is only ![alt](name) is a picture; only [$ text](link) is a button.
	// PicURL says where a picture's name points: "cid:"+name (default) for a part of the
	// email, or a web address for a preview.
	PicURL func(name string) string
}

// Button is the message's one action. Text is the command, without the "$".
type Button struct {
	Text string
	URL  string
}

func (m Message) defaults() Message {
	if m.Preheader == "" {
		m.Preheader = m.Subject
	}
	if m.Signoff == "" {
		m.Signoff = "the axolotl"
	}
	if m.SiteURL == "" {
		m.SiteURL = "https://evilclub.org"
	}
	m.SiteURL = strings.TrimSuffix(m.SiteURL, "/")
	return m
}

// HTML renders the styled email.
func (m Message) HTML() (string, error) {
	m = m.defaults()
	var b bytes.Buffer
	err := tmpl.Execute(&b, struct {
		Message
		Logo, Host    string
		Before, Later []template.HTML
		FooterHTML    template.HTML
	}{m, ui.LogoText(), strings.TrimPrefix(strings.TrimPrefix(m.SiteURL, "https://"), "http://"),
		m.blocks(m.Paras), m.blocks(m.After), htmlLinks(m.Footer, m.SiteURL)})
	return b.String(), err
}

var (
	picLine = regexp.MustCompile(`^!\[([^\]\n]*)\]\(([^\s()]+)\)$`)
	cmdLine = regexp.MustCompile(`^\[\$ ([^\]\n]+)\]\(((?:https?://|/)[^\s()]*)\)$`)
)

// blocks draws paragraphs: pictures, buttons, and text with its links and line breaks.
func (m Message) blocks(paras []string) []template.HTML {
	out := []template.HTML{}
	for _, p := range paras {
		p = strings.TrimSpace(p)
		var b bytes.Buffer
		switch {
		case p == "":
			continue
		case picLine.MatchString(p):
			g := picLine.FindStringSubmatch(p)
			src := "cid:" + g[2]
			if m.PicURL != nil {
				src = m.PicURL(g[2])
			}
			if !strings.HasPrefix(src, "cid:") && !strings.HasPrefix(src, "https://") && !strings.HasPrefix(src, "http://") && !strings.HasPrefix(src, "/") {
				src = "#"
			}
			// cid: (a part of this email) is safe, but html/template doesn't know the scheme
			partTmpl.ExecuteTemplate(&b, "pic", map[string]any{"Src": template.URL(src), "Alt": g[1]})
		case cmdLine.MatchString(p):
			g := cmdLine.FindStringSubmatch(p)
			partTmpl.ExecuteTemplate(&b, "button", Button{Text: g[1], URL: absURL(g[2], m.SiteURL)})
		default:
			b.WriteString(`<p style="margin:0 0 20px;">`)
			for i, l := range strings.Split(p, "\n") {
				if i > 0 {
					b.WriteString("<br>")
				}
				b.WriteString(string(htmlLinks(l, m.SiteURL)))
			}
			b.WriteString("</p>\n")
		}
		out = append(out, template.HTML(b.String()))
	}
	return out
}

// Blocks is the letter's body as HTML, without the email around it: paragraphs (links work),
// pictures and buttons, in order, for showing a sent letter on a web page. Set PicURL so
// pictures point somewhere a browser can load (not cid:).
func (m Message) Blocks() []template.HTML {
	m = m.defaults()
	return m.blocks(append(append([]string{}, m.Paras...), m.After...))
}

// textBlock is one paragraph of the plain-text part.
func textBlock(p, site string) string {
	p = strings.TrimSpace(p)
	if g := picLine.FindStringSubmatch(p); g != nil {
		if g[1] == "" {
			return "[picture]"
		}
		return "[picture: " + g[1] + "]"
	}
	if g := cmdLine.FindStringSubmatch(p); g != nil {
		return "$ " + g[1] + "\n" + absURL(g[2], site)
	}
	return textLinks(p, site)
}

// Text renders the plain-text version: the same words, the link written out.
func (m Message) Text() string {
	m = m.defaults()
	var b strings.Builder
	for _, p := range m.Paras {
		if strings.TrimSpace(p) != "" {
			b.WriteString(textBlock(p, m.SiteURL) + "\n\n")
		}
	}
	if m.Button != nil {
		b.WriteString("$ " + m.Button.Text + "\n" + m.Button.URL + "\n\n")
	}
	for _, p := range m.After {
		if strings.TrimSpace(p) != "" {
			b.WriteString(textBlock(p, m.SiteURL) + "\n\n")
		}
	}
	if !m.NoSignoff {
		b.WriteString(m.Signoff + "\n")
	}
	b.WriteString("evil club · " + m.SiteURL + "/\n")
	if m.Footer != "" {
		b.WriteString("\n" + textLinks(m.Footer, m.SiteURL) + "\n")
	}
	return b.String()
}

// mdLink is [text](link). Links are https, http, mailto or a site path like /events.
var mdLink = regexp.MustCompile(`\[([^\[\]\n]+)\]\(((?:https?://|mailto:|/)[^\s()]*)\)`)

func absURL(u, site string) string {
	if strings.HasPrefix(u, "/") {
		return site + u
	}
	return u
}

// textLinks writes each [text](link) as "text (full link)" for the plain-text part.
func textLinks(s, site string) string {
	return mdLink.ReplaceAllStringFunc(s, func(m string) string {
		p := mdLink.FindStringSubmatch(m)
		return p[1] + " (" + absURL(p[2], site) + ")"
	})
}

// htmlLinks escapes one line and turns each [text](link) into a link.
func htmlLinks(line, site string) template.HTML {
	var b strings.Builder
	last := 0
	for _, ix := range mdLink.FindAllStringSubmatchIndex(line, -1) {
		b.WriteString(template.HTMLEscapeString(line[last:ix[0]]))
		b.WriteString(`<a href="` + template.HTMLEscapeString(absURL(line[ix[4]:ix[5]], site)) +
			`" style="color:#f5a885;text-decoration:underline;">` + template.HTMLEscapeString(line[ix[2]:ix[3]]) + `</a>`)
		last = ix[1]
	}
	b.WriteString(template.HTMLEscapeString(line[last:]))
	return template.HTML(b.String())
}

const font = `ui-monospace,'SF Mono',Menlo,Consolas,'Liberation Mono','Courier New',monospace`

// parts are shared by the page and by blocks: the button, and a picture.
const parts = `{{define "button"}}
<table role="presentation" cellpadding="0" cellspacing="0" border="0" align="center" style="margin:32px auto 14px;">
<tr><td align="center" style="background:#f5a885;border-radius:6px;">
<a href="{{.URL}}" style="display:inline-block;padding:13px 28px;{{font}};font-size:15px;color:#292b47;text-decoration:none;"><span style="color:#b37385;">$</span> {{.Text}}</a>
</td></tr>
</table>
<p style="margin:0 0 32px;font-size:12px;line-height:1.6;color:#9d9ab6;text-align:center;word-break:break-all;">or open {{.URL}}</p>
{{end}}{{define "pic"}}<p style="margin:0 0 20px;"><img src="{{.Src}}" alt="{{.Alt}}" width="544" style="display:block;width:100%;max-width:544px;height:auto;border:0;border-radius:6px;"></p>
{{end}}`

var partTmpl = template.Must(template.New("parts").Funcs(template.FuncMap{
	"font": func() template.CSS { return template.CSS("font-family:" + font) },
}).Parse(parts))

var tmpl = template.Must(template.Must(template.New("mail").Funcs(template.FuncMap{
	"font": func() template.CSS { return template.CSS("font-family:" + font) },
}).Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="dark">
<meta name="supported-color-schemes" content="dark">
<title>{{.Subject}}</title>
</head>
<body style="margin:0;padding:0;background:#292b47;">
<div style="display:none;max-height:0;overflow:hidden;opacity:0;">{{.Preheader}}</div>
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:#292b47;">
<tr><td align="center" style="padding:36px 16px 44px;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="max-width:560px;">

<tr><td align="center" style="padding:8px 0 40px;">
<pre role="img" aria-label="evil club" style="margin:0;{{font}};font-size:9.5px;line-height:1.15;color:#eceae3;text-shadow:1px 1px 0 #b37385;white-space:pre;overflow:hidden;text-align:left;display:inline-block;">{{.Logo}}</pre>
</td></tr>

<tr><td style="{{font}};font-size:15px;line-height:1.7;color:#eceae3;padding:0 8px;">
{{range .Before}}{{.}}{{end}}
{{with .Button}}{{template "button" .}}{{end}}
{{range .Later}}{{.}}{{end}}
<p style="margin:36px 0 0;padding-top:24px;border-top:1px solid #3f4168;">{{if not .NoSignoff}}{{.Signoff}}<br>{{end}}<a href="{{.SiteURL}}/" style="color:#9d9ab6;text-decoration:none;">evil club · {{.Host}}</a></p>
{{with .Footer}}<p style="margin:24px 0 0;font-size:12px;line-height:1.6;color:#9d9ab6;">{{$.FooterHTML}}</p>{{end}}
</td></tr>

</table>
</td></tr>
</table>
</body>
</html>
`)).Parse(parts))
