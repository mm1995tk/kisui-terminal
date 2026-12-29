package editor

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
)

// restarted ends a with Space q r and gives the core that takes its place.
func restarted(t *testing.T, a *State) *State {
	t.Helper()
	a.Update(RestartReported{On: true})
	f := a.port.(*testFront)
	a.SetFocus(a.Focus)
	a.Apply(a.Restart)
	if !f.exited || f.left == nil {
		t.Fatalf("it did not end: %s", a.Status.Msg)
	}
	b := newCoreAt(a.Root, "")
	resized(b, 100, 30)
	b.Apply(func() []Effect { return b.Resume(f.left) })
	return b
}

func namesOf(ts []*Tab) []string {
	var out []string
	for _, t := range ts {
		out = append(out, filepath.Base(t.Path()))
	}
	return out
}

// The files, their order, what the panes show, the cursors, the selection and
// the scroll come back, and the last files for ga and Space b b.
func TestRestartKeepsTheFiles(t *testing.T) {
	a := newCoreWithText(t, strings.Repeat("some words\n", 200))
	ps := writeFiles(t, a.Root, "b.txt", "c.md", "d.txt", "gone.txt")
	a.Tabs.Settle()
	for _, p := range ps {
		a.OpenFile(p)
		a.Tabs.Settle()
	}
	a.CurText().Transient = true
	a.OpenFile(ps[1])
	a.CurText().Md.Mode = markdown.PreviewSplit
	a.Tabs.Settle()
	first := a.Tabs.All()[0]
	a.Tabs.Show(first)
	a.Tabs.Settle()
	a.SplitOpen() // a.txt on the left, c.md on the right
	a.FocusPane(0)
	a.Apply(func() []Effect { return nil })
	from := buffer.Pos{Row: 119, Col: 2}
	first.Buf.Place(buffer.Pos{Row: 120, Col: 4}, &from, 110, 3)
	recent := namesOf(a.Tabs.Recent())
	if err := os.Remove(ps[3]); err != nil {
		t.Fatal(err)
	}

	b := restarted(t, a)
	if got := namesOf(b.Tabs.All()); !slices.Equal(got, []string{"a.txt", "b.txt", "c.md", "d.txt"}) {
		t.Errorf("open: %v", got)
	}
	cur, other := b.Tabs.Cur(), b.Tabs.Other()
	if !b.Tabs.IsSplit() || b.Tabs.Side() != 0 || cur != b.Tabs.All()[0] || other != b.Tabs.All()[2] || b.Focus != FocusEditor {
		t.Fatalf("shown: %v and %v on side %d, focus %d", cur, other, b.Tabs.Side(), b.Focus)
	}
	if x := cur.Buf; x.Cur != (buffer.Pos{Row: 120, Col: 4}) || x.Anchor == nil || *x.Anchor != from || x.ScrollRow != 110 || x.ScrollCol != 3 {
		t.Errorf("cursor %v, anchor %v, scroll %d %d", x.Cur, x.Anchor, x.ScrollRow, x.ScrollCol)
	}
	if other.Md.Mode != markdown.PreviewSplit {
		t.Errorf("preview: %v", other.Md.Mode)
	}
	if got, want := namesOf(b.Tabs.Recent()), slices.DeleteFunc(recent, func(p string) bool { return p == "gone.txt" }); !slices.Equal(got, want) {
		t.Errorf("recent: %v, want %v", got, want)
	}
	if b.Unsaved() {
		t.Error("something is not saved after the restart")
	}
}

// The folders open in the file tree, the entry its cursor is on, the sidebar and
// the focus come back.
func TestRestartKeepsTheTree(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	for _, d := range []string{"x/y", "z"} {
		if err := os.MkdirAll(filepath.Join(a.Root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	ps := writeFiles(t, a.Root, "x/y/deep.txt", "z/open.txt")
	a.Explorer.Refresh()
	a.OpenFile(ps[1])
	a.Explorer.Toggle(a.Explorer.Selected()) // a file: nothing
	a.Explorer.Reveal(ps[0])
	a.Explorer.Restore([]string{filepath.Join(a.Root, "x")}, filepath.Join(a.Root, "x/y")) // z closed over the open file
	a.SetSide(false)
	a.Focus = FocusExplorer
	b := restarted(t, a)
	if got := b.Explorer.Expanded(); !slices.Equal(got, []string{filepath.Join(a.Root, "x")}) {
		t.Errorf("open folders: %v", got)
	}
	if n := b.Explorer.Selected(); n == nil || n.Path != filepath.Join(a.Root, "x/y") {
		t.Errorf("the cursor of the tree: %+v", n)
	}
	if b.Focus != FocusExplorer || b.layout.SideShown {
		t.Errorf("focus %d, sidebar %v", b.Focus, b.layout.SideShown)
	}
}

// Diff mode opens again.
func TestRestartKeepsDiffMode(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	a.OpenDiff(gitdiff.BaseHead)
	a.SetFocus(FocusChanges)
	b := restarted(t, a)
	if !b.Gd.On || b.Gd.Base != gitdiff.BaseHead || b.Focus != FocusChanges {
		t.Errorf("diff mode %v, base %q, focus %d", b.Gd.On, b.Gd.Base, b.Focus)
	}
}

// What is in no file keeps the editor from ending.
func TestRestartRefuses(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	f := a.port.(*testFront)
	pressKeys(a, "space", "q", "r")
	if f.exited || f.left != nil {
		t.Fatal("a UI that cannot start the editor again was asked to")
	}
	a.Update(RestartReported{On: true})
	a.CurText().Buf.Insert("x")
	pressKeys(a, "space", "q", "r")
	if f.exited || f.left != nil || a.Status.Msg.Key != "app.restartunsaved" {
		t.Fatalf("with unsaved changes: %s", a.Status.Msg)
	}
	if a.mayDiscard() {
		t.Error("auto-save waits after the refusal")
	}
	a.saveAll()
	var th prdata.Thread
	a.Review.Num, a.Review.Pending = 7, []*prdata.Thread{&th}
	pressKeys(a, "space", "q", "r")
	if f.exited || a.Status.Msg.Key != "app.restartunsent" {
		t.Fatalf("with a comment that is not sent: %s", a.Status.Msg)
	}
	a.Review.Pending = nil
	pressKeys(a, "space", "q", "r")
	if !f.exited || f.left == nil {
		t.Errorf("it did not end: %s", a.Status.Msg)
	}
}

// What another version left, or something that is not from an editor, does not
// keep the new one from starting.
func TestResumeOfSomethingElse(t *testing.T) {
	for _, left := range []string{
		"", "{", "[]", "{}", `{"tabs":[{"path":""},{"path":"/no/such"}],"recent":[9,-1,0],"split":true,"side":7,"beside":4,"focus":"?","new":1}`,
	} {
		a := newCoreWithText(t, "one\n")
		a.Apply(func() []Effect { return a.Resume([]byte(left)) })
		pressKeys(a, "j")
	}
}
