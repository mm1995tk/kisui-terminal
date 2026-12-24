package core

import (
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/feature/agent"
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
	a.Agent.OfferContext(agent.PlaceIn(b, a.Rel(b.Path), a.Lsp.Diagnostics(b.Path)).Text(a.text))
	return nil
}

// HandleContextKey drives the preview: Enter pastes, Esc cancels.
func (a *Core) HandleContextKey(k keys.Key) []Effect { return a.agentDid(a.Agent.ContextKey(k)) }

// ContextBodyRows is how many rows of text the context preview shows on a
// screen sh rows high: the box takes at most sh-4 rows (at least 4), of which a
// title row, a position row and a border are not text.
func ContextBodyRows(sh int) int { return max(1, max(4, sh-4)-3) }

// FitContext keeps the scroll of the context preview inside its text, for a
// screen sh rows high.
func (a *Core) FitContext(sh int) { a.Agent.FitContext(ContextBodyRows(sh)) }
