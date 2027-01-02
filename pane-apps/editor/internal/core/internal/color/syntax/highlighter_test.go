package syntax_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// bufferOf is a buffer of lines.
func bufferOf(lines ...string) *buffer.Buffer {
	b := buffer.New()
	b.Lines = nil
	for _, l := range lines {
		b.Lines = append(b.Lines, []rune(l))
	}
	return b
}

// use makes th the active theme for the test.
func use(t *testing.T, th *theme.Theme) {
	t.Helper()
	prev := theme.Current()
	t.Cleanup(func() { theme.Activate(prev) })
	theme.Activate(th)
}

// Edits during a lexing wait for it; until the latest is lexed, the lines that
// did not change keep their colors.
func TestHighlighterCatchesUp(t *testing.T) {
	b := bufferOf("package a", "var x int")
	h := syntax.NewHighlighter("a.go")
	run := h.Lex(b)
	if run == nil || h.Colors(b) != nil {
		t.Fatal("no lexing, or colors before one ran")
	}
	b.Lines[1] = []rune("var yy int")
	b.Version++
	if h.Lex(b) != nil {
		t.Error("a second lexing while one runs")
	}
	h.Apply(run())
	if h.Version == b.Version {
		t.Error("a stale lexing claims the latest version")
	}
	if c := h.Colors(b); c[0][0] == "" || c[1] != nil {
		t.Errorf("colors after an edit = %q", c)
	}
	h.Apply(h.Lex(b)())
	if c := h.Colors(b); c[1][0] == "" {
		t.Errorf("colors did not catch up: %q", c)
	}
	if h.Lex(b) != nil {
		t.Error("a text up to date is lexed again")
	}
	theme.Activate(theme.Current())
	if h.Lex(b) == nil {
		t.Error("not lexed again for a new theme")
	}
}

// A file with no lexer, and one too long, have no colors.
func TestHighlighterWithoutColors(t *testing.T) {
	b := bufferOf("x")
	if h := syntax.NewHighlighter("a.unknown-kind"); h.Lex(b) != nil || h.Language() != "Plain Text" || syntax.Now("a.unknown-kind", b) != nil {
		t.Error("a file with no lexer is lexed")
	}
	const maxLines = 20000 // a longer text is not colored
	long := bufferOf(make([]string, maxLines+1)...)
	if h := syntax.NewHighlighter("a.go"); h.Lex(long) != nil || h.SemanticBehind(long) || syntax.Now("a.go", long) != nil {
		t.Error("a file that is too long is lexed")
	}
}

// The semantic colors go over chroma's, follow the theme, and the lines edited
// since keep chroma's colors only.
func TestSemanticOverlay(t *testing.T) {
	use(t, &theme.DarkPlus)
	b := bufferOf("type S int", "var x int")
	h := syntax.NewHighlighter("a.go")
	h.Apply(h.Lex(b)())
	if !h.SemanticBehind(b) {
		t.Fatal("a server is not asked")
	}
	lines := h.SemanticAsked(b)
	if h.SemanticBehind(b) {
		t.Error("asked again during a request")
	}
	h.ApplySemantic(syntax.Semantic{H: h, Ok: true, Lines: lines, Roles: [][]string{
		{"", "", "", "", "", "Type", "", "", "", ""},
		{"", "", "", "", "Name", "", "", "", ""},
	}})
	if h.SemanticBehind(b) {
		t.Error("asked again for the same text")
	}
	c := h.Colors(b)
	if c[0][5] != "#4ec9b0" || c[1][4] != "#9cdcfe" {
		t.Fatalf("semantic colors missing: %q %q", c[0], c[1])
	}
	if c[0][0] == "" || c[0][0] != syntax.Now("a.go", bufferOf(lines...))[0][0] {
		t.Fatalf("chroma color lost: %q", c[0])
	}
	theme.Activate(&theme.LightPlus)
	if c := h.Colors(b); c[0][5] != "#267f99" {
		t.Fatalf("theme switch not followed: %q", c[0][5])
	}
	theme.Activate(&theme.DarkPlus)
	b.Version++
	b.Lines[1] = []rune("var y int")
	c = h.Colors(b)
	if c[0][5] != "#4ec9b0" {
		t.Fatalf("unchanged line lost its color: %q", c[0])
	}
	if c[1] != nil && c[1][4] != "" {
		t.Fatalf("edited line kept an old color: %q", c[1])
	}
	if !h.SemanticBehind(b) {
		t.Error("not asked about the edit")
	}
	h.SemanticAsked(b)
	h.ApplySemantic(syntax.Semantic{H: h, Lines: nil, Roles: nil, Ok: false})
	if c := h.Colors(b); c[0][5] != "#4ec9b0" {
		t.Errorf("a server that stops answering takes the last colors away: %q", c[0])
	}
}

// A code block has the style of every rune, and none in a language without a
// lexer.
func TestBlock(t *testing.T) {
	got := syntax.Block("go", []string{"var x int //foo", ""})
	if len(got) != 2 || len(got[0]) != 15 || len(got[1]) != 0 || got[0][0] != style.StyleSyntaxKeyword || got[0][10] != style.StyleSyntaxComment {
		t.Errorf("block = %q", got)
	}
	if got := syntax.Block("unknown-kind", []string{"x"}); got != nil {
		t.Errorf("a language without a lexer = %q", got)
	}
}
