package ui

import (
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestMove(t *testing.T) {
	days := []string{"wed", "thu", "fri"}
	for move, want := range map[string][]string{
		"1:up":   {"thu", "wed", "fri"},
		"1:down": {"wed", "fri", "thu"},
		"0:up":   {"wed", "thu", "fri"}, // already first
		"2:down": {"wed", "thu", "fri"}, // already last
		"9:up":   {"wed", "thu", "fri"},
		"x":      {"wed", "thu", "fri"},
		"1:left": {"wed", "thu", "fri"},
	} {
		if got := Move(days, move); !reflect.DeepEqual(got, want) {
			t.Errorf("Move(%q) = %v, want %v", move, got, want)
		}
	}
	if days[0] != "wed" {
		t.Error("Move changed its input")
	}
}

func TestBot(t *testing.T) {
	post := func(v url.Values) bool {
		r := httptest.NewRequest("POST", "/", strings.NewReader(v.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return Bot(r)
	}
	if post(url.Values{"email": {"a@b.c"}}) || !post(url.Values{"website": {"spam.example"}}) {
		t.Error("Bot misjudged a form")
	}
	if !strings.Contains(string(Honeypot()), `name="website"`) {
		t.Error("Honeypot and Bot disagree on the field")
	}
}

func TestRangeField(t *testing.T) {
	h := string(FieldHTML(Field{Name: "evil", Type: "range", Value: "2", Labels: []string{"a little", "some", "very"}}))
	for _, want := range []string{`type="range" min="1" max="3"`, `value="2"`, `aria-valuetext="some"`, `data-labels="a little|some|very"`, `<output for="f-evil" class="k-range-out">some</output>`, `<span>a little</span><span>very</span>`} {
		if !strings.Contains(h, want) {
			t.Errorf("range lacks %q:\n%s", want, h)
		}
	}
}

func TestRankField(t *testing.T) {
	h := string(FieldHTML(Field{Name: "day", Label: "day", Type: "rank", Options: []Option{{Value: "wed", Text: "Wednesday"}, {Value: "fri", Text: "Friday"}}}))
	for _, want := range []string{`<legend>day`, `name="day" value="wed"`, `name="day-move" value="0:up" class="k-rank-btn" aria-label="move Wednesday up" disabled`, `value="1:down" class="k-rank-btn" aria-label="move Friday down" disabled`, `aria-live="polite"`} {
		if !strings.Contains(h, want) {
			t.Errorf("rank lacks %q:\n%s", want, h)
		}
	}
	if strings.Index(h, `class="k-sr" tabindex="-1"`) > strings.Index(h, "k-rank-btn") {
		t.Error("the hidden default submit must come before the arrows, or Enter moves an item")
	}
}
