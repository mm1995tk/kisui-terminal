package scene

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/hang"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// sizes is a screen with room for a text of 60 columns and 20 rows.
func sizes() frame.Sizes {
	var s frame.Sizes
	s.ScreenW, s.ScreenH, s.EditorCols, s.TextCols, s.EditRows = 100, 30, 70, 60, 20
	return s
}

// shown is the texts of an editor with only f.txt open, which holds text, and its tab.
func shown(t *testing.T, text string) (Texts, *desk.Tab) {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir()) // the marks
	root := t.TempDir()
	path := filepath.Join(root, "f.txt")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	d := desk.New(desk.Place{Root: root, Top: root, Single: false}, nil)
	if outs, ok := d.Open(path); !ok {
		t.Fatalf("not opened: %v", outs)
	}
	link := agentlink.New(root, false, config.Options{DirSuffix: "", Sections: nil, NoProject: true})
	return Texts{Desk: &d, Link: &link, Sizes: sizes()}, d.CurText()
}

// compared puts x into diff mode, side by side, against a base of f.txt that holds old.
func compared(t *testing.T, x Texts, old string) {
	t.Helper()
	root := x.Desk.Top()
	path := filepath.Join(root, "f.txt")
	now, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	write := func(text []byte) {
		if err := os.WriteFile(path, text, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		cmd.Dir = root
		if err := cmd.Run(); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	write([]byte(old))
	git("init", "-q")
	git("add", ".")
	git("commit", "-q", "-m", "base")
	write(now)
	g := x.Desk.Diff()
	for _, o := range g.Show(gitdiff.BaseHead, gitdiff.RightWork, nil) {
		if r, ok := o.(gitdiff.Read); ok {
			g.Apply(gitdiff.Load(r.Gen, root, r.Base, r.Right, r.PR), root)
		}
	}
	if !g.Split() {
		g.ToggleSplit()
	}
}

// A mark puts a row under its line, and what is below moves down by it.
func TestPlaceOfATextCountsWhatHangsUnderItsLines(t *testing.T) {
	x, tab := shown(t, "one\ntwo\nthree\n")
	at := buffer.Pos{Row: 2, Col: 1}
	if got := x.At(tab, at); got.ID != tab.Path() || got.Row != 2 || got.Col != 1 {
		t.Fatalf("with nothing under the lines: %+v", got)
	}
	x.Link.Mark(x.Desk, ctl.Request{Cmd: "mark", Op: "add", Path: tab.Path(), Line: "2", Text: "why", Stops: nil})
	if got := x.At(tab, at).Row; got != 3 {
		t.Errorf("below a line with a mark: row %d, want 3", got)
	}
	if rows := x.Hang(tab).Rows; rows.Bubble != (hang.Bubble{After: 0, Rows: 0}) {
		t.Errorf("a bubble with no pointing: %+v", rows.Bubble)
	}
}

// The cursor is in the pane of the base only while it is on that side of the diff.
func TestCursorOnEitherSideOfADiff(t *testing.T) {
	x, tab := shown(t, "one\nnew\nthree\n")
	compared(t, x, "one\nthree\n")
	tab.Buf.SetCursor(2, 1, false)
	if got := x.Cursor(tab); got.ID != tab.Path() || got.Row != 2 {
		t.Errorf("on the right side: %+v", got)
	}
	x.Desk.Diff().Cross(x.Desk.DiffFileOf(tab), true)
	x.Desk.DiffFor(tab, x.Hang(tab))
	left := x.Desk.DiffLeft(tab)
	if left == nil {
		t.Fatal("no left side")
	}
	left.Buf.SetCursor(1, 2, false)
	got := x.Cursor(tab)
	if got.ID != shape.BasePaneID(tab.Path()) || got.Row != 2 || got.Col != 2 {
		t.Errorf("on the left side: %+v, want the row beside line 3 of the file", got)
	}
	if base := x.AtBase(tab, left.Buf.Cur); base != got {
		t.Errorf("AtBase = %+v, Cursor = %+v", base, got)
	}
}
