package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
)

// LexTabs starts lexing every text tab of d whose colors are behind its text.
func LexTabs(d *desk.State) []event.Effect {
	var cmds [][]event.Effect
	lex := func(t *desk.Tab) {
		if run := t.Syntax().Lex(t.Buf); run != nil {
			cmds = append(cmds, event.Async(func() event.Event { return event.HighlightMsg(run()) }))
		}
	}
	for _, t := range d.All() {
		if t.Kind() == desk.TabText {
			lex(t)
		}
	}
	for _, h := range d.Heads() {
		lex(h)
	}
	return event.Batch(cmds...)
}
