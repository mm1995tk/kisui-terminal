package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// route.go is the one place that says which of the open things has the keyboard.
// A key (HandleKey), a paste (HandlePaste), the `?` list (activeArea) and the hover
// popup (hoverBlocked) all ask here.

// taker is what takes every key and paste, whatever has the focus.
type taker int

const (
	takerNone       taker = iota // nothing does: they go to the place with the focus
	takerLeaving                 // the question before quitting with unsaved changes
	takerTrust                   // the question whether to trust the folder
	takerSearch                  // the project search
	takerPalette                 // the palette
	takerComposer                // the comment editor of a review
	takerConfirm                 // a y/n question
	takerProposal                // a change an agent asks to make
	takerContext                 // the context to send to the agent
	takerCmdline                 // the command line
	takerFind                    // the find box
	takerResizeMode              // the keys that move the borders
)

// taker is what has the keyboard now. More than one can be open: an agent, another
// process and the pointer open things without a key.
func (a *State) taker() taker {
	switch {
	case a.ask.Leaving():
		return takerLeaving
	case a.trust.Ask() != nil:
		return takerTrust
	}
	return a.takerInside()
}

// takerInside is taker without the two questions about the whole editor.
func (a *State) takerInside() taker {
	switch {
	case a.search.Open():
		return takerSearch
	case a.pal.Open():
		return takerPalette
	case a.review().Composing():
		return takerComposer
	case a.ask.Asking():
		return takerConfirm
	case a.link.Proposals().Len() > 0:
		return takerProposal
	case a.link.Agent().Context() != nil:
		return takerContext
	case a.cmd.IsOpen():
		return takerCmdline
	case a.finding():
		return takerFind
	case a.regions.Layout().ResizeMode:
		return takerResizeMode
	}
	return takerNone
}

// keyTo hands a key to what takes every key. handled is false when nothing does.
func (a *State) keyTo(to taker, in keys.Key) (effs []Effect, handled bool) {
	switch to {
	case takerNone:
		return nil, false
	case takerLeaving, takerConfirm:
		return a.answer(in.String()), true
	case takerTrust:
		return a.handleTrustKey(in.String()), true
	case takerSearch:
		return a.HandleSearchKey(in), true
	case takerPalette:
		return a.paletteInput(in), true
	case takerComposer:
		return a.HandleComposerKey(in), true
	case takerProposal:
		// y accepts, n and Esc reject (AreaProposal)
		effs, _ := a.areaKey(regions.AreaProposal, in.String())
		return effs, true
	case takerContext:
		return a.linkDid(a.link.ContextKey(in)), true
	case takerCmdline:
		return a.onSide(func(t *desk.Tab) []Effect { return a.handleCmdlineKey(t, in) }), true
	case takerFind:
		return a.onSide(func(*desk.Tab) []Effect { return a.handleFindKey(in) }), true
	case takerResizeMode:
		a.resizeKey(in.String())
		return nil, true
	}
	return nil, false
}

// resizeKey is a key of the resize mode: the front end moves the border.
func (a *State) resizeKey(key string) {
	if a.regions.ResizeKey(key) {
		a.status.Clear()
	} else {
		a.status.Info(msg.T(dict.Dict.ResizeHint))
	}
	a.out.ui.ResizeKey(key)
}

// pasteTo is keyTo for a paste: what takes no text ignores it.
func (a *State) pasteTo(to taker, in keys.Paste) (effs []Effect, handled bool) {
	switch to {
	case takerNone:
		return nil, false
	case takerSearch:
		return a.searchInput(in), true
	case takerPalette:
		return a.paletteInput(in), true
	case takerComposer:
		a.review().Paste(in.Content)
	case takerCmdline:
		a.cmd.Type(a.pasted(in))
	case takerFind:
		return a.onSide(func(*desk.Tab) []Effect { return a.findInput(in) }), true
	case takerLeaving, takerTrust, takerConfirm, takerProposal, takerContext, takerResizeMode:
		// no text to put it in
	}
	return nil, true
}
