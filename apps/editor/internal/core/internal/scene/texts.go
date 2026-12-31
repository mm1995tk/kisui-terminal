package scene

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// Texts is where things are in the texts that the panes show. What hangs under the lines
// of a text moves the rows below it, so every place asks for that first.
type Texts struct {
	desk  *desk.State
	link  *agentlink.State
	sizes frame.Sizes
}

// NewTexts is the texts of d on a screen of sizes. l has what hangs under their lines.
func NewTexts(d *desk.State, l *agentlink.State, sizes frame.Sizes) Texts {
	return Texts{desk: d, link: l, sizes: sizes}
}

// Hang is what hangs under the lines of t: the notes of its marks, and the room of the
// bubble of the pointing.
func (x Texts) Hang(t *desk.Tab) desk.Hang { return x.link.Hang(x.desk, x.sizes, t) }

// Sight is what decides which part of t is in view.
func (x Texts) Sight(t *desk.Tab) desk.Sight { return desk.Sight{Sizes: x.sizes, Hang: x.Hang(t)} }

// DiffOf is the diff view that t shows, nil when it shows none (desk.State.DiffOf).
func (x Texts) DiffOf(t *desk.Tab) *desk.DiffView {
	if x.desk.DiffFileOf(t) == nil {
		return nil // what hangs under its lines need not be made out
	}
	return x.desk.DiffOf(t, x.Hang(t))
}

// At is where the character at p of t's buffer is in the text that the pane of t shows.
func (x Texts) At(t *desk.Tab, p buffer.Pos) view.AtText {
	return view.AtText{
		ID: t.Path(), Row: x.desk.RowAt(t, p.Row, x.Hang(t)), Rows: 1,
		Col: buffer.VisualCol(t.Buf.Lines[p.Row], p.Col), Above: false,
	}
}

// AtBase is where the character at p of the base is in the text beside that of t. While no
// base is beside it, p is in the text of t.
func (x Texts) AtBase(t *desk.Tab, p buffer.Pos) view.AtText {
	dv := x.DiffOf(t)
	if dv == nil || dv.Left == nil || len(dv.Old()) == 0 {
		return x.At(t, p)
	}
	return atBase(t, dv, dv.Left.Buf, p)
}

// atBase is where the character at p of base is in the pane of it beside t, whose diff is dv.
func atBase(t *desk.Tab, dv *desk.DiffView, base *buffer.Buffer, p buffer.Pos) view.AtText {
	return view.AtText{
		ID: shape.BasePaneID(t.Path()), Row: dv.OldRow(p.Row), Rows: 1,
		Col: buffer.VisualCol(base.Lines[p.Row], p.Col), Above: false,
	}
}

// Cursor is where the cursor is in the texts that the pane of t shows: in that of the base
// while it is on the left side of a diff.
func (x Texts) Cursor(t *desk.Tab) view.AtText {
	left, dv := x.desk.DiffLeft(t), x.DiffOf(t)
	if left == nil || dv == nil || len(dv.Old()) == 0 {
		return x.At(t, t.Buf.Cur)
	}
	return atBase(t, dv, left.Buf, left.Buf.Cur)
}

// Mark is where the mark of thread th is in the panes of t, the tab of its file. Side by
// side, a thread on the base is in the pane of the base; in one pane it is on the row that
// shows the line of the base, a deleted one too. ok is false when no row has the mark.
func (x Texts) Mark(t *desk.Tab, th *prdata.Thread) (at view.AtText, ok bool) {
	dv := x.DiffOf(t)
	if th.File || th.Outdated || dv == nil {
		return at, false
	}
	idx, ok := dv.RowOf(th.Lines.End())
	id := t.Path()
	if th.Lines.Side() == prline.Base && dv.TwoPanes() {
		id = shape.BasePaneID(id)
	}
	return view.AtText{ID: id, Row: idx, Rows: 1, Col: 0, Above: false}, ok
}

// PointPopup is the bubble of the pointing, under the lines it points at, in a pane cols
// cells wide.
func (x Texts) PointPopup(cols int) (p view.Popup, ok bool) {
	t := x.desk.CurText()
	rows := x.link.BubbleRows(x.desk, x.sizes, t)
	if rows == 0 {
		return p, false
	}
	start, end, _ := x.link.Bubble(t)
	at := x.At(t, buffer.Pos{Row: start, Col: 0})
	at.Rows += x.At(t, buffer.Pos{Row: end, Col: 0}).Row - at.Row
	if _, noted := x.link.Notes(t)[end]; noted {
		at.Rows++ // the note row of the last line
	}
	return shape.Point(x.link.Agent().Point().Cur(), at, rows, cols), true
}

// OnThread reports whether the cursor of the diff of t is on the row, and in the pane, that
// shows the mark of th.
func (x Texts) OnThread(t *desk.Tab, th *prdata.Thread) bool {
	t = t.File()
	return t != nil && pullreq.CursorOnThread(x.desk, t, x.DiffOf(t), th)
}
