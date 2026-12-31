package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/draw"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mouse"
)

// The base and the head commit of a pull request number their lines apart,
// and the diff shows both. These tests are about each side of the screen
// using its own numbers: the marks, a click on one, the thread and the card
// of the cursor line, and a comment written with the cursor on the left.

// sideApp is a pull request whose a.txt has two lines added after line 4 and
// base line 10 (linej) changed, so the two sides number their lines
// differently, shown side by side. It has a thread on head line 9 (lineg,
// base line 7), one on base line 10 (linej, deleted) and one on base line 8
// (lineh, unchanged; head line 10).
func sideApp(t *testing.T) *App {
	t.Helper()
	a, _ := prAppWith(t, func(lines []string) []string {
		lines[9] = "changed"
		return slices.Insert(lines, 4, "new1", "new2")
	})
	inside(a).Desk.Diff().Command("split")
	a.core.DiffSides().DiffFor(a.core.Facts().Cur.Text())
	cm := func(s string) []core.PrComment {
		return []core.PrComment{{Author: "rev", Body: s, Created: time.Time{}}}
	}
	*coretest.ReviewParts(inside(a).Review).Threads = []*core.PrThread{
		{
			ID:       "R9",
			Path:     "a.txt",
			Lines:    core.PrLineRange(core.PrHead, 0, 9),
			Comments: cm("right"),
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
		{
			ID:       "L10",
			Path:     "a.txt",
			Lines:    core.PrLineRange(core.PrBase, 0, 10),
			Comments: cm("deleted"),
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
		{
			ID:       "L8",
			Path:     "a.txt",
			Lines:    core.PrLineRange(core.PrBase, 0, 8),
			Comments: cm("base"),
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
	}
	return a
}

// markedLines returns the text of the lines that have a ● in rows, the cells
// [from, to) of each drawn row.
func markedLines(rows []string, from, to int) []string {
	var out []string
	for _, r := range rows {
		if s := ansi.Cut(ansi.Strip(r), from, to); strings.Contains(s, "●") {
			out = append(out, strings.Join(strings.Fields(strings.ReplaceAll(s, "●", " ")), " "))
		}
	}
	return out
}

// Each side of the diff shows the marks of its own threads on its own line
// numbers: a thread on the head commit is not marked on the base line that
// happens to have the same number.
func TestCommentMarksPerSide(t *testing.T) {
	a := sideApp(t)
	tb := a.core.Facts().Cur.Text()
	l := a.layout()
	g := a.dvGeom(l)
	rows := a.renderText(tb, l)
	if got, want := markedLines(rows, 0, g.LeftW), []string{"8 lineh", "10 linej"}; !slices.Equal(got, want) {
		t.Errorf("marks on the left side = %q, want %q", got, want)
	}
	if got, want := markedLines(rows, g.RightX-l.rightX, g.RightX-l.rightX+g.RightW), []string{"9 lineg"}; !slices.Equal(got, want) {
		t.Errorf("marks on the right side = %q, want %q", got, want)
	}

	// unified: the deleted line of the base keeps its mark (base line 10),
	// and an unchanged line has the marks of both sides (lineh is base line
	// 8, shown under its number in the file, 10)
	inside(a).Desk.Diff().Command("unified")
	g = a.dvGeom(l)
	rows = a.renderText(tb, l)
	if got, want := markedLines(rows, 0, g.RightW), []string{"9 lineg", "10 lineh", "10 linej"}; !slices.Equal(got, want) {
		t.Errorf("marks of the unified diff = %q, want %q", got, want)
	}
}

// Space v t opens the thread of the line the cursor is on, on the side the
// cursor is on.
func TestOpenThreadOnCursorSide(t *testing.T) {
	a := sideApp(t)
	tb := a.core.Facts().Cur.Text()
	tb.Buf.SetCursor(8, 0, false) // head line 9
	coretest.SpaceMode(a.core, "v", "t")
	if inside(a).Review.Card() == nil || inside(a).Review.Card().Thread().ID != "R9" {
		t.Fatalf("right line 9: card = %+v", inside(a).Review.Card())
	}
	// right line 10 has no thread (the thread of base line 10 is not here): the list
	tb.Buf.SetCursor(9, 0, false)
	inside(a).Review.CloseCard()
	coretest.SpaceMode(a.core, "v", "t")
	if inside(a).Review.Card() != nil {
		t.Errorf("right line 10 opened %s", inside(a).Review.Card().Thread().ID)
	}
	keys(a, "esc")
	keys(a, "space", "w", "h")
	lt := a.core.Facts().Of(tb).Left
	if lt == nil {
		t.Fatal("no left side")
	}
	for line, id := range map[int]string{10: "L10", 8: "L8"} {
		lt.Buf.SetCursor(line-1, 0, false)
		inside(a).Review.CloseCard()
		coretest.SpaceMode(a.core, "v", "t")
		if inside(a).Review.Card() == nil || inside(a).Review.Card().Thread().ID != id {
			t.Errorf("left line %d: card = %+v, want %s", line, inside(a).Review.Card(), id)
		}
	}
	// left line 9 has no thread (the thread of head line 9 is not here): the list
	lt.Buf.SetCursor(8, 0, false)
	inside(a).Review.CloseCard()
	coretest.SpaceMode(a.core, "v", "t")
	if inside(a).Review.Card() != nil {
		t.Errorf("left line 9 opened %s", inside(a).Review.Card().Thread().ID)
	}
	keys(a, "esc")

	// unified: the row of an unchanged line shows the threads of both sides
	keys(a, "space", "w", "l")
	inside(a).Desk.Diff().Command("unified")
	a.core.DiffSides().DiffFor(tb)
	tb.Buf.SetCursor(9, 0, false) // lineh: head line 10, base line 8
	inside(a).Review.CloseCard()
	coretest.SpaceMode(a.core, "v", "t")
	if inside(a).Review.Card() == nil || inside(a).Review.Card().Thread().ID != "L8" {
		t.Errorf("unified, lineh: card = %+v, want L8", inside(a).Review.Card())
	}
}

// A click on a ● opens the thread of that side.
func TestMarkerClickPerSide(t *testing.T) {
	a := sideApp(t)
	tb := a.core.Facts().Cur.Text()
	l := a.layout()
	g := a.dvGeom(l)
	dv := a.core.DiffSides().DiffFor(tb)
	press := func(x, y int) {
		inside(a).Review.CloseCard()
		a.HandleMouse(a.locate(x, y, mouse.Event{
			Action: mouse.Press,
			Button: mouse.Left,
			Region: 0,
			Row:    0,
			Col:    0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
			Clicks: 0,
		}))
	}
	rowY := func(row func(line int) int, line int) int { return g.Top + row(line-1) - dv.Start(tb.Buf.ScrollRow) }
	for line, id := range map[int]string{10: "L10", 8: "L8"} {
		press(l.rightX, rowY(dv.OldRow, line))
		if inside(a).Review.Card() == nil || inside(a).Review.Card().Thread().ID != id {
			t.Errorf("click on the ● of left line %d: card = %+v, want %s", line, inside(a).Review.Card(), id)
		}
	}
	press(l.rightX, rowY(dv.OldRow, 9))
	if inside(a).Review.Card() != nil {
		t.Errorf("click on left line 9 opened %s", inside(a).Review.Card().Thread().ID)
	}
	press(g.RightX, rowY(dv.NewRow, 9))
	if inside(a).Review.Card() == nil || inside(a).Review.Card().Thread().ID != "R9" {
		t.Errorf("click on the ● of right line 9: card = %+v", inside(a).Review.Card())
	}
	press(g.RightX, rowY(dv.NewRow, 10))
	if inside(a).Review.Card() != nil {
		t.Errorf("click on right line 10 opened %s", inside(a).Review.Card().Thread().ID)
	}
}

// The card of a thread hangs under the cursor when the cursor is on the
// thread's line on its side, not when it is on the line of the other side
// that has the same number.
func TestCardHangsOnItsSide(t *testing.T) {
	a := sideApp(t)
	tb := a.core.Facts().Cur.Text()
	l := a.layout()
	left10 := (*coretest.ReviewParts(inside(a).Review).Threads)[1]
	boxAt := func() (x, y int) {
		b := boxOf(t, a, core.PopupCard)
		return b.X, b.Y
	}
	// the cursor on right line 10: the card of the thread of left line 10 is not hung there
	tb.Buf.SetCursor(9, 0, false)
	inside(a).Review.OpenCard(left10, "a.txt")
	if inside(a).Panes.Texts.OnThread(tb, left10) {
		t.Error("the cursor on right line 10 counts as on the thread of left line 10")
	}
	rows := boxOf(t, a, core.PopupCard).Rows
	wx, wy := draw.PopupPos(l.editArea(), a.w, l.rightX, l.editY, rows)
	if x, y := boxAt(); x != wx || y != wy {
		t.Errorf("card of left line 10 with the cursor on right line 10 is at %d,%d; want the corner %d,%d", x, y, wx, wy)
	}
	// the cursor on left line 10: under the cursor
	inside(a).Review.CloseCard()
	keys(a, "space", "w", "h")
	lt := a.core.Facts().Of(tb).Left
	if lt == nil {
		t.Fatal("no left side")
	}
	lt.Buf.SetCursor(9, 0, false)
	coretest.SpaceMode(a.core, "v", "t")
	if inside(a).Review.Card() == nil || inside(a).Review.Card().Thread() != left10 {
		t.Fatalf("card = %+v", inside(a).Review.Card())
	}
	cx, cy := a.cursorScreen(tb, l)
	rows = boxOf(t, a, core.PopupCard).Rows
	wx, wy = draw.PopupPos(l.editArea(), a.w, max(cx-4, l.rightX), cy, rows)
	if x, y := boxAt(); x != wx || y != wy || !inside(a).Panes.Texts.OnThread(tb, left10) {
		t.Errorf("card of left line 10 with the cursor on it is at %d,%d; want under the cursor, %d,%d", x, y, wx, wy)
	}
	if dv := a.core.DiffSides().DiffFor(tb); cy != a.dvGeom(l).Top+dv.OldRow(9)-dv.Start(tb.Buf.ScrollRow) {
		t.Errorf("the cursor is drawn on row %d, not on the row of left line 10", cy)
	}
}

// Space v c with the cursor on the left side comments on the line of the
// base the cursor is on, not on the line the right side's cursor was left on.
func TestCommentFromLeftSide(t *testing.T) {
	a := sideApp(t)
	*coretest.ReviewParts(inside(a).Review).Threads = nil
	tb := a.core.Facts().Cur.Text()
	tb.Buf.SetCursor(0, 0, false) // head line 1, outside the hunks
	keys(a, "space", "w", "h")
	lt := a.core.Facts().Of(tb).Left
	if lt == nil {
		t.Fatal("no left side")
	}
	// base line 16 is outside the hunks
	lt.Buf.SetCursor(15, 0, false)
	coretest.SpaceMode(a.core, "v", "c")
	if inside(a).Review.Composer() != nil || !inside(a).Status.Bad() {
		t.Fatalf("comment outside the hunk was accepted (%s)", inside(a).Status.Msg())
	}
	lt.Buf.SetCursor(9, 0, false) // base line 10, linej (deleted)
	keys(a, "space", "v", "c")
	if inside(a).Review.Composer() == nil {
		t.Fatalf("no editor: %s", inside(a).Status.Msg())
	}
	if title := inside(a).Review.Composer().Title().String(); !strings.Contains(title, "a.txt (左) の 10 行目") {
		t.Errorf("title = %q", title)
	}
	// a suggestion replaces lines of the file: none on the base, and not
	// one made of line 10 of the file
	a.core.Reviews().HandleComposerKey(core.Key{
		Code:        's',
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if v := inside(a).Review.Composer().Input().Value(); v != "" {
		t.Errorf("suggestion block on a line of the base: %q", v)
	}
	inside(a).Review.Composer().Input().SetValue("なぜ消しますか")
	a.core.Reviews().HandleComposerKey(core.Key{
		Code:        KeyEnter,
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if inside(a).Review.Composer() != nil || len(*coretest.ReviewParts(inside(a).Review).Pending) != 1 {
		t.Fatal("comment not added")
	}
	th := (*coretest.ReviewParts(inside(a).Review).Pending)[0]
	if th.Path != "a.txt" || th.Lines != core.PrLineRange(core.PrBase, 0, 10) || th.Comments[0].Body != "なぜ消しますか" {
		t.Errorf("thread = %+v", th)
	}
	l := a.layout()
	g := a.dvGeom(l)
	rows := a.renderText(tb, l)
	if got, want := markedLines(rows, 0, g.LeftW), []string{"10 linej"}; !slices.Equal(got, want) {
		t.Errorf("marks on the left side = %q, want %q", got, want)
	}
	if got := markedLines(rows, g.RightX-l.rightX, g.RightX-l.rightX+g.RightW); len(got) != 0 {
		t.Errorf("marks on the right side = %q, want none", got)
	}
	// its card names the side, and editing it offers no suggestion either
	coretest.SpaceMode(a.core, "v", "t")
	if inside(a).Review.Card() == nil || inside(a).Review.Card().Thread() != th {
		t.Fatalf("card = %+v", inside(a).Review.Card())
	}
	if s := ansi.Strip(a.render()); !strings.Contains(s, "左 10 行目") {
		t.Error("the card does not say it is on left line 10")
	}

	// selected lines of the base: a range of the base
	inside(a).Review.CloseCard()
	anchor := core.Pos{Row: 8, Col: 0}
	lt.Buf.Anchor, lt.Buf.Cur = &anchor, core.Pos{Row: 11, Col: 0} // lines 9..11, as Helix x selects them
	coretest.SpaceMode(a.core, "v", "c")
	if inside(a).Review.Composer() == nil {
		t.Fatalf("no editor for a range: %s", inside(a).Status.Msg())
	}
	inside(a).Review.Composer().Input().SetValue("range")
	a.core.Reviews().HandleComposerKey(core.Key{
		Code:        KeyEnter,
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if n := len(*coretest.ReviewParts(inside(a).Review).Pending); n != 2 || (*coretest.ReviewParts(inside(a).Review).Pending)[1].Lines != core.PrLineRange(core.PrBase, 9, 11) {
		t.Errorf("pending = %d, last on %+v", n, (*coretest.ReviewParts(inside(a).Review).Pending)[n-1].Lines)
	}
}
