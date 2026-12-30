package state

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// popups.go turns what is open over the screen into view.Popup: the small ones
// here, those of the language servers in popupslsp.go, of the review of a pull
// request in popupsreview.go, and those that hang from no text in package shape.

// Popups is what is over the screen now, in the room r, from the bottom to the
// top.
func (a *State) Popups(r frame.Room) []view.Popup {
	var out []view.Popup
	add := func(p view.Popup, ok bool) {
		if ok {
			if !a.takesTyping(p.Name) {
				p.Fields = unfocused(p.Fields)
			}
			out = append(out, p)
		}
	}
	if a.find.Open() && a.desk.Side().IsText() {
		add(shape.Find(a.findIn()), true)
	}
	add(a.pointPopup(r.Main))
	add(a.completionPopup(r.Main))
	add(a.hoverPopup(r.Main))
	add(a.signaturePopup())
	add(a.cardPopup(r.Main))
	add(a.composerPopup(r.Main))
	menu, rows, open := a.SpaceMenu()
	add(shape.Keys(view.PopupMenu, menu, rows, open))
	add(shape.Palette(&a.pal.State, a.pal.yanks))
	add(shape.Search(a.searchIn()))
	add(shape.Context(a.link.Agent().Context(), agentlink.ContextRows(a.regions.Sizes().PopupH())))
	question := a.ask.Current()
	if question == nil { // it gets the keys, and the same y would seem to accept the change
		add(shape.Proposal(a.link.Proposals(), a.root, agentlink.ProposalRows(a.regions.Sizes().PopupH())))
	}
	help, rows, open := a.KeyHelp()
	add(shape.Keys(view.PopupKeys, help, rows, open))
	add(shape.Trust(&a.trust, a.root))
	add(shape.Cmdline(&a.cmd))
	add(shape.Confirm(question))
	return out
}

// unfocused is fields without the cursor in any of them.
func unfocused(fields []view.Field) []view.Field {
	out := slices.Clone(fields)
	for i := range out {
		out[i].Focused = false
	}
	return out
}

// fitPopups brings the state of the open popups that depends on the room they
// have up to date for the frame about to be drawn: their scrolls, the widths of
// their inputs, and what the search window previews.
func (a *State) fitPopups(r frame.Room) {
	a.fitHover(r.Main)
	a.fitPalette()
	a.fitSearch()
	a.link.Fit(a.regions.Sizes().PopupH())
	shape.FitFind(&a.find, r.Main.Width)
	a.cmd.Fit(a.regions.Sizes().ScreenW)
	a.fitReview(r.Main)
}

// ---- where a popup hangs ----

// textAt is where the character at p of t's buffer is in the text that the pane
// of t shows.
func (a *State) textAt(t *desk.Tab, p buffer.Pos) view.AtText {
	return view.AtText{ID: t.Path(), Row: a.desk.RowAt(t, p.Row, a.hang(t)), Rows: 1, Col: buffer.VisualCol(t.Buf.Lines[p.Row], p.Col), Above: false}
}

// CursorAt is where the cursor is in the texts that the pane of t shows: in that
// of the base while it is on the left side of a diff.
func (a *State) CursorAt(t *desk.Tab) view.AtText {
	lt, dv := a.desk.DiffLeft(t), a.DiffOf(t)
	if lt == nil || dv == nil || len(dv.Old()) == 0 {
		return a.textAt(t, t.Buf.Cur)
	}
	cur := lt.Buf.Cur
	return view.AtText{
		ID: shape.BasePaneID(t.Path()), Row: dv.OldRow(cur.Row), Rows: 1,
		Col: buffer.VisualCol(lt.Buf.Lines[cur.Row], cur.Col), Above: false,
	}
}

// ---- the parts of a popup ----

// ---- the popups ----

// pointPopup is the bubble of the pointing, under the lines it points at.
func (a *State) pointPopup(r frame.PaneRoom) (p view.Popup, ok bool) {
	t := a.desk.CurText()
	rows := a.link.BubbleRows(&a.desk, a.regions.Sizes(), t)
	if rows == 0 {
		return p, false
	}
	start, end, _ := a.link.Bubble(t)
	at := a.textAt(t, buffer.Pos{Row: start, Col: 0})
	at.Rows += a.textAt(t, buffer.Pos{Row: end, Col: 0}).Row - at.Row
	if _, noted := a.link.Notes(t)[end]; noted {
		at.Rows++ // the note row of the last line
	}
	return shape.Point(a.link.Agent().Point().Cur(), at, rows, r.Cols), true
}
