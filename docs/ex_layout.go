package docs

import (
	"time"

	"github.com/evilclub-org/kit/evil"
	"github.com/evilclub-org/kit/ui"
)

// layout: the bar, sub-menu, sidebar and status bar every page is built from.
func layout() []Example {
	member := evil.User{Handle: "nyx", Role: evil.RoleMember}
	admin := evil.User{Handle: "axolotl", Role: evil.RoleAdmin}
	chess := []ui.Link{{Text: "play", Href: "#sub"}, {Text: "bots", Href: "#sub"}, {Text: "leaderboard", Href: "#sub"}, {Text: "submit a bot", Href: "#sub", Badge: "new"}}
	adminSide := []ui.Link{{Text: "overview", Href: "#side", Key: "1"}, {Text: "members", Href: "#side", Key: "2"}, {Text: "quests & stickers", Href: "#side", Key: "3", Badge: "2"}}

	return []Example{
		{
			ID: "bar", Title: "top bar",
			About: `Always there. Brand and path on the left; site links and the visitor on the right.
Anonymous visitors see <code>$ login</code>, which brings them back to this page afterwards. Members see
their handle, admins also "· admin". The links come from <code>Config.Nav</code> (default events and
members); <code>Page.Here</code> marks the current one.`,
			Go: `ui.Page{Path: "~/events", Here: "events"}`,
			Part: []partDemo{
				{"anonymous", "bar", ui.Page{Path: "~/events", Here: "events"}},
				{"member", "bar", ui.Page{Path: "~/members/nyx", Here: "members", User: member}},
				{"admin", "bar", ui.Page{Path: "~/admin/overview", User: admin}},
			},
		},
		{
			ID: "sub", Title: "sub-menu",
			About: `An event's own menu, right under the club bar, so the club stays one click away.
Badges are short peach notes after a link.`,
			Go: `ui.Page{
	Path: "~/events/chess",
	Sub: []ui.Link{
		{Text: "play", Href: base + "/"},
		{Text: "bots", Href: base + "/bots"},
		{Text: "leaderboard", Href: base + "/top"},
		{Text: "submit a bot", Href: base + "/submit", Badge: "new"},
	},
	SubHere: "play",
}`,
			Part: []partDemo{{"", "sub", ui.Page{Sub: chess, SubHere: "play"}}},
		},
		{
			ID: "side", Title: "sidebar",
			About: `For apps with sections, like admin. On wide screens it sits on the left and stays put
while you scroll; on phones it becomes a row of links above the page. Give links a <code>Key</code> and
kit.js binds it (press <kbd>1</kbd>–<kbd>0</kbd> on this page). This page's own sidebar is one.`,
			Go: `ui.Page{
	Width: "wide",
	Side: []ui.Link{
		{Text: "overview", Href: "/admin", Key: "1"},
		{Text: "members", Href: "/admin/members", Key: "2"},
		{Text: "quests & stickers", Href: "/admin/quests", Key: "3", Badge: "2"},
	},
	Current: "members",
}`,
			Part: []partDemo{{"", "side", ui.Page{Side: adminSide, Current: "members"}}},
		},
		{
			ID: "status", Title: "status bar and undo",
			About: `Says what just happened, with <b>undo</b> next to it instead of an "are you sure?" dialog,
and how fresh the page is, with refresh next to it. Undo is a form that POSTs to the URL you give;
<kbd>u</kbd> presses it, <kbd>r</kbd> refreshes. This page has one at the bottom: try the ban button in
"two-click buttons" below, then undo it.`,
			Go: `// after a change, redirect back with something that identifies it
st := &ui.Status{Synced: time.Now()}
if a := lastAction(r); a != nil {
	st.Text = a.Text                         // "banned @mallory"
	st.Undo = base + "/undo/" + a.ID         // POST target
}
site.Render(w, r, "members", ui.Page{Status: st, Refresh: true})`,
			Part: []partDemo{
				{"after an action", "status", ui.Page{Status: &ui.Status{Text: "banned @mallory", Undo: "demo/undo", Synced: time.Now()}}},
				{"quiet", "status", ui.Page{Status: &ui.Status{Synced: time.Now()}}},
			},
		},
	}
}
