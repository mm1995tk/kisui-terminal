// Package syntax colors source: it lexes it, keeps the colors of a buffer up to
// date while it is edited (Highlighter), draws what a language server knows of
// it over them, and splits a line into runs of one color.
package syntax

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
)

// Colors returns per-rune colors ("" = default) of lines under style, or
// nil if lexing fails. It is where source is lexed and colored: the text of a
// tab and the right side of a diff (Highlighter), and through it the lines of
// Line (the left side of a diff), Spans (the code blocks of Markdown) and
// Block (the code blocks of hover).
func Colors(lexer chroma.Lexer, style *chroma.Style, lines []string) [][]string {
	it, err := lexer.Tokenise(nil, strings.Join(lines, "\n"))
	if err != nil {
		return nil
	}
	color := newSyntaxColors(lexer, style)
	colors := make([][]string, len(lines))
	for i, l := range lines {
		colors[i] = make([]string, len([]rune(l)))
	}
	row, col := 0, 0
	for tok := it(); tok != chroma.EOF; tok = it() {
		c := color.of(tok)
		if !strings.ContainsRune(tok.Value, '\n') && c == "" {
			col += len([]rune(tok.Value))
			continue
		}
		for _, r := range tok.Value {
			if r == '\n' {
				row++
				col = 0
				continue
			}
			if row < len(colors) && col < len(colors[row]) {
				colors[row][col] = c
			}
			col++
		}
	}
	return colors
}

// isGoLexer reports whether lexer is chroma's Go lexer (possibly coalesced).
func isGoLexer(lexer chroma.Lexer) bool {
	return lexer != nil && lexer.Config() != nil && lexer.Config().Name == "Go"
}

// syntaxColors turns the tokens of one lexer into colors under one style. Its
// of is the only place that does: Colors uses it, and every place that
// colors source goes through Colors, so the rules of one language are
// written once (#634).
type syntaxColors struct {
	style *chroma.Style
	isGo  bool
	cache map[chroma.TokenType]string
}

func newSyntaxColors(lexer chroma.Lexer, style *chroma.Style) *syntaxColors {
	syntaxColors2 := syntaxColors{style: style, isGo: isGoLexer(lexer), cache: map[chroma.TokenType]string{}}
	return &syntaxColors2
}

// of is the color ("" = default) of tok.
func (s *syntaxColors) of(tok chroma.Token) string {
	tt := tok.Type
	if s.isGo && tt == chroma.CommentPreproc && !goDirective(tok.Value) {
		tt = chroma.CommentSingle
	}
	c, ok := s.cache[tt]
	if !ok {
		if e := s.style.Get(tt); e.Colour.IsSet() {
			c = e.Colour.String()
		}
		s.cache[tt] = c
	}
	return c
}

// goDirective reports whether a Go line comment that has no space after "//"
// is a directive: "//go:build", "//nolint:x" (a lower-case word, ":" and a
// word character), a bare "//nolint", "//line ", "//export " or "//extern ".
// chroma's Go lexer marks every such comment as a preprocessor line, so a
// plain "//Note" would get the directive color; syntaxColors keeps that
// color only for these forms.
func goDirective(s string) bool {
	for _, p := range []string{"//line ", "//export ", "//extern "} {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	s = strings.TrimPrefix(s, "//")
	word := func(b byte) bool { return b >= 'a' && b <= 'z' || b >= '0' && b <= '9' }
	i := 0
	for i < len(s) && word(s[i]) {
		i++
	}
	if s[:i] == "nolint" && (i == len(s) || s[i] == ' ' || s[i] == '\t') {
		return true
	}
	return i > 0 && i+1 < len(s) && s[i] == ':' && word(s[i+1])
}
