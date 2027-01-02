package prdata_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// The mark of a thread is on the last of its lines, on the side it is on, and
// a comment on a whole file or on a line that is gone has none.
func TestMarkAt(t *testing.T) {
	th := prdata.Thread{
		ID:       "",
		Path:     "a.go",
		Lines:    prline.Lines(prline.Head, 3, 5),
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
		Comments: nil,
	}
	for l, want := range map[prline.Range]bool{
		prline.Line(prline.Head, 5): true,
		prline.Line(prline.Head, 3): false,
		prline.Line(prline.Base, 5): false,
	} {
		if got := th.MarkAt(l); got != want {
			t.Errorf("MarkAt(%+v) = %v", l, got)
		}
	}
	file, outdated := th, th
	file.File, outdated.Outdated = true, true
	if l := prline.Line(prline.Head, 5); file.MarkAt(l) || outdated.MarkAt(l) {
		t.Error("a thread without a line has a mark")
	}
}

// Not fetching the pull request is told before how the commits differ.
func TestSyncText(t *testing.T) {
	for _, c := range []struct {
		s    prdata.Sync
		want string
	}{
		{s: prdata.Sync{Known: true, Ahead: 0, Behind: 0, NotFetched: false}, want: ""},
		{s: prdata.Sync{Known: false, Ahead: 0, Behind: 0, NotFetched: false}, want: ""},
		{s: prdata.Sync{Known: true, Ahead: 3, Behind: 0, NotFetched: false}, want: dict.Current().GitHubUnpushed(3)},
		{s: prdata.Sync{Known: true, Ahead: 0, Behind: 1, NotFetched: false}, want: dict.Current().GitHubPRUpdated()},
		{s: prdata.Sync{Known: true, Ahead: 1, Behind: 1, NotFetched: false}, want: dict.Current().GitHubDiverged()},
		{s: prdata.Sync{Known: true, Ahead: 1, Behind: 1, NotFetched: true}, want: dict.Current().GitHubNotFetchedStale()},
		{s: prdata.Sync{Known: false, Ahead: 0, Behind: 0, NotFetched: true}, want: dict.Current().GitHubNotFetchedNoHead()},
	} {
		if got := c.s.Text().String(); got != c.want {
			t.Errorf("%+v: %q, want %q", c.s, got, c.want)
		}
	}
}
