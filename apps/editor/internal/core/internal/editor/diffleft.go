package editor

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
)

// diffleft.go is the cursor on the left side of diff mode, the base (HEAD or
// a pull request's base): it moves, selects and copies there as on the right
// side, and cannot change anything.
//
// The left side is a read-only tab of its own (DiffView.Left, made when the
// cursor first goes there), holding the base as the diff has it, so the cursor,
// the selection, the search and the keys of both modes work on it as they do
// on any buffer. A key or a paste is handled with the tab it acts on as an
// argument (onSide): that one, with the cursor on the left. So are the commands
// that edit where the cursor is (editTab), which are refused there. Everything
// else (drawing, saving, the review, the other commands of Space) keeps to the
// file's tab, Cur. The two sides scroll together: the view is the file's
// buffer scroll (and sub, below), and the left tab's scroll is made from it
// before a key and written back after it. The keys of the bottom line (a search,
// Go to line) act on the side of the cursor in the same way.

// DiffLeft returns the left side of the diff of t when the cursor is there, or
// nil: the cursor is on the right side, or t has no left side (it is not a
// diff, the diff is unified, or the file is new).
func (a *State) DiffLeft(t *Tab) *Tab {
	if !a.Gd.Left || !a.Gd.Split || t == nil {
		return nil
	}
	f := a.DiffFileOf(t)
	if f == nil || gitdiff.Single(f) || !a.diffFresh(t.Dv, f) {
		return nil
	}
	return t.Dv.Left
}

// newLeftTab is the left side of the diff dv of t: the base as a read-only
// tab, with the cursor on the line the cursor of t is level with.
func newLeftTab(dv *DiffView, t *Tab) *Tab {
	l := NewTab(buffer.NewReadOnly(t.Buf.Path, strings.Join(dv.Old, "\n")))
	l.leftOf = t
	l.Buf.UseTabs = t.Buf.UseTabs
	if len(dv.NewIdx) > 0 {
		r := dv.NewIdx[min(t.Buf.Cur.Row, len(dv.NewIdx)-1)]
		l.Buf.Cur = l.Buf.ClampPos(buffer.Pos{Row: dv.NearestOld(r), Col: 0})
	}
	return l
}

// SetDiffSide moves the cursor to the left side (left) or the right side of
// the diff of the current file, and reports whether it can: there is a left
// side only in the side by side diff of a file that is in the base.
func (a *State) SetDiffSide(left bool) bool {
	t := a.CurText()
	f := a.DiffFileOf(t)
	if f == nil {
		return false
	}
	outs, ok := a.Gd.Cross(f, left)
	a.diffDid(outs)
	if ok {
		a.DiffFor(t)
	}
	return ok
}

// FocusDiffSide is SetDiffSide for the keys: it puts the focus on the editor
// too.
func (a *State) FocusDiffSide(left bool) []Effect {
	if !a.SetDiffSide(left) {
		return nil
	}
	return a.SetFocus(FocusEditor)
}

// onSide handles a key or a paste with handle, which is given the tab it acts
// on (nil: no tab is open): the side of the diff that the cursor is on.
func (a *State) onSide(handle func(t *Tab) []Effect) []Effect {
	t := a.Cur()
	if l := a.DiffLeft(t); l != nil {
		return a.onLeft(t, l, handle)
	}
	return handle(t)
}

// onLeft is onSide with the cursor on the left side l of the diff of t.
func (a *State) onLeft(t, l *Tab, handle func(t *Tab) []Effect) []Effect {
	dv := t.Dv
	l.Buf.ScrollCol = t.Buf.ScrollCol
	l.Buf.ScrollRow = dv.LeftTop(t.Buf.ScrollRow)
	top, col := l.Buf.ScrollRow, l.Buf.ScrollCol
	effs := handle(l)
	if l.Buf.ScrollCol != col { // otherwise the key may have scrolled the file (to a mark)
		t.Buf.ScrollCol = l.Buf.ScrollCol
	}
	if l.Buf.ScrollRow != top && len(dv.OldIdx) > 0 { // a key that scrolls (Ctrl+D)
		dv.SetTop(t.Buf, dv.OldIdx[Clamp(l.Buf.ScrollRow, 0, len(dv.OldIdx)-1)], diffRows(a.EditRows()))
	}
	return effs
}

// ensureLeftVisible scrolls the view (the rows of the file's buffer and
// the columns both sides share) so that the cursor of the left side l is on
// screen, h rows high.
func (a *State) ensureLeftVisible(t *Tab, dv *DiffView, l *Tab, h int) {
	lb := l.Buf
	lb.ScrollCol = t.Buf.ScrollCol
	EnsureCursorVisible(lb, a.DiffBaseCols(), h)
	t.Buf.ScrollCol = lb.ScrollCol
	if h <= 0 || len(dv.OldIdx) == 0 {
		return
	}
	margin := min(3, (h-1)/2)
	r := dv.OldIdx[Clamp(lb.Cur.Row, 0, len(dv.OldIdx)-1)]
	top := dv.Start(t.Buf.ScrollRow)
	switch {
	case r < top+margin:
		top = max(0, r-margin)
	case r >= top+h-margin:
		top = r - h + margin + 1
	default:
		return
	}
	dv.SetTop(t.Buf, top, h)
}

// sideTab is the tab the cursor is in: the left side of the diff when the
// cursor is there, otherwise Cur.
func (a *State) sideTab() *Tab {
	t := a.Cur()
	if l := a.DiffLeft(t); l != nil {
		return l
	}
	return t
}

// editTab is the tab that a command that edits the text at the cursor acts on.
// It is nil when there is none: no text is open, or the one the cursor is in is
// read-only (a side of a diff), which the person is told.
func (a *State) editTab() *Tab {
	t := a.sideTab()
	if !t.IsText() || t.Buf.Refuse() {
		return nil
	}
	return t
}

// sameSide is the tab that the rest of what a key does acts on, when it began
// on t: a step of it may have shown another file, which it goes on in on the
// same side.
func (a *State) sameSide(t *Tab) *Tab {
	if t != nil && t.leftOf != nil {
		if cur := a.CurText(); cur != nil && cur.Dv != nil && cur.Dv.Left != nil {
			a.DiffFor(cur) // it may be out of date, and the left side with it
		}
		return a.sideTab()
	}
	return a.Cur()
}

// SelectWordAtPointer is the second press of a double click in the editor,
// right after the press put the cursor under the pointer: it selects the word
// there (`miw`). In a diff it works on the side that has the cursor.
func (a *State) SelectWordAtPointer() {
	t := a.CurText()
	if t == nil {
		return
	}
	b := t.Buf
	if lt := a.DiffLeft(t); lt != nil {
		b = lt.Buf
	}
	b.SelectWordAtCursor()
}
