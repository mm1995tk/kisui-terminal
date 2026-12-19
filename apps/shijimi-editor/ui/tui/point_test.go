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
	a.Update(core.CtlRequest{Req: ctl.Request{
		Cmd:   "point",
		Path:  path,
		Line:  lines,
		Text:  text,
		Op:    "",
		Stops: nil,
	}, Reply: ch})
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
	point(t, a, a.core.CurText().Buf.Path, "50-52", "context に s.timeout を付けて Store に渡します")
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
	a.core.Gd.Split = true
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
	point(t, a, a.core.CurText().Buf.Path, "2", "hello \x1bP$qm\x1b\\ world")
	if frame := a.render(); strings.Contains(frame, "\x1bP") {
		t.Errorf("the DCS of the text reached the frame: %q", frame)
	}
}

func TestTourDrawsItsBubbleAndTheStatusLine(t *testing.T) {
	var src strings.Builder
	for i := 1; i <= 100; i++ {
		fmt.Fprintf(&src, "line %d\n", i)
	}
	a := newTestApp(t, src.String())
	a.core.Focus = core.FocusEditor
	path := a.core.CurText().Buf.Path
	ch := make(chan core.CtlResponse, 1)
	a.Update(core.CtlRequest{Req: ctl.Request{Cmd: "tour", Stops: []ctl.TourStop{
		{Path: path, Line: "10", Text: "first \x1bP$qm\x1b\\ stop"},
		{Path: path, Line: "35-37", Text: "リクエストの context に s.timeout を付けて"},
	},
		Op:   "",
		Path: "",
		Line: "",
		Text: "",
	}, Reply: ch})
	if r := <-ch; !r.OK {
		t.Fatalf("tour: %+v", r)
	}
	if frame := a.render(); strings.Contains(frame, "\x1bP") {
		t.Errorf("the DCS of the text reached the frame: %q", frame)
	}
	keys(a, "n")
	rows := frameRows(a)
	frame := strings.Join(rows, "\n")
	last := -1
	for i, r := range rows {
		if strings.Contains(r, "line 37") {
			last = i
		}
	}
	if last < 0 || last+3 >= len(rows) {
		t.Fatalf("lines not in view:\n%s", frame)
	}
	if !strings.Contains(rows[last+1], "╭─ Tour 2/2 ─") || !strings.Contains(rows[last+3], " p prev  q end ─╯") || strings.Contains(rows[last+3], "n next") {
		t.Errorf("bubble:\n%s", strings.Join(rows[last:last+4], "\n"))
	}
	status := rows[len(rows)-1]
	if !strings.Contains(status, " NOR  TOUR 2/2 ") {
		t.Errorf("status line: %q", status)
	}
	// Esc closes the bubble; the status line keeps the tour and the lines stay lit.
	keys(a, "esc")
	rows = frameRows(a)
	if strings.Contains(strings.Join(rows, "\n"), "q end") || !strings.Contains(rows[len(rows)-1], "TOUR 2/2") || !strings.Contains(rows[last], "▌") {
		t.Errorf("after Esc:\n%s", strings.Join(rows, "\n"))
	}
	keys(a, "q")
	if strings.Contains(strings.Join(frameRows(a), "\n"), "TOUR") {
		t.Error("the tour is still on the status line after q")
	}
}

func TestTourStopWithoutTextDrawsTheHeadingAndKeys(t *testing.T) {
	var src strings.Builder
	for i := 1; i <= 30; i++ {
		fmt.Fprintf(&src, "line %d\n", i)
	}
	a := newTestApp(t, src.String())
	a.core.Focus = core.FocusEditor
	path := a.core.CurText().Buf.Path
	ch := make(chan core.CtlResponse, 1)
	a.Update(core.CtlRequest{Req: ctl.Request{
		Cmd:   "tour",
		Stops: []ctl.TourStop{{Path: path, Line: "5", Text: ""}, {Path: path, Line: "9", Text: ""}},
		Op:    "",
		Path:  "",
		Line:  "",
		Text:  "",
	}, Reply: ch})
	if r := <-ch; !r.OK {
		t.Fatalf("tour: %+v", r)
	}
	rows := frameRows(a)
	for i, r := range rows {
		if strings.Contains(r, "line 5 ") || strings.HasSuffix(strings.TrimRight(r, " "), "line 5") {
			if i+2 >= len(rows) || !strings.Contains(rows[i+1], "╭─ Tour 1/2 ─") || !strings.Contains(rows[i+2], " n next  q end ─╯") {
				t.Errorf("bubble:\n%s", strings.Join(rows[i:min(i+3, len(rows))], "\n"))
			}
			return
		}
	}
	t.Fatalf("line 5 not in view:\n%s", strings.Join(rows, "\n"))
}
