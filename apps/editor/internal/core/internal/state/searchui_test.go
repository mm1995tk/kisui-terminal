package state

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/match"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// Typing in the search window waits, searches and takes the result, each step
// through the Effect of the one before.
func TestTypingInTheSearchWindowSearches(t *testing.T) {
	a := newCoreWithText(t, "needle\n")
	a.SearchWindow().Open(search.FQuery)
	var typed []event.Effect
	for _, r := range "needle" {
		typed = a.SearchWindow().Take(textKey(string(r)))
	}
	if len(typed) != 1 {
		t.Fatalf("typing must start a wait, got %#v", typed)
	}
	wait, ok := typed[0].(event.StartTimer)
	if !ok {
		t.Fatalf("got %#v", typed[0])
	}
	effs := a.HandleEvent(wait.Fire)
	if len(effs) != 1 {
		t.Fatalf("the end of the wait must start a search, got %#v", effs)
	}
	run, ok := effs[0].(event.RunSearch)
	if !ok {
		t.Fatalf("got %#v", effs[0])
	}
	a.HandleEvent(run.Run())
	if a.search.Busy() || len(a.search.Res().Hits) != 1 {
		t.Fatalf("the result was not taken: busy=%v hits=%d", a.search.Busy(), len(a.search.Res().Hits))
	}
}

// The line chosen after the query was emptied leaves nothing for `n` to look
// for, a regular expression too, and the match is selected and shown.
func TestChosenLineSetsWhatIsLookedFor(t *testing.T) {
	for _, c := range []struct {
		name  string
		query string
		regex bool
		want  string
	}{
		{name: "a text", query: "needle", regex: false, want: "needle"},
		{name: "emptied before the line was chosen", query: "", regex: false, want: ""},
		{name: "a regular expression", query: "nee.le", regex: true, want: "nee.le"},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := newCoreWithText(t, "needle\n")
			a.editKeys.SearchFor(match.New(match.Cond{Text: "before", Case: false, Word: false, Regex: false}), false)
			for _, e := range a.SearchWindow().OpenArgs("needle", false) {
				a.HandleEvent(e.(event.RunSearch).Run())
			}
			a.search.In(search.FQuery).SetValue(c.query)
			if c.regex {
				a.search.ToggleRegex()
			}
			a.SearchWindow().Take(keys.Key{
				Code:        keys.KeyEnter,
				ShiftedCode: 0,
				BaseCode:    0,
				Text:        "",
				Mod:         0,
				Repeat:      false,
			})
			if a.search.Open() || a.editKeys.Search().Cond.Text != c.want {
				t.Fatalf("open=%v for=%q", a.search.Open(), a.editKeys.Search().Cond.Text)
			}
			if pressKeys(a, "/"); (dicttest.Is(a.find.Input().Placeholder, dict.Dict.FindTitle)) != (c.want == "") {
				t.Errorf("the empty find box shows %+v", a.find.Input().Placeholder)
			}
			pressKeys(a, "esc")
			b := a.desk.CurText().Buf
			if b.SelectedText() != "needle" || a.editKeys.Lit(b) == nil {
				t.Fatalf("selected %q, lit %v", b.SelectedText(), a.editKeys.Lit(b) != nil)
			}
		})
	}
}
