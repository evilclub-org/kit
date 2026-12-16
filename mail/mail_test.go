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

// A letter: pictures and a button between paragraphs, no sign-off, a link in the footer.
func TestLetterBlocks(t *testing.T) {
	m := Message{Subject: "s", NoSignoff: true,
		Paras:  []string{"hi\nthere", "[$ open evilclub.org](https://evilclub.org/)", "![the stickers](stickers.jpg)", "", "end <b>"},
		Footer: "why you got this. [stop these letters](/me/stop-letters?t=x&y=1)"}
	h, err := m.HTML()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"hi<br>there", `</span> open evilclub.org</a>`, "or open https://evilclub.org/",
		`<img src="cid:stickers.jpg" alt="the stickers"`, "end &lt;b&gt;",
		`<a href="https://evilclub.org/me/stop-letters?t=x&amp;y=1"`,
	} {
		if !strings.Contains(h, want) {
			t.Errorf("html lacks %q", want)
		}
	}
	if strings.Contains(h, "the axolotl") || strings.Contains(h, "ZgotmplZ") {
		t.Error("html has a sign-off or a filtered value")
	}
	m.PicURL = func(n string) string { return "/admin/letters/1/pics/" + n }
	if h, _ := m.HTML(); !strings.Contains(h, `src="/admin/letters/1/pics/stickers.jpg"`) {
		t.Error("PicURL not used")
	}
	txt := m.Text()
	for _, want := range []string{"hi\nthere\n\n$ open evilclub.org\nhttps://evilclub.org/\n\n[picture: the stickers]\n\nend <b>\n\nevil club", "stop these letters (https://evilclub.org/me/stop-letters?t=x&y=1)"} {
		if !strings.Contains(txt, want) {
			t.Errorf("text lacks %q:\n%s", want, txt)
		}
	}
	if strings.Contains(txt, "the axolotl") {
		t.Error("text has a sign-off")
	}
}

func TestBlocksForTheWeb(t *testing.T) {
	m := Message{Paras: []string{"hi [there](/x)", "![a board](chess.jpg)", "[$ go](/events)"},
		PicURL: func(n string) string { return "/diary/1/" + n }}
	b := m.Blocks()
	if len(b) != 3 || !strings.Contains(string(b[0]), `href="https://evilclub.org/x"`) ||
		!strings.Contains(string(b[1]), `src="/diary/1/chess.jpg"`) || !strings.Contains(string(b[2]), "$</span> go") {
		t.Fatalf("blocks = %q", b)
	}
}
