package state_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/scene"
)

// takes is something that takes every key while it is open.
type takes struct {
	name  string
	open  func(a *editor)
	shown func(a *editor) bool
	typed func(a *editor) string // the text typed into it; nil when it takes none
}

// takers is all of them, the one that has the keys first when all are open.
func takers() []takes {
	question := func() ops.Question {
		return ops.Question{Prompt: msg.S("?"), Yes: msg.S("y"), No: msg.S("n"), OnYes: ops.Nothing, OnNo: ops.Nothing, Discards: false}
	}
	return []takes{
		{
			name:  "the question before quitting",
			open:  func(a *editor) { inside(a).Ask.OpenLeaving(question()) },
			shown: func(a *editor) bool { return inside(a).Ask.Leaving() },
			typed: nil,
		},
		{
			name: "the trust of the folder",
			open: func(a *editor) {
				inside(a).Trust.AskForPR()
			},
			shown: func(a *editor) bool { return inside(a).Trust.Ask() != nil },
			typed: nil,
		},
		{
			name:  "the project search",
			open:  func(a *editor) { a.SearchWindow().Open(search.FQuery) },
			shown: func(a *editor) bool { return inside(a).Search.Open() },
			typed: func(a *editor) string { return inside(a).Search.In(search.FQuery).Value() },
		},
		{
			name:  "the palette",
			open:  func(a *editor) { inside(a).Pal.Show(a.Facts().Root, "") },
			shown: func(a *editor) bool { return inside(a).Pal.Open() },
			typed: func(a *editor) string { return inside(a).Pal.Input().Value() },
		},
		{
			name: "the comment editor",
			open: func(a *editor) {
				inside(a).Review.Compose(msg.S("comment"), "", nil, func(string) []review.Outcome { return nil })
			},
			shown: func(a *editor) bool { return a.Facts().Composing },
			typed: func(a *editor) string { return inside(a).Review.Composer().Input().Value() },
		},
		{
			name:  "a question",
			open:  func(a *editor) { inside(a).Ask.Open(question()) },
			shown: func(a *editor) bool { return inside(a).Ask.Asking() },
			typed: nil,
		},
		{
			name: "the change an agent asks to make",
			open: func(a *editor) {
				path := a.Facts().Cur.Text().Path()
				ideCallRaw(a, "openDiff", map[string]any{"old_file_path": path, "new_file_path": path, "new_file_contents": "two\n", "tab_name": "x"})
			},
			shown: func(a *editor) bool { return inside(a).Proposals.Len() > 0 },
			typed: nil,
		},
		{
			name:  "the context for the agent",
			open:  func(a *editor) { inside(a).Agent.OfferContext("context") },
			shown: func(a *editor) bool { return inside(a).Agent.Context() != nil },
			typed: nil,
		},
		{
			name:  "the command line",
			open:  func(a *editor) { inside(a).Cmd.Open(cmdline.GoTo, "") },
			shown: func(a *editor) bool { return inside(a).Cmd.IsOpen() },
			typed: func(a *editor) string { return inside(a).Cmd.Input().Value() },
		},
		{
			name:  "the find box",
			open:  func(a *editor) { a.FindBox().Open(a.Facts().Cur.Tab, false) },
			shown: func(a *editor) bool { return a.Facts().FindOpen },
			typed: func(a *editor) string { return inside(a).Find.Input().Value() },
		},
		{
			name:  "the resize mode",
			open:  func(a *editor) { a.Regions().StartResize() },
			shown: func(a *editor) bool { return a.Facts().Layout.ResizeMode },
			typed: nil,
		},
	}
}

// cursorsIn is the text of each field that shows the cursor.
func cursorsIn(a *editor) []string {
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
				if got := a.Facts().Cur.Text().Buf.Text(); got != "one\ntwo\n" {
					t.Errorf("%s over %s: the text is %q", first.name, second.name, got)
				}
			}
		}
	}
}
