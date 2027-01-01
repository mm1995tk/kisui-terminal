package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
)

// point sends "shj point" to a as the control socket does and fails the test
// when it is refused.
func point(t *testing.T, a *App, path, lines, text string) {
	t.Helper()
	ch := make(chan core.CtlAnswer, 1)
	a.Update(core.CtlCall{Req: core.CtlRequest{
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
	point(t, a, a.core.Facts().Cur.Text().Buf.Path, "50-52", "context に s.timeout を付けて Store に渡します")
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
	inside(a).Desk.Diff().Command("split")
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
	point(t, a, a.core.Facts().Cur.Text().Buf.Path, "2", "hello \x1bP$qm\x1b\\ world")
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
	inside(a).Regions.SetFocus(core.FocusEditor)
	path := a.core.Facts().Cur.Text().Buf.Path
	ch := make(chan core.CtlAnswer, 1)
	a.Update(core.CtlCall{Req: core.CtlRequest{Cmd: "tour", Stops: []core.TourStop{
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
	inside(a).Regions.SetFocus(core.FocusEditor)
	path := a.core.Facts().Cur.Text().Buf.Path
	ch := make(chan core.CtlAnswer, 1)
	a.Update(core.CtlCall{Req: core.CtlRequest{
		Cmd:   "tour",
		Stops: []core.TourStop{{Path: path, Line: "5", Text: ""}, {Path: path, Line: "9", Text: ""}},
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

// numbered is n lines, "line 1" to "line n".
func numbered(n int) string {
	var sb strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&sb, "line %d\n", i)
	}
	return sb.String()
}

// rowWith is the first of rows that has s, or -1.
func rowWith(rows []string, s string) int {
	return slices.IndexFunc(rows, func(r string) bool { return strings.Contains(r, s) })
}

// The bubble hides no line: the one after the lines pointed at comes under it.
func TestPointBubbleLeavesTheLinesInView(t *testing.T) {
	for _, c := range []struct {
		name  string
		lines string
		last  int
	}{
		{name: "in the middle", lines: "50-52", last: 52},
		{name: "at the top", lines: "1", last: 1},
		{name: "near the end", lines: "98", last: 98},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := newTestApp(t, strings.TrimSuffix(numbered(100), "\n"))
			point(t, a, a.core.Facts().Cur.Text().Buf.Path, c.lines, "the words")
			rows := frameRows(a)
			at := rowWith(rows, "╭─ AI ─")
			if at < 1 || at+3 >= len(rows) || !strings.Contains(rows[at-1], fmt.Sprintf("line %d ", c.last)) ||
				!strings.Contains(rows[at+2], "╰") {
				t.Fatalf("bubble:\n%s", strings.Join(rows, "\n"))
			}
			if c.last < 98 && !strings.Contains(rows[at+3], fmt.Sprintf("line %d ", c.last+1)) {
				t.Errorf("the line after is hidden:\n%s", strings.Join(rows, "\n"))
			}
			keys(a, "esc") // the room goes with the bubble
			rows = frameRows(a)
			if at := rowWith(rows, fmt.Sprintf("line %d ", c.last)); !strings.Contains(rows[at+1], fmt.Sprintf("line %d ", c.last+1)) {
				t.Errorf("after Esc:\n%s", strings.Join(rows, "\n"))
			}
		})
	}
}

// The last line of the file still comes into view under a bubble.
func TestScrollToTheEndUnderABubble(t *testing.T) {
	a := newTestApp(t, strings.TrimSuffix(numbered(100), "\n"))
	point(t, a, a.core.Facts().Cur.Text().Buf.Path, "98", "the words")
	a.core.Scroll().Wheel(100)
	rows := frameRows(a)
	at := rowWith(rows, "╰")
	if at < 0 || !strings.Contains(rows[at+1], "line 99 ") || !strings.Contains(rows[at+2], "line 100 ") {
		t.Errorf("the end of the file:\n%s", strings.Join(rows, "\n"))
	}
}

// Lines and a bubble higher than the pane: the bubble stays at the bottom, so
// that its keys are in view, until its room is scrolled to.
func TestPointBubbleOfLinesHigherThanThePane(t *testing.T) {
	a := newTestApp(t, numbered(200))
	point(t, a, a.core.Facts().Cur.Text().Buf.Path, "50-120", "the words")
	rows := frameRows(a)
	if rowWith(rows, "line 50 ") < 0 || rowWith(rows, "Esc close") < 0 {
		t.Fatalf("at first:\n%s", strings.Join(rows, "\n"))
	}
	a.core.Facts().Cur.Text().Buf.ScrollRow = 115
	rows = frameRows(a)
	at := rowWith(rows, "╭─ AI ─")
	if at < 1 || !strings.Contains(rows[at-1], "line 120 ") || !strings.Contains(rows[at+3], "line 121 ") {
		t.Errorf("scrolled to its room:\n%s", strings.Join(rows, "\n"))
	}
	a.core.Facts().Cur.Text().Buf.ScrollRow = 120 // past the lines
	if rows = frameRows(a); rowWith(rows, "╭─ AI ─") >= 0 {
		t.Errorf("scrolled past:\n%s", strings.Join(rows, "\n"))
	}
}

// In a diff the bubble hides no line of either side.
func TestPointBubbleLeavesTheLinesOfADiff(t *testing.T) {
	for _, split := range []bool{true, false} {
		a, file := gitDiffApp(t)
		*coretest.DiffParts(inside(a).Desk.Diff()).Split = split
		frameRows(a)
		dv := a.core.DiffSides().DiffFor(a.core.Facts().Cur.Text())
		before := len(dv.Rows())
		point(t, a, file, "2", "the words")
		rows := frameRows(a)
		at := rowWith(rows, "╭─ AI ─")
		if at < 0 {
			t.Fatalf("no bubble (split %v):\n%s", split, strings.Join(rows, "\n"))
		}
		dv = a.core.DiffSides().DiffFor(a.core.Facts().Cur.Text())
		if len(dv.Rows()) != before+3 {
			t.Errorf("split %v: %d rows, %d without the bubble", split, len(dv.Rows()), before)
		}
		for i := range 3 { // the rows under the bubble are the room, not lines
			if r := dv.Rows()[dv.NewRow(1)+1+i]; !r.Bubble || r.New >= 0 || r.Old >= 0 {
				t.Errorf("split %v: row %d under the line = %+v", split, i, r)
			}
		}
		if g := a.dvGeom(a.layout()); at != g.Top+dv.NewRow(1)+1-dv.Start(a.core.Facts().Cur.Text().Buf.ScrollRow) {
			t.Errorf("split %v: the bubble is not in its room:\n%s", split, strings.Join(rows, "\n"))
		}
		keys(a, "esc")
		frameRows(a)
		if n := len(a.core.DiffSides().DiffFor(a.core.Facts().Cur.Text()).Rows()); n != before {
			t.Errorf("split %v: %d rows after Esc, want %d", split, n, before)
		}
	}
}
