package scene_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/hang"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/worktree"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// sizes is a screen with room for a text of 60 columns and 20 rows.
func sizes() frame.Sizes {
	return frame.Sizes{ScreenW: 100, ScreenH: 30, EditRows: 20, EditorCols: 70, TextCols: 60, DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0}
}

// editor is the texts of an editor, and what they are shown from.
type editor struct {
	scene.Texts
	desk *desk.State
	link *agentlink.State
}

// shown is an editor with only f.txt open, which holds text, and its tab.
func shown(t *testing.T, text string) (editor, *desk.Tab) {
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
	link := agentlink.New(root, false, settings.Options{DirSuffix: "", Sections: nil, NoProject: true})
	return editor{Texts: scene.NewTexts(&d, &link, sizes()), desk: &d, link: &link}, d.CurText()
}

// compared puts x into diff mode, side by side, against a base of f.txt that holds old.
func compared(t *testing.T, x editor, old string) {
	t.Helper()
	root := x.desk.Top()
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
	g := x.desk.Diff()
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
	x.link.Mark(x.desk, ctl.Request{Cmd: "mark", Op: "add", Path: tab.Path(), Line: "2", Text: "why", Stops: nil})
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
	x.desk.Diff().Cross(x.desk.DiffFileOf(tab), true)
	x.desk.DiffFor(tab, x.Hang(tab))
	left := x.desk.DiffLeft(tab)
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

// partsOf is what the panes of x are drawn from, in normal mode.
func partsOf(x editor) scene.PaneParts {
	var cfg settings.Config
	root := x.desk.Top()
	lang, pulls, box := language.New(&cfg, root), pullreq.New(root, worktree.Repo{Top: root, Branch: ""}), find.New()
	return scene.PaneParts{
		Keys: new(editkeys.State), Lang: &lang, Pulls: &pulls, Find: &box, Set: &cfg.Editor,
		Root: root, Single: false, Copied: "", Relative: false, Typing: false,
	}
}

// panesOf is the panes of x as they are drawn from from.
func panesOf(x editor, from scene.PaneParts) scene.Panes {
	return scene.NewPanes(x.Texts, scene.NewPreviews(x.desk.Previews(), ""), from)
}

func TestTitleOfAPane(t *testing.T) {
	x, tab := shown(t, "one\n")
	from := partsOf(x)
	from.Root = filepath.Dir(x.desk.Top())
	within := filepath.Join(filepath.Base(x.desk.Top()), "f.txt")
	if got := panesOf(x, from).Title(tab); got.Text != within || got.Copied || !got.Copy {
		t.Errorf("title = %+v, want the path from the root", got)
	}
	from.Copied = tab.Path()
	if !panesOf(x, from).Title(tab).Copied {
		t.Error("the title does not show that its path was copied")
	}
	from.Single = true
	if got := panesOf(x, from).Title(tab).Text; got != "f.txt" {
		t.Errorf("in single-file mode: %q", got)
	}
	if panesOf(x, from).Title(nil) != nil {
		t.Error("a title with no file open")
	}
}

// The cursor is drawn as that of the focused pane only while the keys go to the text.
func TestPaneIsFocusedWhileTheKeysGoToIt(t *testing.T) {
	x, tab := shown(t, "one\n")
	from := partsOf(x)
	drawn := func(focused bool) bool {
		var room frame.PaneRoom // no preview and no diff
		room.Width, room.Cols, room.Rows = 70, 60, 20
		return panesOf(x, from).Pane(tab, room, true, focused).(view.Text).Edit.Focused
	}
	if !drawn(true) || drawn(false) {
		t.Error("the pane does not say whether it is focused")
	}
	from.Typing = true
	if drawn(true) {
		t.Error("focused while the command line is typed in")
	}
	from.Typing = false
	from.Find.Show(tab.Buf, "", false, nil)
	if drawn(true) {
		t.Error("focused while the find box is typed in")
	}
}

// In a field the list hangs from the beginning of the word, since it goes beyond the few
// rows of the field; elsewhere it hangs from the cursor.
func TestCompletionHangsFromTheTextTheCursorIsIn(t *testing.T) {
	x, tab := shown(t, "one\nsel\n")
	tab.Buf.SetCursor(1, 3, false)
	lang := partsOf(x).Lang
	items := make([]lspdata.CompletionItem, 1)
	items[0].Label = "select"
	var room frame.PaneRoom
	lang.Popups().Offer(tab.Buf, buffer.Pos{Row: 1, Col: 0}, items)
	for _, c := range []struct {
		field bool
		col   int
	}{{field: false, col: 3}, {field: true, col: 0}} {
		p, ok := scene.Language{Texts: x.Texts, Lang: lang, Field: c.field, Icons: false}.Completion(room)
		if !ok {
			t.Fatal("no candidates are shown")
		}
		if at, _ := p.At.(view.AtText); at.Row != 1 || at.Col != c.col {
			t.Errorf("field %v: it hangs from %+v, want column %d of the line", c.field, p.At, c.col)
		}
	}
	tab.Buf.SetCursor(0, 0, false)
	if _, ok := (scene.Language{Texts: x.Texts, Lang: lang, Field: false, Icons: false}).Completion(room); ok {
		t.Error("shown though the cursor left the word")
	}
}
