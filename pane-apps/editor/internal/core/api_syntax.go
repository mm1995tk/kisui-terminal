package core

import (
	"github.com/alecthomas/chroma/v2"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
)

// LexSpans splits text, one line, into runs of one syntax color, colored as a
// line of a tab is. With no lexer (or when lexing fails) it is one run of the
// plain text color.
func LexSpans(text string, lex chroma.Lexer) []Span { return syntax.Spans(text, lex) }
