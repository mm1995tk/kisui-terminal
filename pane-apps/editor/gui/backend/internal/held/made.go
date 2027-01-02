package held

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/backend/internal/shapes"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/schema"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// Made is the lines of a text as the last frame made them, each with what it was
// made of. The window holds far more lines than it shows, and a key that only moves
// the cursor changes none of them: a frame makes only those made of something new.
type Made struct {
	side core.DiffSide
	from int // the row of the first
	rows []madeLine
}

// madeLine is a line, and all that shapes.Liner.Line reads for it but the side.
type madeLine struct {
	src   core.PaneLine
	found []core.TextFound
	out   schema.Line
	held  Row
}

// Lines is the lines of v, a text of the panes that is edited, from the row from on.
func (m *Made) Lines(lm shapes.Liner, v core.Text) ([]schema.Line, []Row) {
	was := *m
	if was.side != v.Side {
		was.rows = nil
	}
	moved := v.From - was.from // where a row was, less where it is
	*m = Made{side: v.Side, from: v.From, rows: make([]madeLine, len(v.Lines))}
	lines, rows := make([]schema.Line, len(v.Lines)), make([]Row, len(v.Lines))
	for i, l := range v.Lines {
		found := v.Edit.FoundOn(l, v.Side)
		again := false
		for _, d := range [...]int{0, 1, -1} { // the lines after one that was added or removed are a row further
			j := i + moved + d
			if j < 0 || j >= len(was.rows) || !sameLine(was.rows[j].src, l) || !slices.EqualFunc(was.rows[j].found, found, sameFound) {
				continue
			}
			m.rows[i], again = was.rows[j], true
			moved += d
			break
		}
		if again && l.No != m.rows[i].src.No {
			m.rows[i].src.No = l.No
			if m.rows[i].out.No >= 0 { // it has a number
				m.rows[i].out.No, m.rows[i].held.no = l.No, l.No
			}
		}
		if !again {
			out := lm.Line(l)
			m.rows[i] = madeLine{src: l, found: slices.Clone(found), out: out, held: RowOf(out)}
		}
		lines[i], rows[i] = m.rows[i].out, m.rows[i].held
	}
	return lines, rows
}

// sameLine is whether a and b are the same but for their number: whether they
// have one, which the window is told, counts.
func sameLine(a, b core.PaneLine) bool {
	return (a.No < 0) == (b.No < 0) && a.Blank == b.Blank && a.Indent == b.Indent && a.Dim == b.Dim && a.Point == b.Point && a.Rule == b.Rule &&
		a.Note == b.Note && slices.Equal(a.Spans, b.Spans) && slices.Equal(a.Marks, b.Marks) && slices.Equal(a.Diag, b.Diag) &&
		slices.Equal(a.Guides, b.Guides) && slices.Equal(a.Bright, b.Bright) && slices.Equal(a.Words, b.Words) && slices.Equal(a.Right, b.Right)
}

// sameFound is whether a and b, matches on lines that are the same, are too. Which
// line it is does not count.
func sameFound(a, b core.TextFound) bool { return a.Cols == b.Cols && a.Now == b.Now }
