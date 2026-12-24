package textline

import (
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/guide"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/hang"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/style"
)

// View is what a pane shows on the lines of a buffer besides their text.
type View struct {
	Unit  int // columns between the indent guides, 0 = no guides
	Diags []lspdata.Diagnostic
	Point *[2]int   // the lines the pointing lights (Line.Point), first and last; nil = none
	Under hang.Rows // the notes of the lines with a mark of an agent (shj mark), and the room for the bubble of the pointing
}

// Lines are the rows of a pane h rows high from the top line of b
// (b.ScrollRow), with the note row of each line with a mark under it and blank
// rows where the bubble goes. colors are the highlighter's (may be nil), and
// block is the block of the cursor (may be nil).
func (v View) Lines(b *buffer.Buffer, colors [][]string, block *guide.Block, h int) []Line {
	var out []Line
	for row := b.ScrollRow; row < len(b.Lines) && len(out) < h; row++ {
		ln := v.Line(b, colors, row)
		if block.Has(row) {
			ln.Brighten(block)
		}
		out = append(out, ln)
		if note, ok := v.Under.Notes[row]; ok && len(out) < h {
			out = append(out, Note(row, note))
		}
		if row != v.Under.Bubble.After {
			continue
		}
		for i := 0; i < v.Under.Bubble.Rows && len(out) < h; i++ {
			out = append(out, Blank())
		}
	}
	return out
}

// Line is the line row of b with its colors (the highlighter's, may be nil),
// diagnostics, marks and indent guides.
func (v View) Line(b *buffer.Buffer, colors [][]string, row int) Line {
	line := b.Lines[row]
	var lc []string
	if colors != nil && row < len(colors) {
		lc = colors[row]
	}
	ln := Source(len(b.Lines), func(i int) []rune { return b.Lines[i] }, lc, row, v.Unit)
	ln.Diag = diagnosticsOn(line, row, v.Diags)
	if d, ok := HeadDiagnostic(ln.Diag); ok {
		ln.Marks = append(ln.Marks, style.Mark{Kind: style.MarkDiag, Style: lspdata.DiagStyle(d.Severity)})
	}
	ln.Point = v.Point != nil && row >= v.Point[0] && row <= v.Point[1]
	if _, ok := v.Under.Notes[row]; ok {
		ln.Marks = append(ln.Marks, style.Mark{Kind: style.MarkNote, Style: style.StyleMark})
	}
	return ln
}
