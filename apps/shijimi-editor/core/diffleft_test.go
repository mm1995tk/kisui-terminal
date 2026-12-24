package core

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/jumplist"
)

// shortenedApp is diff mode on a.txt, of which the working tree has kept the
// first two of the lines "line 1" to "line 9" that HEAD has, with the cursor on
// the last line of the left side.
func shortenedApp(t *testing.T) (a *Core, right, left *Tab) {
	t.Helper()
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	gitIn(t, dir, "init", "-q", "-b", "main")
	os.WriteFile(file, []byte("line 1\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7\nline 8\nline 9\n"), 0o644)
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	os.WriteFile(file, []byte("line 1\nline 2\n"), 0o644)
	a = newCoreAt(dir, file)
	resized(a, 120, 40)
	settle(a, a.OpenDiff(BaseHead))
	a.Focus = FocusEditor
	if !a.SetDiffSide(true) {
		t.Fatal("setup: no left side")
	}
	right = a.CurText()
	left = a.DiffLeft(right)
	left.Buf.Cur = buffer.Pos{Row: 8, Col: 0}
	return a, right, left
}

// The lines typed at the bottom act on the side of the diff the cursor is on:
// here the left one, which has lines that the file does not.
func TestBottomLineOnTheLeftSide(t *testing.T) {
	for _, c := range []struct {
		what string
		open func(a *Core)
		text string
		want buffer.Pos
	}{
		{
			what: "search",
			open: func(a *Core) { pressKeys(a, "/") },
			text: "line 4",
			want: buffer.Pos{Row: 3, Col: 6},
		},
		{
			what: "search from the command palette",
			open: func(a *Core) { a.openCmdLine("/") },
			text: "line 4",
			want: buffer.Pos{Row: 3, Col: 6},
		},
		{
			what: "search backwards",
			open: func(a *Core) { pressKeys(a, "?") },
			text: "line 4",
			want: buffer.Pos{Row: 3, Col: 6},
		},
		{
			what: "Go to line",
			open: func(a *Core) { a.openCmdLine("#") },
			text: "6",
			want: buffer.Pos{Row: 5, Col: 0},
		},
	} {
		a, right, left := shortenedApp(t)
		c.open(a)
		if !a.Cmd.Open {
			t.Fatalf("%s: no line opened", c.what)
		}
		pressKeys(a, strings.Split(c.text, "")...)
		pressKeys(a, "enter")
		if left.Buf.Cur != c.want {
			t.Errorf("%s: the cursor of the left side is at %+v, want %+v", c.what, left.Buf.Cur, c.want)
		}
		if right.Buf.Cur != (buffer.Pos{Row: 0, Col: 0}) {
			t.Errorf("%s: the cursor of the file moved to %+v", c.what, right.Buf.Cur)
		}
	}
}

// The text may get shorter while a search is typed: the search starts inside
// what is left, also when it finds nothing.
func TestSearchInATextGotShorter(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\nthree\nfour\n")
	b := a.CurText().Buf
	b.Cur = buffer.Pos{Row: 3, Col: 2}
	pressKeys(a, "/", "z")
	b.Lines = b.Lines[:1]
	b.Cur = b.ClampPos(b.Cur)
	pressKeys(a, "enter", "x", "y")
	if got := a.Helix.Register; got != "one" {
		t.Errorf("x y after the search copied %q", got)
	}
}

// A key acts on the side of the diff that the cursor is on; a command
// line acts on the file.
func TestWhichSideACommandActsOn(t *testing.T) {
	a, right, left := shortenedApp(t)
	left.Buf.Cur = buffer.Pos{Row: 2, Col: 0}
	pressKeys(a, "j")
	if left.Buf.Cur.Row != 3 || right.Buf.Cur != (buffer.Pos{Row: 0, Col: 0}) {
		t.Errorf("j: left at %+v, the file at %+v", left.Buf.Cur, right.Buf.Cur)
	}
	a.ExecCommand("2")
	if left.Buf.Cur.Row != 3 || right.Buf.Cur.Row != 1 {
		t.Errorf(":2: left at %+v, the file at %+v", left.Buf.Cur, right.Buf.Cur)
	}
}

// Moving to a mark from the left side of a diff shows the mark from the first
// column, and Ctrl+O goes back to the line the cursor was on there.
func TestMarkFromTheLeftSide(t *testing.T) {
	a, right, left := shortenedApp(t)
	markCall(t, a, "add", right.Path(), "2", "look")
	left.Buf.Cur = buffer.Pos{Row: 6, Col: 0}
	right.Buf.ScrollCol = 3 // the two sides scroll sideways together
	pressKeys(a, "]", "m")
	if a.Gd.Left || right.Buf.Cur.Row != 1 || right.Buf.ScrollCol != 0 {
		t.Errorf("at the mark: left side %v, row %d, scrolled %d columns", a.Gd.Left, right.Buf.Cur.Row, right.Buf.ScrollCol)
	}
	if to := a.jumps.Move(-1, cursorLoc(right)); len(to) != 1 || to[0].(jumplist.Show).To.Row != 6 {
		t.Errorf("the way back: %+v", to)
	}
}

// twoShortened is diff mode on b.txt, with a.txt open before it. Of the 40 lines
// that HEAD has in a.txt, b.txt and c.txt, the working tree has lost the first
// 10.
func twoShortened(t *testing.T) *Core {
	t.Helper()
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	var lines []string
	for i := range 40 {
		lines = append(lines, "line "+strconv.Itoa(i)+"\n")
	}
	files := []string{"a.txt", "b.txt", "c.txt"}
	for _, f := range files {
		os.WriteFile(filepath.Join(dir, f), []byte(strings.Join(lines, "")), 0o644)
	}
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	for _, f := range files {
		os.WriteFile(filepath.Join(dir, f), []byte(strings.Join(lines[10:], "")), 0o644)
	}
	a := newCoreAt(dir, filepath.Join(dir, "a.txt"))
	a.Focus = FocusEditor
	resized(a, 120, 40)
	a.Apply(func() []Effect { a.OpenFile(filepath.Join(dir, "b.txt")); return nil })
	settle(a, a.OpenDiff(BaseHead))
	a.DiffFor(a.CurText()) // as drawing does
	return a
}

// Ctrl+O from the left side goes back to the line of the left side of the other
// file, also when its diff is out of date because HEAD has moved since.
func TestJumpBackToTheLeftSideAfterACommit(t *testing.T) {
	a := twoShortened(t)
	if !a.SetDiffSide(true) {
		t.Fatal("setup: no left side")
	}
	a.sideTab().Buf.Cur = buffer.Pos{Row: 25, Col: 0}
	pressKeys(a, "g", "a")
	gitIn(t, a.Root, "commit", "-q", "-m", "c", "c.txt")
	settle(a, a.OpenDiff(BaseHead))
	a.SetDiffSide(true)
	if a.Cur().Title() != "a.txt" || a.sideTab() == a.Cur() {
		t.Fatalf("setup: %s, left side %v", a.Cur().Title(), a.sideTab() != a.Cur())
	}
	ctrlO(a)
	if l := a.sideTab(); a.Cur().Title() != "b.txt" || l.leftOf == nil || l.Buf.Cur.Row != 25 {
		t.Errorf("back in %s, left side %v, row %d", a.Cur().Title(), l.leftOf != nil, l.Buf.Cur.Row)
	}
}

// In a file whose left side the cursor has not been on, the line remembered is
// one of the file: the left side shows the line beside it.
func TestJumpBackToAFileOnlySeenOnTheRight(t *testing.T) {
	a := twoShortened(t)
	a.CurText().Buf.Cur = buffer.Pos{Row: 5, Col: 0}
	pressKeys(a, "g", "a")
	if !a.SetDiffSide(true) {
		t.Fatal("setup: no left side")
	}
	ctrlO(a)
	a.DiffFor(a.CurText()) // as drawing does
	if a.Cur().Title() != "b.txt" || a.Cur().Buf.Cur.Row != 5 || a.sideTab().Buf.Cur.Row != 15 {
		t.Errorf("back in %s, row %d, left side at %d", a.Cur().Title(), a.Cur().Buf.Cur.Row, a.sideTab().Buf.Cur.Row)
	}
}
