package state

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/scene"
)

// takes is something that takes every key while it is open.
type takes struct {
	name  string
	open  func(a *State)
	shown func(a *State) bool
	typed func(a *State) string // the text typed into it; nil when it takes none
}

// takers is all of them, the one that has the keys first when all are open.
func takers() []takes {
	question := func() ops.Question {
		return ops.Question{Prompt: msg.S("?"), Yes: msg.S("y"), No: msg.S("n"), OnYes: ops.Nothing, OnNo: ops.Nothing, Discards: false}
	}
	return []takes{
		{
			name:  "the question before quitting",
			open:  func(a *State) { a.ask.OpenLeaving(question()) },
			shown: func(a *State) bool { return a.ask.Leaving() },
			typed: nil,
		},
		{
			name: "the trust of the folder",
			open: func(a *State) {
				a.trust.AskForPR()
			},
			shown: func(a *State) bool { return a.trust.Ask() != nil },
			typed: nil,
		},
		{
			name:  "the project search",
			open:  func(a *State) { a.SearchWindow().Open(search.FQuery) },
			shown: func(a *State) bool { return a.search.Open() },
			typed: func(a *State) string { return a.search.In(search.FQuery).Value() },
		},
		{
			name:  "the palette",
			open:  func(a *State) { a.pal.Show(a.root, "") },
			shown: func(a *State) bool { return a.pal.Open() },
			typed: func(a *State) string { return a.pal.Input().Value() },
		},
		{
			name: "the comment editor",
			open: func(a *State) {
				a.pulls.Review().Compose(msg.S("comment"), "", nil, func(string) []review.Outcome { return nil })
			},
			shown: func(a *State) bool { return a.pulls.Review().Composing() },
			typed: func(a *State) string { return a.pulls.Review().Composer().Input().Value() },
		},
		{
			name:  "a question",
			open:  func(a *State) { a.ask.Open(question()) },
			shown: func(a *State) bool { return a.ask.Asking() },
			typed: nil,
		},
		{
			name: "the change an agent asks to make",
			open: func(a *State) {
				a.link.Propose("x", a.desk.CurText().Path(), "one\n", "two\n", make(chan ide.Reply, 1))
			},
			shown: func(a *State) bool { return a.link.Proposals().Len() > 0 },
			typed: nil,
		},
		{
			name:  "the context for the agent",
			open:  func(a *State) { a.link.Agent().OfferContext("context") },
			shown: func(a *State) bool { return a.link.Agent().Context() != nil },
			typed: nil,
		},
		{
			name:  "the command line",
			open:  func(a *State) { a.cmd.Open(cmdline.GoTo, "") },
			shown: func(a *State) bool { return a.cmd.IsOpen() },
			typed: func(a *State) string { return a.cmd.Input().Value() },
		},
		{
			name:  "the find box",
			open:  func(a *State) { a.FindBox().Open(a.desk.Cur(), false) },
			shown: func(a *State) bool { return a.find.Open() },
			typed: func(a *State) string { return a.find.Input().Value() },
		},
		{
			name:  "the resize mode",
			open:  func(a *State) { a.Regions().StartResize() },
			shown: func(a *State) bool { return a.regions.Layout().ResizeMode },
			typed: nil,
		},
	}
}

// cursorsIn is the text of each field that shows the cursor.
func cursorsIn(a *State) []string {
	var out []string
	for _, p := range a.Popups(popupRoom()) {
		for _, f := range p.Fields {
			if f.Focused {
				out = append(out, f.Text)
			}
		}
	}
	return out
}

// Of two things open together, which can be opened in either order, the one before
// the other takes the paste and the key, once, and the other and the text under them
// stay as they are. The cursor is where the paste went, or nowhere.
func TestOneOfTwoOpenTakesTheInput(t *testing.T) {
	all := takers()
	for i, first := range all {
		for _, second := range all[i+1:] {
			for _, swapped := range []bool{false, true} {
				a := newFindCore(t, "one\ntwo\n")
				pressKeys(a, "i") // a key or a paste that gets through is typed
				if swapped {
					first.open(a)
					second.open(a)
				} else {
					second.open(a)
					first.open(a)
				}
				if !first.shown(a) || !second.shown(a) {
					t.Fatalf("setup: %s and %s are not both open", first.name, second.name)
				}
				a.HandlePaste(keys.Paste{Content: "p"})
				if first.typed != nil && first.typed(a) != "p" {
					t.Errorf("%s over %s: it has %q after a paste", first.name, second.name, first.typed(a))
				}
				if second.typed != nil && second.typed(a) != "" {
					t.Errorf("%s over %s: the paste went to the second: %q", first.name, second.name, second.typed(a))
				}
				if typing := a.Caret().Typing().In; (typing != scene.TypingNowhere) != (first.typed != nil) {
					t.Errorf("%s over %s: typing goes to %d", first.name, second.name, typing)
				}
				if got := cursorsIn(a); first.typed == nil && len(got) != 0 || first.typed != nil && !slices.Equal(got, []string{"p"}) {
					t.Errorf("%s over %s: the fields with the cursor have %q", first.name, second.name, got)
				}
				a.HandleKey(textKey("esc"))
				if first.shown(a) || !second.shown(a) {
					t.Errorf("%s over %s: after Esc, open: %v and %v; want only the second", first.name, second.name, first.shown(a), second.shown(a))
				}
				if got := a.desk.CurText().Buf.Text(); got != "one\ntwo\n" {
					t.Errorf("%s over %s: the text is %q", first.name, second.name, got)
				}
			}
		}
	}
}
