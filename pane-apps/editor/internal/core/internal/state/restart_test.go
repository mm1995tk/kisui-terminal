package state_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// restarted ends a with Space q r and gives the core that takes its place.
func restarted(t *testing.T, a *editor) *editor {
	t.Helper()
	a.Update(event.RestartReported{On: true})
	f := a.front
	a.SetFocus(a.Facts().Focus)
	a.Apply(a.Restarting().Restart)
	if !f.exited || f.left == nil {
		t.Fatalf("it did not end: %s", inside(a).Status.Msg())
	}
	b := newCoreAt(a.Facts().Root, "")
	resized(b, 100, 30)
	b.Apply(func() []event.Effect { return b.Resume(f.left) })
	return b
}

func namesOf(ts []*desk.Tab) []string {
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
	ps := writeFiles(t, a.Facts().Root, "b.txt", "c.md", "d.txt", "gone.txt")
	inside(a).Desk.Settle()
	for _, p := range ps {
		inside(a).Files.Open(p)
		inside(a).Desk.Settle()
	}
	a.Facts().Cur.Text().Lend()
	inside(a).Files.Open(ps[1])
	a.Facts().Cur.Text().Preview().Restore(markdown.PreviewSplit)
	inside(a).Desk.Settle()
	first := inside(a).Desk.All()[0]
	inside(a).Desk.Show(first)
	inside(a).Desk.Settle()
	a.TwoPanes().Split() // a.txt on the left, c.md on the right
	a.TwoPanes().Focus(0)
	a.Apply(func() []event.Effect { return nil })
	from := buffer.Pos{Row: 119, Col: 2}
	first.Buf.Place(buffer.Pos{Row: 120, Col: 4}, &from, 110, 3)
	recent := namesOf(inside(a).Desk.Recent())
	if err := os.Remove(ps[3]); err != nil {
		t.Fatal(err)
	}

	b := restarted(t, a)
	if got := namesOf(inside(b).Desk.All()); !slices.Equal(got, []string{"a.txt", "b.txt", "c.md", "d.txt"}) {
		t.Errorf("open: %v", got)
	}
	cur, other := inside(b).Desk.CurTab(), inside(b).Desk.OtherTab()
	if !inside(b).Desk.IsSplit() || b.Facts().Side != 0 || cur != inside(b).Desk.All()[0] || other != inside(b).Desk.All()[2] || b.Facts().Focus != regions.FocusEditor {
		t.Fatalf("shown: %v and %v on side %d, focus %d", cur, other, b.Facts().Side, b.Facts().Focus)
	}
	if x := cur.Buf; x.Cur != (buffer.Pos{Row: 120, Col: 4}) || x.Anchor == nil || *x.Anchor != from || x.ScrollRow != 110 || x.ScrollCol != 3 {
		t.Errorf("cursor %v, anchor %v, scroll %d %d", x.Cur, x.Anchor, x.ScrollRow, x.ScrollCol)
	}
	if other.Preview().Mode() != markdown.PreviewSplit {
		t.Errorf("preview: %v", other.Preview().Mode())
	}
	if got, want := namesOf(inside(b).Desk.Recent()), slices.DeleteFunc(recent, func(p string) bool { return p == "gone.txt" }); !slices.Equal(got, want) {
		t.Errorf("recent: %v, want %v", got, want)
	}
	if b.Leaving().Unsaved() > 0 {
		t.Error("something is not saved after the restart")
	}
}

// The folders open in the file tree, the entry its cursor is on, the sidebar and
// the focus come back.
func TestRestartKeepsTheTree(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	for _, d := range []string{"x/y", "z"} {
		if err := os.MkdirAll(filepath.Join(a.Facts().Root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	ps := writeFiles(t, a.Facts().Root, "x/y/deep.txt", "z/open.txt")
	inside(a).Explorer.Refresh()
	inside(a).Files.Open(ps[1])
	inside(a).Explorer.Toggle(inside(a).Explorer.Selected()) // a file: nothing
	inside(a).Explorer.Reveal(ps[0])
	inside(a).Explorer.Restore([]string{filepath.Join(a.Facts().Root, "x")}, filepath.Join(a.Facts().Root, "x/y")) // z closed over the open file
	inside(a).Stage.ShowSide(false)
	inside(a).Regions.SetFocus(regions.FocusExplorer)
	b := restarted(t, a)
	if got := inside(b).Explorer.Expanded(); !slices.Equal(got, []string{filepath.Join(a.Facts().Root, "x")}) {
		t.Errorf("open folders: %v", got)
	}
	if n := inside(b).Explorer.Selected(); n == nil || n.Path != filepath.Join(a.Facts().Root, "x/y") {
		t.Errorf("the cursor of the tree: %+v", n)
	}
	if b.Facts().Focus != regions.FocusExplorer || b.Facts().Layout.SideShown {
		t.Errorf("focus %d, sidebar %v", b.Facts().Focus, b.Facts().Layout.SideShown)
	}
}

// Diff mode opens again.
func TestRestartKeepsDiffMode(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	a.Diffs().Open(gitdiff.BaseHead)
	a.SetFocus(regions.FocusChanges)
	b := restarted(t, a)
	if !b.Facts().DiffOn || inside(b).Desk.Diff().Base() != gitdiff.BaseHead || b.Facts().Focus != regions.FocusChanges {
		t.Errorf("diff mode %v, base %q, focus %d", b.Facts().DiffOn, inside(b).Desk.Diff().Base(), b.Facts().Focus)
	}
}

// What is in no file keeps the editor from ending.
func TestRestartRefuses(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	f := a.front
	pressKeys(a, "space", "q", "r")
	if f.exited || f.left != nil {
		t.Fatal("a UI that cannot start the editor again was asked to")
	}
	a.Update(event.RestartReported{On: true})
	a.Facts().Cur.Text().Buf.Insert("x")
	pressKeys(a, "space", "q", "r")
	if f.exited || f.left != nil || !dicttest.Is(inside(a).Status.Msg(), dict.Dict.RestartUnsaved) {
		t.Fatalf("with unsaved changes: %s", inside(a).Status.Msg())
	}
	if inside(a).Ask.MayDiscard() {
		t.Error("auto-save waits after the refusal")
	}
	if a.ExecCommand("wa"); a.Facts().Unsaved {
		t.Fatal(inside(a).Status.Msg())
	}
	var th prdata.Thread
	*review.PartsForTest(inside(a).Review).Num, *review.PartsForTest(inside(a).Review).Pending = 7, []*prdata.Thread{&th}
	pressKeys(a, "space", "q", "r")
	if f.exited || !dicttest.Is(inside(a).Status.Msg(), dict.Dict.RestartUnsent) {
		t.Fatalf("with a comment that is not sent: %s", inside(a).Status.Msg())
	}
	*review.PartsForTest(inside(a).Review).Pending = nil
	pressKeys(a, "space", "q", "r")
	if !f.exited || f.left == nil {
		t.Errorf("it did not end: %s", inside(a).Status.Msg())
	}
}

// What another version left, or something that is not from an editor, does not
// keep the new one from starting.
func TestResumeOfSomethingElse(t *testing.T) {
	for _, left := range []string{
		"", "{", "[]", "{}", `{"tabs":[{"path":""},{"path":"/no/such"}],"recent":[9,-1,0],"split":true,"side":7,"beside":4,"focus":"?","new":1}`,
	} {
		a := newCoreWithText(t, "one\n")
		a.Apply(func() []event.Effect { return a.Resume([]byte(left)) })
		pressKeys(a, "j")
	}
}
