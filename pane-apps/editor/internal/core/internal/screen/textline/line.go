// Package textline makes the lines of text that an editor pane shows: the text
// in runs of one color, the indent guides, the diagnostics and the marks beside
// the line number, and the rows between the lines (a note, the room of a
// bubble).
package textline

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/guide"
)

// Line は文章の表示する 1 行。
type Line struct {
	No     int // バッファの行番号（0 始まり）
	Spans  []style.Span
	Marks  []style.Mark // 行番号の横の印
	Diag   []Diagnostic
	Guides []int        // インデントガイドを引く桁（表示上の桁、小さい順）。文字の上でも、空行の行末より右でも引く
	Bright []int        // Guides のうち、カーソルのあるブロック（括弧の対）の線の桁。ほかより明るい StyleIndentCur で引く
	Blank  bool         // 行の無い表示行の空き（差分で相手側にだけ行がある所と、指差しの吹き出しが入る所）。No は -1
	Words  []Cols       // 差分で、行の中の変わった部分（rune の位置）
	Indent int          // ガイドが及ぶ幅（桁）。空行は前後の行の深いほうから決まる。ガイドを引かないときは 0
	Dim    bool         // 差分で、HEAD が remote とずれているときの HEAD 側の行。文字も差分の色も灰色に落として描く
	Point  bool         // 指差し（shj point）の行。地を StylePointBg にし（差分の色より先）、行番号の左に StylePoint の帯を出す
	Right  []style.Span // 右端に寄せるもの（ホバーの見出しの、コピーの印）
	Rule   bool         // 幅いっぱいの水平線（ホバーのセクションの間）。Spans は空
	Note   string       // 後で見ての印（shj mark）の一言をはさむ行。No は印のある行で、Spans は空。地を StyleMarkBg、文字を StyleMark にして行の幅いっぱいに描き、行番号は出さない
}

// HasMark は行が種類 k の印を持つかを返す。
func (l Line) HasMark(k style.MarkKind) bool {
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

// Brighten marks the guide of the block g on l, if l has one there.
func (l *Line) Brighten(g *guide.Block) {
	if slices.Contains(l.Guides, g.Col) {
		l.Bright = []int{g.Col}
	}
}

// Note is the note row of a mark (shj mark) on line row.
func Note(row int, note string) Line {
	return Line{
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
		Right:  nil,
		Rule:   false,
	}
}

// Blank is a row with no line: where only the other side of a diff has
// one, and the room for the bubble of the pointing.
func Blank() Line {
	return Line{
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
		Right:  nil,
		Rule:   false,
		Note:   "",
	}
}

// Plain is row no of a text that is only read (a preview, a hover): its spans
// and nothing beside them.
func Plain(no int, spans []style.Span) Line {
	return Line{
		No:     no,
		Spans:  spans,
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
	}
}

// Rule is row no of a text that is only read, a line across its width.
func Rule(no int) Line {
	l := Plain(no, nil)
	l.Rule = true
	return l
}

// Source is line row of the n lines that line gives, colored by lc (the
// per-rune colors of syntax.Colors, may be nil), with indent guides unit
// columns apart (0 for none) and tabs tab columns wide. Every line of source in an editor pane is made by
// it: a line of a tab, and either side of a diff.
func Source(n int, line func(int) []rune, lc []string, row, unit, tab int) Line {
	indent := 0
	var guides []int
	if unit > 0 {
		indent = guide.Width(n, line, row, tab)
		guides = guide.Cols(indent, unit)
	}
	return Line{
		No:     row,
		Spans:  syntax.SpansOf(line(row), lc),
		Marks:  nil,
		Diag:   nil,
		Guides: guides,
		Bright: nil,
		Blank:  false,
		Words:  nil,
		Indent: indent,
		Dim:    false,
		Point:  false,
		Right:  nil,
		Rule:   false,
		Note:   "",
	}
}
