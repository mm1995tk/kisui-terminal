package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
)

// route.go is the one place that says which of the open things has the keyboard.
// First taker, and when nothing takes every key, keysAt.
// A key (HandleKey), a paste (HandlePaste), the place where what is typed shows (Typing,
// taker.typesInto), the `?` list (activeArea), the hover popup (TextPointer) and the scroll
// of a held key (wantsReleases) all ask here.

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
	case a.search.Open():
		return takerSearch
	case a.pal.Open():
		return takerPalette
	case a.pulls.Review().Composing():
		return takerComposer
	case a.ask.Asking():
		return takerConfirm
	case a.link.Proposals().Len() > 0:
		return takerProposal
	case a.link.Agent().Context() != nil:
		return takerContext
	case a.cmd.IsOpen():
		return takerCmdline
	case a.FindBox().takesKeys():
		return takerFind
	case a.regions.Layout().ResizeMode:
		return takerResizeMode
	}
	return takerNone
}

// pastes reports whether Ctrl+V pastes the clipboard in what has the keyboard: a one-line
// field, which does not know the clipboard.
func (to taker) pastes() bool {
	switch to {
	case takerSearch, takerPalette, takerCmdline, takerFind:
		return true
	case takerNone, takerLeaving, takerTrust, takerComposer, takerConfirm, takerProposal, takerContext, takerResizeMode:
		return false
	}
	return false
}

// keyHolder is what has the keys when nothing takes every key (takerNone). What hangs from the
// text (the hover popup, the completion list, a snippet) has them only in placeText.
type keyHolder int

const (
	placeText     keyHolder = iota // the editor area: a text, an image, or the first screen
	placeTerminal                  // the terminal panel: the shell owns the keyboard, whatever is open over the text
	placeCard                      // the review card that was not opened by the pointer
	placeTree                      // the file tree
	placeChanges                   // the CHANGES list
)

// keysAt is where the next key goes when nothing takes every key.
func (a *State) keysAt() keyHolder {
	focus := a.regions.Focus()
	if focus != regions.FocusTerminal && a.pulls.Review().CardTakesKeys() {
		return placeCard
	}
	switch focus {
	case regions.FocusTerminal:
		return placeTerminal
	case regions.FocusExplorer:
		return placeTree
	case regions.FocusChanges:
		return placeChanges
	case regions.FocusEditor:
		// after the switch
	}
	return placeText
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
func (a *State) keyTo(to taker, in keys.Key) (effs []event.Effect, handled bool) {
	if isClipKey(in) && to.pastes() {
		return a.Pasting().read(clipField, nil, to), true
	}
	switch to {
	case takerNone:
		return nil, false
	case takerLeaving, takerConfirm:
		return ops.AnswerKey(&a.ask, in.String()), true
	case takerTrust:
		return a.comparing().pullDid(a.folderTrust().key(in.String())), true
	case takerSearch:
		return a.SearchWindow().Take(in), true
	case takerPalette:
		return a.paletteDid(a.pal.Take(in, a.settings.commands)), true
	case takerComposer:
		return a.Reviews().HandleComposerKey(in), true
	case takerProposal:
		// y accepts, n and Esc reject (AreaProposal)
		effs, _ := a.areaKey(regions.AreaProposal, in.String())
		return effs, true
	case takerContext:
		return a.Agents().did(a.link.ContextKey(in)), true
	case takerCmdline:
		return a.onSide(func(t *desk.Tab) []event.Effect { return a.handleCmdlineKey(t, in) }), true
	case takerFind:
		return a.onSide(func(*desk.Tab) []event.Effect { a.FindBox().Take(in); return nil }), true
	case takerResizeMode:
		a.Regions().resizeKey(in.String())
		return nil, true
	}
	return nil, false
}

// pasteTo is keyTo for a paste: what takes no text ignores it.
func (a *State) pasteTo(to taker, in keys.Paste) (effs []event.Effect, handled bool) {
	switch to {
	case takerNone:
		return nil, false
	case takerSearch:
		return a.SearchWindow().Take(in), true
	case takerPalette:
		return a.paletteDid(a.pal.Take(in, a.settings.commands)), true
	case takerComposer:
		a.pulls.Review().Paste(in.Content)
	case takerCmdline:
		a.cmd.Type(in)
	case takerFind:
		return a.onSide(func(*desk.Tab) []event.Effect { a.FindBox().Take(in); return nil }), true
	case takerLeaving, takerTrust, takerConfirm, takerProposal, takerContext, takerResizeMode:
		// no text to put it in
	}
	return nil, true
}
