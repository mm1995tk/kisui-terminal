package state

import (
	"context"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
)

// HighlightMsg is a finished lexing of a tab's text.
type HighlightMsg syntax.Lexed

// LexTabs starts lexing every text tab whose colors are behind its text.
func (a *State) LexTabs() []Effect {
	var cmds [][]Effect
	lex := func(t *desk.Tab) {
		if run := t.Syntax().Lex(t.Buf); run != nil {
			cmds = append(cmds, async(func() Event { return HighlightMsg(run()) }))
		}
	}
	for _, t := range a.desk.All() {
		if t.Kind() == desk.TabText {
			lex(t)
		}
	}
	for _, h := range a.desk.Heads() {
		lex(h)
	}
	return Batch(cmds...)
}

// SemanticMsg carries the result of a semantic tokens request.
type SemanticMsg syntax.Semantic

// semanticCmd asks the language server for the semantic tokens of t's current
// text. It is nil when they are current, a request is under way, or no server
// provides them.
func (a *State) semanticCmd(t *desk.Tab) []Effect {
	if t.Kind() != desk.TabText {
		return nil
	}
	h := t.Syntax()
	if t.Lang() == nil || !h.SemanticBehind(t.Buf) || !t.IsSent() {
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
	for _, t := range a.desk.All() {
		cmds = append(cmds, a.semanticCmd(t))
	}
	return Batch(cmds...)
}
