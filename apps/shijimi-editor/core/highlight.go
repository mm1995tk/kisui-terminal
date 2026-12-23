package core

import (
	"path/filepath"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
)

const maxHighlightLines = 20000

// ChromaStyle holds the current theme's token colors; set by applyTheme. It
// is replaced, never modified, so a lexing command may keep the one it read.
var ChromaStyle *chroma.Style

// highlighter colors one buffer. Lexing the whole buffer takes milliseconds,
// and bubbletea renders after every message, so lexing runs as a command
// (LexCmd) outside the render. Colors only returns what the last lexing
// produced, mapped onto the buffer's current lines.
type highlighter struct {
	Lexer   chroma.Lexer
	Running bool // a LexCmd is under way

	// The last lexing.
	Version int        // buffer version lexed; -1 before the first
	gen     int        // ThemeGen it was colored with
	lines   []string   // the lines lexed
	colors  [][]string // per-rune colors of lines ("" = default)

	// colors mapped onto the buffer at viewVersion.
	viewVersion int
	view        [][]string

	Sem semanticState
}

// HighlightMsg carries the result of a LexCmd.
type HighlightMsg struct {
	H       *highlighter
	Version int
	Gen     int
	Lines   []string
	Colors  [][]string
}

// NewHighlighter is the syntax highlighter for the file at path, picked by its
// name.
func NewHighlighter(path string) *highlighter {
	highlighter2 := highlighter{
		Version:     -1,
		viewVersion: -1,
		Lexer:       nil,
		Running:     false,
		gen:         0,
		lines:       nil,
		colors:      nil,
		view:        nil,
		Sem: semanticState{
			running:  false,
			version:  0,
			asked:    false,
			lines:    nil,
			roles:    nil,
			stamp:    0,
			cVersion: 0,
			cStamp:   0,
			cGen:     0,
			cValid:   false,
			merged:   nil,
		},
	}
	h := &highlighter2
	if path != "" {
		h.Lexer = lexers.Match(filepath.Base(path))
	}
	if h.Lexer != nil {
		h.Lexer = chroma.Coalesce(h.Lexer)
	}
	return h
}

// Language is a human-readable name of the detected language.
func (h *highlighter) Language() string {
	if h.Lexer == nil {
		return "Plain Text"
	}
	return h.Lexer.Config().Name
}

// LexCmd returns a command that lexes b's current text, or nil when the
// colors are current or a lexing is under way. Edits made meanwhile are
// lexed once that one is applied, so a burst of edits costs two lexings.
func (h *highlighter) LexCmd(b *buffer.Buffer) []Effect {
	if h.Lexer == nil || h.Running || len(b.Lines) > maxHighlightLines ||
		h.Version == b.Version && h.gen == ThemeGen {
		return nil
	}
	h.Running = true
	lines := make([]string, len(b.Lines))
	for i, l := range b.Lines {
		lines[i] = string(l)
	}
	msg := HighlightMsg{
		H:       h,
		Version: b.Version,
		Gen:     ThemeGen,
		Lines:   lines,
		Colors:  nil,
	}
	lexer, style := h.Lexer, ChromaStyle
	return async(func() Event {
		msg.Colors = LexColors(lexer, style, lines)
		return msg
	})
}

// apply stores the result of a LexCmd.
func (h *highlighter) Apply(m HighlightMsg) {
	h.Running = false
	if m.Colors == nil {
		h.Version, h.gen = m.Version, m.Gen // lexing failed; do not retry
		return
	}
	h.Version, h.gen, h.lines, h.colors = m.Version, m.Gen, m.Lines, m.Colors
	h.viewVersion = -1
	h.Sem.stamp++
}

// Colors returns per-rune colors ("" = default) for b, or nil before the first
// lexing. Until the latest edit is lexed, lines left unchanged keep their
// colors and edited lines have none.
func (h *highlighter) Colors(b *buffer.Buffer) [][]string {
	base := h.chromaColors(b)
	if h.Sem.roles == nil {
		return base
	}
	return h.Sem.overlay(b, base)
}

// chromaColors is Colors without the semantic tokens.
func (h *highlighter) chromaColors(b *buffer.Buffer) [][]string {
	if h.colors == nil || h.Version == b.Version {
		return h.colors
	}
	if h.viewVersion != b.Version {
		h.view = alignColors(h.lines, h.colors, b.Lines)
		h.viewVersion = b.Version
	}
	return h.view
}

// alignColors maps colors of the lexed lines onto lines: the lines both
// start and end with keep their colors, the ones between have none.
func alignColors(lexed []string, colors [][]string, lines [][]rune) [][]string {
	out := make([][]string, len(lines))
	pre := 0
	for pre < len(lexed) && pre < len(lines) && lexed[pre] == string(lines[pre]) {
		out[pre] = colors[pre]
		pre++
	}
	for i, j := len(lexed)-1, len(lines)-1; i >= pre && j >= pre && lexed[i] == string(lines[j]); i, j = i-1, j-1 {
		out[j] = colors[i]
	}
	return out
}

// highlightNow lexes b right away, for a file shown once without a tab.
func highlightNow(path string, b *buffer.Buffer) [][]string {
	h := NewHighlighter(path)
	if h.Lexer == nil || len(b.Lines) > maxHighlightLines {
		return nil
	}
	lines := make([]string, len(b.Lines))
	for i, l := range b.Lines {
		lines[i] = string(l)
	}
	return LexColors(h.Lexer, ChromaStyle, lines)
}

// LexColors returns per-rune colors ("" = default) of lines under style, or
// nil if lexing fails. It is where source is lexed and colored: the text of a
// tab and the right side of a diff (the highlighter), and through it the
// lines of lexLine (the left side of a diff), LexSpans (the code blocks of
// Markdown) and codeCells (the code blocks of hover).
func LexColors(lexer chroma.Lexer, style *chroma.Style, lines []string) [][]string {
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

// commentPrefix returns the line comment token for a file, or "".
func commentPrefix(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go", ".js", ".jsx", ".ts", ".tsx", ".c", ".h", ".cpp", ".hpp", ".cc",
		".java", ".rs", ".swift", ".kt", ".scala", ".cs", ".dart", ".zig", ".php", ".jsonc":
		return "//"
	case ".py", ".sh", ".bash", ".zsh", ".rb", ".yaml", ".yml", ".toml", ".nix",
		".pl", ".r", ".conf", ".ini", ".mk", ".dockerfile", ".fish", ".ps1":
		return "#"
	case ".lua", ".sql", ".hs", ".elm":
		return "--"
	case ".vim":
		return "\""
	case ".lisp", ".el", ".clj", ".scm":
		return ";"
	}
	switch filepath.Base(path) {
	case "Makefile", "makefile", "Dockerfile", ".gitignore", ".env":
		return "#"
	}
	return ""
}

// LexTabs starts lexing every text tab whose colors are behind its text.
func (a *Core) LexTabs() []Effect {
	var cmds [][]Effect
	for _, t := range a.Tabs {
		if t.Kind() == TabText {
			cmds = append(cmds, t.Hl.LexCmd(t.Buf))
		}
	}
	for _, h := range a.heads() {
		cmds = append(cmds, h.Hl.LexCmd(h.Buf))
	}
	return Batch(cmds...)
}

// isGoLexer reports whether lexer is chroma's Go lexer (possibly coalesced).
func isGoLexer(lexer chroma.Lexer) bool {
	return lexer != nil && lexer.Config() != nil && lexer.Config().Name == "Go"
}

// syntaxColors turns the tokens of one lexer into colors under one style. Its
// of is the only place that does: LexColors uses it, and every place that
// colors source goes through LexColors, so the rules of one language are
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
