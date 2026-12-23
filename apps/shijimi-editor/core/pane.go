package core

import (
	"strings"

	"github.com/alecthomas/chroma/v2"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/agent"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/lsp"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// PaneOpts is what App decides about the contents of a text pane, apart from
// the buffer itself. How it is drawn (focus, search highlight, line number
// style, diff colors) stays with EditorOpts.
// extraCursor is a cursor of a multi-cursor edit with its selection (an empty pair
// when it selects nothing).
type extraCursor struct {
	cursor buffer.Pos
	sel    [2]buffer.Pos
}

// PaneOpts are the options a text pane is built with.
type PaneOpts struct {
	cursorAt     buffer.Pos    // where the cursor is drawn
	extras       []extraCursor // cursors of a multi-cursor edit
	IndentGuides bool          // fill Line.Guides
	title        *screen.Title // the title row of the pane, nil = just the file name
	diags        []lsp.Diagnostic
	point        *[2]int        // the lines the pointing lights (Line.Point), first and last; nil = none
	marks        map[int]string // the lines with a mark of an agent (shj mark) and their notes; nil = none
	bubble       agent.Bubble   // the room for the bubble of the pointing; no rows = none
}

// BuildTextPane makes the screen.Pane of the buffer of t as it is now: the
// lines in view (scrolled by the buffer's ScrollRow, h rows of them at most)
// with their text split into spans by syntax color, the cursors and
// selections, the diagnostics and the indent guides, and the note row of each
// line with a mark (o.marks) under it, and blank rows where the bubble of the
// pointing goes (o.bubble). It changes nothing. w is the width of
// the pane with the line numbers; the line numbers themselves, the widths of
// characters and the tab stops are the drawing side's work (the mapping from
// a screen column back to a rune is buffer.ColFromVisual).
func BuildTextPane(t *Tab, w, h int, o PaneOpts) screen.Pane {
	b := t.Buf
	p := textPaneHead(t, w, h, o)
	colors := t.Hl.Colors(b)
	unit := guideUnit(b, o)
	block := paneBlock(b, colors, o)
	for row := b.ScrollRow; row < len(b.Lines) && len(p.Lines) < h; row++ {
		ln := textLine(b, colors, row, o, unit)
		if block.has(row) {
			block.brighten(&ln)
		}
		p.Lines = append(p.Lines, ln)
		if note, ok := o.marks[row]; ok && len(p.Lines) < h {
			p.Lines = append(p.Lines, noteLine(row, note))
		}
		if row != o.bubble.After {
			continue
		}
		for i := 0; i < o.bubble.Rows && len(p.Lines) < h; i++ {
			p.Lines = append(p.Lines, blankLine())
		}
	}
	return p
}

// noteLine is the note row of a mark (shj mark) on line row.
func noteLine(row int, note string) screen.Line {
	return screen.Line{
		No:     row,
		Note:   note,
		Spans:  nil,
		Marks:  nil,
		Diag:   nil,
		Guides: nil,
		Bright: nil,
		Blank:  false,
		Words:  nil,
		Indent: 0,
		Band:   "",
		Dim:    false,
		Rule:   false,
		Point:  false,
		Head:   nil,
	}
}

// blankLine is a row with no line: where only the other side of a diff has
// one, and the room for the bubble of the pointing.
func blankLine() screen.Line {
	return screen.Line{
		No:     -1,
		Blank:  true,
		Spans:  nil,
		Marks:  nil,
		Diag:   nil,
		Guides: nil,
		Bright: nil,
		Words:  nil,
		Indent: 0,
		Band:   "",
		Dim:    false,
		Rule:   false,
		Point:  false,
		Note:   "",
		Head:   nil,
	}
}

// guideUnit is the step of the indent guides of b (1 when there are none).
func guideUnit(b *buffer.Buffer, o PaneOpts) int {
	if o.IndentGuides {
		return indentUnitWidth(b)
	}
	return 1
}

// paneBlock is the block of the cursor in b, nil when there is none or when o
// asks for no indent guides.
func paneBlock(b *buffer.Buffer, colors [][]string, o PaneOpts) *guideBlock {
	if !o.IndentGuides {
		return nil
	}
	return cursorBlock(b, colors, o.cursorAt)
}

// textPaneHead is BuildTextPane without the lines: the title, the viewport and
// the cursors and selections of the buffer of t.
func textPaneHead(t *Tab, w, h int, o PaneOpts) screen.Pane {
	b := t.Buf
	// Cursors[0] is the main one; Selections is parallel to Cursors.
	cursors := []screen.Pos{ToScreenPos(o.cursorAt)}
	var selections []screen.Range
	if s, e, ok := b.Selection(); ok {
		selections = append(selections, screen.Range{Start: ToScreenPos(s), End: ToScreenPos(e)})
	} else {
		selections = append(selections, screen.Range{Start: cursors[0], End: cursors[0]})
	}
	for _, x := range o.extras {
		sp := ToScreenPos(x.cursor)
		r := screen.Range{Start: sp, End: sp}
		if s := x.sel; s[0] != s[1] {
			r = screen.Range{Start: ToScreenPos(s[0]), End: ToScreenPos(s[1])}
		}
		cursors = append(cursors, sp)
		selections = append(selections, r)
	}
	title := screen.Title{
		Text:     t.Title(),
		Dirty:    t.dirty(),
		ReadOnly: false,
		Peer:     "",
		Copy:     false,
		Copied:   false,
		Added:    0,
		Deleted:  0,
		Note:     msg.Msg{Key: "", Args: nil},
		NoteWarn: false,
	}
	if o.title != nil {
		title = *o.title
	}
	return screen.Pane{
		ID:    t.Path(),
		Kind:  screen.KindText,
		Title: title,
		Viewport: screen.Viewport{
			Top: b.ScrollRow, Rows: h, Cols: max(0, w-GutterWidth(b)),
			Left: b.ScrollCol, Total: len(b.Lines),
		},
		CurLine:    b.Cur.Row,
		Lines:      nil,
		Cursors:    cursors,
		Selections: selections,
		Image:      nil,
		Caption:    msg.Msg{Key: "", Args: nil},
		Diff:       nil,
		Preview:    nil,
		Dim:        false,
	}
}

// textLine is the line row of b with its colors (the highlighter's, may be
// nil), diagnostics and indent guides (unit apart, see guideUnit).
func textLine(b *buffer.Buffer, colors [][]string, row int, o PaneOpts, unit int) screen.Line {
	line := b.Lines[row]
	var lc []string
	if colors != nil && row < len(colors) {
		lc = colors[row]
	}
	ln := sourceLine(len(b.Lines), func(i int) []rune { return b.Lines[i] }, lc, row, o, unit)
	ln.Diag = lineDiagnostics(line, row, o.diags)
	if d, ok := HeadDiagnostic(ln.Diag); ok {
		ln.Marks = append(ln.Marks, screen.Mark{Kind: screen.MarkDiag, Style: DiagStyle(d.Severity)})
	}
	ln.Point = o.point != nil && row >= o.point[0] && row <= o.point[1]
	if _, ok := o.marks[row]; ok {
		ln.Marks = append(ln.Marks, screen.Mark{Kind: screen.MarkNote, Style: screen.StyleMark})
	}
	return ln
}

// sourceLine is line row of the n lines that line gives, colored by lc (the
// per-rune colors of LexColors, may be nil), with indent guides (unit apart)
// when o asks for them. Every line of source in an editor pane is made by it:
// a line of a tab, and either side of a diff.
func sourceLine(n int, line func(int) []rune, lc []string, row int, o PaneOpts, unit int) screen.Line {
	indent := 0
	var guides []int
	if o.IndentGuides {
		indent = guideWidthOf(n, line, row)
		guides = guideCols(indent, unit)
	}
	return screen.Line{
		No:     row,
		Spans:  spansOf(line(row), lc),
		Marks:  nil,
		Diag:   nil,
		Guides: guides,
		Bright: nil,
		Blank:  false,
		Words:  nil,
		Indent: indent,
		Band:   "",
		Dim:    false,
		Rule:   false,
		Point:  false,
		Note:   "",
		Head:   nil,
	}
}

// ToScreenPos is p as a screen.Pos.
func ToScreenPos(p buffer.Pos) screen.Pos { return screen.Pos{Line: p.Row, Col: p.Col} }

// PosLess reports whether a comes before b.
func PosLess(a, b screen.Pos) bool {
	return a.Line < b.Line || a.Line == b.Line && a.Col < b.Col
}

// spansOf splits line into runs of one color. lc is the per-rune color
// ("" = none) of the highlighter, which becomes the theme's name for that
// color.
func spansOf(line []rune, lc []string) []screen.Span {
	var spans []screen.Span
	start := 0
	for i := 1; i <= len(line); i++ {
		if i < len(line) && styleAt(lc, i) == styleAt(lc, start) {
			continue
		}
		spans = append(spans, screen.Span{
			Text:      string(line[start:i]),
			Style:     styleAt(lc, start),
			Bg:        "",
			Bold:      false,
			Italic:    false,
			Underline: false,
			Strike:    false,
			Link:      "",
		})
		start = i
	}
	return spans
}

func styleAt(lc []string, i int) screen.Style {
	if i < len(lc) {
		return syntaxStyleOf(lc[i])
	}
	return ""
}

// syntaxOrder is the order in which syntax colors are looked up by color
// when several of them have the same one.
var syntaxOrder = []screen.Style{
	screen.StyleSyntaxText, screen.StyleSyntaxKeyword, screen.StyleSyntaxType, screen.StyleSyntaxFunction,
	screen.StyleSyntaxName, screen.StyleSyntaxConst, screen.StyleSyntaxString, screen.StyleSyntaxNumber,
	screen.StyleSyntaxComment, screen.StyleSyntaxNamespace, screen.StyleSyntaxEscape, screen.StyleSyntaxPreproc,
	screen.StyleSyntaxControl,
}

// themeCache holds what is derived from the current theme, rebuilt when
// ThemeGen changes.
var themeCache struct {
	gen     int
	palette screen.Palette
	byColor map[string]screen.Style // normalized syntax color -> its name
}

func themeTables() {
	if themeCache.palette != nil && themeCache.gen == ThemeGen {
		return
	}
	themeCache.gen = ThemeGen
	themeCache.palette = CurTheme.Palette()
	themeCache.byColor = map[string]screen.Style{}
	for _, st := range syntaxOrder {
		c := normColor(themeCache.palette[st])
		if _, ok := themeCache.byColor[c]; c != "" && !ok {
			themeCache.byColor[c] = st
		}
	}
}

func normColor(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToLower(chroma.ParseColour(s).String())
}

// syntaxStyleOf is the name of the syntax color hex ("" when it is none of the
// theme's, as for colors lexed under the theme before the last switch).
func syntaxStyleOf(hex string) screen.Style {
	if hex == "" {
		return ""
	}
	themeTables()
	return themeCache.byColor[normColor(hex)]
}

// StyleColor is the color the current theme gives to st ("" when it has none).
func StyleColor(st screen.Style) string {
	if st == "" {
		return ""
	}
	themeTables()
	return themeCache.palette[st]
}

// DiagStyle is the name of the color of a diagnostic of severity sev.
func DiagStyle(sev screen.Severity) screen.Style {
	switch sev {
	case screen.SeverityWarning:
		return screen.StyleDiagWarn
	case screen.SeverityInfo:
		return screen.StyleDiagInfo
	case screen.SeverityHint:
		return screen.StyleDiagHint
	case screen.SeverityError:
		// handled after the switch
	}
	return screen.StyleDiagError
}

// lineDiagnostics is the diagnostics that touch row, with their range in
// runes of line. One that starts on an earlier row has Cont set.
func lineDiagnostics(line []rune, row int, diags []lsp.Diagnostic) []screen.Diagnostic {
	var out []screen.Diagnostic
	for _, dg := range diags {
		if dg.Range.Start.Line > row || dg.Range.End.Line < row {
			continue
		}
		s, e := 0, len(line)+1
		if dg.Range.Start.Line == row {
			s = lsp.FromUTF16(line, dg.Range.Start.Character)
		}
		if dg.Range.End.Line == row {
			e = lsp.FromUTF16(line, dg.Range.End.Character)
		}
		if e == s {
			e = s + 1
		}
		out = append(out, screen.Diagnostic{
			Start: s, End: e, Severity: screen.Severity(sevRank(dg.Severity)),
			Message: dg.Message, Cont: dg.Range.Start.Line < row,
		})
	}
	return out
}

// HeadDiagnostic is the diagnostic that shows at the end of the line and in
// the gutter: the most severe of those starting on the line, the first of
// equals.
func HeadDiagnostic(ds []screen.Diagnostic) (screen.Diagnostic, bool) {
	var best screen.Diagnostic
	found := false
	for _, d := range ds {
		if d.Cont {
			continue
		}
		if !found || d.Severity < best.Severity {
			best, found = d, true
		}
	}
	return best, found
}
