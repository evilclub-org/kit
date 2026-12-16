package mail

import (
	"strings"
	"testing"
)

func TestMessage(t *testing.T) {
	m := Message{
		Subject: "log in to evil club",
		Paras:   []string{"line one\nline <two>"},
		Button:  &Button{Text: "confirm-login", URL: "https://evilclub.org/login/confirm?t=abc&x=1"},
		Footer:  "works once",
	}
	h, err := m.HTML()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<title>log in to evil club</title>", "line one<br>line &lt;two&gt;",
		`href="https://evilclub.org/login/confirm?t=abc&amp;x=1"`, "</span> confirm-login</a>",
		"the axolotl<br>", "evil club · evilclub.org", "works once", `aria-label="evil club"`,
	} {
		if !strings.Contains(h, want) {
			t.Errorf("html lacks %q", want)
		}
	}
	if strings.Contains(h, "ZgotmplZ") || strings.Contains(h, "<img") {
		t.Error("html has a filtered value or an image")
	}

	txt := m.Text()
	for _, want := range []string{"line one\nline <two>\n\n", "$ confirm-login\nhttps://evilclub.org/login/confirm?t=abc&x=1\n", "evil club · https://evilclub.org/", "works once"} {
		if !strings.Contains(txt, want) {
			t.Errorf("text lacks %q:\n%s", want, txt)
		}
	}
}

func TestLinks(t *testing.T) {
	m := Message{Subject: "s", Paras: []string{"see [the event](/events/website/) & [phone <alerts>](https://x.org/a?b=1&c=2)\nnot [a link](javascript:alert(1)) or [this](ftp://x)"}}
	h, err := m.HTML()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`see <a href="https://evilclub.org/events/website/" style="color:#f5a885;text-decoration:underline;">the event</a> &amp; `,
		`<a href="https://x.org/a?b=1&amp;c=2" style="color:#f5a885;text-decoration:underline;">phone &lt;alerts&gt;</a><br>`,
		`not [a link](javascript:alert(1)) or [this](ftp://x)`,
	} {
		if !strings.Contains(h, want) {
			t.Errorf("html lacks %q", want)
		}
	}
	if strings.Contains(h, `href="javascript`) {
		t.Error("javascript link rendered")
	}
	txt := m.Text()
	want := "see the event (https://evilclub.org/events/website/) & phone <alerts> (https://x.org/a?b=1&c=2)\nnot [a link](javascript:alert(1)) or [this](ftp://x)\n\n"
	if !strings.Contains(txt, want) {
		t.Errorf("text lacks %q:\n%s", want, txt)
	}
}
