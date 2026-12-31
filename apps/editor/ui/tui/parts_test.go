package tui

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/draw"
)

// parts_test.go draws one part of the frame at a time, the way renderFrame
// does.

// paneView is what the pane of t shows in the room r. current says whether it is the pane
// the editor is in.
func (a *App) paneView(t *core.Tab, r core.PaneRoom, current bool) core.View {
	f := a.core.Facts()
	return a.core.Panes().Pane(t, r, current, current && f.Focus == core.FocusEditor && !f.Overlaid)
}

// renderPane is the pane of t in layout l, with the bar above it.
func (a *App) renderPane(t *core.Tab, l layout, current bool) []string {
	return a.drawPane(t, a.paneView(t, a.paneRoom(t, l), current), l, current)
}

// renderText is what renderPane shows below the bar.
func (a *App) renderText(t *core.Tab, l layout) []string {
	return a.drawBody(t, a.paneView(t, a.paneRoom(t, l), true), l, l.rightW)
}

// renderTitle is the bar above the pane of t, w cells wide.
func (a *App) renderTitle(t *core.Tab, w int) string { return draw.Bar(a.titleBar(t), w) }

func (a *App) titleBar(t *core.Tab) core.Bar {
	return headOf(a.paneView(t, a.paneRoom(t, a.layout()), true))
}

// renderPreview is the Markdown preview of t alone, w x h cells with its
// scroll bar.
func (a *App) renderPreview(t *core.Tab, w, h int) []string {
	r := a.paneRoom(t, a.layout())
	r.PreviewCols, r.Rows = max(0, w-1), h
	v, ok := a.paneView(t, r, true).(core.Text)
	if s, split := a.paneView(t, r, true).(core.Split); split {
		v, ok = s.Second.(core.Text)
	}
	if !ok {
		return nil
	}
	rows := draw.Text(v, w, h, a.imageOf(t))
	a.markPreview(t, v, rows, w)
	return rows
}

// boxOf is the popup called name as the frame shows it now.
func boxOf(t *testing.T, a *App, name core.PopupName) draw.Box {
	t.Helper()
	b, ok := a.popup(name, a.layout())
	if !ok {
		t.Fatalf("no popup called %s on the screen", name)
	}
	return b
}

// boxText is the text in the popup b.
func boxText(t *testing.T, b draw.Box) (text core.Text) {
	t.Helper()
	for _, v := range b.Of.Body {
		if text, ok := v.(core.Text); ok {
			return text
		}
	}
	t.Fatalf("no text in %+v", b.Of)
	return text
}

// renderStatus is the status line.
func (a *App) renderStatus() string {
	foot := a.core.Screen(a.room(a.layout())).Foot
	return draw.Bar(foot[len(foot)-1], a.w)
}

// drawLines draws the text of t in w x h cells, the cursor and the rest of it
// as o says.
func (a *App) drawLines(t *core.Tab, w, h int) []string {
	r := a.paneRoom(t, a.layout())
	r.Cols, r.Rows = w, h
	v, ok := a.paneView(t, r, true).(core.Text)
	if !ok {
		return nil
	}
	v.Bar = nil
	return draw.Text(v, w, h, a.imageOf(t))
}

// textOf is a text of lines with line numbers up to total, and no cursor on
// it.
func textOf(total int, side core.DiffSide, lines ...core.PaneLine) core.Text {
	edit := core.TextEdit{
		CurLine: -1, Lit: false, Cursors: nil, Selections: nil, Cursor: "", Focused: false, Relative: false, Numbers: total, Found: nil,
	}
	return core.Text{
		ID:     "",
		Head:   core.NoBar(),
		View:   core.Viewport{Top: 0, Rows: len(lines), Cols: 0, Left: 0, Total: len(lines)},
		From:   0,
		Lines:  lines,
		Edit:   &edit,
		Side:   side,
		Dim:    false,
		Images: nil,
		Bar:    nil,
		Start:  nil,
	}
}

// scrollBar is a scroll bar of h cells over total rows from row top.
func scrollBar(total, top, h int) []string {
	return draw.ScrollBar(core.Scroll{Total: total, Top: top, Rows: h, Marks: nil, Dim: false}, h)
}

// filesTree is the file tree e, h rows high with its title.
func filesTree(t *testing.T, e *core.Explorer, h int) core.Tree {
	a := mustNew(t.TempDir(), "")
	coretest.SetTree(a.core, e)
	r := a.room(a.layout())
	r.SideRows = h
	a.core.Regions().SetSizes(core.Sizes{ScreenW: 100, ScreenH: h + 1, EditRows: 0, EditorCols: 0, TextCols: 0, DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0})
	tree, _ := a.core.Screen(r).Side.(core.Tree)
	return tree
}
