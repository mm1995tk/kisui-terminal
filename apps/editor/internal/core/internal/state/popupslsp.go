package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
)

// fieldListRows is how many candidates a field shows at once.
const fieldListRows = 8

// completionPopup is the candidates for the word being typed.
func (a *State) completionPopup(r frame.PaneRoom) (p view.Popup, ok bool) {
	t := a.CurText()
	if t == nil || a.desk.FullPreview(t) || !a.Completing() {
		return p, false
	}
	c := a.lspUI.Completion()
	if a.IsField() {
		// a field is only a few rows high, and its list goes beyond it
		return shape.Completion(c, a.textAt(t, c.Start()), fieldListRows, t.Buf.Cur.Col-c.Start().Col), true
	}
	return shape.Completion(c, a.textAt(t, t.Buf.Cur), max(3, r.Rows/2), 0), true
}

// signaturePopup is the signature of the call the cursor is in. A completion or a
// hover takes its place.
func (a *State) signaturePopup() (p view.Popup, ok bool) {
	if a.lspUI.CompletionOpen() || a.lspUI.Hover().Open() || !a.sigVisible() {
		return p, false
	}
	return shape.Signature(a.lspUI.Sig(), a.CursorAt(a.CurText())), true
}

// hoverShown reports whether the hover popup is on the screen.
func (a *State) hoverShown() bool {
	t := a.CurText()
	return a.lspUI.Hover().Open() && t != nil && !a.desk.FullPreview(t) && !a.Completing()
}

// hoverView is the hover popup laid out in the room r. Its height is that of the
// larger free side of what it hangs from, so that it hides none of it; the
// zoomed one takes about two thirds of the pane whatever the text is, and is
// never narrower than it was.
func (a *State) hoverView(r frame.PaneRoom) lspui.HoverView {
	w, h := min(80, r.Width-2), r.Rows*2/3-a.regions.Sizes().PopupPad/2
	if a.lspUI.Hover().Zoomed() {
		return a.lspUI.Hover().View(max(r.Width*2/3, w, 20), max(h, 8))
	}
	t := a.CurText()
	above := a.textAt(t, a.lspUI.Anchor(t.Buf)).Row - a.desk.TextTop(t, a.hang(t))
	return a.lspUI.Hover().View(w, max(min(h, max(above, r.Rows-above-1)-a.regions.Sizes().PopupPad/2), 6))
}

// fitHover keeps the scroll of the hover popup inside its rows in the room r. A
// popup that opens again starts without the old selection.
func (a *State) fitHover(r frame.PaneRoom) {
	if hp := a.lspUI.Hover(); !hp.Open() && !hp.Selecting() {
		hp.DropSel()
	}
	if a.hoverShown() {
		a.lspUI.Hover().Fit(a.hoverView(r))
	}
}

// hoverPopup is the hover popup. It hangs from the character it describes (the
// pointer's for a hover it triggered, the cursor's otherwise), and stands in the
// middle of the pane while it is zoomed.
func (a *State) hoverPopup(r frame.PaneRoom) (p view.Popup, ok bool) {
	if !a.hoverShown() {
		return p, false
	}
	hp, t := a.lspUI.Hover(), a.CurText()
	var at view.Anchor = view.AtPlace{Place: view.PlaceMiddle}
	if !hp.Zoomed() {
		at = a.textAt(t, a.lspUI.Anchor(t.Buf))
	}
	return shape.Hover(hp, a.hoverView(r), at, a.cfg.Editor.FileIcons), true
}
