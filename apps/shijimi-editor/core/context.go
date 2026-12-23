package core

import (
	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/agent"
)

// SendContext tells a connected IDE-integrated agent about the current
// selection; otherwise it opens the preview of the context to paste.
func (a *Core) SendContext() []Effect {
	if a.single {
		return nil
	}
	if a.mentionContext() {
		return nil
	}
	t := a.CurText()
	if t == nil || t.Buf.Path == "" {
		a.Status.Fail(msg.Err("ctx.savefirst"))
		return nil
	}
	b := t.Buf
	a.Agent.OfferContext(agent.PlaceIn(b, a.Rel(b.Path), a.Lsp.diagnostics(b.Path)).Text(a.text))
	return nil
}

// HandleContextKey drives the preview: Enter pastes, Esc cancels.
func (a *Core) HandleContextKey(k keys.Key) []Effect { return a.agentDid(a.Agent.ContextKey(k)) }
