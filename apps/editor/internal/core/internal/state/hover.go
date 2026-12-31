package state

import (
	"strconv"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
)

// The hover popup in the editor: asked for with K, or by resting the pointer on
// a word (TextPointer.Rest).

// HoverPointer is what the pointer does to the hover popup.
type HoverPointer struct {
	popup  *lspui.HoverPopup
	copies HoverCopies
	pages  ops.WebPages // opens a link
}

// HoverPointer is the pointer while the hover popup may be open.
func (a *State) HoverPointer() HoverPointer {
	return HoverPointer{popup: a.lang.Popups().Hover(), copies: a.hoverCopies(), pages: a.webPages()}
}

// OverHover is what of the hover popup the pointer is on.
type OverHover struct {
	Shown  bool          // the popup is on the screen
	On     bool          // the pointer is on it
	At     lspui.HoverPt // the cell of its text there, or the nearest one
	Action string        // what a press there does (HoverPointer.press), "" for nothing
	Link   string        // the URL of the link there, "" for none
}

// Point is the pointer doing act while the hover popup may be open. The popup
// takes the wheel (one that the pointer opened, only while the pointer is on it) and
// a press on it: on a heading, or to select its text. taken is false when the act is
// not for the popup.
func (x HoverPointer) Point(act PointerAct, h OverHover) (effs []event.Effect, taken bool) {
	hover := x.popup
	if !hover.Open() {
		return nil, false
	}
	if act.Wheel != 0 && (!hover.ByPointer() || h.On) {
		if act.Press {
			hover.ScrollBy(act.Wheel)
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
		return x.press(h.Action), true
	}
	return x.Select(act, h)
}

// Select is the left button on the text of the hover popup: a press starts a
// selection, a move widens it, and the release copies what it covers, or opens the
// link when nothing was selected. The popup stays open throughout. taken is false
// when the act is not for the selection.
func (x HoverPointer) Select(act PointerAct, h OverHover) (effs []event.Effect, taken bool) {
	hover := x.popup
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
	x.Drag(h.At, act.Release)
	if act.Release && live && !hover.HasSel() && h.Link != "" {
		x.pages.Open(h.Link)
	}
	return nil, true
}

// Drag is the pointer, whose press began on the text of the hover popup
// (Begin), at p of it: the selection goes there, and letting go (release) copies it.
func (x HoverPointer) Drag(p lspui.HoverPt, release bool) {
	if o, ok := x.popup.DragSel(p, release); ok {
		x.copies.selection(o)
	}
}

// Begin is a press at p of the text of the hover popup, for a UI that knows which cell of it
// the pointer is on: a selection begins there, which Drag goes on with.
func (x HoverPointer) Begin(p lspui.HoverPt) { x.popup.StartSel(p) }

// Elsewhere is the pointer going to where it is on no text. An open popup stays, since the
// pointer may be going to it, and one that waits for the pointer to rest does not open.
func (x HoverPointer) Elsewhere() { x.popup.StaleMouse() }

// Selected is the columns of row, which is cols wide, of the text of the popup that are
// selected.
func (x HoverPointer) Selected(row, cols int) (from, to int) { return x.popup.SelCols(row, cols) }

// press does the operation action of a button of the popup: the heading of a section makes
// it the current one, and its copy icon copies the section.
func (x HoverPointer) press(action string) []event.Effect {
	if s, ok := strings.CutPrefix(action, shape.PressHoverSection); ok {
		if i, err := strconv.Atoi(s); err == nil {
			x.popup.FocusSection(i)
		}
	}
	if s, ok := strings.CutPrefix(action, shape.PressHoverCopy); ok {
		if i, err := strconv.Atoi(s); err == nil {
			if o, ok := x.popup.Copy(i); ok {
				return x.copies.section(o)
			}
		}
	}
	return nil
}

// hoverCopiedFor is how long a section's copy icon shows that it was copied.
const hoverCopiedFor = titleCopiedFor
