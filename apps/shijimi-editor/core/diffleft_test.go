package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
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
