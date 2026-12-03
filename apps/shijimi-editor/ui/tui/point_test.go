package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/ctl"
)

// point sends "shj point" to a as the control socket does and fails the test
// when it is refused.
func point(t *testing.T, a *App, path, lines, text string) {
	t.Helper()
	ch := make(chan core.CtlResponse, 1)
	a.Update(core.CtlRequest{Req: ctl.Request{Cmd: "point", Path: path, Line: lines, Text: text}, Reply: ch})
	if r := <-ch; !r.OK {
		t.Fatalf("point %s %s: %+v", path, lines, r)
	}
}

// frameRows is the frame a draws, as plain text rows.
func frameRows(a *App) []string {
	return strings.Split(ansi.Strip(a.render()), "\n")
}

func TestPointDrawsTheBandAndTheBubbleUnderTheLines(t *testing.T) {
	var src strings.Builder
	for i := 1; i <= 100; i++ {
		fmt.Fprintf(&src, "line %d\n", i)
	}
	a := newTestApp(t, src.String())
	point(t, a, a.CurText().Buf.Path, "50-52", "context に s.timeout を付けて Store に渡します")
	rows := frameRows(a)
	last := -1
	for i, r := range rows {
		if strings.Contains(r, "line 50") || strings.Contains(r, "line 51") || strings.Contains(r, "line 52") {
			if !strings.Contains(r, "▌") {
				t.Errorf("no band on %q", r)
			}
			last = i
		}
	}
	if last < 0 || last+3 >= len(rows) {
		t.Fatalf("lines not in view:\n%s", strings.Join(rows, "\n"))
	}
	if !strings.Contains(rows[last+1], "╭─ AI ─") || !strings.Contains(rows[last+2], "context に s.timeout") || !strings.Contains(rows[last+3], " Esc close ─╯") {
		t.Errorf("bubble:\n%s", strings.Join(rows[last:last+4], "\n"))
	}
	// Esc closes the bubble; the band fades with the light.
	keys(a, "esc")
	if strings.Contains(strings.Join(frameRows(a), "\n"), "Esc close") {
		t.Error("the bubble is still there after Esc")
	}
}

func TestPointDrawsOnTheChangedSideOfADiff(t *testing.T) {
	a, file := gitDiffApp(t)
	a.Gd.Split = true
	point(t, a, file, "4", "x を足した")
	rows := frameRows(a)
	at := -1
	for i, r := range rows {
		if strings.Contains(r, "▌") {
			at = i
		}
	}
	if at < 0 || at+1 >= len(rows) || !strings.Contains(rows[at], "x") {
		t.Fatalf("no band:\n%s", strings.Join(rows, "\n"))
	}
	g := a.dvGeom(a.layout())
	bubble := rows[at+1]
	if before, _, ok := strings.Cut(bubble, "╭"); !ok || ansi.StringWidth(before) != g.RightX {
		t.Errorf("the bubble is not on the changed side (x=%d):\n%s", g.RightX, strings.Join(rows, "\n"))
	}
}

func TestPointBubbleSendsNoControlSequence(t *testing.T) {
	a := newTestApp(t, "a\nb\nc\n")
	point(t, a, a.CurText().Buf.Path, "2", "hello \x1bP$qm\x1b\\ world")
	if frame := a.render(); strings.Contains(frame, "\x1bP") {
		t.Errorf("the DCS of the text reached the frame: %q", frame)
	}
}
