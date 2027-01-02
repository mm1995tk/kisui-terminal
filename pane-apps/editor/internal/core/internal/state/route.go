package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/route"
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

// give hands a key to the receiver to. handled is false when it passes the key on.
func (a *State) give(to route.Receiver, in keys.Key) (effs []event.Effect, handled bool) {
	key := in.String()
	switch to {
	case route.Nobody:
		return nil, false
	case route.Field:
		return nil, a.embedded != nil && a.Field().Key(in)
	case route.Taken:
		return a.keyTo(a.route().Taker(), in)
	case route.Terminal:
		return a.terminalKey(in), true
	case route.Card:
		return a.handleCardKey(in)
	case route.Bubble:
		return nil, a.bubbleKey(key)
	case route.Hover:
		outs, handled := a.lang.Popups().Hover().Key(key)
		return a.language().PopupsDid(outs), handled
	case route.Completion:
		outs, handled := a.lang.CompletionKey(&a.desk, key)
		return a.language().PopupsDid(outs), handled
	case route.Snippet:
		return nil, a.snippetKey(key)
	case route.Commands:
		return a.commandKey(key)
	case route.Tree:
		return a.HandleExplorerKey(in), true
	case route.Changes:
		return a.handleChangesKey(in), true
	case route.FirstScreen:
		return a.firstScreenKey(key), true
	case route.Image:
		return a.imageKey(key), true
	case route.Tour:
		return a.tourKey(key)
	case route.Text:
		return a.onSide(func(t *desk.Tab) []event.Effect { return a.HandleEditKey(t, in) }), true
	}
	return nil, false
}

// bubbleKey closes the bubble of a pointing: Esc only closes it, any other key closes it and
// goes on.
func (a *State) bubbleKey(key string) (handled bool) {
	point := a.link.Agent().Point()
	if p := point.Cur(); p == nil || !p.Bubble {
		return false
	}
	point.CloseBubble()
	return key == "esc"
}

// snippetKey moves between the stops of the snippet being filled in.
func (a *State) snippetKey(key string) (handled bool) {
	if !a.snip.Key(key, a.textKeys().TypedInto()) {
		return false
	}
	a.desk.Follow()
	return true
}

// commandKey is a key that does the same in every place but the terminal.
func (a *State) commandKey(key string) (effs []event.Effect, handled bool) {
	if a.single && singleBlocked(key) {
		return nil, true
	}
	switch key {
	case "ctrl+q":
		return a.Leaving().Quit(), true
	case "ctrl+s", "super+s":
		return shown(a.saves().Save()), true
	case "ctrl+`":
		a.stage().ToggleTerm()
		return nil, true
	}
	return nil, false
}

// firstScreenKey is a key on the first screen: its keys are those of the Space tree.
func (a *State) firstScreenKey(key string) []event.Effect {
	if a.editKeys.InSpaceTree() {
		return a.spaceKey(key)
	}
	switch key {
	case "space":
		a.editKeys.EnterSpace("")
	case "esc", "tab":
		a.stage().ToSide(regions.FocusExplorer)
	}
	return nil
}

// imageKey is a key on an image.
func (a *State) imageKey(key string) []event.Effect {
	if a.editKeys.InSpaceTree() {
		return a.spaceKey(key)
	}
	switch key {
	case "q", "esc":
		return a.Closing().Close(true)
	case "space":
		a.editKeys.EnterSpace("")
	}
	return nil
}

// tourKey is a key while the tour lasts: n, p, q and ? are the tour's (the editor's n and p
// come back when it ends); any other key goes on to the text.
func (a *State) tourKey(key string) (effs []event.Effect, handled bool) {
	if key == "p" && a.link.Agent().Tour().At == 0 {
		a.edits().RefusedByTour() // there is no stop before: the person means to paste
	}
	return a.areaKey(regions.AreaTour, key)
}

// terminalKey is a key while the terminal has the keys. The shell owns the keyboard; only
// these two stay global. Ctrl+J is not one of them: many terminals send Shift+Enter as LF,
// which arrives as ctrl+j, and the program in the shell takes it as a newline.
func (a *State) terminalKey(in keys.Key) []event.Effect {
	switch in.String() {
	case "ctrl+q":
		return a.Leaving().Quit()
	case "ctrl+`":
		a.stage().ToggleTerm()
		return nil
	}
	a.out.ui.TermKey(in)
	return nil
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
		a.Regions().ResizeKey(in.String())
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
