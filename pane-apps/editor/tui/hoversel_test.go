package tui_test

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/coretest"
)

// openPointerHover shows a hover popup that the pointer opened, and returns
// its top-left corner.
func openPointerHover(t *testing.T, a *testApp, text string) (bx, by int) {
	t.Helper()
	l := a.layout()
	gw := core.GutterWidth(a.core.Facts().Cur.Text().Buf)
	x, y := l.rightX+gw+2, l.editY
	a.move(x, y)
	*coretest.HoverParts(inside(a).LspUI).Text, *coretest.HoverParts(inside(a).LspUI).Scroll = text, 0
	pos := core.Pos{Row: 0, Col: x - l.rightX - gw}
	*coretest.HoverParts(inside(a).LspUI).At = &pos
	*coretest.HoverParts(inside(a).LspUI).Word = core.WordSpan{Row: 0, Start: 0, End: 5}
	b := boxOf(t, a, core.PopupHover)
	return b.X, b.Y
}

func TestHoverMouseSelectCopiesSelectedText(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond\n")
	bx, by := openPointerHover(t, a, "alpha beta\ngamma delta\n")
	inside(a).EditKeys.Keep("keep")
	// Content starts 2 cells right of the box's corner; the first row is the heading of the section.
	a.press(bx+2+6, by+2) // on "b" of beta
	if !inside(a).LspUI.Hover().Open() {
		t.Fatal("a press in the popup closed it")
	}
	a.drag(bx+2+4, by+3) // col 4 of line 2: "gamma"
	if !inside(a).LspUI.Hover().Open() {
		t.Fatal("dragging closed the popup")
	}
	box := boxOf(t, a, core.PopupHover).Rows
	if !strings.Contains(strings.Join(box, "\n"), "\x1b[7m") {
		t.Fatalf("selection is not drawn reversed: %q", box[1])
	}
	a.release(bx+2+4, by+3)
	if want := "beta\ngamma"; inside(a).EditKeys.Register() != want {
		t.Fatalf("clipboard = %q, want %q", inside(a).EditKeys.Register(), want)
	}
	if !inside(a).LspUI.Hover().Open() {
		t.Fatal("the release closed the popup")
	}
}

func TestHoverMouseSelectStopsAtBoxEdge(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond\n")
	bx, by := openPointerHover(t, a, "alpha beta\ngamma delta\n")
	a.press(bx+2+6, by+2)
	a.drag(bx+80, by+20) // far outside: stays selecting, clamped
	if !inside(a).LspUI.Hover().Open() {
		t.Fatal("the popup closed while dragging out of it")
	}
	a.release(bx+80, by+20)
	if want := "beta\ngamma delta"; inside(a).EditKeys.Register() != want {
		t.Fatalf("clipboard = %q, want %q", inside(a).EditKeys.Register(), want)
	}
}

func TestHoverMouseClickWithoutDragDoesNothing(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond\n")
	bx, by := openPointerHover(t, a, "alpha beta\n")
	inside(a).EditKeys.Keep("keep")
	a.click(bx+2+1, by+2)
	if !inside(a).LspUI.Hover().Open() || inside(a).EditKeys.Register() != "keep" {
		t.Fatalf("hovering=%v clipboard=%q", inside(a).LspUI.Hover().Open(), inside(a).EditKeys.Register())
	}
}

func TestHoverMousePressOutsideClosesAndCopyIconKeepsWorking(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond\n")
	bx, by := openPointerHover(t, a, "alpha beta\n")
	l := a.layout()
	box := boxOf(t, a, core.PopupHover).Rows
	cx := bx + ansi.StringWidth(box[0]) - 3 // the copy icon at the right end of the heading
	a.click(cx, by+1)
	if inside(a).EditKeys.Register() != "alpha beta" || !inside(a).LspUI.Hover().Open() {
		t.Fatalf("copy icon: clipboard=%q hovering=%v ", inside(a).EditKeys.Register(), inside(a).LspUI.Hover().Open())
	}
	a.click(l.rightX+40, l.editY+15)
	if inside(a).LspUI.Hover().Open() {
		t.Fatal("a click outside the popup should close it")
	}
}

func TestHoverMouseSelectBlankSpaceKeepsClipboard(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond\n")
	bx, by := openPointerHover(t, a, "alpha beta gamma\nx\n")
	inside(a).EditKeys.Keep("keep")
	a.press(bx+2+5, by+3) // right of the short line "x"
	a.drag(bx+2+9, by+3)
	a.release(bx+2+9, by+3)
	if inside(a).EditKeys.Register() != "keep" || !inside(a).LspUI.Hover().Open() {
		t.Fatalf("clipboard = %q hovering=%v", inside(a).EditKeys.Register(), inside(a).LspUI.Hover().Open())
	}
}

func TestHoverSelectionGoneWhenPopupClosesAndReopens(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond\n")
	bx, by := openPointerHover(t, a, "alpha beta\n")
	a.press(bx+2, by+2)
	a.drag(bx+2+3, by+2)
	a.release(bx+2+3, by+2)
	inside(a).LspUI.Hover().Close()
	a.render()
	*coretest.HoverParts(inside(a).LspUI).Text = "alpha beta\n"
	if strings.Contains(strings.Join(boxOf(t, a, core.PopupHover).Rows, "\n"), "\x1b[7m") {
		t.Fatal("the old selection came back with the reopened popup")
	}
}

// A popup the pointer opened while the button was held takes the release when
// the pointer is on its heading; the drag in the editor still ends there.
func TestReleaseOnAPopupEndsTheEditorDrag(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond\nthird\nfourth\nfifth\nsixth\n")
	l := a.layout()
	gw := core.GutterWidth(a.core.Facts().Cur.Text().Buf)
	a.press(l.rightX+gw+1, l.editY+5) // in the text, below where the popup opens
	bx, by := openPointerHover(t, a, "alpha beta\n")
	a.release(bx+2, by+1) // on the heading
	selected := a.core.Facts().Cur.Text().Buf.SelectedText()
	inside(a).LspUI.Hover().Close()
	a.move(l.rightX+gw+3, l.editY+2)
	if got := a.core.Facts().Cur.Text().Buf.SelectedText(); got != selected {
		t.Errorf("the release on the popup left the editor dragging: selected %q, then %q", selected, got)
	}
}
