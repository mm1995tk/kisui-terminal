package state

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// restarted ends a with Space q r and gives the core that takes its place.
func restarted(t *testing.T, a *State) *State {
	t.Helper()
	a.Update(event.RestartReported{On: true})
	f := a.out.ui.(*testFront)
	a.SetFocus(a.regions.Focus())
	a.Apply(a.Restarting().Restart)
	if !f.exited || f.left == nil {
		t.Fatalf("it did not end: %s", a.status.Msg())
	}
	b := newCoreAt(a.root, "")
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
	ps := writeFiles(t, a.root, "b.txt", "c.md", "d.txt", "gone.txt")
	a.desk.Settle()
	for _, p := range ps {
		a.files().Open(p)
		a.desk.Settle()
	}
	a.desk.CurText().Lend()
	a.files().Open(ps[1])
	a.desk.CurText().Preview().Restore(markdown.PreviewSplit)
	a.desk.Settle()
	first := a.desk.All()[0]
	a.desk.Show(first)
	a.desk.Settle()
	a.TwoPanes().Split() // a.txt on the left, c.md on the right
	a.TwoPanes().Focus(0)
	a.Apply(func() []event.Effect { return nil })
	from := buffer.Pos{Row: 119, Col: 2}
	first.Buf.Place(buffer.Pos{Row: 120, Col: 4}, &from, 110, 3)
	recent := namesOf(a.desk.Recent())
	if err := os.Remove(ps[3]); err != nil {
		t.Fatal(err)
	}

	b := restarted(t, a)
	if got := namesOf(b.desk.All()); !slices.Equal(got, []string{"a.txt", "b.txt", "c.md", "d.txt"}) {
		t.Errorf("open: %v", got)
	}
	cur, other := b.desk.CurTab(), b.desk.OtherTab()
	if !b.desk.IsSplit() || b.desk.PaneSide() != 0 || cur != b.desk.All()[0] || other != b.desk.All()[2] || b.regions.Focus() != regions.FocusEditor {
		t.Fatalf("shown: %v and %v on side %d, focus %d", cur, other, b.desk.PaneSide(), b.regions.Focus())
	}
	if x := cur.Buf; x.Cur != (buffer.Pos{Row: 120, Col: 4}) || x.Anchor == nil || *x.Anchor != from || x.ScrollRow != 110 || x.ScrollCol != 3 {
		t.Errorf("cursor %v, anchor %v, scroll %d %d", x.Cur, x.Anchor, x.ScrollRow, x.ScrollCol)
	}
	if other.Preview().Mode() != markdown.PreviewSplit {
		t.Errorf("preview: %v", other.Preview().Mode())
	}
	if got, want := namesOf(b.desk.Recent()), slices.DeleteFunc(recent, func(p string) bool { return p == "gone.txt" }); !slices.Equal(got, want) {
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
		if err := os.MkdirAll(filepath.Join(a.root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	ps := writeFiles(t, a.root, "x/y/deep.txt", "z/open.txt")
	a.explorer.Refresh()
	a.files().Open(ps[1])
	a.explorer.Toggle(a.explorer.Selected()) // a file: nothing
	a.explorer.Reveal(ps[0])
	a.explorer.Restore([]string{filepath.Join(a.root, "x")}, filepath.Join(a.root, "x/y")) // z closed over the open file
	a.stage().ShowSide(false)
	a.regions.SetFocus(regions.FocusExplorer)
	b := restarted(t, a)
	if got := b.explorer.Expanded(); !slices.Equal(got, []string{filepath.Join(a.root, "x")}) {
		t.Errorf("open folders: %v", got)
	}
	if n := b.explorer.Selected(); n == nil || n.Path != filepath.Join(a.root, "x/y") {
		t.Errorf("the cursor of the tree: %+v", n)
	}
	if b.regions.Focus() != regions.FocusExplorer || b.regions.Layout().SideShown {
		t.Errorf("focus %d, sidebar %v", b.regions.Focus(), b.regions.Layout().SideShown)
	}
}

// Diff mode opens again.
func TestRestartKeepsDiffMode(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	a.Diffs().Open(gitdiff.BaseHead)
	a.SetFocus(regions.FocusChanges)
	b := restarted(t, a)
	if !b.desk.Diff().On() || b.desk.Diff().Base() != gitdiff.BaseHead || b.regions.Focus() != regions.FocusChanges {
		t.Errorf("diff mode %v, base %q, focus %d", b.desk.Diff().On(), b.desk.Diff().Base(), b.regions.Focus())
	}
}

// What is in no file keeps the editor from ending.
func TestRestartRefuses(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	f := a.out.ui.(*testFront)
	pressKeys(a, "space", "q", "r")
	if f.exited || f.left != nil {
		t.Fatal("a UI that cannot start the editor again was asked to")
	}
	a.Update(event.RestartReported{On: true})
	a.desk.CurText().Buf.Insert("x")
	pressKeys(a, "space", "q", "r")
	if f.exited || f.left != nil || !dicttest.Is(a.status.Msg(), dict.Dict.RestartUnsaved) {
		t.Fatalf("with unsaved changes: %s", a.status.Msg())
	}
	if a.ask.MayDiscard() {
		t.Error("auto-save waits after the refusal")
	}
	if err := a.disk().SaveAll(); err != nil {
		t.Fatal(err)
	}
	var th prdata.Thread
	*review.PartsForTest(a.pulls.Review()).Num, *review.PartsForTest(a.pulls.Review()).Pending = 7, []*prdata.Thread{&th}
	pressKeys(a, "space", "q", "r")
	if f.exited || !dicttest.Is(a.status.Msg(), dict.Dict.RestartUnsent) {
		t.Fatalf("with a comment that is not sent: %s", a.status.Msg())
	}
	*review.PartsForTest(a.pulls.Review()).Pending = nil
	pressKeys(a, "space", "q", "r")
	if !f.exited || f.left == nil {
		t.Errorf("it did not end: %s", a.status.Msg())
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
