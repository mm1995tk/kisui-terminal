package theme

import (
	"strings"

	"github.com/alecthomas/chroma/v2"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
)

// The active theme. Only Activate writes these.
var (
	current *Theme
	gen     int
	// chromaStyle is replaced, never modified, so a lexing off the main loop
	// may keep the one it was given.
	chromaStyle *chroma.Style
)

// Current is the active theme.
func Current() *Theme { return current }

// Gen is a number that every Activate changes, for caches of what was made
// with the theme to tell that it is out of date.
func Gen() int { return gen }

// Chroma is the token colors of the active theme, for lexing.
func Chroma() *chroma.Style { return chromaStyle }

// Activate makes t the active theme: the current one, a new Gen, and the token
// colors made from it.
func Activate(t *Theme) {
	current = t
	gen++
	s := t.Syntax
	chromaStyle = chroma.MustNewStyle(t.Name, chroma.StyleEntries{
		chroma.Text:                s.Text,
		chroma.Comment:             s.Comment,
		chroma.CommentPreproc:      s.Preproc,
		chroma.Keyword:             s.Keyword,
		chroma.KeywordNamespace:    s.Namespace,
		chroma.KeywordType:         s.Type,
		chroma.Name:                s.Name,
		chroma.NameBuiltin:         s.Type,
		chroma.NameFunction:        s.Function,
		chroma.NameClass:           s.Type,
		chroma.NameConstant:        s.Const,
		chroma.NameTag:             s.Keyword,
		chroma.NameAttribute:       s.Name,
		chroma.NameDecorator:       s.Function,
		chroma.LiteralString:       s.String,
		chroma.LiteralStringEscape: s.Escape,
		chroma.LiteralNumber:       s.Number,
		chroma.Operator:            s.Text,
		chroma.Punctuation:         s.Text,
		chroma.GenericHeading:      "bold " + s.Keyword,
		chroma.GenericSubheading:   "bold " + s.Keyword,
		chroma.GenericInserted:     s.Number,
		chroma.GenericDeleted:      s.String,
		chroma.GenericEmph:         "italic",
		chroma.GenericStrong:       "bold",
	})
}

// init makes the default theme the active one before any config is read.
func init() { Activate(Default()) }

// syntaxOrder is the order in which syntax colors are looked up by color
// when several of them have the same one.
var syntaxOrder = []style.Style{
	style.StyleSyntaxText, style.StyleSyntaxKeyword, style.StyleSyntaxType, style.StyleSyntaxFunction,
	style.StyleSyntaxName, style.StyleSyntaxConst, style.StyleSyntaxString, style.StyleSyntaxNumber,
	style.StyleSyntaxComment, style.StyleSyntaxNamespace, style.StyleSyntaxEscape, style.StyleSyntaxPreproc,
	style.StyleSyntaxControl,
}

// derived holds what is derived from the current theme, rebuilt when
// gen changes.
var derived struct {
	gen     int
	palette style.Palette
	byColor map[string]style.Style // normalized syntax color -> its name
}

func derive() {
	if derived.palette != nil && derived.gen == gen {
		return
	}
	derived.gen = gen
	derived.palette = current.Palette()
	derived.byColor = map[string]style.Style{}
	for _, st := range syntaxOrder {
		c := normColor(derived.palette[st])
		if _, ok := derived.byColor[c]; c != "" && !ok {
			derived.byColor[c] = st
		}
	}
}

func normColor(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToLower(chroma.ParseColour(s).String())
}

// SyntaxStyle is the name of the syntax color hex ("" when it is none of the
// theme's, as for colors lexed under the theme before the last switch).
func SyntaxStyle(hex string) style.Style {
	if hex == "" {
		return ""
	}
	derive()
	return derived.byColor[normColor(hex)]
}

// Color is the color the current theme gives to st ("" when it has none).
func Color(st style.Style) string {
	if st == "" {
		return ""
	}
	if st[0] == '#' { // a color of its own, not a name (the icon of a file)
		return string(st)
	}
	derive()
	return derived.palette[st]
}
