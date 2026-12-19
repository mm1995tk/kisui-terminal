package core

import (
	"strings"

	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// mdText holds the graphemes that the preview draws. A grapheme takes the
// style of its first byte, even when an inline marker or lexer token splits it.
type mdText []mdGlyph

type mdGlyph struct {
	text  string
	width int
	style *screen.Span
}

func mdGraphemes(spans []screen.Span) mdText {
	var plain strings.Builder
	ends := make([]int, len(spans))
	for i, sp := range spans {
		// a control character is drawn as its visible stand-in, so it is measured as one
		plain.WriteString(cells.Visible(strings.ReplaceAll(sp.Text, "\t", "    ")))
		ends[i] = plain.Len()
	}
	var glyphs mdText
	style, start := 0, 0
	for ch, width := range cells.Graphemes(plain.String()) {
		for start >= ends[style] {
			style++
		}
		glyphs = append(glyphs, mdGlyph{ch, width, &spans[style]})
		start += len(ch)
	}
	return glyphs
}

func (text mdText) width() int {
	var width int
	for _, glyph := range text {
		width += glyph.width
	}
	return width
}

// prefix keeps as many whole graphemes as fit in w columns.
func (text mdText) prefix(w int) mdText {
	for i, glyph := range text {
		w -= glyph.width
		if w < 0 {
			return text[:i]
		}
	}
	return text
}

type mdWrappedLine struct {
	text  mdText
	space bool // a space separates this row from the next one when copied
}

// wrap wraps the text with cells.Wrap: prose (atSpaces) at the line breaks of
// UAX #14, code at the width, where every space belongs to a row, including
// each of the four spaces drawn for a tab.
func (text mdText) wrap(w int, atSpaces bool) []mdWrappedLine {
	texts, widths := make([]string, len(text)), make([]int, len(text))
	for i, glyph := range text {
		texts[i], widths[i] = glyph.text, glyph.width
	}
	var lines []mdWrappedLine
	for _, r := range cells.Wrap(texts, widths, w, atSpaces) {
		lines = append(lines, mdWrappedLine{text: text[r.Start:r.End], space: r.Next > r.End && r.Next < len(text)})
	}
	return lines
}

func (text mdText) spans() []screen.Span {
	var spans []screen.Span
	for len(text) > 0 {
		style := text[0].style
		var run strings.Builder
		for len(text) > 0 && text[0].style == style {
			run.WriteString(text[0].text)
			text = text[1:]
		}
		sp := *style
		sp.Text = run.String()
		spans = append(spans, sp)
	}
	return spans
}

// trim drops the spaces at both ends.
func (text mdText) trim() mdText {
	for len(text) > 0 && text[0].text == " " {
		text = text[1:]
	}
	for len(text) > 0 && text[len(text)-1].text == " " {
		text = text[:len(text)-1]
	}
	return text
}
