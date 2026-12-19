package core

import (
	"testing"
)

func TestSearchPanelDebounce(t *testing.T) {
	a := newCoreWithText(t, "needle\n")
	a.OpenSearch(FQuery)
	keys := func(s string) {
		for _, r := range s {
			a.HandleSearchKey(textKey(string(r)))
		}
	}
	keys("nee")
	stale := SearchTick{seq: a.Search.seq.Load()}
	keys("dle")
	if a.HandleEvent(stale) != nil {
		t.Fatal("a superseded tick must be dropped")
	}
	effs := a.HandleEvent(SearchTick{seq: a.Search.seq.Load()})
	if len(effs) != 1 {
		t.Fatalf("the latest tick must start a search, got %#v", effs)
	}
	run, ok := effs[0].(RunSearch)
	if !ok {
		t.Fatalf("got %#v", effs[0])
	}
	done, ok := run.Run().(SearchDone)
	if !ok || len(done.res.Hits) != 1 {
		t.Fatalf("got %#v", done)
	}
	if a.HandleEvent(done) != nil || a.Search.Busy || len(a.Search.Res.Hits) != 1 {
		t.Fatal("the result was not taken")
	}
}
