package lspui

// hoverSel is the selection the pointer makes in the hover popup: a press in the
// popup starts it, a drag widens it, and the release copies what it covers. It is
// of the text it was made in, and nothing when the popup shows other text.
type hoverSel struct {
	text     string // the hover text it was made in
	dragging bool
	on       bool // moved from where it began: something is selected and drawn
	a, b     HoverPt
}

// noHoverSel is no selection.
func noHoverSel() hoverSel {
	return hoverSel{text: "", dragging: false, on: false, a: HoverPt{Row: 0, Col: 0}, b: HoverPt{Row: 0, Col: 0}}
}

// StartSel is a press at p of the text of the popup.
func (hp *HoverPopup) StartSel(p HoverPt) {
	hp.sel = hoverSel{text: hp.text, dragging: true, on: false, a: p, b: p}
}

// DragSel widens the selection to p. Letting go (release) copies what it covers: ok
// is true, and c is that.
func (hp *HoverPopup) DragSel(p HoverPt, release bool) (c SelCopied, ok bool) {
	if !hp.SelLive() {
		hp.DropSel()
		return c, false
	}
	hp.sel.b = p
	hp.sel.on = hp.sel.a != hp.sel.b
	if !release {
		return c, false
	}
	hp.sel.dragging = false
	if !hp.sel.on {
		return c, false
	}
	text := hp.laid.v.SelText(hp.sel.a, hp.sel.b)
	if text == "" { // only the blank right of a short line was dragged: the clipboard stays
		return c, false
	}
	return SelCopied{Text: text}, true
}

// Selecting reports whether the pointer is making a selection.
func (hp *HoverPopup) Selecting() bool { return hp.sel.dragging }

// EndSel ends a drag whose release was lost. What it covers stays selected.
func (hp *HoverPopup) EndSel() { hp.sel.dragging = false }

// DropSel drops the selection.
func (hp *HoverPopup) DropSel() { hp.sel = noHoverSel() }

// SelCols is the columns [s0, s1) of line row of the text of the popup, w cells
// wide, that the selection covers: none without one.
func (hp *HoverPopup) SelCols(row, w int) (s0, s1 int) {
	if !hp.HasSel() {
		return 0, 0
	}
	return HoverSelCols(row, w, hp.sel.a, hp.sel.b)
}

// SelLive reports whether the last press was on the text the popup shows now.
func (hp *HoverPopup) SelLive() bool { return hp.Open() && hp.sel.text == hp.text }

// HasSel reports whether some of the text the popup shows is selected.
func (hp *HoverPopup) HasSel() bool { return hp.sel.on && hp.SelLive() }
