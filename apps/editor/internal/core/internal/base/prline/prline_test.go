package prline

import "testing"

// The numbers of a Range are given only for the side it is on.
func TestOnOtherSide(t *testing.T) {
	r := Lines(Head, 7, 8)
	if f, l, ok := r.On(Head); !ok || f != 7 || l != 8 {
		t.Errorf("On(Head) = %d, %d, %v", f, l, ok)
	}
	if f, l, ok := r.On(Base); ok || f != 0 || l != 0 {
		t.Errorf("On(Base) = %d, %d, %v; want nothing", f, l, ok)
	}
	if Line(Head, 7) == Line(Base, 7) {
		t.Error("line 7 of the head equals line 7 of the base")
	}
	if r.End() != Line(Head, 8) || !r.End().Single() || r.Single() {
		t.Errorf("End = %+v", r.End())
	}
}

func TestNoLine(t *testing.T) {
	for _, r := range []Range{{side: 0, first: 0, last: 0}, None(Base), Lines(Head, 3, 0), Lines(0, 1, 2)} {
		if _, _, ok := r.On(Head); ok || r.HasLine() || r.Single() {
			t.Errorf("%+v has a line", r)
		}
		if _, _, ok := r.On(Base); ok {
			t.Errorf("%+v has a line of the base", r)
		}
	}
	if None(Base).Side() != Base || (Range{side: 0, first: 0, last: 0}).Side() != 0 {
		t.Error("the side of a Range with no line is lost")
	}
	// a first line that is not before the last is no run
	if Lines(Base, 9, 4) != Line(Base, 4) || Lines(Base, 0, 4) != Line(Base, 4) {
		t.Error("Lines does not fall back to the last line")
	}
}
