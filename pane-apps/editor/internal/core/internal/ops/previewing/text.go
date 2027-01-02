package previewing

import (
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Text is the text that a Markdown preview shows: its width, its scrolling with the bar beside
// it, and the selection that is dragged in it.
type Text struct {
	kept   *markdown.State // has the selection
	shown  scene.Previews  // where the text is on the screen
	desk   *desk.State
	copy   ops.Copies
	status *statusline.State
	ui     event.DisplayPort
}

// NewText is the text of the previews, as shown draws them.
func NewText(
	kept *markdown.State, shown scene.Previews, desk *desk.State, copy ops.Copies, status *statusline.State,
	ui event.DisplayPort,
) Text {
	return Text{kept: kept, shown: shown, desk: desk, copy: copy, status: status, ui: ui}
}

// Fit brings t's preview up to date for width w. The front end calls it
// before drawing (fit), so drawing it (scene.Previews.Pane) only reads it.
func (x Text) Fit(t *desk.Tab, w int) { x.kept.Fit(x.shown.Of(t, w)) }

// BarClick scrolls t's Markdown preview, w text columns by h rows,
// to the rendered rows represented by bar cell i, leaving the editor cursor.
func (x Text) BarClick(t *desk.Tab, w, h, i int) {
	if i < 0 || i >= h {
		return
	}
	pane := x.shown.Pane(t, w, h)
	rows := pane.Viewport.Rows
	if i >= rows {
		return
	}
	t.Preview().ScrollTo(min(gitdiff.BarTarget(i, rows, pane.Viewport.Total), pane.Viewport.Total-rows))
}

// SelStart starts a selection at the cell at of t's preview, w columns of
// text wide.
func (x Text) SelStart(t *desk.Tab, w int, at markdown.TextPos) {
	x.kept.SelStart(x.shown.Of(t, w), at)
}

// SelMove moves the end of the selection being dragged to the cell at of
// t's preview, w columns of text wide. The release copies the text it covers.
func (x Text) SelMove(t *desk.Tab, w int, at markdown.TextPos, release bool) {
	if copied := x.kept.SelMove(x.shown.Of(t, w), at, release); copied != "" {
		x.copy.Text(copied)
		x.status.Info(msg.T1(dict.Dict.PreviewSelCopied, utf8.RuneCountInString(copied)))
		x.ui.SelectionCopied()
	}
}

// Drag follows a drag that began on the text of t's preview, which has rows
// rows of it in view from row top on, to at. Past the top or the bottom of the
// view it scrolls the preview by a row.
func (x Text) Drag(t *desk.Tab, w, top, rows int, at markdown.TextPos, release bool) {
	switch {
	case at.Row < top:
		at.Row = max(0, top-1)
		t.Preview().ScrollTo(at.Row)
	case at.Row >= top+rows:
		at.Row = top + rows
		t.Preview().ScrollTo(top + 1)
	}
	x.SelMove(t, w, at, release)
}

// OverPreview is where the pointer is in the Markdown preview of the current text,
// which has Cols columns of text and Height rows: Row and Col count from its corner,
// and can be outside it.
type OverPreview struct{ Cols, Height, Row, Col int }

// Point is the pointer doing act while a selection of the Markdown preview is
// dragged (PreviewDragging), wherever the pointer goes. taken is false when the act is
// not part of the drag.
func (x Text) Point(act ops.PointerAct, at OverPreview) (taken bool) {
	if act.Press {
		if act.Wheel == 0 { // scrolling keeps the selection
			x.kept.EndDrag() // the release was lost
		}
		return false
	}
	t := x.desk.CurText()
	if t == nil || t.Preview().Mode() == markdown.PreviewOff || x.desk.DiffFileOf(t) != nil {
		x.kept.DropSel()
		return true
	}
	top, rows := t.Preview().Top(), x.shown.Pane(t, at.Cols, at.Height).Viewport.Rows
	x.Drag(t, at.Cols, top, rows, markdown.TextPos{Row: top + at.Row, Col: at.Col}, act.Release)
	return true
}
