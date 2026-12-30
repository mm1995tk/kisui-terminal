package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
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
