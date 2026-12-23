package core

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/theme"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/gitdiff"
)

// Until an edit is lexed, unchanged lines keep their colors and edited ones
// have none, even when lines were inserted above.
func TestAlignColors(t *testing.T) {
	lexed := []string{"a", "b", "c"}
	colors := [][]string{{"1"}, {"2"}, {"3"}}
	got := alignColors(lexed, colors, [][]rune{[]rune("a"), []rune("x"), []rune("y"), []rune("c")})
	want := [][]string{{"1"}, nil, nil, {"3"}}
	for i := range want {
		if len(got[i]) != len(want[i]) || len(got[i]) > 0 && got[i][0] != want[i][0] {
			t.Fatalf("line %d = %v, want %v", i, got[i], want[i])
		}
	}
}

// chroma's Go lexer gives every "//x" comment the preprocessor color; only
// directives keep it (#634).
func TestLexColorsGoComment(t *testing.T) {
	style := chroma.MustNewStyle("test", chroma.StyleEntries{
		chroma.Comment:        "#111111",
		chroma.CommentPreproc: "#222222",
	})
	pre := style.Get(chroma.CommentPreproc).Colour.String()
	com := style.Get(chroma.CommentSingle).Colour.String()
	lines := []string{
		"//RecordMain は x", "// RecordMain は x", "//go:build linux",
		"//go:generate stringer", "//line a.go:1", "//export Foo", "//http://x",
		"//nolint", "//nolint // why", "//nolintx",
	}
	want := []string{com, com, pre, pre, pre, pre, com, pre, pre, com}
	got := LexColors(lexers.Get("go"), style, lines)
	for i := range lines {
		if got[i][0] != want[i] {
			t.Errorf("%q: color %q, want %q", lines[i], got[i][0], want[i])
		}
	}
}

// goCommentDiffApp is diff mode, split, on a.go whose base and buffer each
// have an indented "//x" comment that is not a directive, with the
// highlighter of its tab up to date.
func goCommentDiffApp(t *testing.T) (*Core, *Tab) {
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
	a.Gd.On, a.Gd.Base, a.Gd.Split = true, BaseHead, true
	a.ApplyChanges(LoadChanges(a.Gd.Gen, a.Root, BaseHead, nil).(ChangesLoadedMsg))
	a.OpenFile(file)
	tb := a.CurText()
	lines := make([]string, len(tb.Buf.Lines))
	for i, l := range tb.Buf.Lines {
		lines[i] = string(l)
	}
	tb.Hl.Apply(HighlightMsg{H: tb.Hl, Version: tb.Buf.Version, Gen: theme.Gen(), Lines: lines,
		Colors: LexColors(tb.Hl.Lexer, theme.Chroma(), lines)})
	return a, tb
}

// commentStyles are the styles of a Go comment and of a Go directive, which
// the tests below tell apart.
func commentStyles(t *testing.T) (com, pre style.Style) {
	t.Helper()
	sc := newSyntaxColors(lexers.Get("go"), theme.Chroma())
	com = theme.SyntaxStyle(sc.of(chroma.Token{Type: chroma.CommentSingle, Value: "// x"}))
	pre = theme.SyntaxStyle(sc.of(chroma.Token{Type: chroma.CommentPreproc, Value: "//go:build x"}))
	if com == "" || com == pre {
		t.Fatalf("the theme does not tell a comment (%q) from a directive (%q)", com, pre)
	}
	return com, pre
}

// styleOfText is the style of the span of ln whose text, with the leading
// whitespace dropped, is text.
func styleOfText(ln PaneLine, text string) (style.Style, bool) {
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
	com, _ := commentStyles(t)
	o := a.EditorOpts(tb, true).PaneOpts

	check := func(where string, ln PaneLine, text string) {
		t.Helper()
		if st, ok := styleOfText(ln, text); !ok || st != com {
			t.Errorf("%s: %q has style %q (found %v), want the comment's %q; spans %+v", where, text, st, ok, com, ln.Spans)
		}
	}

	check("the text of a tab", BuildTextPane(tb, 80, 10, o).Lines[3], "//foo")

	dv := a.DiffFor(tb)
	if dv == nil {
		t.Fatal("no diff view")
	}
	panes := a.BuildDiffPanes(tb, dv, DiffGeom{
		Top:    1,
		H:      20,
		RightW: 40,
		LeftW:  40,
		RightX: 0,
		BarX:   0,
	}, o)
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

	check("a code block of Markdown", PaneLine{
		Spans:  LexSpans("\t//foo", chroma.Coalesce(lexers.Get("go"))),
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
		Note:   "",
	}, "//foo")

	var hover []string
	v := NewHoverView("```go\ntype T struct {\n\tX int //foo\n}\n```", nil, 80, 20, false)
	for _, l := range v.Overlay(0, -1, -1).Lines {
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
	o := a.EditorOpts(tb, true).PaneOpts
	o.IndentGuides = true
	panes := a.BuildDiffPanes(tb, a.DiffFor(tb), DiffGeom{
		Top:    1,
		H:      20,
		RightW: 40,
		LeftW:  40,
		RightX: 0,
		BarX:   0,
	}, o)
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

// Directives keep the directive color, and "//foo" the comment color, in
// LexSpans as in LexColors.
func TestGoDirectiveColorIsTheSameInLexSpansAndLexColors(t *testing.T) {
	lex := chroma.Coalesce(lexers.Get("go"))
	com, pre := commentStyles(t)
	cases := []struct {
		line string
		want style.Style
	}{
		{line: "//foo", want: com},
		{line: "// foo", want: com},
		{line: "//go:build linux", want: pre},
		{line: "//nolint", want: pre},
	}
	for _, c := range cases {
		spans := LexSpans(c.line, lex)
		if len(spans) != 1 || spans[0].Style != c.want {
			t.Errorf("LexSpans(%q) = %+v, want one span of %q", c.line, spans, c.want)
		}
		col := LexColors(lex, theme.Chroma(), []string{c.line})[0][0]
		if got := theme.SyntaxStyle(col); got != c.want {
			t.Errorf("LexColors(%q) = %q (%q), want %q", c.line, col, got, c.want)
		}
	}
}
