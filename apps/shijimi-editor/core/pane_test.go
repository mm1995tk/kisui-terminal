package core

import (
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/hang"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/syntax"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/theme"
)

func paneTab(src string) *Tab {
	b := buffer.New()
	b.Lines = nil
	for l := range strings.SplitSeq(src, "\n") {
		b.Lines = append(b.Lines, []rune(l))
	}
	return NewTab(b)
}

// The Pane has the lines in view with their text whole, colors as names of
// the theme, the cursors and selections, diagnostics and indent guides.
func TestBuildTextPane(t *testing.T) {
	tb := paneTab("a\n    b\n\n    c")
	b := tb.Buf
	b.ScrollRow = 1
	b.Cur = buffer.Pos{Row: 1, Col: 5}
	anchor := buffer.Pos{Row: 1, Col: 4}
	b.Anchor = &anchor
	diag := lspdata.Diagnostic{
		Range:    lspdata.Range{Start: lspdata.Position{Line: 1, Character: 4}, End: lspdata.Position{Line: 2, Character: 0}},
		Severity: 2, Message: "careful",
		Source:          "",
		Code:            nil,
		Data:            nil,
		CodeDescription: nil,
	}
	p := BuildTextPane(tb, 40, 3, PaneOpts{
		cursorAt: b.Cur, IndentGuides: true, diags: []lspdata.Diagnostic{diag},
		extras: []extraCursor{{cursor: buffer.Pos{Row: 3, Col: 4}, sel: [2]buffer.Pos{{Row: 3, Col: 4}, {Row: 3, Col: 4}}}},
		title:  nil,
		point:  nil,
		marks:  nil,
		bubble: hang.Bubble{After: 0, Rows: 0},
	})

	if p.Kind != KindText || p.CurLine != 1 {
		t.Errorf("kind %q curLine %d", p.Kind, p.CurLine)
	}
	if want := (style.Viewport{
		Top:   1,
		Rows:  3,
		Cols:  40 - GutterWidth(b),
		Total: 4,
		Left:  0,
	}); p.Viewport != want {
		t.Errorf("viewport = %+v, want %+v", p.Viewport, want)
	}
	if len(p.Lines) != 3 || p.Lines[0].No != 1 || p.Lines[2].No != 3 {
		t.Fatalf("lines = %+v", p.Lines)
	}
	if got := p.Lines[0].Spans; len(got) != 1 || got[0].Text != "    b" {
		t.Errorf("spans = %+v", got)
	}
	if got := p.Lines[0].Guides; len(got) != 1 || got[0] != 0 || p.Lines[0].Indent != 4 {
		t.Errorf("guides = %v indent %d", got, p.Lines[0].Indent)
	}
	// the blank line takes the deeper of its neighbours
	if l := p.Lines[1]; l.Indent != 4 || len(l.Spans) != 0 {
		t.Errorf("blank line = %+v", l)
	}
	if len(p.Cursors) != 2 || p.Cursors[0] != (buffer.Pos{Row: 1, Col: 5}) || p.Cursors[1] != (buffer.Pos{Row: 3, Col: 4}) {
		t.Errorf("cursors = %v", p.Cursors)
	}
	if len(p.Selections) != 2 || p.Selections[0] != (Range{Start: buffer.Pos{Row: 1, Col: 4}, End: buffer.Pos{Row: 1, Col: 5}}) ||
		p.Selections[1].Start != p.Selections[1].End {
		t.Errorf("selections = %v", p.Selections)
	}
	l0 := p.Lines[0]
	if len(l0.Diag) != 1 || l0.Diag[0].Cont || l0.Diag[0].Start != 4 || l0.Diag[0].Severity != lspdata.SeverityWarning {
		t.Errorf("diag = %+v", l0.Diag)
	}
	if len(l0.Marks) != 1 || l0.Marks[0].Kind != style.MarkDiag || l0.Marks[0].Style != style.StyleDiagWarn {
		t.Errorf("marks = %+v", l0.Marks)
	}
	// the diagnostic goes on to the next line, as an underline only
	if l1 := p.Lines[1]; len(l1.Diag) != 1 || !l1.Diag[0].Cont || len(l1.Marks) != 0 {
		t.Errorf("continued diag = %+v marks %+v", l1.Diag, l1.Marks)
	}
}

// The block of the cursor is lit from where the cursor is drawn, and only when
// the pane has indent guides.
func TestBuildTextPaneBrightGuide(t *testing.T) {
	tb := paneTab("f {\n    a\n}")
	for _, guides := range []bool{true, false} {
		p := BuildTextPane(tb, 40, 3, PaneOpts{
			cursorAt:     buffer.Pos{Row: 1, Col: 4},
			extras:       nil,
			IndentGuides: guides,
			title:        nil,
			diags:        nil,
			point:        nil,
			marks:        nil,
			bubble:       hang.Bubble{After: 0, Rows: 0},
		})
		if got := len(p.Lines[1].Bright) == 1; got != guides {
			t.Errorf("guides %v: line = %+v", guides, p.Lines[1])
		}
	}
}

// Syntax colors reach the Pane as the theme's names, and the same name gives
// the same color back.
func TestPaneSyntaxStyles(t *testing.T) {
	tb := paneTab(`if "x"`)
	kw := theme.Current().Syntax.Keyword
	tb.Hl = syntax.NewHighlighter("a.go")
	tb.Hl.Apply(tb.Hl.Lex(tb.Buf)())
	p := BuildTextPane(tb, 20, 1, PaneOpts{
		cursorAt:     buffer.Pos{Row: 0, Col: 0},
		extras:       nil,
		IndentGuides: false,
		title:        nil,
		diags:        nil,
		point:        nil,
		marks:        nil,
		bubble:       hang.Bubble{After: 0, Rows: 0},
	})
	got := p.Lines[0].Spans
	want := []style.Span{
		{
			Text:      "if",
			Style:     style.StyleSyntaxKeyword,
			Bg:        "",
			Bold:      false,
			Italic:    false,
			Underline: false,
			Strike:    false,
			Link:      "",
		},
		{
			Text:      " ",
			Style:     style.StyleSyntaxText,
			Bg:        "",
			Bold:      false,
			Italic:    false,
			Underline: false,
			Strike:    false,
			Link:      "",
		},
		{
			Text:      `"x"`,
			Style:     style.StyleSyntaxString,
			Bg:        "",
			Bold:      false,
			Italic:    false,
			Underline: false,
			Strike:    false,
			Link:      "",
		},
	}
	if len(got) != len(want) {
		t.Fatalf("spans = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("span %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	if theme.Color(style.StyleSyntaxKeyword) != kw {
		t.Errorf("keyword color = %q, want %q", theme.Color(style.StyleSyntaxKeyword), kw)
	}
}

// A click maps the screen column to the rune of the clicked line, from the
// characters of that line.
func TestMouseColumnToRune(t *testing.T) {
	line := []rune("a世é\tb")
	for _, c := range []struct{ vis, col int }{
		{vis: 0, col: 0}, {vis: 1, col: 1}, // a | 世 starts at 1
		{vis: 2, col: 1},                   // 世 takes the cells 1 and 2; both put the cursor before it
		{vis: 3, col: 2},                   // the cell after it puts the cursor after it
		{vis: 4, col: 3},                   // e at 3, combining at 4
		{vis: 5, col: 4},                   // the tab starts at 5
		{vis: 6, col: 4}, {vis: 7, col: 5}, // inside the tab (cells 5 to 7): the nearer edge
		{vis: 8, col: 5},          // b
		{vis: 99, col: len(line)}, // past the end
	} {
		if got := buffer.ColFromVisual(line, c.vis); got != c.col {
			t.Errorf("ColFromVisual(%d) = %d, want %d", c.vis, got, c.col)
		}
	}
}
