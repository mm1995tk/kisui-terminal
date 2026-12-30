package ide

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

func TestSelectText(t *testing.T) {
	b := buffer.New()
	b.Insert("héllo wörld\nfoo bar")
	SelectText(b, "wör", "ld")
	if got := b.SelectedText(); got != "wörld" {
		t.Errorf("selected %q", got)
	}
	SelectText(b, "bar", "")
	if got := b.SelectedText(); got != "bar" {
		t.Errorf("selected %q", got)
	}
}

func TestSelectionTracker(t *testing.T) {
	var tr SelectionTracker
	a := Selection{
		FilePath:  "/x",
		Selection: Range{Start: Pos{Line: 1, Character: 0}, End: Pos{Line: 1, Character: 0}, IsEmpty: true},
		Text:      "",
		FileURL:   "",
	}
	if !tr.Observe(a) {
		t.Error("the first selection is pushed")
	}
	if tr.Observe(a) {
		t.Error("the same selection is not pushed twice")
	}
	b := a
	b.Selection.Start.Line = 2
	if !tr.Observe(b) || tr.Last().Selection.Start.Line != 2 {
		t.Errorf("a moved selection is pushed; last = %+v", tr.Last())
	}
}

func TestAnswersToOpenDiff(t *testing.T) {
	if got := Saved("y\n").Content; len(got) != 2 || got[0].Text != "FILE_SAVED" || got[1].Text != "y\n" {
		t.Errorf("accepted = %+v", got)
	}
	if got := Rejected("two").Content; len(got) != 2 || got[0].Text != "DIFF_REJECTED" || got[1].Text != "two" {
		t.Errorf("rejected = %+v", got)
	}
}
