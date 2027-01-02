package shape_test

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/hang"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// plainSource is the text src with nothing on it.
func plainSource(src string) shape.Source {
	b := buffer.New()
	b.Lines = nil
	for l := range strings.SplitSeq(src, "\n") {
		b.Lines = append(b.Lines, []rune(l))
	}
	return shape.Source{
		ID: "a.go", Title: shape.PlainTitle("a.go", false), Buf: b, Colors: nil,
		CursorAt: b.Cur, Extras: nil, IndentGuides: false, Diags: nil, Point: nil,
		Under: hang.Rows{Notes: nil, Bubble: hang.Bubble{After: 0, Rows: 0}},
		Found: func([]textline.Line) []view.Found { return nil },
	}
}

// The Pane has the lines in view with their text whole, colors as names of
// the theme, the cursors and selections, diagnostics and indent guides.
func TestSourcePane(t *testing.T) {
	src := plainSource("a\n    b\n\n    c")
	b := src.Buf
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
	src.CursorAt, src.IndentGuides, src.Diags = b.Cur, true, []lspdata.Diagnostic{diag}
	at := buffer.Pos{Row: 3, Col: 4}
	src.Extras = []shape.ExtraCursor{{At: at, Sel: view.Range{Start: at, End: at}}}
	p := src.Pane(40, 3, src.InView(3))

	if p.Kind != shape.KindText || p.CurLine != 1 {
		t.Errorf("kind %q curLine %d", p.Kind, p.CurLine)
	}
	if want := (style.Viewport{
		Top:   1,
		Rows:  3,
		Cols:  40 - textline.GutterWidth(b),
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
	if len(p.Selections) != 2 || p.Selections[0] != (view.Range{Start: buffer.Pos{Row: 1, Col: 4}, End: buffer.Pos{Row: 1, Col: 5}}) ||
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
func TestSourcePaneBrightGuide(t *testing.T) {
	src := plainSource("f {\n    a\n}")
	for _, guides := range []bool{true, false} {
		src.CursorAt, src.IndentGuides = buffer.Pos{Row: 1, Col: 4}, guides
		p := src.Pane(40, 3, src.InView(3))
		if got := len(p.Lines[1].Bright) == 1; got != guides {
			t.Errorf("guides %v: line = %+v", guides, p.Lines[1])
		}
	}
}

// Syntax colors reach the Pane as the theme's names, and the same name gives
// the same color back.
func TestPaneSyntaxStyles(t *testing.T) {
	src := plainSource(`if "x"`)
	kw := theme.Current().Syntax.Keyword
	src.Colors = syntax.Now("a.go", src.Buf)
	p := src.Pane(20, 1, src.InView(1))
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
