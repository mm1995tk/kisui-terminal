package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
)

// What answers a question is in the row above it, also on a narrow screen, and a
// press on an answer gives it.
func TestAnswersOfAQuestion(t *testing.T) {
	for _, w := range []int{120, 40} {
		a := newTestApp(t, "one\n")
		a.w = w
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
		pressAt(a, x-1, y) // between the two
		if !inside(a).Ask.Asking() {
			t.Fatal("answered by a press beside the answers")
		}
		if pressAt(a, x, y); inside(a).Ask.Asking() || a.core.Facts().Cur.Text() == nil {
			t.Fatalf("a press on n: asked %v, file %v", inside(a).Ask.Current(), a.core.Facts().Cur.Text())
		}
		if strings.Contains(ansi.Strip(a.render()), "Keep editing") {
			t.Error("the answers stay")
		}
		a.core.Closing().Close(false)
		x, y = at("y Discard and close")
		if pressAt(a, x+len("y Discard"), y); inside(a).Ask.Asking() || a.core.Facts().Cur.Text() != nil {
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
	if pressAt(a, b.X+n, b.Y); !inside(a).Pal.Open() {
		t.Error("the press went to the palette")
	}
	if len(a.core.Popups(a.room(a.layout()))) != 1 {
		t.Error("the question is still open")
	}
}
