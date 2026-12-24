package core

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/keys"
)

// Typing in the search window waits, searches and takes the result, each step
// through the Effect of the one before.
func TestTypingInTheSearchWindowSearches(t *testing.T) {
	a := newCoreWithText(t, "needle\n")
	a.OpenSearch(FQuery)
	var typed []Effect
	for _, r := range "needle" {
		typed = a.HandleSearchKey(textKey(string(r)))
	}
	if len(typed) != 1 {
		t.Fatalf("typing must start a wait, got %#v", typed)
	}
	wait, ok := typed[0].(StartTimer)
	if !ok {
		t.Fatalf("got %#v", typed[0])
	}
	effs := a.HandleEvent(wait.Fire)
	if len(effs) != 1 {
		t.Fatalf("the end of the wait must start a search, got %#v", effs)
	}
	run, ok := effs[0].(RunSearch)
	if !ok {
		t.Fatalf("got %#v", effs[0])
	}
	a.HandleEvent(run.Run())
	if a.Search.Busy || len(a.Search.Res.Hits) != 1 {
		t.Fatalf("the result was not taken: busy=%v hits=%d", a.Search.Busy, len(a.Search.Res.Hits))
	}
}

// The line chosen after the query was emptied leaves nothing for `n` to look
// for, and a regular expression leaves what was there.
func TestChosenLineSetsWhatIsLookedFor(t *testing.T) {
	for _, c := range []struct {
		name  string
		query string
		regex bool
		want  string
	}{
		{name: "a text", query: "needle", regex: false, want: "needle"},
		{name: "emptied before the line was chosen", query: "", regex: false, want: ""},
		{name: "a regular expression", query: "nee.le", regex: true, want: "before"},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := newCoreWithText(t, "needle\n")
			a.Helix.LastSearch = "before"
			for _, e := range a.OpenSearchArgs("needle", false) {
				a.HandleEvent(e.(RunSearch).Run())
			}
			a.Search.In[FQuery].SetValue(c.query)
			a.Search.Regex = c.regex
			a.HandleSearchKey(keys.Key{
				Code:        keys.KeyEnter,
				ShiftedCode: 0,
				BaseCode:    0,
				Text:        "",
				Mod:         0,
				Repeat:      false,
			})
			if a.Search.Open || a.Helix.LastSearch != c.want {
				t.Fatalf("open=%v LastSearch=%q", a.Search.Open, a.Helix.LastSearch)
			}
		})
	}
}
