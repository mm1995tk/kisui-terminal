package core

import (
	"context"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/theme"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/lspui"
)

// semanticState holds the last semantic tokens of a buffer, drawn over the
// chroma colors. They are kept as roles (names of SyntaxColors fields), not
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

// SemanticMsg carries the result of a semantic tokens request.
type SemanticMsg struct {
	h       *highlighter
	version int
	Lines   []string
	Roles   [][]string
	Ok      bool // the server answered; false on errors and unsupported servers
}

// semanticCmd returns a command that asks the language server for the
// semantic tokens of t's current text, or nil when they are current, a request
// is under way, or no server provides them. Edits made meanwhile are requested
// once that one is applied.
func (a *Core) semanticCmd(t *Tab) []Effect {
	if t.Kind() != TabText {
		return nil
	}
	h := t.Hl
	s := &h.Sem
	if t.Lang == nil || s.running || len(t.Buf.Lines) > maxHighlightLines ||
		s.asked && s.version == t.Buf.Version || t.lspOn.version != t.Buf.Version {
		return nil
	}
	c := a.Lsp.client(t, "semanticTokensProvider")
	if c == nil {
		return nil
	}
	s.running, s.asked, s.version = true, true, t.Buf.Version
	lines := make([]string, len(t.Buf.Lines))
	for i, l := range t.Buf.Lines {
		lines[i] = string(l)
	}
	path, version := t.Buf.Path, t.Buf.Version
	return a.lspReq(func(ctx context.Context) Event {
		toks, err := c.SemanticTokens(ctx, path)
		var roles [][]string
		ok := err == nil && toks != nil
		if ok {
			roles = lspui.SemanticRoles(lines, toks)
		}
		return SemanticMsg{
			h:       h,
			version: version,
			Lines:   lines,
			Roles:   roles,
			Ok:      ok,
		}
	})
}

// SemanticTabs requests semantic tokens for every text tab that is behind.
func (a *Core) SemanticTabs() []Effect {
	var cmds [][]Effect
	for _, t := range a.Tabs {
		cmds = append(cmds, a.semanticCmd(t))
	}
	return Batch(cmds...)
}

// apply stores the result of a semanticCmd. A server that stops answering
// leaves the last tokens in place.
func (s *semanticState) Apply(m SemanticMsg) {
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
