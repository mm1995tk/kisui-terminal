package core

import (
	"context"
	"slices"
	"strings"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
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
			roles = SemanticRoles(lines, toks)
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
	if s.cValid && s.cVersion == b.Version && s.cStamp == s.stamp && s.cGen == ThemeGen {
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
	s.cValid, s.cVersion, s.cStamp, s.cGen, s.merged = true, b.Version, s.stamp, ThemeGen, out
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
	s := CurTheme.Syntax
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

// controlKeywords are the keywords VS Code colors as control flow (purple in
// Dark+) rather than as declarations (blue).
var controlKeywords = map[string]bool{
	"if": true, "else": true, "elif": true, "for": true, "while": true, "do": true,
	"switch": true, "case": true, "default": true, "match": true, "return": true,
	"break": true, "continue": true, "goto": true, "select": true, "defer": true,
	"go": true, "fallthrough": true, "range": true, "try": true, "catch": true,
	"finally": true, "throw": true, "yield": true, "await": true, "import": true,
	"from": true, "export": true, "except": true, "raise": true, "with": true,
}

// semanticRole maps a token to a role, or "" to keep the chroma color. Only
// kinds whose color chroma cannot tell are mapped; strings, numbers and
// comments stay as chroma colors them (it knows escapes).
func semanticRole(t lspdata.SemanticToken, text string) string {
	has := func(m string) bool {
		return slices.Contains(t.Modifiers, m)
	}
	switch t.Type {
	case "namespace", "type", "class", "enum", "interface", "struct", "typeParameter":
		return "Type"
	case "parameter", "property":
		return "Name"
	case "variable":
		if has("defaultLibrary") {
			return "" // nil, true, iota: chroma colors them as keywords
		}
		if has("readonly") {
			return "Const"
		}
		return "Name"
	case "enumMember":
		return "Const"
	case "function", "method", "macro":
		return "Function"
	case "keyword":
		if controlKeywords[text] {
			return "Control"
		}
		return "Keyword"
	case "modifier":
		return "Keyword"
	}
	return ""
}

// SemanticRoles turns tokens into per-rune roles of lines. The tokens'
// positions are in UTF-16 code units; they are converted to rune columns here.
// Tokens without a type, outside the text, or spanning lines are skipped.
func SemanticRoles(lines []string, toks []lspdata.SemanticToken) [][]string {
	out := make([][]string, len(lines))
	runes := make([][]rune, len(lines))
	for _, t := range toks {
		if t.Type == "" || t.Length <= 0 || t.Line < 0 || t.Line >= len(lines) {
			continue
		}
		if runes[t.Line] == nil {
			runes[t.Line] = []rune(lines[t.Line])
			out[t.Line] = make([]string, len(runes[t.Line]))
		}
		l := runes[t.Line]
		start := lspdata.FromUTF16(l, t.StartChar)
		end := lspdata.FromUTF16(l, t.StartChar+t.Length)
		if start >= end || end > len(l) {
			continue
		}
		role := semanticRole(t, strings.TrimSpace(string(l[start:end])))
		if role == "" {
			continue
		}
		for i := start; i < end; i++ {
			out[t.Line][i] = role
		}
	}
	return out
}
