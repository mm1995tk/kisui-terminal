package syntax_test

import (
	"slices"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
)

// Until an edit is lexed, unchanged lines keep their colors and edited ones
// have none, even when lines were inserted above.
func TestColorsOfUnchangedLines(t *testing.T) {
	b := bufferOf("package a", "var x int", "func f() {}")
	h := syntax.NewHighlighter("a.go")
	h.Apply(h.Lex(b)())
	lexed := slices.Clone(h.Colors(b))
	b.Lines = bufferOf("package a", "type T int", "type U int", "func f() {}").Lines
	b.Version++
	got, want := h.Colors(b), [][]string{lexed[0], nil, nil, lexed[2]}
	if !slices.EqualFunc(got, want, slices.Equal) || got[0][0] == "" || got[3][0] == "" {
		t.Fatalf("colors = %q, want %q", got, want)
	}
}

// chroma's Go lexer gives every "//x" comment the preprocessor color; only
// directives keep it (#634).
func TestColorsGoComment(t *testing.T) {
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
	got := syntax.Colors(lexers.Get("go"), style, lines)
	for i := range lines {
		if got[i][0] != want[i] {
			t.Errorf("%q: color %q, want %q", lines[i], got[i][0], want[i])
		}
	}
}

// commentStyles are the styles of a Go comment and of a Go directive, which
// the tests below tell apart.
func commentStyles(t *testing.T) (com, pre style.Style) {
	t.Helper()
	com = theme.SyntaxStyle(theme.Chroma().Get(chroma.CommentSingle).Colour.String())
	pre = theme.SyntaxStyle(theme.Chroma().Get(chroma.CommentPreproc).Colour.String())
	if com == "" || com == pre {
		t.Fatalf("the theme does not tell a comment (%q) from a directive (%q)", com, pre)
	}
	return com, pre
}

// Directives keep the directive color, and "//foo" the comment color, in
// Spans as in Colors.
func TestGoDirectiveColorIsTheSameInSpansAndColors(t *testing.T) {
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
		spans := syntax.Spans(c.line, lex)
		if len(spans) != 1 || spans[0].Style != c.want {
			t.Errorf("Spans(%q) = %+v, want one span of %q", c.line, spans, c.want)
		}
		col := syntax.Colors(lex, theme.Chroma(), []string{c.line})[0][0]
		if got := theme.SyntaxStyle(col); got != c.want {
			t.Errorf("Colors(%q) = %q (%q), want %q", c.line, col, got, c.want)
		}
	}
}
