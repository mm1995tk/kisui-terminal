package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
)

// pointerpopups.go decides which popup the pointer is for, and what it closes. A UI
// says what the pointer did and what it is on; it asks in this order: Facts.PointerOwner
// (and PointOwner), SelectHover while a selection is dragged, PointHover, PointPopups.
// What none of them takes is for the panes.

// PointerAct is what the pointer did. A turn of the wheel is a press too, of no
// button. One that is neither a press nor a release is a move.
type PointerAct struct {
	Press, Release bool
	Left           bool // with the left button
	Wheel          int  // the rows the wheel turns, down when positive
}

// pointerOwner is the open popup that owns the pointer wherever it is, "" when there
// is none.
func (a *State) pointerOwner() view.PopupName {
	switch {
	case a.trust.Ask() != nil:
		return view.PopupTrust
	case a.search.Open():
		return view.PopupSearch
	case a.pal.Open():
		return view.PopupPalette
	}
	return ""
}

// PointOwner is the pointer doing act while Facts.PointerOwner is open. inside says that
// it is on the popup. The wheel scrolls it, and a press outside it closes it; the
// question of the trust is answered with keys only.
func (a *State) PointOwner(act PointerAct, inside bool) {
	owner := a.pointerOwner()
	switch {
	case owner == "" || owner == view.PopupTrust || !act.Press:
		return
	case act.Wheel != 0:
		a.ScrollPopup(owner, act.Wheel)
	case act.Left && (!inside || owner == view.PopupPalette): // the palette also closes with a press on it that is on no item
		a.Dismiss(owner)
	}
}

// OverHover is what of the hover popup the pointer is on.
type OverHover struct {
	Shown  bool          // the popup is on the screen
	On     bool          // the pointer is on it
	At     lspui.HoverPt // the cell of its text there, or the nearest one
	Action string        // what a press there does (Press), "" for nothing
	Link   string        // the URL of the link there, "" for none
}

// PointHover is the pointer doing act while the hover popup may be open. The popup
// takes the wheel (one that the pointer opened, only while the pointer is on it) and
// a press on it: on a heading, or to select its text. taken is false when the act is
// not for the popup.
func (a *State) PointHover(act PointerAct, h OverHover) (effs []Effect, taken bool) {
	hover := a.lang.Popups().Hover()
	if !hover.Open() {
		return nil, false
	}
	if act.Wheel != 0 && (!hover.ByPointer() || h.On) {
		if act.Press {
			a.ScrollPopup(view.PopupHover, act.Wheel)
		}
		return nil, true
	}
	if !act.Left {
		return nil, false
	}
	if h.Shown && !hover.Selecting() && h.Action != "" {
		if !act.Press {
			return nil, true // the release of the press on the heading must not close the popup
		}
		return a.Press(h.Action), true
	}
	return a.SelectHover(act, h)
}

// SelectHover is the left button on the text of the hover popup: a press starts a
// selection, a move widens it, and the release copies what it covers, or opens the
// link when nothing was selected. The popup stays open throughout. taken is false
// when the act is not for the selection.
func (a *State) SelectHover(act PointerAct, h OverHover) (effs []Effect, taken bool) {
	hover := a.lang.Popups().Hover()
	switch {
	case !hover.Selecting():
		if !act.Press || !act.Left || !h.On {
			return nil, false
		}
		hover.StartSel(h.At)
		return nil, true
	case act.Press:
		hover.EndSel() // the release was lost
		return nil, false
	case !h.Shown:
		hover.DropSel()
		return nil, true
	}
	live := hover.SelLive()
	effs = a.DragHover(h.At, act.Release)
	if act.Release && live && !hover.HasSel() && h.Link != "" {
		a.openHoverLink(h.Link)
	}
	return effs, true
}

// PointPopups is the pointer doing act that PointHover did not take: a press drops
// the selection of the hover popup, and closes the review card unless it is on it
// (onCard); the wheel scrolls the card it is on. taken is false when the act goes on
// to the panes; the hover that the pointer opened is over then.
func (a *State) PointPopups(act PointerAct, onCard bool) (taken bool) {
	if act.Press {
		a.lang.Popups().Hover().DropSel()
		switch {
		case a.pulls.Review().Card() == nil:
		case onCard:
			if act.Wheel != 0 {
				a.ScrollPopup(view.PopupCard, act.Wheel)
			}
			return true // reading the card
		case act.Wheel == 0:
			a.pulls.Review().CloseCard()
		}
	}
	a.lang.Popups().Hover().PointerMoved()
	return false
}

// OverPreview is where the pointer is in the Markdown preview of the current text,
// which has Cols columns of text and Height rows: Row and Col count from its corner,
// and can be outside it.
type OverPreview struct{ Cols, Height, Row, Col int }

// PointPreview is the pointer doing act while a selection of the Markdown preview is
// dragged (PreviewDragging), wherever the pointer goes. taken is false when the act is
// not part of the drag.
func (a *State) PointPreview(act PointerAct, p OverPreview) (effs []Effect, taken bool) {
	if act.Press {
		if act.Wheel == 0 { // scrolling keeps the selection
			a.desk.Previews().EndDrag() // the release was lost
		}
		return nil, false
	}
	t := a.desk.CurText()
	if t == nil || t.Preview().Mode() == markdown.PreviewOff || a.desk.DiffFileOf(t) != nil {
		a.desk.Previews().DropSel()
		return nil, true
	}
	top, rows := t.Preview().Top(), a.previews().Pane(t, p.Cols, p.Height).Viewport.Rows
	return a.Preview().Drag(t, p.Cols, top, rows, markdown.TextPos{Row: top + p.Row, Col: p.Col}, act.Release), true
}
