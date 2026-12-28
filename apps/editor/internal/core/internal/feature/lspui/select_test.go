package lspui

import "testing"

// A press, a drag and a release on the text of the hover popup copy what they
// cover, and a selection is of the text it was made in.
func TestSelectInHover(t *testing.T) {
	hp := newHoverPopup()
	hp.Show("hello world", nil)
	hp.View(40, 10) // the text is under the heading of its section

	hp.StartSel(HoverPt{Row: 1, Col: 0})
	if !hp.Selecting() || hp.HasSel() {
		t.Fatal("a press alone selects nothing")
	}
	if out := hp.DragSel(HoverPt{Row: 1, Col: 4}, false); out != nil || !hp.HasSel() {
		t.Fatalf("a drag: %#v, selected %v", out, hp.HasSel())
	}
	if s0, s1 := hp.SelCols(1, 40); s0 != 0 || s1 != 5 {
		t.Errorf("columns %d to %d", s0, s1)
	}
	out := hp.DragSel(HoverPt{Row: 1, Col: 4}, true)
	if len(out) != 1 || out[0] != (SelCopied{Text: "hello"}) {
		t.Errorf("the release: %#v", out)
	}
	if hp.Selecting() || !hp.HasSel() {
		t.Error("the release ends the drag and keeps the selection")
	}

	hp.StartSel(HoverPt{Row: 1, Col: 2})
	if out := hp.DragSel(HoverPt{Row: 1, Col: 2}, true); out != nil {
		t.Errorf("a click copied %#v", out)
	}

	hp.StartSel(HoverPt{Row: 1, Col: 0})
	hp.Show("other", nil)
	if out := hp.DragSel(HoverPt{Row: 1, Col: 3}, true); out != nil || hp.HasSel() || hp.Selecting() {
		t.Errorf("a drag over another text: %#v", out)
	}
}
