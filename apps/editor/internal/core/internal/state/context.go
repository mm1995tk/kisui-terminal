package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// SendContext tells a connected IDE-integrated agent about the current
// selection; otherwise it opens the preview of the context to paste.
func (a *State) SendContext() []Effect {
	if a.single {
		return nil
	}
	if a.mentionContext() {
		return nil
	}
	t := a.CurText()
	if t == nil || t.Buf.Path == "" {
		a.status.Fail(msg.Err(dict.Dict.AgentContextSaveFirst))
		return nil
	}
	b := t.Buf
	a.agent.OfferContext(agent.PlaceIn(b, a.Rel(b.Path), a.out.lsp.Diagnostics(b.Path)).Text())
	return nil
}

// HandleContextKey drives the preview: Enter pastes, Esc cancels.
func (a *State) HandleContextKey(k keys.Key) []Effect { return a.agentDid(a.agent.ContextKey(k)) }

// contextRows is how many rows of text the context preview shows: its box takes
// at most the height of the screen less 4 rows (at least 4), of which a title row,
// a position row and a border are not text.
func (a *State) contextRows() int { return max(1, max(4, a.regions.Sizes().PopupH()-4)-3) }

// fitContext keeps the scroll of the context preview inside its text.
func (a *State) fitContext() { a.agent.FitContext(a.contextRows()) }
