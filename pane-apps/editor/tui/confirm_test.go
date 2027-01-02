package tui_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// What answers a question is in the row above it, also on a narrow screen, and a
// press on an answer gives it.
func TestAnswersOfAQuestion(t *testing.T) {
	for _, w := range []int{120, 40} {
		a := newTestApp(t, "one\n")
		a.Update(tea.WindowSizeMsg{Width: w, Height: 30})
		a.core.Facts().Cur.Text().Buf.Insert("x")
		at := func(answer string) (x, y int) {
			rows := strings.Split(ansi.Strip(a.render()), "\n")
			y = len(rows) - 2
			i := strings.Index(rows[y], answer)
			if i < 0 {
				t.Fatalf("%d cells wide: no %q in %q", w, answer, rows[y])
			}
			return ansi.StringWidth(rows[y][:i]), y
		}
		a.core.Closing().Close(false)
		x, y := at("n Keep editing")
		a.press(x-1, y) // between the two
		if !inside(a).Ask.Asking() {
			t.Fatal("answered by a press beside the answers")
		}
		if a.press(x, y); inside(a).Ask.Asking() || a.core.Facts().Cur.Text() == nil {
			t.Fatalf("a press on n: asked %v, file %v", inside(a).Ask.Current(), a.core.Facts().Cur.Text())
		}
		if strings.Contains(ansi.Strip(a.render()), "Keep editing") {
			t.Error("the answers stay")
		}
		a.core.Closing().Close(false)
		x, y = at("y Discard and close")
		if a.press(x+len("y Discard"), y); inside(a).Ask.Asking() || a.core.Facts().Cur.Text() != nil {
			t.Errorf("a press on y: asked %v, file %v", inside(a).Ask.Current(), a.core.Facts().Cur.Text())
		}
	}
}

// The answers are pressed also while something else that takes the mouse is open.
func TestAnswerOverThePalette(t *testing.T) {
	a := newTestApp(t, "one\n")
	a.core.Facts().Cur.Text().Buf.Insert("x")
	inside(a).Pal.Show(*inside(a).Root, "")
	a.core.Leaving().AskQuit()
	b := boxOf(t, a, core.PopupConfirm)
	n := strings.Index(ansi.Strip(b.Rows[0]), "n Keep")
	if a.press(b.X+n, b.Y); !inside(a).Pal.Open() {
		t.Error("the press went to the palette")
	}
	if _, asked := popupOf(a, core.PopupConfirm); asked || len(a.core.Popups(a.room())) != 1 {
		t.Error("the question is still open")
	}
}
