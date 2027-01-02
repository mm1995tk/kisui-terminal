package syntax

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
)

// Spans splits text, one line, into runs of one syntax color, colored by
// Colors as a line of a tab is. With no lexer (or when lexing fails) it is
// one run of the plain text color.
func Spans(text string, lex chroma.Lexer) []style.Span {
	if lc := Line(text, lex); lc != nil {
		return SpansOf([]rune(text), lc)
	}
	return []style.Span{{
		Text:      text,
		Style:     "",
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}}
}

// Line is the per-rune colors of text, one line, lexed alone by lex; nil
// with no lexer or when lexing fails.
func Line(text string, lex chroma.Lexer) []string {
	if lex == nil {
		return nil
	}
	if c := Colors(lex, theme.Chroma(), []string{text}); c != nil {
		return c[0]
	}
	return nil
}

// Block is the styles of the lines of a code block in the language lang, one
// for each rune ("" for none), or nil when the language is not known.
func Block(lang string, lines []string) [][]style.Style {
	lx := lexers.Get(lang)
	if lx == nil {
		return nil
	}
	colors := Colors(chroma.Coalesce(lx), theme.Chroma(), lines)
	out := make([][]style.Style, len(colors))
	for i, lc := range colors {
		out[i] = make([]style.Style, len(lc))
		for j, c := range lc {
			out[i][j] = theme.SyntaxStyle(c)
		}
	}
	return out
}

// SpansOf splits line into runs of one color. lc is its per-rune colors
// ("" = none; may be nil), which become the theme's names for them.
func SpansOf(line []rune, lc []string) []style.Span {
	var spans []style.Span
	start := 0
	for i := 1; i <= len(line); i++ {
		// comparing the colors first spares looking up the name of each rune's
		if i < len(line) && (colorAt(lc, i) == colorAt(lc, start) || styleAt(lc, i) == styleAt(lc, start)) {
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

func styleAt(lc []string, i int) style.Style { return theme.SyntaxStyle(colorAt(lc, i)) }

func colorAt(lc []string, i int) string {
	if i < len(lc) {
		return lc[i]
	}
	return ""
}
