package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/diff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/feature/gitdiff"
)

func testRoom(split bool) Room {
	pane := PaneRoom{Width: 45, Cols: 40, Rows: 10, PreviewCols: 30, Diff: DiffGeom{Top: 0, H: 10, LeftW: 20, RightX: 21, RightW: 20, BarX: 41}, Hold: RowRange{From: 0, To: 0}, HoldPreview: RowRange{From: 0, To: 0}}
	return Room{Main: pane, Other: pane, Split: split, SideRows: 20, Whole: false}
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
	a.SetSizes(Sizes{ScreenW: 80, ScreenH: 24, EditRows: 10, EditorCols: 60, TextCols: 40, DiffBaseCols: 0})
	a.SetFocus(FocusEditor)
	s := a.Screen(testRoom(false))
	text, ok := s.Main.(view.Text)
	if !ok || text.Edit == nil || text.Bar == nil {
		t.Fatalf("main = %+v", s.Main)
	}
	if text.ID != file || len(text.Lines) < 2 || spansText(text.Lines[1].Spans) != "two" || !text.Edit.Focused || !text.Edit.Lit {
		t.Errorf("text = %+v, edit = %+v", text, text.Edit)
	}
	if b := text.Head.Left[0]; b.Link != view.ActionPrefix+PressCopyPath {
		t.Errorf("the title does not begin with the button that copies the path: %+v", b)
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
	a.SplitOpen()
	s, ok := a.Screen(testRoom(true)).Main.(view.Split)
	if !ok || s.Border != view.BorderPanes || s.Active != a.Tabs.Side() {
		t.Errorf("main = %+v", a.Screen(testRoom(true)).Main)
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
	tb := a.CurText()
	tb.Md.Mode = PreviewSplit
	a.FitPreview(tb, 30)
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
	a.Gd.On, a.Gd.Base = true, BaseHead
	a.Gd.Files, a.Gd.Rows = gitdiff.ChangeTree([]*diff.File{{NewPath: "a.txt", OldPath: "a.txt", Status: "added", Hunks: nil, Added: 3, Deleted: 1}})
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
