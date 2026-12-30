package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// popups.go turns what is open over the screen into view.Popup: the small ones
// here, those of the language servers in popupslsp.go, of the review of a pull
// request in popupsreview.go, and those that hang from no text in package shape.

// Popups is what is over the screen now, in the room r, from the bottom to the
// top.
func (a *State) Popups(r Room) []view.Popup {
	var out []view.Popup
	add := func(p view.Popup, ok bool) {
		if ok {
			out = append(out, p)
		}
	}
	if a.find.Open() && a.sideTab().IsText() {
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
	add(shape.Context(a.agent.Context(), a.contextRows()))
	question := a.ask.Current()
	if question == nil { // it gets the keys, and the same y would seem to accept the change
		add(shape.Proposal(&a.proposals, a.root, a.proposalRows()))
	}
	help, rows, open := a.KeyHelp()
	add(shape.Keys(view.PopupKeys, help, rows, open))
	add(shape.Trust(&a.trust.State, a.root))
	add(shape.Cmdline(&a.cmd))
	add(shape.Confirm(question))
	return out
}

// fitPopups brings the state of the open popups that depends on the room they
// have up to date for the frame about to be drawn: their scrolls, the widths of
// their inputs, and what the search window previews.
func (a *State) fitPopups(r Room) {
	a.fitHover(r.Main)
	a.fitPalette()
	a.fitSearch()
	a.fitContext()
	shape.FitFind(&a.find, r.Main.Width)
	a.cmd.Fit(a.regions.Sizes().ScreenW)
	a.fitProposals()
	a.fitReview(r.Main)
}

// ---- where a popup hangs ----

// textAt is where the character at p of t's buffer is in the text that the pane
// of t shows.
func (a *State) textAt(t *Tab, p buffer.Pos) view.AtText {
	row := p.Row + a.under(t).In(0, p.Row)
	if dv := a.DiffOf(t); dv != nil {
		row = dv.NewRow(p.Row)
	}
	return view.AtText{ID: t.Path(), Row: row, Rows: 1, Col: buffer.VisualCol(t.Buf.Lines[p.Row], p.Col), Above: false}
}

// CursorAt is where the cursor is in the texts that the pane of t shows: in that
// of the base while it is on the left side of a diff.
func (a *State) CursorAt(t *Tab) view.AtText {
	lt, dv := a.DiffLeft(t), a.DiffOf(t)
	if lt == nil || dv == nil || len(dv.Old) == 0 {
		return a.textAt(t, t.Buf.Cur)
	}
	cur := lt.Buf.Cur
	return view.AtText{
		ID: basePaneID(t.Path()), Row: dv.OldRow(cur.Row), Rows: 1,
		Col: buffer.VisualCol(lt.Buf.Lines[cur.Row], cur.Col), Above: false,
	}
}

// TextTop is the row at the top of the view of the text of t, counted as
// AtText.Row is.
func (a *State) TextTop(t *Tab) int {
	if dv := a.DiffOf(t); dv != nil {
		return dv.Start(t.Buf.ScrollRow)
	}
	_, top := a.TextBarRows(t)
	return top
}

// ---- the parts of a popup ----

// ---- the popups ----

// pointPopup is the bubble of the pointing, under the lines it points at.
func (a *State) pointPopup(r PaneRoom) (p view.Popup, ok bool) {
	t := a.CurText()
	rows := a.BubbleRows(t)
	if rows == 0 {
		return p, false
	}
	start, end, _ := a.PointBubble(t)
	at := a.textAt(t, buffer.Pos{Row: start, Col: 0})
	at.Rows += a.textAt(t, buffer.Pos{Row: end, Col: 0}).Row - at.Row
	if a.hasNoteRow(t, end) {
		at.Rows++ // the note row of the last line
	}
	cur := a.agent.Point().Cur()
	cols := agent.TextW(r.Cols)
	var lines []textline.Line
	for i, s := range cur.Shown(cols, rows-2) { // without the borders
		lines = append(lines, textline.Plain(i, []style.Span{view.Say(s, "")}))
	}
	keys := shape.HintsIn(cur.Hint)
	return view.Popup{
		Name: view.PopupPoint, At: at, Title: shape.Say(cur.Title), More: "", Fields: nil,
		Body: []view.View{shape.ReadText("", lines, 0, len(lines), cols, len(lines))}, Hint: " " + shape.HintLine(keys, shape.KeyThenName, "  ") + " ", Keys: keys, From: shape.NoHint, Sections: nil,
	}, true
}
