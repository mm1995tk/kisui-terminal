package state

import (
	"strconv"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
)

// The hover popup in the editor: asked for with K, or by resting the pointer on
// a word (TextPointer.Rest).

// HoverPointer is what the pointer does to the hover popup.
type HoverPointer struct {
	Popup    *lspui.HoverPopup // for a UI that knows which cells of its text the pointer is on
	Language Language          // copies what is selected, and opens a link
}

// HoverPointer is the pointer while the hover popup may be open.
func (a *State) HoverPointer() HoverPointer {
	return HoverPointer{Popup: a.lang.Popups().Hover(), Language: a.language()}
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
func (x HoverPointer) Point(act PointerAct, h OverHover) (effs []Effect, taken bool) {
	hover := x.Popup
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
func (x HoverPointer) Select(act PointerAct, h OverHover) (effs []Effect, taken bool) {
	hover := x.Popup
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
	effs = x.Drag(h.At, act.Release)
	if act.Release && live && !hover.HasSel() && h.Link != "" {
		x.Language.Pages.open(h.Link)
	}
	return effs, true
}

// Drag is the pointer, whose press began on the text of the hover popup
// (HoverPopup.StartSel), at p of it: the selection goes there, and letting go
// (release) copies it.
func (x HoverPointer) Drag(p lspui.HoverPt, release bool) []Effect {
	return x.Language.popupsDid(x.Popup.DragSel(p, release))
}

// press does the operation action of a button of the popup: the heading of a section makes
// it the current one, and its copy icon copies the section.
func (x HoverPointer) press(action string) []Effect {
	if s, ok := strings.CutPrefix(action, shape.PressHoverSection); ok {
		if i, err := strconv.Atoi(s); err == nil {
			x.Popup.FocusSection(i)
		}
	}
	if s, ok := strings.CutPrefix(action, shape.PressHoverCopy); ok {
		if i, err := strconv.Atoi(s); err == nil {
			return x.Language.popupsDid(x.Popup.Copy(i))
		}
	}
	return nil
}

// hoverCopiedFor is how long a section's copy icon shows that it was copied.
const hoverCopiedFor = titleCopiedFor

// HoverCopiedFade puts the copy icon of a copy back when it is still the one
// shown.
type HoverCopiedFade struct{ copied lspui.Copied }

func (HoverCopiedFade) isEvent() {}
