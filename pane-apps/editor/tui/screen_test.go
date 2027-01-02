package tui_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/draw"
)

// screen_test.go is how the tests find their way on the screen: where its parts are, what
// is drawn in them, and the pointer over them.

// layout is where the parts of the screen are, in cells.
type layout struct {
	top, bodyH     int // the rows between the header of the diff mode and the status line
	sideW          int
	rightX, rightW int // the pane with the focus
	fullX, fullW   int // the editor area, which the terminal under it also spans
	split          bool
	otherX, otherW int // the pane beside it
	editY, editH   int // the text of a pane
	panelY, panelH int // the terminal panel
	statusY        int
}

// settle has the App tell the editor the sizes of the screen, as it does after every
// message: a test that changed the editor itself calls it before it asks for them.
// What the App was asked to start since the last message is the result.
func (a *testApp) settle() tea.Cmd {
	_, cmd := a.Update(nil)
	return cmd
}

// sizes is the sizes that the App told the editor last.
func (a *testApp) sizes() core.Sizes { return inside(a).Regions.Sizes() }

// layout works out where the parts are from the sizes that the App told the editor.
func (a *testApp) layout() layout {
	f, s := a.core.Facts(), a.sizes()
	top := 0
	if f.DiffOn {
		top = 1 + f.DiffBandRows
	}
	fullX := s.ScreenW - s.EditorCols
	l := layout{
		top: top, bodyH: f.BodyH, sideW: max(0, fullX-1),
		rightX: fullX, rightW: s.EditorCols, fullX: fullX, fullW: s.EditorCols,
		split: f.Split && s.EditorCols >= core.MinSplitW, otherX: 0, otherW: 0,
		editY: top + 1, editH: s.EditRows, panelY: 0, panelH: 0, statusY: s.ScreenH - 1,
	}
	if f.FindOpen {
		l.editY++
	}
	l.panelY = l.editY + l.editH
	l.panelH = top + f.BodyH - l.panelY
	if l.split {
		first := (l.fullW - 1) / 2
		l.rightW, l.otherX, l.otherW = first, fullX+first+1, l.fullW-1-first
		if f.Side == 1 {
			l.rightX, l.rightW, l.otherX, l.otherW = l.otherX, l.otherW, l.rightX, l.rightW
		}
	}
	return l
}

// editArea is the text of the pane with the focus, which the popups over it stay inside.
func (l layout) editArea() draw.Area {
	return draw.Area{X: l.rightX, Y: l.editY, W: l.rightW, H: l.editH}
}

// textW is the width of the text of the pane with the focus, its line numbers included
// and its scroll bar not.
func (a *testApp) textW() int { return a.sizes().TextCols }

// previewW is the width of the text of the Markdown preview in the pane with the focus,
// without its scroll bar.
func (a *testApp) previewW() int {
	l := a.layout()
	if x, _ := a.previewOrigin(); x < l.rightX+l.rightW {
		return l.rightX + l.rightW - 1 - x
	}
	return 0
}

// previewOrigin is the screen cell where the text of the Markdown preview begins.
func (a *testApp) previewOrigin() (x, y int) {
	l := a.layout()
	if a.core.Facts().Cur.Full {
		return l.rightX, l.editY
	}
	return l.rightX + a.textW() + 2, l.editY // the editor, its scroll bar and the line between
}

// dvGeom is where the sides of the diff in the pane with the focus are.
func (a *testApp) dvGeom() core.DiffGeom {
	return draw.DiffGeomIn(a.layout().editArea(), a.core.Facts().Cur.Split, a.sizes().DiffBaseCols)
}

// textCell is the screen cell of column col of row row of the text shown.
func textCell(a *testApp, row, col int) (x, y int) {
	l := a.layout()
	return l.rightX + core.GutterWidth(a.core.Facts().Cur.Text().Buf) + col, l.editY + row
}

// The pointer, at the screen cell (x, y).

// button presses the button b.
func (a *testApp) button(b tea.MouseButton, x, y int) tea.Cmd {
	return a.point(tea.MouseClickMsg{X: x, Y: y, Button: b, Mod: 0})
}

// press presses the left button, drag moves the pointer with it held, and release lets it go.
func (a *testApp) press(x, y int) tea.Cmd { return a.button(tea.MouseLeft, x, y) }

func (a *testApp) drag(x, y int) tea.Cmd {
	return a.point(tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseLeft, Mod: 0})
}

func (a *testApp) release(x, y int) tea.Cmd {
	return a.point(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft, Mod: 0})
}

// click is a press and its release.
func (a *testApp) click(x, y int) {
	a.press(x, y)
	a.release(x, y)
}

// move moves the pointer with no button held.
func (a *testApp) move(x, y int) tea.Cmd {
	return a.point(tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseNone, Mod: 0})
}

// wheel turns the wheel one step.
func (a *testApp) wheel(b tea.MouseButton, x, y int) tea.Cmd {
	return a.point(tea.MouseWheelMsg{X: x, Y: y, Button: b, Mod: 0})
}

func (a *testApp) point(msg tea.MouseMsg) tea.Cmd {
	_, cmd := a.Update(msg)
	return cmd
}

// What is drawn.

// cursor is where the terminal has its own cursor, hidden: where an IME shows what is being
// composed, and macOS its input mode mark.
func (a *testApp) cursor() (x, y int) {
	c := a.View().Cursor
	return c.Position.X, c.Position.Y
}

// render is the frame.
func (a *testApp) render() string { return a.View().Content }

// frameRows is the frame as plain text rows.
func frameRows(a *testApp) []string {
	return strings.Split(ansi.Strip(a.render()), "\n")
}

// paneRows is what is drawn in the pane with the focus, with the bar above it.
func (a *testApp) paneRows() []string {
	l := a.layout()
	return cut(a.render(), l.rightX, l.top, l.rightW, l.editY+l.editH-l.top)
}

// textRows is what paneRows has below the bar (and the find box).
func (a *testApp) textRows() []string {
	l := a.layout()
	return a.paneRows()[l.editY-l.top:]
}

// titleRow is the bar above the pane with the focus, as plain text.
func (a *testApp) titleRow() string { return ansi.Strip(a.paneRows()[0]) }

// statusRow is the status line, as plain text.
func (a *testApp) statusRow() string {
	rows := frameRows(a)
	return rows[len(rows)-1]
}

// cut is the part of frame that is w x h cells from (x, y).
func cut(frame string, x, y, w, h int) []string {
	rows := strings.Split(frame, "\n")[y : y+h]
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = ansi.Cut(r, x, x+w)
	}
	return out
}

// popupOf is the popup called name, which the editor shows; ok is false when it shows none.
func popupOf(a *testApp, name core.PopupName) (p core.Popup, ok bool) {
	for _, p := range a.core.Popups(a.room()) {
		if p.Name == name {
			return p, true
		}
	}
	return p, false
}

// boxOf is the popup called name as it is on the screen.
func boxOf(t *testing.T, a *testApp, name core.PopupName) draw.Box {
	t.Helper()
	frame := a.render()
	p, ok := popupOf(a, name)
	if !ok {
		t.Fatalf("no popup called %s", name)
	}
	s := a.sizes()
	rows := draw.Popup(p, draw.Room{
		W: s.ScreenW, H: s.ScreenH, Area: a.layout().editArea(), Search: a.core.Facts().SearchGeom, Img: a.core.Images().Preview,
	})
	if x, y, ok := find(frame, rows); ok {
		return draw.Box{Rows: cut(frame, x, y, ansi.StringWidth(rows[0]), len(rows)), X: x, Y: y, Of: p}
	}
	t.Fatalf("the popup %s is not on the screen:\n%s\n---\n%s", name, ansi.Strip(strings.Join(rows, "\n")), ansi.Strip(frame))
	panic("unreachable")
}

// find is the cell of frame where the text of rows begins.
func find(frame string, rows []string) (x, y int, ok bool) {
	if len(rows) == 0 {
		return 0, 0, false
	}
	first, lines := ansi.Strip(rows[0]), strings.Split(ansi.Strip(frame), "\n")
	for y := range max(0, len(lines)-len(rows)+1) {
		for at := 0; ; at++ {
			i := strings.Index(lines[y][at:], first)
			if i < 0 {
				break
			}
			at += i
			if x := ansi.StringWidth(lines[y][:at]); sameText(cut(frame, x, y, ansi.StringWidth(first), len(rows)), rows) {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// sameText reports whether a and b say the same, whatever their style.
func sameText(a, b []string) bool {
	for i := range a {
		if ansi.Strip(a[i]) != ansi.Strip(b[i]) {
			return false
		}
	}
	return true
}

// room is the room the screen has for its parts, as the App tells it to the editor when
// it asks for what to draw.
func (a *testApp) room() core.Room {
	return core.Room{Main: a.paneRoom(), Other: emptyRoom, Split: false, SideRows: a.layout().bodyH, Whole: false}
}

var emptyRoom = core.PaneRoom{
	Width: 0, Cols: 0, Rows: 0, PreviewCols: 0, Diff: core.DiffGeom{Top: 0, H: 0, LeftW: 0, RightX: 0, RightW: 0, BarX: 0},
	Hold: inView, HoldPreview: inView,
}

// inView asks for the rows in view.
var inView = core.RowRange{From: 0, To: 0}

// paneRoom is the room of the pane with the focus.
func (a *testApp) paneRoom() core.PaneRoom {
	l := a.layout()
	return core.PaneRoom{
		Width: l.rightW, Cols: a.textW(), Rows: l.editH, PreviewCols: a.previewW(), Diff: a.dvGeom(), Hold: inView, HoldPreview: inView,
	}
}

// Parts drawn by themselves, at a size that the test chooses.

// paneView is what the pane with the focus shows in the room r.
func (a *testApp) paneView(r core.PaneRoom) core.View {
	f := a.core.Facts()
	return a.core.Panes().Pane(f.Cur.Tab, r, true, f.Focus == core.FocusEditor && !f.Overlaid)
}

// titleBar is the bar above the pane with the focus.
func (a *testApp) titleBar() core.Bar {
	if v, split := a.paneView(a.paneRoom()).(core.Split); split {
		return v.Head
	}
	v, _ := a.paneView(a.paneRoom()).(core.Text)
	return v.Head
}

// drawLines draws the tab shown in w x h cells, without its scroll bar.
func (a *testApp) drawLines(w, h int) []string {
	r := a.paneRoom()
	r.Cols, r.Rows = w, h
	v, ok := a.paneView(r).(core.Text)
	if !ok {
		return nil
	}
	v.Bar = nil
	images := a.core.Images().Named
	if a.core.Facts().Cur.Tab.IsText() {
		images = a.core.Images().Preview
	}
	return draw.Text(v, w, h, images)
}

// drawPreview draws the Markdown preview of the text shown in w x h cells, with its scroll
// bar.
func (a *testApp) drawPreview(w, h int) []string {
	r := a.paneRoom()
	r.PreviewCols, r.Rows = max(0, w-1), h
	v, ok := a.paneView(r).(core.Text)
	if s, split := a.paneView(r).(core.Split); split {
		v, ok = s.Second.(core.Text)
	}
	if !ok {
		return nil
	}
	return draw.Text(v, w, h, a.core.Images().Preview)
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

// textOf is a text of lines with line numbers up to total, and no cursor on
// it.
func textOf(total int, side core.DiffSide, lines ...core.PaneLine) core.Text {
	edit := core.TextEdit{
		CurLine: -1, Lit: false, Cursors: nil, Selections: nil, Cursor: "", Focused: false, Relative: false, Numbers: total, TabWidth: core.UsualTabWidth, Found: nil,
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
	r := a.room()
	r.SideRows = h
	a.core.Regions().SetSizes(core.Sizes{ScreenW: 100, ScreenH: h + 1, EditRows: 0, EditorCols: 0, TextCols: 0, DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0})
	tree, _ := a.core.Screen(r).Side.(core.Tree)
	return tree
}
