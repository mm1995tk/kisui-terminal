// Package route says who gets the input: the one place that decides which of the open things
// has the keyboard. It changes nothing. First Taker, and when nothing takes every key, At. A
// key goes through what can have a use for it in the order of Next. A key, a paste, the place
// where what is typed shows, the `?` list, the hover popup and the scroll of a held key all ask
// here.
package route

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// Route is what the input can go to, which says who has the keyboard.
type Route struct {
	Ask interface { // the y/n questions, and the one before quitting
		Leaving() bool
		Asking() bool
	}
	Trust     *trust.State
	Search    *search.Panel
	Palette   *palette.State
	Review    *review.State
	Proposals *proposal.State
	Agent     *agent.State
	Line      *cmdline.State
	Find      *find.Box
	Regions   *regions.State
	Desk      *desk.State
	Keys      *editkeys.State
}

// Taker is what takes every key and paste, whatever has the focus.
type Taker int

const (
	TakerNone       Taker = iota // nothing does: they go to the place with the focus
	TakerLeaving                 // the question before quitting with unsaved changes
	TakerTrust                   // the question whether to trust the folder
	TakerSearch                  // the project search
	TakerPalette                 // the palette
	TakerComposer                // the comment editor of a review
	TakerConfirm                 // a y/n question
	TakerProposal                // a change an agent asks to make
	TakerContext                 // the context to send to the agent
	TakerCmdline                 // the command line
	TakerFind                    // the find box
	TakerResizeMode              // the keys that move the borders
)

// Taker is what has the keyboard now. More than one can be open: an agent, another
// process and the pointer open things without a key.
func (r Route) Taker() Taker {
	switch {
	case r.Ask.Leaving():
		return TakerLeaving
	case r.Trust.Ask() != nil:
		return TakerTrust
	case r.Search.Open():
		return TakerSearch
	case r.Palette.Open():
		return TakerPalette
	case r.Review.Composing():
		return TakerComposer
	case r.Ask.Asking():
		return TakerConfirm
	case r.Proposals.Len() > 0:
		return TakerProposal
	case r.Agent.Context() != nil:
		return TakerContext
	case r.Line.IsOpen():
		return TakerCmdline
	case r.Find.Open() && r.Regions.Focus() == regions.FocusEditor:
		return TakerFind
	case r.Regions.Layout().ResizeMode:
		return TakerResizeMode
	}
	return TakerNone
}

// Pastes reports whether Ctrl+V pastes the clipboard in what has the keyboard: a one-line
// field, which does not know the clipboard.
func (to Taker) Pastes() bool {
	switch to {
	case TakerSearch, TakerPalette, TakerCmdline, TakerFind:
		return true
	case TakerNone, TakerLeaving, TakerTrust, TakerComposer, TakerConfirm, TakerProposal, TakerContext, TakerResizeMode:
		return false
	}
	return false
}

// Place is what has the keys when nothing takes every key (TakerNone). What hangs from the
// text (the hover popup, the completion list, a snippet) has them only in PlaceText.
type Place int

const (
	PlaceText     Place = iota // the editor area: a text, an image, or the first screen
	PlaceTerminal              // the terminal panel: the shell owns the keyboard, whatever is open over the text
	PlaceCard                  // the review card that was not opened by the pointer
	PlaceTree                  // the file tree
	PlaceChanges               // the CHANGES list
)

// At is where the next key goes when nothing takes every key.
func (r Route) At() Place {
	focus := r.Regions.Focus()
	if focus != regions.FocusTerminal && r.Review.CardTakesKeys() {
		return PlaceCard
	}
	switch focus {
	case regions.FocusTerminal:
		return PlaceTerminal
	case regions.FocusExplorer:
		return PlaceTree
	case regions.FocusChanges:
		return PlaceChanges
	case regions.FocusEditor:
		// after the switch
	}
	return PlaceText
}

// Area is the place that gets the next key, or AreaNone when that is not a place with a `?`
// list.
func (r Route) Area() regions.Area {
	switch r.Taker() {
	case TakerProposal:
		return regions.AreaProposal
	case TakerLeaving, TakerTrust, TakerSearch, TakerPalette, TakerComposer, TakerConfirm, TakerContext, TakerCmdline, TakerFind, TakerResizeMode:
		return regions.AreaNone
	case TakerNone:
		// the place with the focus, after the switch
	}
	switch r.At() {
	case PlaceCard:
		return regions.AreaCard
	case PlaceTree:
		return regions.AreaTree
	case PlaceChanges:
		return regions.AreaChanges
	case PlaceText, PlaceTerminal:
		// decided after the switch
	}
	if r.TourHasKeys() {
		return regions.AreaTour
	}
	return regions.AreaNone
}

// TourHasKeys reports whether the tour takes n, p, q and ? now: a tour is
// shown and the editor has the keys in Normal mode, with no key sequence
// begun and the find box closed.
func (r Route) TourHasKeys() bool {
	return r.Agent.Tour() != nil && r.Regions.Focus() == regions.FocusEditor && r.Desk.CurText() != nil &&
		r.Keys.Mode() == editkeys.Normal && !r.Keys.Begun() && !r.Find.Open()
}

// TypesInto reports whether to has what is typed go into the popup name. More
// than one popup with a field can be open, and only one of them has the cursor.
func (to Taker) TypesInto(name view.PopupName) bool {
	switch to {
	case TakerSearch:
		return name == view.PopupSearch
	case TakerPalette:
		return name == view.PopupPalette
	case TakerComposer:
		return name == view.PopupComposer
	case TakerCmdline:
		return name == view.PopupCmdline
	case TakerFind:
		return name == view.PopupFind
	case TakerNone, TakerLeaving, TakerTrust, TakerConfirm, TakerProposal, TakerContext, TakerResizeMode:
		// into no popup
	}
	return false
}

// Aim is where what is typed goes. Two that are equal are the same place.
type Aim struct {
	taker Taker
	at    Place
	tab   *desk.Tab
	doc   *buffer.Doc // a tab can show another file
}

// Aim is where what is typed goes now.
func (r Route) Aim() Aim {
	return Aim{taker: r.Taker(), at: r.At(), tab: r.Desk.Side(), doc: r.Desk.SideDoc()}
}
