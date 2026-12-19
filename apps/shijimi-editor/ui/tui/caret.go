package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/ui/tui/caret"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
)

// SetCaret hands the app the output writer, which keeps the terminal's cursor
// hidden and carries sequences such as the clipboard (OSC 52).
func (a *App) SetCaret(w *caret.Writer) { a.caret = w }

// SetCellSize hands the app a function that reports the terminal cell size
// in pixels (0, 0 when unknown). Images are sized with it.
func (a *App) SetCellSize(f func() (w, h int)) {
	a.cellSize = f
	core.UpdateCellSize(f())
}

// caretCursor is where the terminal's cursor goes in the frame View is about
// to return. View hands it to bubbletea as the cursor, so an IME shows its
// composition at the typing position. Without one the cursor still goes to
// restPos: it stays hidden, but macOS shows its input mode mark (A / あ) at the
// terminal's cursor, and that should be near where the user is looking.
func (a *App) caretCursor(l layout) *tea.Cursor {
	if x, y, ok := a.caretPos(l); ok {
		return tea.NewCursor(x, y)
	}
	if x, y, ok := a.restPos(l); ok {
		return tea.NewCursor(x, y)
	}
	return nil
}

// restPos is where the hidden cursor rests when nothing is being typed: the
// selected row of the tree or the CHANGES list when it has the focus, and
// otherwise the middle of the editor area (the first screen without a file, a
// full-screen preview, the terminal panel without a cursor).
func (a *App) restPos(l layout) (x, y int, ok bool) {
	switch {
	case a.core.FocusIs(core.FocusExplorer) && a.core.SideVisible() && !a.core.GUI.TreeHidden():
		for i, r := range draw.ExplorerRows(a.core.Explorer, a.core.ExplorerH(), "") {
			if r.Selected {
				// The first row of the sidebar is its title.
				return sideRowX(r.Depth, l), l.top + 1 + i, true
			}
		}
	case a.core.FocusIs(core.FocusChanges) && a.core.SideVisible() && a.core.ChangesListShown():
		off := a.core.ExplorerH()
		for i, r := range a.core.ChangesOf(l.bodyH - off).Rows {
			if r.Selected {
				return sideRowX(r.Depth, l), l.top + off + 1 + i, true
			}
		}
	}
	if l.fullW <= 0 || a.w <= 0 || a.h <= 1 {
		return 0, 0, false
	}
	x = l.fullX + l.fullW/2
	y = l.editY + l.editH/2
	return min(x, a.w-1), min(y, a.h-2), true
}

// caretPos is the screen cell where typed text goes, if any.
func (a *App) caretPos(l layout) (x, y int, ok bool) {
	switch {
	case a.core.Composing():
		return a.composerCaret(l)
	case a.core.Cmd.Open:
		x = a.core.CmdlineCaretCols()
		return min(x, a.w-1), a.h - 1, true
	case a.core.SearchOpen():
		return a.core.SearchCaret()
	case a.core.PaletteOpen():
		pw := a.core.PaletteWidth()
		return (a.w-pw)/2 + a.core.PaletteCaretCols(), 2, true
	case a.core.Find.Open:
		return l.rightX + a.core.FindCaretCols(), l.editY - 1, true
	case a.core.FocusIs(core.FocusTerminal) && a.areas.showTerm:
		tab := a.term.cur()
		if tab == nil {
			return 0, 0, false
		}
		sn := &tab.snap
		if sn.Offset != 0 || sn.CursorY < 0 || sn.CursorY >= len(sn.Cells) {
			return 0, 0, false
		}
		// The panel's first two rows are its border and tab bar.
		x, y = l.fullX+sn.CursorX, l.panelY+2+sn.CursorY
		return x, y, x < a.w && y < l.statusY
	case a.core.FocusIs(core.FocusEditor):
		t := a.core.CurText()
		if t == nil || a.core.FullPreview(t) {
			return 0, 0, false
		}
		x, y = a.cursorScreen(t, l)
		return x, y, a.cursorShown(t, l, x, y)
	}
	return 0, 0, false
}

// sideRowX is the column of the name in a row of the sidebar that is depth
// levels down: a blank cell, two cells for each level, and two for the mark
// (chevron or status) before the name. It is clamped to the sidebar.
func sideRowX(depth int, l layout) int {
	return min(2*depth+3, max(0, l.sideW-1))
}
