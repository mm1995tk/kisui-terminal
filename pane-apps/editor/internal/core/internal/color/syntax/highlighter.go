package syntax

import (
	"path/filepath"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// maxLines is how long a text may be to be colored.
const maxLines = 20000

// Highlighter colors one buffer. Lexing the whole buffer takes milliseconds,
// and the screen is drawn after every event, so lexing runs off the main loop
// (Lex). Colors only returns what the last lexing produced, mapped onto the
// buffer's current lines.
type Highlighter struct {
	lexer   chroma.Lexer
	Running bool // a lexing is under way

	// The last lexing.
	Version int        // buffer version lexed; -1 before the first
	gen     int        // theme.Gen it was colored with
	lines   []string   // the lines lexed
	colors  [][]string // per-rune colors of lines ("" = default)

	// colors mapped onto the buffer at viewVersion.
	viewVersion int
	view        [][]string

	sem semanticState
}

// Lexed is what a lexing (Highlighter.Lex) produced. Give it to Apply of H.
type Lexed struct {
	H       *Highlighter
	version int // of the buffer
	gen     int // of the theme
	lines   []string
	colors  [][]string // nil when it failed
}

// NewHighlighter is the syntax highlighter for the file at path, picked by its
// name.
func NewHighlighter(path string) *Highlighter {
	highlighter := Highlighter{
		Version:     -1,
		viewVersion: -1,
		lexer:       nil,
		Running:     false,
		gen:         0,
		lines:       nil,
		colors:      nil,
		view:        nil,
		sem: semanticState{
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
	h := &highlighter
	if path != "" {
		h.lexer = lexers.Match(filepath.Base(path))
	}
	if h.lexer != nil {
		h.lexer = chroma.Coalesce(h.lexer)
	}
	return h
}

// Language is a human-readable name of the detected language.
func (h *Highlighter) Language() string {
	if h.lexer == nil {
		return "Plain Text"
	}
	return h.lexer.Config().Name
}

// Lex is a lexing of b's current text to run off the main loop, or nil when the
// colors are current or a lexing is under way. Edits made meanwhile are lexed
// once that one is applied, so a burst of edits costs two lexings.
func (h *Highlighter) Lex(b *buffer.Buffer) func() Lexed {
	if h.lexer == nil || h.Running || len(b.Lines) > maxLines ||
		h.Version == b.Version && h.gen == theme.Gen() {
		return nil
	}
	h.Running = true
	m := Lexed{H: h, version: b.Version, gen: theme.Gen(), lines: textOf(b), colors: nil}
	lexer, style := h.lexer, theme.Chroma()
	return func() Lexed {
		m.colors = Colors(lexer, style, m.lines)
		return m
	}
}

// textOf is the lines of b as they are now.
func textOf(b *buffer.Buffer) []string {
	lines := make([]string, len(b.Lines))
	for i, l := range b.Lines {
		lines[i] = string(l)
	}
	return lines
}

// Apply stores the result of a Lex.
func (h *Highlighter) Apply(m Lexed) {
	h.Running = false
	if m.colors == nil {
		h.Version, h.gen = m.version, m.gen // lexing failed; do not retry
		return
	}
	h.Version, h.gen, h.lines, h.colors = m.version, m.gen, m.lines, m.colors
	h.viewVersion = -1
	h.sem.stamp++
}

// Colors returns per-rune colors ("" = default) for b, or nil before the first
// lexing. Until the latest edit is lexed, lines left unchanged keep their
// colors and edited lines have none.
func (h *Highlighter) Colors(b *buffer.Buffer) [][]string {
	base := h.chromaColors(b)
	if h.sem.roles == nil {
		return base
	}
	return h.sem.overlay(b, base)
}

// chromaColors is Colors without the semantic tokens.
func (h *Highlighter) chromaColors(b *buffer.Buffer) [][]string {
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

// Now is the colors of b, the text of the file at path, lexed right away, for a
// file shown once without a tab. It is nil when there are none.
func Now(path string, b *buffer.Buffer) [][]string {
	h := NewHighlighter(path)
	if h.lexer == nil || len(b.Lines) > maxLines {
		return nil
	}
	return Colors(h.lexer, theme.Chroma(), textOf(b))
}
