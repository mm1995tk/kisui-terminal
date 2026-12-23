package core

import (
	"strings"

	"github.com/alecthomas/chroma/v2"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/hang"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/gitdiff"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/markdown"
)

// PaneKind は Pane の中身の種類。
type PaneKind string

const (
	KindText    PaneKind = "text"
	KindImage   PaneKind = "image"
	KindDiff    PaneKind = "diff"
	KindPreview PaneKind = "preview"
	KindWelcome PaneKind = "welcome"
)

// Pane はエディタの 1 つの区画。差分は左右の Pane を 2 つ返す。
type Pane struct {
	ID         string
	Title      Title
	Kind       PaneKind
	Viewport   style.Viewport
	Lines      []PaneLine            // 見えている行だけ。Kind が KindPreview のときは空で、行は Preview.Lines
	CurLine    int                   // カーソルのある行（バッファの行番号）。行の強調と相対行番号の基準。Cursors の描く位置とは別（選択が前向きのとき、描く位置は 1 つ前の文字になる）
	Cursors    []buffer.Pos          // 描くカーソルの位置。先頭が主のカーソルで、残りが複数カーソルの追加分
	Selections []Range               // Cursors と同じ並び。選択が無いカーソルは Start == End の空の範囲
	Image      *PaneImage            // Kind が KindImage のとき。読めなかったときは nil
	Caption    msg.Msg               // Kind が KindImage のとき、画像の説明の行（形式・大きさ・容量。読めなかったときはその理由）
	Diff       *gitdiff.DiffInfo     // Kind が KindDiff のとき
	Preview    *markdown.PreviewInfo // Kind が KindPreview のとき
	Dim        bool                  // Kind が KindDiff のとき、HEAD が remote とずれていて、この Pane が HEAD 側。Pane 全体（見出しと変更の帯も）を灰色に落として描く
}

// Title はペインのタイトル行。
type Title struct {
	Text     string // ファイル名など
	Dirty    bool
	ReadOnly bool
	Peer     string // 差分の相手など
	Copy     bool   // 相対パスをコピーするアイコンをパスの先頭に出す（ファイルのパスがあるとき）
	Copied   bool   // パスをコピーした直後で、アイコンがコピーできたことを示す

	// 差分の Pane（変更後の側）のタイトル。
	Added    int     // 足した行の数
	Deleted  int     // 消した行の数
	Note     msg.Msg // レビューの注記
	NoteWarn bool    // 注記が警告（PR の先頭と作業ツリーが食い違っている）
}

// PaneLine はエディタの Pane の表示する 1 行。
type PaneLine struct {
	No     int // バッファの行番号（0 始まり）
	Spans  []style.Span
	Marks  []style.Mark // 行番号の横の印
	Diag   []LineDiagnostic
	Guides []int  // インデントガイドを引く桁（表示上の桁、小さい順）。文字の上でも、空行の行末より右でも引く
	Bright []int  // Guides のうち、カーソルのあるブロック（括弧の対）の線の桁。ほかより明るい StyleIndentCur で引く
	Blank  bool   // 行の無い表示行の空き（差分で相手側にだけ行がある所と、指差しの吹き出しが入る所）。No は -1
	Words  []Cols // 差分で、行の中の変わった部分（rune の位置）
	Indent int    // ガイドが及ぶ幅（桁）。空行は前後の行の深いほうから決まる。ガイドを引かないときは 0
	Dim    bool   // 差分で、HEAD が remote とずれているときの HEAD 側の行。文字も差分の色も灰色に落として描く
	Point  bool   // 指差し（shj point）の行。地を StylePointBg にし（差分の色より先）、行番号の左に StylePoint の帯を出す
	Note   string // 後で見ての印（shj mark）の一言をはさむ行。No は印のある行で、Spans は空。地を StyleMarkBg、文字を StyleMark にして行の幅いっぱいに描き、行番号は出さない
}

// HasMark は行が種類 k の印を持つかを返す。
func (l PaneLine) HasMark(k style.MarkKind) bool {
	for _, m := range l.Marks {
		if m.Kind == k {
			return true
		}
	}
	return false
}

// Cols は行の中の rune の範囲 [Start, End)。
type Cols struct {
	Start int
	End   int
}

// Range は [Start, End) の範囲。
type Range struct {
	Start buffer.Pos
	End   buffer.Pos
}

// PaneImage は画像の Pane の画像。実体は Blob で引く（Core.BlobImage）。
type PaneImage struct {
	Blob   string
	Width  int
	Height int

	Format string // 画像の形式（png など）。Pane.Kind が KindImage のとき
	Size   int64  // ファイルの大きさ（バイト）。同上
}

// Severity は診断の重さ（LSP の DiagnosticSeverity と同じ数）。
type Severity int

const (
	SeverityError Severity = iota + 1
	SeverityWarning
	SeverityInfo
	SeverityHint
)

// LineDiagnostic は 1 つの診断。範囲は行の中の rune の位置。
type LineDiagnostic struct {
	Start    int
	End      int
	Severity Severity
	Message  string
	Cont     bool // 前の行から続く診断。下線だけ引き、行末の文言と行番号の横の印には使わない
}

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
	title        *Title        // the title row of the pane, nil = just the file name
	diags        []lspdata.Diagnostic
	point        *[2]int        // the lines the pointing lights (Line.Point), first and last; nil = none
	marks        map[int]string // the lines with a mark of an agent (shj mark) and their notes; nil = none
	bubble       hang.Bubble    // the room for the bubble of the pointing; no rows = none
}

// BuildTextPane makes the Pane of the buffer of t as it is now: the
// lines in view (scrolled by the buffer's ScrollRow, h rows of them at most)
// with their text split into spans by syntax color, the cursors and
// selections, the diagnostics and the indent guides, and the note row of each
// line with a mark (o.marks) under it, and blank rows where the bubble of the
// pointing goes (o.bubble). It changes nothing. w is the width of
// the pane with the line numbers; the line numbers themselves, the widths of
// characters and the tab stops are the drawing side's work (the mapping from
// a screen column back to a rune is buffer.ColFromVisual).
func BuildTextPane(t *Tab, w, h int, o PaneOpts) Pane {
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
func noteLine(row int, note string) PaneLine {
	return PaneLine{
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
		Dim:    false,
		Point:  false,
	}
}

// blankLine is a row with no line: where only the other side of a diff has
// one, and the room for the bubble of the pointing.
func blankLine() PaneLine {
	return PaneLine{
		No:     -1,
		Blank:  true,
		Spans:  nil,
		Marks:  nil,
		Diag:   nil,
		Guides: nil,
		Bright: nil,
		Words:  nil,
		Indent: 0,
		Dim:    false,
		Point:  false,
		Note:   "",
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
func textPaneHead(t *Tab, w, h int, o PaneOpts) Pane {
	b := t.Buf
	// Cursors[0] is the main one; Selections is parallel to Cursors.
	cursors := []buffer.Pos{o.cursorAt}
	var selections []Range
	if s, e, ok := b.Selection(); ok {
		selections = append(selections, Range{Start: s, End: e})
	} else {
		selections = append(selections, Range{Start: cursors[0], End: cursors[0]})
	}
	for _, x := range o.extras {
		sp := x.cursor
		r := Range{Start: sp, End: sp}
		if s := x.sel; s[0] != s[1] {
			r = Range{Start: s[0], End: s[1]}
		}
		cursors = append(cursors, sp)
		selections = append(selections, r)
	}
	title := Title{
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
	return Pane{
		ID:    t.Path(),
		Kind:  KindText,
		Title: title,
		Viewport: style.Viewport{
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
func textLine(b *buffer.Buffer, colors [][]string, row int, o PaneOpts, unit int) PaneLine {
	line := b.Lines[row]
	var lc []string
	if colors != nil && row < len(colors) {
		lc = colors[row]
	}
	ln := sourceLine(len(b.Lines), func(i int) []rune { return b.Lines[i] }, lc, row, o, unit)
	ln.Diag = lineDiagnostics(line, row, o.diags)
	if d, ok := HeadDiagnostic(ln.Diag); ok {
		ln.Marks = append(ln.Marks, style.Mark{Kind: style.MarkDiag, Style: DiagStyle(d.Severity)})
	}
	ln.Point = o.point != nil && row >= o.point[0] && row <= o.point[1]
	if _, ok := o.marks[row]; ok {
		ln.Marks = append(ln.Marks, style.Mark{Kind: style.MarkNote, Style: style.StyleMark})
	}
	return ln
}

// sourceLine is line row of the n lines that line gives, colored by lc (the
// per-rune colors of LexColors, may be nil), with indent guides (unit apart)
// when o asks for them. Every line of source in an editor pane is made by it:
// a line of a tab, and either side of a diff.
func sourceLine(n int, line func(int) []rune, lc []string, row int, o PaneOpts, unit int) PaneLine {
	indent := 0
	var guides []int
	if o.IndentGuides {
		indent = guideWidthOf(n, line, row)
		guides = guideCols(indent, unit)
	}
	return PaneLine{
		No:     row,
		Spans:  spansOf(line(row), lc),
		Marks:  nil,
		Diag:   nil,
		Guides: guides,
		Bright: nil,
		Blank:  false,
		Words:  nil,
		Indent: indent,
		Dim:    false,
		Point:  false,
		Note:   "",
	}
}

// spansOf splits line into runs of one color. lc is the per-rune color
// ("" = none) of the highlighter, which becomes the theme's name for that
// color.
func spansOf(line []rune, lc []string) []style.Span {
	var spans []style.Span
	start := 0
	for i := 1; i <= len(line); i++ {
		if i < len(line) && styleAt(lc, i) == styleAt(lc, start) {
			continue
		}
		spans = append(spans, style.Span{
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

func styleAt(lc []string, i int) style.Style {
	if i < len(lc) {
		return syntaxStyleOf(lc[i])
	}
	return ""
}

// syntaxOrder is the order in which syntax colors are looked up by color
// when several of them have the same one.
var syntaxOrder = []style.Style{
	style.StyleSyntaxText, style.StyleSyntaxKeyword, style.StyleSyntaxType, style.StyleSyntaxFunction,
	style.StyleSyntaxName, style.StyleSyntaxConst, style.StyleSyntaxString, style.StyleSyntaxNumber,
	style.StyleSyntaxComment, style.StyleSyntaxNamespace, style.StyleSyntaxEscape, style.StyleSyntaxPreproc,
	style.StyleSyntaxControl,
}

// themeCache holds what is derived from the current theme, rebuilt when
// ThemeGen changes.
var themeCache struct {
	gen     int
	palette style.Palette
	byColor map[string]style.Style // normalized syntax color -> its name
}

func themeTables() {
	if themeCache.palette != nil && themeCache.gen == ThemeGen {
		return
	}
	themeCache.gen = ThemeGen
	themeCache.palette = CurTheme.Palette()
	themeCache.byColor = map[string]style.Style{}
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
func syntaxStyleOf(hex string) style.Style {
	if hex == "" {
		return ""
	}
	themeTables()
	return themeCache.byColor[normColor(hex)]
}

// StyleColor is the color the current theme gives to st ("" when it has none).
func StyleColor(st style.Style) string {
	if st == "" {
		return ""
	}
	themeTables()
	return themeCache.palette[st]
}

// DiagStyle is the name of the color of a diagnostic of severity sev.
func DiagStyle(sev Severity) style.Style {
	switch sev {
	case SeverityWarning:
		return style.StyleDiagWarn
	case SeverityInfo:
		return style.StyleDiagInfo
	case SeverityHint:
		return style.StyleDiagHint
	case SeverityError:
		// handled after the switch
	}
	return style.StyleDiagError
}

// lineDiagnostics is the diagnostics that touch row, with their range in
// runes of line. One that starts on an earlier row has Cont set.
func lineDiagnostics(line []rune, row int, diags []lspdata.Diagnostic) []LineDiagnostic {
	var out []LineDiagnostic
	for _, dg := range diags {
		if dg.Range.Start.Line > row || dg.Range.End.Line < row {
			continue
		}
		s, e := 0, len(line)+1
		if dg.Range.Start.Line == row {
			s = lspdata.FromUTF16(line, dg.Range.Start.Character)
		}
		if dg.Range.End.Line == row {
			e = lspdata.FromUTF16(line, dg.Range.End.Character)
		}
		if e == s {
			e = s + 1
		}
		out = append(out, LineDiagnostic{
			Start: s, End: e, Severity: Severity(sevRank(dg.Severity)),
			Message: dg.Message, Cont: dg.Range.Start.Line < row,
		})
	}
	return out
}

// HeadDiagnostic is the diagnostic that shows at the end of the line and in
// the gutter: the most severe of those starting on the line, the first of
// equals.
func HeadDiagnostic(ds []LineDiagnostic) (LineDiagnostic, bool) {
	var best LineDiagnostic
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
