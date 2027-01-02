package prline_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
)

// The numbers of a Range are given only for the side it is on.
func TestOnOtherSide(t *testing.T) {
	r := prline.Lines(prline.Head, 7, 8)
	if f, l, ok := r.On(prline.Head); !ok || f != 7 || l != 8 {
		t.Errorf("On(Head) = %d, %d, %v", f, l, ok)
	}
	if f, l, ok := r.On(prline.Base); ok || f != 0 || l != 0 {
		t.Errorf("On(Base) = %d, %d, %v; want nothing", f, l, ok)
	}
	if prline.Line(prline.Head, 7) == prline.Line(prline.Base, 7) {
		t.Error("line 7 of the head equals line 7 of the base")
	}
	if r.End() != prline.Line(prline.Head, 8) || !r.End().Single() || r.Single() {
		t.Errorf("End = %+v", r.End())
	}
}

func TestNoLine(t *testing.T) {
	for _, r := range []prline.Range{{}, prline.None(prline.Base), prline.Lines(prline.Head, 3, 0), prline.Lines(0, 1, 2)} {
		if _, _, ok := r.On(prline.Head); ok || r.HasLine() || r.Single() {
			t.Errorf("%+v has a line", r)
		}
		if _, _, ok := r.On(prline.Base); ok {
			t.Errorf("%+v has a line of the base", r)
		}
	}
	if prline.None(prline.Base).Side() != prline.Base || (prline.Range{}).Side() != 0 {
		t.Error("the side of a Range with no line is lost")
	}
	// a first line that is not before the last is no run
	if prline.Lines(prline.Base, 9, 4) != prline.Line(prline.Base, 4) || prline.Lines(prline.Base, 0, 4) != prline.Line(prline.Base, 4) {
		t.Error("Lines does not fall back to the last line")
	}
}
