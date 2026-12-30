package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// The scrolling that Ctrl+D and Ctrl+U ask for (editkeys says when): how far
// a file can scroll, and which rows of the screen are lines of it, depends on
// the diff view and on the rows that hang under the lines.

// halfPage scrolls by half a page, for one press of Ctrl+D or Ctrl+U: the
// cursor's line goes to the middle of the screen, or the cursor stays.
func (a *State) halfPage(t *desk.Tab, o editkeys.HalfPage) {
	b, n := t.Buf, o.Dir*a.PageSize()/2
	if o.Keep {
		a.scrollKeepCursor(t, b, n, o.Extend)
		return
	}
	b.MoveLines(n, o.Extend)
	b.ScrollRow = Clamp(b.Cur.Row-a.regions.Sizes().EditRows/2, 0, a.maxScrollRowOf(t, b))
	if t := a.plainTab(t, b); t != nil { // the note rows above push the line down
		for top := a.maxScrollRowOf(t, b); b.ScrollRow < min(b.Cur.Row, top) && a.TextRowOf(t, b.Cur.Row) > a.regions.Sizes().EditRows/2; {
			b.ScrollRow++
		}
	}
}

// scrollLine scrolls one line of a held scroll, and reports whether it moved
// (not at the start or end of the file). It moves the cursor and the view one
// line together, so the cursor stays on its screen row while the text flows
// past it.
func (a *State) scrollLine(t *desk.Tab, o editkeys.ScrollLine) bool {
	b := o.Buf
	if o.Keep {
		return a.scrollKeepCursor(t, b, o.Dir, o.Extend)
	}
	row := b.Cur.Row
	b.MoveLines(o.Dir, o.Extend)
	if b.Cur.Row == row {
		return false
	}
	b.ScrollRow = Clamp(b.ScrollRow+o.Dir, 0, a.maxScrollRowOf(t, b))
	a.desk.Follow()
	return true
}

// WantKeyReleases reports whether Ctrl+D / Ctrl+U would scroll now: the Helix
// normal or select mode in the editor, with nothing open on top (the comment
// editor included). Text is not typed there, so losing IME input to
// key-release reporting does no harm.
func (a *State) WantKeyReleases() bool {
	return a.editKeys.Mode() != editkeys.Insert && a.regions.Focus() == regions.FocusEditor && a.CurText() != nil &&
		!a.overlayOpen() && !a.cmd.IsOpen() && !a.find.Open() && a.proposals.Len() == 0 && a.agent.Context() == nil && !a.review.Composing()
}

// scrollKeepCursor scrolls the view by n lines (Ctrl+Alt+D / Ctrl+Alt+U) and
// leaves the cursor on its line. Once the line would leave the screen (within
// the same margin that keeps the cursor in view) the cursor is pushed along
// the edge. It reports whether the view moved; the view stops when the first
// or the last line is at the edge of the screen.
func (a *State) scrollKeepCursor(t *desk.Tab, b *buffer.Buffer, n int, ext bool) bool {
	h := a.regions.Sizes().EditRows
	if h <= 0 {
		return false
	}
	old := b.ScrollRow
	b.ScrollRow = Clamp(old+n, 0, a.maxScrollRowOf(t, b))
	moved := b.ScrollRow != old
	margin := min(3, (h-1)/2)
	lo, hi := a.screenLine(t, b, margin), a.screenLine(t, b, h-1-margin)
	if b.ScrollRow == 0 {
		lo = 0 // the top of the file has no line above to keep in view
	}
	if b.ScrollRow == a.maxScrollRowOf(t, b) {
		hi = len(b.Lines) - 1 // nor does the bottom have a line below
	}
	row := Clamp(b.Cur.Row, lo, max(lo, hi))
	if row != b.Cur.Row {
		b.MoveLines(row-b.Cur.Row, ext)
	}
	a.desk.Stay() // the view must not be pulled back to the cursor
	return moved
}
