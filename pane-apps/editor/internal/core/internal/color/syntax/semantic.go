package syntax

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// semanticState holds the last semantic tokens of a buffer, drawn over the
// chroma colors. They are kept as roles (names of theme.SyntaxColors fields), not
// colors, so that a theme switch recolors them without asking the server again.
type semanticState struct {
	running bool
	version int // buffer version requested last, valid if asked
	asked   bool

	lines []string   // the lines the tokens are for
	roles [][]string // per-rune role of lines ("" = keep the chroma color)

	// cache of the merged colors
	stamp                  int // changes when roles or the chroma colors change
	cVersion, cStamp, cGen int
	cValid                 bool
	merged                 [][]string
}

// Semantic is the answer to SemanticAsked: what a language server knows of the
// text of H's buffer. Give it to ApplySemantic of H.
type Semantic struct {
	H     *Highlighter
	Lines []string   // the lines that were asked about
	Roles [][]string // the role of each rune of Lines ("" = none)
	Ok    bool       // the server answered; false on errors and unsupported servers
}

// SemanticBehind reports whether a server should be asked for the semantic
// tokens of b's current text: it was not yet, and no request is under way.
// Edits made during a request are asked about once it is applied.
func (h *Highlighter) SemanticBehind(b *buffer.Buffer) bool {
	s := &h.sem
	return !s.running && len(b.Lines) <= maxLines && (!s.asked || s.version != b.Version)
}

// SemanticAsked notes that a server is asked for the semantic tokens of b's
// current text, and gives that text back for the answer (Semantic.Lines).
func (h *Highlighter) SemanticAsked(b *buffer.Buffer) []string {
	h.sem.running, h.sem.asked, h.sem.version = true, true, b.Version
	return textOf(b)
}

// ApplySemantic stores the answer to SemanticAsked. A server that stops
// answering leaves the last tokens in place.
func (h *Highlighter) ApplySemantic(m Semantic) {
	s := &h.sem
	s.running = false
	if !m.Ok {
		return
	}
	s.lines, s.roles = m.Lines, m.Roles
	s.stamp++
}

// overlay draws the semantic roles over base (chroma colors, possibly nil).
// Lines edited since the tokens were taken have no roles, like alignColors.
func (s *semanticState) overlay(b *buffer.Buffer, base [][]string) [][]string {
	if s.cValid && s.cVersion == b.Version && s.cStamp == s.stamp && s.cGen == theme.Gen() {
		return s.merged
	}
	roles := s.roles
	if len(s.lines) != len(b.Lines) || !sameLines(s.lines, b.Lines) {
		roles = alignColors(s.lines, s.roles, b.Lines)
	}
	out := make([][]string, len(b.Lines))
	for i, l := range b.Lines {
		var row []string
		if i < len(base) {
			row = base[i]
		}
		if i >= len(roles) || roles[i] == nil || len(roles[i]) != len(l) {
			out[i] = row
			continue
		}
		merged := make([]string, len(l))
		copy(merged, row)
		for j, role := range roles[i] {
			if c := semanticColor(role); c != "" {
				merged[j] = c
			}
		}
		out[i] = merged
	}
	s.cValid, s.cVersion, s.cStamp, s.cGen, s.merged = true, b.Version, s.stamp, theme.Gen(), out
	return out
}

func sameLines(lexed []string, lines [][]rune) bool {
	for i, l := range lexed {
		if l != string(lines[i]) {
			return false
		}
	}
	return true
}

// semanticColor returns the current theme's color for a role.
func semanticColor(role string) string {
	s := theme.Current().Syntax
	switch role {
	case "Type":
		return s.Type
	case "Name":
		return s.Name
	case "Function":
		return s.Function
	case "Const":
		return s.Const
	case "Keyword":
		return s.Keyword
	case "Control":
		if s.Control != "" {
			return s.Control
		}
		return s.Keyword
	}
	return ""
}
