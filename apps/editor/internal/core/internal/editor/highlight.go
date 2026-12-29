package editor

import (
	"context"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
)

// HighlightMsg is a finished lexing of a tab's text.
type HighlightMsg syntax.Lexed

// LexTabs starts lexing every text tab whose colors are behind its text.
func (a *State) LexTabs() []Effect {
	var cmds [][]Effect
	lex := func(t *Tab) {
		if run := t.Hl.Lex(t.Buf); run != nil {
			cmds = append(cmds, async(func() Event { return HighlightMsg(run()) }))
		}
	}
	for _, t := range a.Tabs.All() {
		if t.Kind() == TabText {
			lex(t)
		}
	}
	for _, h := range a.heads() {
		lex(h)
	}
	return Batch(cmds...)
}

// SemanticMsg carries the result of a semantic tokens request.
type SemanticMsg syntax.Semantic

// semanticCmd asks the language server for the semantic tokens of t's current
// text. It is nil when they are current, a request is under way, or no server
// provides them.
func (a *State) semanticCmd(t *Tab) []Effect {
	if t.Kind() != TabText {
		return nil
	}
	h := t.Hl
	if t.Lang == nil || !h.SemanticBehind(t.Buf) || t.lspOn.version != t.Buf.Version {
		return nil
	}
	c := a.clientWith(t, "semanticTokensProvider")
	if c == nil {
		return nil
	}
	lines := h.SemanticAsked(t.Buf)
	path := t.Buf.Path
	return a.lspReq(func(ctx context.Context) Event {
		toks, err := c.SemanticTokens(ctx, path)
		var roles [][]string
		ok := err == nil && toks != nil
		if ok {
			roles = lspui.SemanticRoles(lines, toks)
		}
		return SemanticMsg{H: h, Lines: lines, Roles: roles, Ok: ok}
	})
}

// SemanticTabs requests semantic tokens for every text tab that is behind.
func (a *State) SemanticTabs() []Effect {
	var cmds [][]Effect
	for _, t := range a.Tabs.All() {
		cmds = append(cmds, a.semanticCmd(t))
	}
	return Batch(cmds...)
}
