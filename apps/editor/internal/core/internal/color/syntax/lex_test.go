package syntax

import (
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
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
	got := Colors(lexers.Get("go"), style, lines)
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
	sc := newSyntaxColors(lexers.Get("go"), theme.Chroma())
	com = theme.SyntaxStyle(sc.of(chroma.Token{Type: chroma.CommentSingle, Value: "// x"}))
	pre = theme.SyntaxStyle(sc.of(chroma.Token{Type: chroma.CommentPreproc, Value: "//go:build x"}))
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
		spans := Spans(c.line, lex)
		if len(spans) != 1 || spans[0].Style != c.want {
			t.Errorf("Spans(%q) = %+v, want one span of %q", c.line, spans, c.want)
		}
		col := Colors(lex, theme.Chroma(), []string{c.line})[0][0]
		if got := theme.SyntaxStyle(col); got != c.want {
			t.Errorf("Colors(%q) = %q (%q), want %q", c.line, col, got, c.want)
		}
	}
}
