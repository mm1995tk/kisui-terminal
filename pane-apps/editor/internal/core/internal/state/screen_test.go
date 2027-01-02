package state_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
)

func testRoom(split bool) frame.Room {
	pane := frame.PaneRoom{Width: 45, Cols: 40, Rows: 10, PreviewCols: 30, Diff: frame.DiffGeom{Top: 0, H: 10, LeftW: 20, RightX: 21, RightW: 20, BarX: 41}, Hold: frame.RowRange{From: 0, To: 0}, HoldPreview: frame.RowRange{From: 0, To: 0}}
	return frame.Room{Main: pane, Other: pane, Split: split, SideRows: 20, Whole: false}
}

func spansText(spans []style.Span) string {
	s := ""
	for _, sp := range spans {
		s += sp.Text
	}
	return s
}

// The pane of a file is a Text with line numbers, the cursor and a scroll bar,
// under a bar whose button copies the path.
func TestScreenOfAFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(file, []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := newCoreAt(dir, file)
	a.Regions().SetSizes(frame.Sizes{ScreenW: 80, ScreenH: 24, EditRows: 10, EditorCols: 60, TextCols: 40, DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0})
	a.SetFocus(regions.FocusEditor)
	s := a.Screen(testRoom(false))
	text, ok := s.Main.(view.Text)
	if !ok || text.Edit == nil || text.Bar == nil {
		t.Fatalf("main = %+v", s.Main)
	}
	if text.ID != file || len(text.Lines) < 2 || spansText(text.Lines[1].Spans) != "two" || !text.Edit.Focused || !text.Edit.Lit {
		t.Errorf("text = %+v, edit = %+v", text, text.Edit)
	}
	if left := text.Head.Left; len(left) != 2 || left[0].Link != view.ActionPrefix+shape.PressCopyPath || left[1].Link != left[0].Link {
		t.Errorf("the title is not the icon and the name as one button that copies the path: %+v", left)
	}
	if files, ok := s.Side.(view.Tree); !ok || len(files.Nodes) != 1 || files.Nodes[0].Label.Text != "a.txt" || !files.Nodes[0].Current {
		t.Errorf("side = %+v", s.Side)
	}
	if len(s.Head) != 0 || len(s.Foot) != 1 {
		t.Errorf("bars = %+v %+v", s.Head, s.Foot)
	}
}

// Two panes are a Split whose Active is the side of the pane the editor is in.
func TestScreenOfTwoPanes(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(file, []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := newCoreAt(dir, file)
	a.TwoPanes().Split()
	s, ok := a.Screen(testRoom(true)).Main.(view.Split)
	if !ok || s.Border != view.BorderPanes || s.Active != a.Facts().Side {
		t.Errorf("main = %+v", a.Screen(testRoom(true)).Main)
	}
}

// A press on the heading of the other pane moves there, and copies the path of
// the file in it, not of the one the editor was in.
func TestPressTheNameInTheOtherPane(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("one\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a := newCoreAt(dir, filepath.Join(dir, "a.txt"))
	a.Regions().SetSizes(frame.Sizes{ScreenW: 200, ScreenH: 24, EditRows: 10, EditorCols: 160, TextCols: 70, DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0})
	a.TwoPanes().Split()
	a.ExecCommand("o b.txt")
	s, ok := a.Screen(testRoom(true)).Main.(view.Split)
	if !ok || a.CurPath().Path() != filepath.Join(dir, "b.txt") {
		t.Fatalf("main = %+v", a.Screen(testRoom(true)).Main)
	}
	other, ok := s.First.(view.Text)
	if s.Active == 0 {
		other, ok = s.Second.(view.Text)
	}
	if !ok {
		t.Fatalf("split = %+v", s)
	}
	for _, b := range other.Head.Left {
		if b.Link != view.ActionPrefix+shape.PressCopyOther {
			t.Errorf("not a button that copies the path of the other pane: %+v", b)
		}
	}
	a.Press(shape.PressCopyOther)
	if inside(a).EditKeys.Register() != "a.txt" || a.CurPath().Path() != filepath.Join(dir, "a.txt") {
		t.Errorf("copied %q, in %q", inside(a).EditKeys.Register(), a.CurPath().Path())
	}
}

// The Markdown preview beside the text is a Text to read only.
func TestScreenOfAPreview(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.md")
	if err := os.WriteFile(file, []byte("# Title\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := newCoreAt(dir, file)
	tb := a.Facts().Cur.Text()
	tb.Preview().Restore(markdown.PreviewSplit)
	a.PreviewText().Fit(tb, 30)
	s, ok := a.Screen(testRoom(false)).Main.(view.Split)
	if !ok || s.Border != view.BorderPreview {
		t.Fatalf("main = %+v", a.Screen(testRoom(false)).Main)
	}
	if text, ok := s.First.(view.Text); !ok || text.Edit == nil || !text.Head.Empty() {
		t.Errorf("the text = %+v", s.First)
	}
	if prev, ok := s.Second.(view.Text); !ok || prev.Edit != nil || len(prev.Lines) == 0 {
		t.Errorf("the preview = %+v", s.Second)
	}
}

// In diff mode the bars say what is compared and the keys, and the list of
// changes is under the file tree.
func TestScreenOfDiffMode(t *testing.T) {
	a := newCoreAt(t.TempDir(), "")
	*gitdiff.PartsForTest(inside(a).Desk.Diff()).On, *gitdiff.PartsForTest(inside(a).Desk.Diff()).Base = true, gitdiff.BaseHead
	*gitdiff.PartsForTest(inside(a).Desk.Diff()).Files, *gitdiff.PartsForTest(inside(a).Desk.Diff()).Rows = gitdiff.ChangeTree([]*diff.File{{NewPath: "a.txt", OldPath: "a.txt", Status: "added", Hunks: nil, Added: 3, Deleted: 1}})
	s := a.Screen(testRoom(false))
	if len(s.Head) != 1 || len(s.Foot) != 2 {
		t.Errorf("bars = %+v %+v", s.Head, s.Foot)
	}
	side, ok := s.Side.(view.Split)
	if !ok || side.Border != view.BorderTree {
		t.Fatalf("side = %+v", s.Side)
	}
	changes, ok := side.Second.(view.Tree)
	if !ok || len(changes.Nodes) != 1 {
		t.Fatalf("changes = %+v", side.Second)
	}
	if n := changes.Nodes[0]; n.Icon.Text != "A " || n.Label.Text != "a.txt" || spansText(n.Right) != " +3 -1 " {
		t.Errorf("node = %+v", n)
	}
}
