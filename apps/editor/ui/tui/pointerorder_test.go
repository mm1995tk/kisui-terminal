package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mouse"
)

// These tests hold which part of the screen the pointer goes to when several are
// open, and what a press outside a popup closes.

// buttonAt is a press of button b on the screen cell (x, y).
func buttonAt(a *App, b mouse.Button, x, y int) {
	a.HandleMouse(a.locate(x, y, mouse.Event{
		Action: mouse.Press,
		Button: b,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 1,
	}))
}

// textCell is the screen cell of column col of row row of the text shown.
func textCell(a *App, row, col int) (x, y int) {
	l := a.layout()
	return l.rightX + core.GutterWidth(a.core.Facts().Cur.Text().Buf) + col, l.editY + row
}

func TestTheQuestionOfTheTrustTakesEveryPress(t *testing.T) {
	a := newTestApp(t, "one\ntwo\n")
	inside(a).Pal.Show(*inside(a).Root, "")
	a.core.Leaving().AskQuit()
	inside(a).Trust.AskForPR()
	x, y := textCell(a, 1, 1)
	for _, b := range []mouse.Button{mouse.Left, mouse.Right, mouse.WheelDown} {
		buttonAt(a, b, x, y)
	}
	if inside(a).Trust.Ask() == nil || !inside(a).Pal.Open() || a.core.Facts().Cur.Text().Buf.Cur.Row != 0 {
		t.Errorf("asked %v, palette %v, cursor %v", inside(a).Trust.Ask(), inside(a).Pal.Open(), a.core.Facts().Cur.Text().Buf.Cur)
	}
}

func TestPressAroundTheSearch(t *testing.T) {
	a := newTestApp(t, "foo 1\nfoo 2\nfoo 3\nfoo 4\nfoo 5\n")
	drive(a, cmdOf(a, a.core.SearchWindow().OpenArgs("foo", true)))
	a.fit()
	b := boxOf(t, a, core.PopupSearch)
	buttonAt(a, mouse.WheelDown, b.X, b.Y)
	if inside(a).Search.Cursor() != 3 {
		t.Errorf("the wheel selected line %d", inside(a).Search.Cursor())
	}
	buttonAt(a, mouse.Right, b.X-1, b.Y)
	if buttonAt(a, mouse.Left, b.X+1, b.Y+1); !inside(a).Search.Open() {
		t.Fatal("closed by a right press, or a press on it")
	}
	if buttonAt(a, mouse.Left, b.X-1, b.Y); inside(a).Search.Open() {
		t.Error("a press outside it does not close it")
	}
	if a.core.Facts().Cur.Text().Buf.Cur.Row != 0 {
		t.Error("the press went on to the text")
	}
}

func TestPressAroundThePalette(t *testing.T) {
	for name, at := range map[string]func(t *testing.T, a *App) (x, y int){
		"on it": func(t *testing.T, a *App) (x, y int) {
			b := boxOf(t, a, core.PopupPalette)
			return b.X + 1, b.Y + 1
		},
		"outside it": func(_ *testing.T, a *App) (x, y int) { return a.w - 1, a.h - 1 },
	} {
		a := newTestApp(t, "one\ntwo\n")
		inside(a).Pal.Show(*inside(a).Root, "")
		x, y := at(t, a)
		if buttonAt(a, mouse.Right, x, y); !inside(a).Pal.Open() {
			t.Fatalf("%s: a right press closed it", name)
		}
		if buttonAt(a, mouse.Left, x, y); inside(a).Pal.Open() {
			t.Errorf("%s: a press does not close it", name)
		}
	}
}

func TestPressAroundTheCard(t *testing.T) {
	open := func(t *testing.T) *App {
		t.Helper()
		a, _ := prApp(t)
		inside(a).Desk.Diff().Command("unified")
		th := core.PrThread{
			ID:       "T1",
			Path:     "a.txt",
			Lines:    core.PrLineRange(core.PrHead, 10, 10),
			Comments: []core.PrComment{{Author: "alice", Body: strings.Repeat("words\n\n", 40), Created: time.Time{}}},
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		}
		*coretest.ReviewParts(inside(a).Review).Threads = []*core.PrThread{&th}
		inside(a).Review.OpenCard(&th, "a.txt")
		a.fit()
		return a
	}
	a := open(t)
	b := boxOf(t, a, core.PopupCard)
	cur := a.core.Facts().Cur.Text().Buf.Cur
	before := slices.Clone(b.Rows)
	buttonAt(a, mouse.Left, b.X+2, b.Y+2)
	if inside(a).Review.Card() == nil || a.core.Facts().Cur.Text().Buf.Cur != cur {
		t.Fatalf("a press on the card: card %v, cursor %v", inside(a).Review.Card(), a.core.Facts().Cur.Text().Buf.Cur)
	}
	buttonAt(a, mouse.WheelDown, b.X+2, b.Y+2)
	if inside(a).Review.Card() == nil || slices.Equal(boxOf(t, a, core.PopupCard).Rows, before) {
		t.Error("the wheel on the card does not scroll it")
	}
	l := a.layout()
	if buttonAt(a, mouse.WheelUp, l.rightX+1, l.editY); inside(a).Review.Card() == nil {
		t.Error("the wheel outside the card closes it")
	}
	if buttonAt(a, mouse.Right, l.rightX+1, l.editY); inside(a).Review.Card() != nil {
		t.Error("a right press outside the card does not close it")
	}
}

func TestPressOutsideTheHoverGoesOnToTheText(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond\nthird\nfourth\nfifth\nsixth\nseventh\neighth\n")
	openPointerHover(t, a, "alpha")
	x, y := textCell(a, 7, 2)
	if boxOf(t, a, core.PopupHover).Has(x, y) {
		t.Fatal("the popup covers the last line")
	}
	buttonAt(a, mouse.Left, x, y)
	if inside(a).LspUI.Hover().Open() || a.core.Facts().Cur.Text().Buf.Cur != (core.Pos{Row: 7, Col: 2}) {
		t.Errorf("open %v, cursor %v", inside(a).LspUI.Hover().Open(), a.core.Facts().Cur.Text().Buf.Cur)
	}
}

func TestOnlyALeftPressLeavesTheFindBox(t *testing.T) {
	a := newTestApp(t, "one\ntwo\n")
	keys(a, "/")
	typing := func() bool {
		_, ok := a.popup(core.PopupFind, a.layout())
		return ok
	}
	if !typing() {
		t.Fatal("no find box")
	}
	x, y := textCell(a, 1, 1)
	if buttonAt(a, mouse.Right, x, y); !typing() {
		t.Fatal("a right press closed it")
	}
	if buttonAt(a, mouse.Left, x, y); a.core.Facts().Cur.Text().Buf.Cur.Row != 1 {
		t.Errorf("cursor %v", a.core.Facts().Cur.Text().Buf.Cur)
	}
	if typing() {
		t.Error("a press on the text does not leave it")
	}
}
