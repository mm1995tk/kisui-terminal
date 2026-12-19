package tui

import (
	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/input"
)

// layout.go is where the screen is laid out in terminal cells: how wide each
// pane is and where it starts. It belongs to the TUI. The state that decides
// what is shown (core) never takes a layout; it reads the few sizes it is given
// (core.Sizes), which are rows and columns of a region.
// Mouse positions arrive as a region plus a row and column in it (see Mouse),
// and only the TUI turns those into screen cells.

type layout struct {
	top, bodyH     int // rows between the diff mode header and the help/status lines
	sideW          int
	rightX, rightW int // the focused editor pane (the whole editor area unless split)
	fullX, fullW   int // the editor area, which the terminal under it also spans
	split          bool
	otherX, otherW int // the other editor pane while split
	editY, editH   int
	panelY, panelH int
	statusY        int
}

func (a *App) layout() layout {
	var l layout
	l.statusY = a.h - 1
	l.bodyH = a.core.BodyH()
	if a.core.DiffMode() {
		l.top = 1 + a.core.DiffBandRows() // the compare bar, and the band under it while HEAD has drifted
	}
	if a.core.SideVisible() {
		l.sideW = a.sideWidth()
		l.rightX = l.sideW + 1
	}
	l.rightW = max(0, a.w-l.rightX)
	l.fullX, l.fullW = l.rightX, l.rightW
	if a.core.SplitWanted() && l.fullW >= core.MinSplitW {
		l.split = true
		first := (l.fullW - 1) / 2
		second := l.fullW - 1 - first
		if a.core.FocusedFirst() {
			l.rightW, l.otherX, l.otherW = first, l.fullX+first+1, second
		} else {
			l.rightX, l.rightW, l.otherX, l.otherW = l.fullX+first+1, second, l.fullX, first
		}
	}
	l.editY = l.top + 1
	if a.core.FindShown() {
		l.editY++
	}
	if a.areas.showTerm {
		l.panelH = a.panelHeight()
	}
	l.editH = max(0, l.top+l.bodyH-l.editY-l.panelH)
	l.panelY = l.editY + l.editH
	return l
}

// sizes is the screen and pane sizes the core reads (core.Sizes), worked out from
// the layout now.
func (a *App) sizes() input.Sizes {
	l := a.layout()
	s := input.Sizes{
		ScreenW: a.w, ScreenH: a.h,
		EditRows:     l.editH,
		EditorCols:   l.fullW,
		TextCols:     l.rightW,
		DiffBaseCols: a.dvGeom(l).LeftW,
	}
	if t := a.core.Cur(); t != nil {
		s.TextCols = a.editW(t, l)
	}
	return s
}

// pushSizes hands the core the sizes the layout has now. It runs after every
// message, which may have moved a border or opened a panel.
func (a *App) pushSizes() { a.core.SetSizes(a.sizes()) }

// inEditorText reports whether the pointer is over the text of the current text
// tab, where the sideways wheel scrolls it.
func (a *App) inEditorText(l layout, msg input.Mouse) bool {
	t := a.core.Cur()
	if t == nil || t.Kind != core.TabText || a.core.FullPreview(t) || msg.Region != input.RegionEditor {
		return false
	}
	top := l.editY - l.top
	return msg.Row >= top && msg.Row < top+l.editH
}

// overPreview reports whether the pointer is over the Markdown preview beside
// the text of the current tab.
func (a *App) overPreview(l layout, msg input.Mouse) bool {
	t := a.core.Cur()
	return t != nil && t.Kind == core.TabText && t.Md.Mode == core.PreviewSplit && a.core.DiffFile(t) == nil &&
		msg.Col > a.editAreaW(t, l) && msg.Row >= l.editY-l.top && msg.Row < l.editY-l.top+l.editH
}

// cursorShown reports whether the cursor drawn at (x, y) is inside the text
// of its pane: sideways scrolling can take it over the line numbers, the
// base side of a split diff or off the edge.
func (a *App) cursorShown(t *core.Tab, l layout, x, y int) bool {
	left, w, top, h := l.rightX, a.editW(t, l), l.editY, l.editH
	if dv := a.core.DiffOf(t); dv != nil {
		g := a.dvGeom(l)
		if a.core.DiffLeft(t) != nil { // the cursor is on the base side
			return x >= l.rightX+core.GutterWidthFor(len(dv.OldIdx)) && x < l.rightX+g.LeftW && x < a.w && y >= g.Top && y < g.Top+g.H
		}
		left, top, h = g.RightX, g.Top, g.H
	}
	return x >= left+core.GutterWidth(t.Buf) && x < left+w && x < a.w && y >= top && y < top+h
}

// otherLayout is l for the pane that is not focused.
func (l layout) otherLayout() layout {
	l.rightX, l.rightW = l.otherX, l.otherW
	return l
}

// inOtherPane reports whether the cell (x, y) is in the unfocused pane,
// including its title row.
func (l layout) inOtherPane(x, y int) bool {
	return l.split && x >= l.otherX && x < l.otherX+l.otherW && y >= l.top && y < l.panelY
}
