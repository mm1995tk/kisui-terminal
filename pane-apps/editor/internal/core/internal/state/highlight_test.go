package state_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/state"
)

// goCommentDiffApp is diff mode, split, on a.go whose base and buffer each
// have an indented "//x" comment that is not a directive, with the
// highlighter of its tab up to date.
func goCommentDiffApp(t *testing.T) (*editor, *desk.Tab) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git がありません")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	file := filepath.Join(dir, "a.go")
	os.WriteFile(file, []byte("package a\n\nfunc f() {\n\t//old\n\tx := 1\n}\n"), 0o644)
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "init")
	os.WriteFile(file, []byte("package a\n\nfunc f() {\n\t//foo\n\ty := 2\n}\n"), 0o644)
	a := newCoreAt(dir, file)
	resized(a, 100, 30)
	inside(a).Desk.Diff().Show(gitdiff.BaseHead, gitdiff.RightWork, nil)
	inside(a).Desk.Diff().Command("split")
	readChanges(a, gitdiff.BaseHead, gitdiff.RightWork, nil)
	inside(a).Files.Open(file)
	tb := a.Facts().Cur.Text()
	lexed(a)
	return a, tb
}

// lexed runs the lexings a's tabs are behind with, as the UI does. One that a
// test dropped with the Effects of an event is started again.
func lexed(a *editor) {
	for _, t := range inside(a).Desk.All() {
		t.Syntax().Running = false
	}
	for _, e := range state.LexTabs(inside(a).Desk) {
		a.HandleEvent(e.(event.Run).Run())
	}
}

// Lexing runs off the main loop and its end colors the tab; a tab that is up
// to date is not lexed again until the text or the theme changes.
func TestLexTabs(t *testing.T) {
	prev := theme.Current()
	t.Cleanup(func() { theme.Activate(prev) })
	tb := paneTab("package a")
	tb.SaveAs("a.go")
	a := newCoreWithText(t, "no lexer\n")
	inside(a).Desk.Add(tb)

	effs := state.LexTabs(inside(a).Desk)
	if len(effs) != 1 || tb.Syntax().Colors(tb.Buf) != nil {
		t.Fatalf("%d lexings, colors %v before one ran", len(effs), tb.Syntax().Colors(tb.Buf))
	}
	if again := state.LexTabs(inside(a).Desk); again != nil {
		t.Errorf("a second lexing started while one runs: %v", again)
	}
	a.HandleEvent(effs[0].(event.Run).Run())
	if c := tb.Syntax().Colors(tb.Buf); len(c) != 1 || c[0][0] == "" {
		t.Fatalf("package has no color: %v", c)
	}
	if again := state.LexTabs(inside(a).Desk); again != nil {
		t.Errorf("a text up to date is lexed again: %v", again)
	}
	theme.Activate(&theme.LightPlus)
	lexed(a)
	if c := tb.Syntax().Colors(tb.Buf); c[0][0] != theme.LightPlus.Syntax.Namespace {
		t.Errorf("package = %q after the theme changed, want %q", c[0][0], theme.LightPlus.Syntax.Namespace)
	}
}

// styleOfText is the style of the span of ln whose text, with the leading
// whitespace dropped, is text.
func styleOfText(ln textline.Line, text string) (style.Style, bool) {
	for _, sp := range ln.Spans {
		if strings.TrimLeft(sp.Text, " \t") == text {
			return sp.Style, true
		}
	}
	return "", false
}

// "//foo" in Go is a comment wherever source is colored: the text of a tab,
// both sides of a diff, the code blocks of Markdown and of hover (#634).
func TestGoCommentHasTheCommentColorEverywhere(t *testing.T) {
	a, tb := goCommentDiffApp(t)
	com := style.StyleSyntaxComment

	check := func(where string, ln textline.Line, text string) {
		t.Helper()
		if st, ok := styleOfText(ln, text); !ok || st != com {
			t.Errorf("%s: %q has style %q (found %v), want the comment's %q; spans %+v", where, text, st, ok, com, ln.Spans)
		}
	}

	check("the text of a tab", textPane(a, tb, 80, 10).Lines[3], "//foo")

	dv := a.DiffSides().DiffFor(tb)
	if dv == nil {
		t.Fatal("no diff view")
	}
	panes := diffPanes(a, tb, dv, frame.DiffGeom{
		Top:    1,
		H:      20,
		RightW: 40,
		LeftW:  40,
		RightX: 0,
		BarX:   0,
	})
	if len(panes) != 2 {
		t.Fatalf("panes = %d, want the two sides", len(panes))
	}
	found := map[string]bool{}
	for _, p := range panes {
		for _, ln := range p.Lines {
			for _, text := range []string{"//old", "//foo"} {
				if _, ok := styleOfText(ln, text); ok {
					check(string(p.Diff.Side)+" side of the diff", ln, text)
					found[string(p.Diff.Side)+text] = true
				}
			}
		}
	}
	if !found[string(gitdiff.SideOld)+"//old"] || !found[string(gitdiff.SideNew)+"//foo"] {
		t.Errorf("the comments are not on their sides: %v", found)
	}

	check("a code block of Markdown", textline.Line{
		Spans:  syntax.Spans("\t//foo", chroma.Coalesce(lexers.Get("go"))),
		No:     0,
		Marks:  nil,
		Diag:   nil,
		Guides: nil,
		Bright: nil,
		Blank:  false,
		Words:  nil,
		Indent: 0,
		Dim:    false,
		Point:  false,
		Right:  nil,
		Rule:   false,
		Note:   "",
	}, "//foo")

	var hover []string
	inside(a).LspUI.Hover().Show("```go\ntype T struct {\n\tX int //foo\n}\n```", nil)
	for _, l := range popupText(t, popupNamed(t, a, view.PopupHover)).Lines {
		var text string
		for _, sp := range l.Spans {
			if strings.Contains(sp.Text, "//foo") && sp.Style != com {
				t.Errorf("a code block of hover: //foo has style %q, want %q", sp.Style, com)
			}
			text += sp.Text
		}
		hover = append(hover, text)
	}
	if !strings.Contains(strings.Join(hover, "\n"), "//foo") {
		t.Errorf("hover code = %q", hover)
	}
}

// The left side of a diff gets indent guides as the right side does, from
// the same line maker (#688).
func TestIndentGuidesOnTheLeftSideOfADiff(t *testing.T) {
	a, tb := goCommentDiffApp(t)
	inside(a).Cfg.Editor.IndentGuides = true
	panes := diffPanes(a, tb, a.DiffSides().DiffFor(tb), frame.DiffGeom{
		Top:    1,
		H:      20,
		RightW: 40,
		LeftW:  40,
		RightX: 0,
		BarX:   0,
	})
	if len(panes) != 2 {
		t.Fatalf("panes = %d, want the two sides", len(panes))
	}
	for _, p := range panes {
		var got []string
		for _, ln := range p.Lines {
			if !ln.Blank {
				got = append(got, fmt.Sprintf("%d:%v", ln.No, ln.Guides))
			}
		}
		// lines 3 and 4 (the comment and the assignment) are indented one level
		want := "0:[] 1:[] 2:[] 3:[0] 4:[0] 5:[] 6:[]"
		if strings.Join(got, " ") != want {
			t.Errorf("%s side: guides %v, want %s", p.Diff.Side, got, want)
		}
	}
}
