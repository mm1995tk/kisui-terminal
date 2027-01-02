package scene

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
)

// Previews is the Markdown previews of the texts, and what they are made with.
type Previews struct {
	kept    *markdown.State // what the previews share: the images and the diagrams
	command string          // the command that draws the diagrams, "" for none
}

// NewPreviews is the previews that share kept. command draws their diagrams, "" for none.
func NewPreviews(kept *markdown.State, command string) Previews {
	return Previews{kept: kept, command: command}
}

// kit is what the previews are made with.
func (x Previews) kit() markdown.Kit { return markdown.Kit{Command: x.command} }

// Of is the preview of t, w columns of text wide.
func (x Previews) Of(t *desk.Tab, w int) markdown.Shown {
	return markdown.Shown{Preview: t.Preview(), Buf: t.Buf, Width: w, Kit: x.kit()}
}

// Diagram makes the rows of the diagram code (or its placeholder), w columns wide.
func (x Previews) Diagram(code string, w int) *markdown.Media {
	return x.kept.DiagramLines(x.kit(), code, w)
}

// Pane is the preview of t, w columns wide and h rows high: the part of the document in
// view (markdown.State.Window). Viewport.Rows is the text height, shared by scrolling and
// the scroll bar.
func (x Previews) Pane(t *desk.Tab, w, h int) shape.Pane {
	info, rows := x.kept.Window(x.Of(t, w), h)
	return shape.PreviewPane(t.Path(), shape.PlainTitle(t.Title(), t.Dirty()), t.Buf.Cur.Row, w, rows, &info)
}

// SelCols is the columns [from, to) of row of the preview of t, w columns wide, that are
// drawn selected; from == to when none are.
func (x Previews) SelCols(t *desk.Tab, w, row int, l style.Line) (from, to int) {
	return x.kept.SelCols(x.Of(t, w), row, l)
}

// view is the preview of t in the room r under head.
func (x Previews) view(t *desk.Tab, r frame.PaneRoom, head view.Bar) view.Text {
	p := x.Pane(t, r.PreviewCols, r.Rows)
	from, rows := p.Viewport.Top, *p.Preview
	if h := r.HoldPreview; h.From < h.To {
		h = h.OrView(0, 0, p.Viewport.Total)
		from, rows = h.From, x.kept.Part(x.Of(t, r.PreviewCols), h.From, h.To)
	}
	return shape.Preview(p, from, rows, head)
}
