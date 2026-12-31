package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/route"
)

// route.go hands the input to what has the keyboard. Package route says what that is.

// route says who gets the input now.
func (a *State) route() route.Route {
	return route.Route{
		Ask: &a.ask, Trust: &a.trust, Search: a.search, Palette: &a.pal.State, Review: a.pulls.Review(), Proposals: a.link.Proposals(),
		Agent: a.link.Agent(), Line: &a.cmd, Find: &a.find, Regions: &a.regions, Desk: &a.desk, Keys: &a.editKeys,
	}
}

// closeTextPopups closes what hangs from the text and takes keys once the text has lost
// them: the pointer can move the keys while one is open.
func (a *State) closeTextPopups() {
	if a.regions.Focus() != regions.FocusEditor {
		a.lang.Popups().CloseCompletion()
		a.lang.Popups().Hover().Close()
	}
}

// keyTo hands a key to what takes every key. handled is false when nothing does.
func (a *State) keyTo(to route.Taker, in keys.Key) (effs []event.Effect, handled bool) {
	if in.String() == "ctrl+v" && to.Pastes() {
		return a.Pasting().InField(to), true
	}
	switch to {
	case route.TakerNone:
		return nil, false
	case route.TakerLeaving, route.TakerConfirm:
		return ops.AnswerKey(&a.ask, in.String()), true
	case route.TakerTrust:
		return a.comparing().PullDid(a.folderTrust().Key(in.String())), true
	case route.TakerSearch:
		return a.SearchWindow().Take(in), true
	case route.TakerPalette:
		return a.paletteDid(a.pal.Take(in, a.settings.Commands)), true
	case route.TakerComposer:
		return a.Reviews().HandleComposerKey(in), true
	case route.TakerProposal:
		// y accepts, n and Esc reject (AreaProposal)
		effs, _ := a.areaKey(regions.AreaProposal, in.String())
		return effs, true
	case route.TakerContext:
		return a.Agents().Did(a.link.ContextKey(in)), true
	case route.TakerCmdline:
		return a.onSide(func(t *desk.Tab) []event.Effect { return a.handleCmdlineKey(t, in) }), true
	case route.TakerFind:
		return a.onSide(func(*desk.Tab) []event.Effect { a.FindBox().Take(in); return nil }), true
	case route.TakerResizeMode:
		a.Regions().resizeKey(in.String())
		return nil, true
	}
	return nil, false
}

// pasteTo is keyTo for a paste: what takes no text ignores it.
func (a *State) pasteTo(to route.Taker, in keys.Paste) (effs []event.Effect, handled bool) {
	switch to {
	case route.TakerNone:
		return nil, false
	case route.TakerSearch:
		return a.SearchWindow().Take(in), true
	case route.TakerPalette:
		return a.paletteDid(a.pal.Take(in, a.settings.Commands)), true
	case route.TakerComposer:
		a.pulls.Review().Paste(in.Content)
	case route.TakerCmdline:
		a.cmd.Type(in)
	case route.TakerFind:
		return a.onSide(func(*desk.Tab) []event.Effect { a.FindBox().Take(in); return nil }), true
	case route.TakerLeaving, route.TakerTrust, route.TakerConfirm, route.TakerProposal, route.TakerContext, route.TakerResizeMode:
		// no text to put it in
	}
	return nil, true
}
