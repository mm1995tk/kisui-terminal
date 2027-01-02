package tui

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/draw"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/mouse"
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
	f := a.core.Facts()
	top := 0
	if f.DiffOn {
		top = 1 + f.DiffBandRows // the compare bar, and the band under it while HEAD has drifted
	}
	sideW, fullX := 0, 0
	if f.Layout.SideShown {
		sideW = a.sideWidth()
		fullX = sideW + 1
	}
	fullW := max(0, a.w-fullX)
	rightX, rightW, otherX, otherW := fullX, fullW, 0, 0
	split := f.Split && fullW >= core.MinSplitW
	if split {
		first := (fullW - 1) / 2
		second := fullW - 1 - first
		if f.Side == 0 {
			rightW, otherX, otherW = first, fullX+first+1, second
		} else {
			rightX, rightW, otherX, otherW = fullX+first+1, second, fullX, first
		}
	}
	editY := top + 1
	if f.FindOpen {
		editY++
	}
	panelH := 0
	if a.areas.showTerm {
		panelH = a.panelHeight()
	}
	bodyH := f.BodyH
	editH := max(0, top+bodyH-editY-panelH)
	return layout{
		top:     top,
		bodyH:   bodyH,
		sideW:   sideW,
		rightX:  rightX,
		rightW:  rightW,
		fullX:   fullX,
		fullW:   fullW,
		split:   split,
		otherX:  otherX,
		otherW:  otherW,
		editY:   editY,
		editH:   editH,
		panelY:  editY + editH,
		panelH:  panelH,
		statusY: a.h - 1,
	}
}

// sizes is the screen and pane sizes the core reads (core.Sizes), worked out from
// the layout now.
func (a *App) sizes() core.Sizes {
	l := a.layout()
	textCols := l.rightW
	if t := a.core.Facts().Cur.Tab; t != nil {
		textCols = a.editW(t, l)
	}
	return core.Sizes{
		ScreenW: a.w, ScreenH: a.h,
		EditRows:     l.editH,
		EditorCols:   l.fullW,
		TextCols:     textCols,
		DiffBaseCols: a.dvGeom(l).LeftW,
		PopupPad:     0,
		PopupPadCols: 0,
	}
}

// pushSizes hands the core the sizes the layout has now. It runs after every
// message, which may have moved a border or opened a panel.
func (a *App) pushSizes() { a.core.Regions().SetSizes(a.sizes()) }

// inEditorText reports whether the pointer is over the text of the current text
// tab, where the sideways wheel scrolls it.
func (a *App) inEditorText(l layout, msg mouse.Event) bool {
	f := a.core.Facts()
	t := f.Cur.Tab
	if t == nil || t.Kind() != core.TabText || f.Cur.Full || msg.Region != mouse.RegionEditor {
		return false
	}
	top := l.editY - l.top
	return msg.Row >= top && msg.Row < top+l.editH
}

// overPreview reports whether the pointer is over the Markdown preview beside
// the text of the current tab.
func (a *App) overPreview(l layout, msg mouse.Event) bool {
	f := a.core.Facts()
	t := f.Cur.Tab
	return t != nil && t.Kind() == core.TabText && t.Preview().Mode() == core.PreviewSplit && f.Cur.Diff == nil &&
		msg.Col > a.editAreaW(t, l) && msg.Row >= l.editY-l.top && msg.Row < l.editY-l.top+l.editH
}

// cursorShown reports whether the cursor drawn at (x, y) is inside the text
// of its pane: sideways scrolling can take it over the line numbers, the
// base side of a split diff or off the edge.
func (a *App) cursorShown(t *core.Tab, l layout, x, y int) bool {
	left, w, top, h := l.rightX, a.editW(t, l), l.editY, l.editH
	if dv := a.core.Panes().Texts.DiffOf(t); dv != nil {
		g := a.dvGeom(l)
		if a.core.Facts().Of(t).Left != nil { // the cursor is on the base side
			return x >= l.rightX+core.GutterWidthFor(len(dv.Old())) && x < l.rightX+g.LeftW && x < a.w && y >= g.Top && y < g.Top+g.H
		}
		left, top, h = g.RightX, g.Top, g.H
	}
	return x >= left+core.GutterWidth(t.Buf) && x < left+w && x < a.w && y >= top && y < top+h
}

// editArea is the text area of the focused pane, which the popups over it
// stay inside.
func (l layout) editArea() draw.Area {
	return draw.Area{X: l.rightX, Y: l.editY, W: l.rightW, H: l.editH}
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
