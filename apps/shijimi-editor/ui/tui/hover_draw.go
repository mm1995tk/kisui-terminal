package tui

import (
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
)

// hoverSel is the mouse selection in the hover popup: a press in the popup
// starts it, a drag widens it, and the release copies what it covers (as the
// terminal panel's selection does). It belongs to the text it was made in;
// when the popup shows other text, it is nothing.
type hoverSel struct {
	text     string // the hover text it was made in
	dragging bool
	on       bool // moved from where it began: something is selected and drawn
	a, b     core.HoverPt
}

// hoverSelLive reports whether the selection is of the text the popup shows now.
func (a *App) hoverSelLive() bool { return a.hsel.text != "" && a.hsel.text == a.core.LspUI.Hover.Text }

// hoverSelCols is what hoverBox draws as selected: nil when nothing is.
func (a *App) hoverSelCols(v core.HoverView) func(int) (int, int) {
	if !a.hsel.on || !a.hoverSelLive() {
		return nil
	}
	return func(no int) (int, int) { return v.SelCols(no, a.hsel.a, a.hsel.b) }
}
