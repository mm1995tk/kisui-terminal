package state_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// shortenedApp is diff mode on a.txt, of which the working tree has kept the
// first two of the lines "line 1" to "line 9" that HEAD has, with the cursor on
// the last line of the left side.
func shortenedApp(t *testing.T) (a *editor, right, left *desk.Tab) {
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
	settle(a, a.Diffs().Open(gitdiff.BaseHead))
	inside(a).Regions.SetFocus(regions.FocusEditor)
	if !a.DiffSides().SetDiffSide(true) {
		t.Fatal("setup: no left side")
	}
	right = a.Facts().Cur.Text()
	left = inside(a).Desk.DiffLeft(right)
	left.Buf.Cur = buffer.Pos{Row: 8, Col: 0}
	return a, right, left
}

// The base beside a file has its indent, also when the settings are read again.
func TestLeftSideHasTheIndentOfTheFile(t *testing.T) {
	_, right, left := shortenedApp(t)
	right.IndentAs(&settings.Language{
		Name: "x", LanguageID: "", FileTypes: nil, Globs: nil, Roots: nil, Servers: nil, ServersChosen: false, Formatter: nil, TabWidth: 7, IndentUnit: "  ",
	})
	if unit, width := left.Buf.IndentUnit(), left.Buf.TabWidth(); unit != "  " || width != 7 {
		t.Errorf("the left side has the indent %q with tabs of %d", unit, width)
	}
}

// What is typed in the find box and in the line at the bottom acts on the side of the diff the cursor is on:
// here the left one, which has lines that the file does not.
func TestSearchOnTheLeftSide(t *testing.T) {
	for _, c := range []struct {
		what string
		open func(a *editor)
		text string
		want buffer.Pos
	}{
		{
			what: "search",
			open: func(a *editor) { pressKeys(a, "/") },
			text: "line 4",
			want: buffer.Pos{Row: 3, Col: 6},
		},
		{
			what: "search from the command palette",
			open: func(a *editor) {
				fromPalette(a, dict.Current().CommandFind())
			},
			text: "line 4",
			want: buffer.Pos{Row: 3, Col: 6},
		},
		{
			what: "search backwards",
			open: func(a *editor) { pressKeys(a, "?") },
			text: "line 4",
			want: buffer.Pos{Row: 3, Col: 6},
		},
		{
			what: "Go to line",
			open: func(a *editor) { inside(a).Cmd.Open(cmdline.GoTo, "") },
			text: "6",
			want: buffer.Pos{Row: 5, Col: 0},
		},
	} {
		a, right, left := shortenedApp(t)
		c.open(a)
		if !inside(a).Cmd.IsOpen() && !a.Facts().FindOpen {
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
	b := a.Facts().Cur.Text().Buf
	b.Cur = buffer.Pos{Row: 3, Col: 2}
	pressKeys(a, "/", "z")
	b.Lines = b.Lines[:1]
	b.Version++
	b.Cur = b.ClampPos(b.Cur)
	pressKeys(a, "enter", "esc", "x", "y")
	if got := inside(a).EditKeys.Register(); got != "one" {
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
	if inside(a).Desk.Diff().Left() || right.Buf.Cur.Row != 1 || right.Buf.ScrollCol != 0 {
		t.Errorf("at the mark: left side %v, row %d, scrolled %d columns", inside(a).Desk.Diff().Left(), right.Buf.Cur.Row, right.Buf.ScrollCol)
	}
	a.DiffSides().SetDiffSide(true)
	if inside(a).Files.Jump(left, -1, a.Panes().Texts.Hang); left.Buf.Cur.Row != 6 {
		t.Errorf("the way back: row %d", left.Buf.Cur.Row)
	}
}

// twoShortened is diff mode on b.txt, with a.txt open before it. Of the 40 lines
// that HEAD has in a.txt, b.txt and c.txt, the working tree has lost the first
// 10.
func twoShortened(t *testing.T) *editor {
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
	inside(a).Regions.SetFocus(regions.FocusEditor)
	resized(a, 120, 40)
	a.Apply(func() []event.Effect { inside(a).Files.Open(filepath.Join(dir, "b.txt")); return nil })
	settle(a, a.Diffs().Open(gitdiff.BaseHead))
	a.DiffSides().DiffFor(a.Facts().Cur.Text()) // as drawing does
	return a
}

// Ctrl+O from the left side goes back to the line of the left side of the other
// file, also when its diff is out of date because HEAD has moved since.
func TestJumpBackToTheLeftSideAfterACommit(t *testing.T) {
	a := twoShortened(t)
	if !a.DiffSides().SetDiffSide(true) {
		t.Fatal("setup: no left side")
	}
	inside(a).Desk.Side().Buf.Cur = buffer.Pos{Row: 25, Col: 0}
	pressKeys(a, "g", "a")
	gitIn(t, a.Facts().Root, "commit", "-q", "-m", "c", "c.txt")
	settle(a, a.Diffs().Open(gitdiff.BaseHead))
	a.DiffSides().SetDiffSide(true)
	if a.Facts().Cur.Tab.Title() != "a.txt" || inside(a).Desk.Side() == a.Facts().Cur.Tab {
		t.Fatalf("setup: %s, left side %v", a.Facts().Cur.Tab.Title(), inside(a).Desk.Side() != a.Facts().Cur.Tab)
	}
	ctrlO(a)
	if l := inside(a).Desk.Side(); a.Facts().Cur.Tab.Title() != "b.txt" || !l.IsBase() || l.Buf.Cur.Row != 25 {
		t.Errorf("back in %s, left side %v, row %d", a.Facts().Cur.Tab.Title(), l.IsBase(), l.Buf.Cur.Row)
	}
}

// In a file whose left side the cursor has not been on, the line remembered is
// one of the file: the left side shows the line beside it.
func TestJumpBackToAFileOnlySeenOnTheRight(t *testing.T) {
	a := twoShortened(t)
	a.Facts().Cur.Text().Buf.Cur = buffer.Pos{Row: 5, Col: 0}
	pressKeys(a, "g", "a")
	if !a.DiffSides().SetDiffSide(true) {
		t.Fatal("setup: no left side")
	}
	ctrlO(a)
	a.DiffSides().DiffFor(a.Facts().Cur.Text()) // as drawing does
	if a.Facts().Cur.Tab.Title() != "b.txt" || a.Facts().Cur.Tab.Buf.Cur.Row != 5 || inside(a).Desk.Side().Buf.Cur.Row != 15 {
		t.Errorf("back in %s, row %d, left side at %d", a.Facts().Cur.Tab.Title(), a.Facts().Cur.Tab.Buf.Cur.Row, inside(a).Desk.Side().Buf.Cur.Row)
	}
}

// checkRefused does each command that changes a text in a side of a diff that
// is read-only: the cursor stays in normal mode where it was, the register keeps
// what it had, and the person is told with why.
func checkRefused(t *testing.T, a *editor, side *desk.Tab, why string) {
	t.Helper()
	for _, ks := range [][]string{
		{"i"},
		{"a"},
		{"I"},
		{"A"},
		{"o"},
		{"O"},
		{"c"},
		{"d"},
		{"p"},
		{"P"},
		{"R"},
		{"u"},
		{"U"},
		{">"},
		{"<"},
		{"J"},
		{"~"},
		{"."},
		{"r", "x"},
		{"space", "p"},
		{"space", "l", "r"},
		{"space", "l", "f"},
		{"space", "l", "."},
	} {
		before := side.Buf.Text()
		side.Buf.SelectRange(buffer.Pos{Row: 1, Col: 0}, buffer.Pos{Row: 1, Col: 3})
		inside(a).EditKeys.Keep("kept")
		inside(a).Status.Clear()
		pressKeys(a, ks...)
		what := strings.Join(ks, " ")
		if got := inside(a).Status.Msg().String(); !inside(a).Status.Bad() || got != why {
			t.Errorf("%s: the status line says %q, want %q", what, got, why)
		}
		if inside(a).EditKeys.Mode() != editkeys.Normal || inside(a).Pal.Open() {
			t.Errorf("%s: mode %v, a list open: %v", what, inside(a).EditKeys.Mode(), inside(a).Pal.Open())
		}
		if inside(a).EditKeys.Register() != "kept" {
			t.Errorf("%s: the register holds %q", what, inside(a).EditKeys.Register())
		}
		if side.Buf.SelectedText() != "lin" || side.Buf.Text() != before {
			t.Errorf("%s: %q is selected of %q", what, side.Buf.SelectedText(), side.Buf.Text())
		}
		pressKeys(a, "esc")
	}
}

// The left side cannot be changed, and what is refused there does not go to the
// file on the right.
func TestTheLeftSideCannotBeEdited(t *testing.T) {
	a, right, left := shortenedApp(t)
	right.Buf.Insert("typed ")
	file, version := right.Buf.Text(), right.Buf.Version
	checkRefused(t, a, left, dict.Current().DiffReadOnlyLeft())

	for _, name := range []string{dict.Current().CommandUndo(), dict.Current().CommandRedo(), dict.Current().CommandToggleComment(), dict.Current().CommandRename(), dict.Current().CommandFormat(), dict.Current().CommandCodeAction()} {
		inside(a).Status.Clear()
		a.Apply(func() []event.Effect { return fromPalette(a, name) })
		if got := inside(a).Status.Msg().String(); got != dict.Current().DiffReadOnlyLeft() {
			t.Errorf("%s: the status line says %q", name, got)
		}
	}
	if right.Buf.Text() != file || right.Buf.Version != version {
		t.Errorf("the file changed: %q", right.Buf.Text())
	}
}

// A paste with the cursor on the left side is refused as a key is, after a key
// that begins to insert too.
func TestPasteOnTheLeftSide(t *testing.T) {
	a, right, left := shortenedApp(t)
	file := right.Buf.Text()
	for _, ks := range [][]string{{}, {"i"}} {
		pressKeys(a, ks...)
		a.Update(keys.Paste{Content: "pasted"})
		if right.Buf.Text() != file || strings.Contains(left.Buf.Text(), "pasted") {
			t.Fatalf("after %v: the file is %q, the left side %q", ks, right.Buf.Text(), left.Buf.Text())
		}
		if got := inside(a).Status.Msg().String(); got != dict.Current().DiffReadOnlyLeft() {
			t.Errorf("after %v: the status line says %q", ks, got)
		}
	}
}

// What is pasted into the find box is searched on the side the cursor is on, as
// what is typed is.
func TestPasteInTheFindBarOnTheLeftSide(t *testing.T) {
	a, right, left := shortenedApp(t)
	a.FindBox().Open(left, false)
	a.Update(keys.Paste{Content: "line 4"})
	if got := left.Buf.SelectedText(); got != "line 4" || left.Buf.Cur.Row != 3 {
		t.Errorf("%q is selected on the left, the cursor at %+v", got, left.Buf.Cur)
	}
	if right.Buf.Cur != (buffer.Pos{Row: 0, Col: 0}) || inside(a).Status.Bad() {
		t.Errorf("the file is at %+v, the status line says %q", right.Buf.Cur, inside(a).Status.Msg().String())
	}
}

// A command that an agent asks for is refused with the cursor on the left side
// too, and the answer says so.
func TestExecIsRefusedOnTheLeftSide(t *testing.T) {
	a, right, _ := shortenedApp(t)
	file := right.Buf.Text()
	got := ctlCall(a, ctl.Request{Cmd: "exec", Line: "fmt", Op: "", Path: "", Text: "", Stops: nil})
	if got.OK || got.Error != dict.Current().DiffReadOnlyLeft() || right.Buf.Text() != file {
		t.Errorf("fmt: ok %v, %q; the file is %q", got.OK, got.Error, right.Buf.Text())
	}
}
