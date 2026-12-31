package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
)

// pointerpopups.go decides which popup the pointer is for, and what it closes. A UI
// says what the pointer did and what it is on; it asks in this order: Facts.PointerOwner
// (and PopupPointer.PointOwner), Preview.Point while a selection of a preview is dragged,
// HoverPointer.Select while one of the hover popup is, HoverPointer.Point, PopupPointer.Point.
// What none of them takes is for the panes.

// PointerAct is what the pointer did. A turn of the wheel is a press too, of no
// button. One that is neither a press nor a release is a move.
type PointerAct struct {
	Press, Release bool
	Left           bool // with the left button
	Wheel          int  // the rows the wheel turns, down when positive
}

// PopupPointer is what the pointer closes and scrolls of the popups.
type PopupPointer struct {
	Popups *lspui.State  // the hover popup and the completion list
	Review *review.State // the card
	Find   FindBox
	Pal    *Palette
	Search *search.Panel
	Trust  *trust.State
}

// PopupPointer is the pointer while popups may be open.
func (a *State) PopupPointer() PopupPointer {
	return PopupPointer{Popups: a.lang.Popups(), Review: a.pulls.Review(), Find: a.FindBox(), Pal: a.pal, Search: a.search, Trust: &a.trust}
}

// owner is the open popup that owns the pointer wherever it is, "" when there
// is none.
func (x PopupPointer) owner() view.PopupName {
	switch {
	case x.Trust.Ask() != nil:
		return view.PopupTrust
	case x.Search.Open():
		return view.PopupSearch
	case x.Pal.Open():
		return view.PopupPalette
	}
	return ""
}

// PointOwner is the pointer doing act while Facts.PointerOwner is open. inside says that
// it is on the popup. The wheel scrolls it, and a press outside it closes it; the
// question of the trust is answered with keys only.
func (x PopupPointer) PointOwner(act PointerAct, inside bool) {
	owner := x.owner()
	switch {
	case owner == "" || owner == view.PopupTrust || !act.Press:
		return
	case act.Wheel != 0:
		x.Scroll(owner, act.Wheel)
	case act.Left && (!inside || owner == view.PopupPalette): // the palette also closes with a press on it that is on no item
		x.Dismiss(owner)
	}
}

// Point is the pointer doing act that HoverPointer.Point did not take: a press drops
// the selection of the hover popup, and closes the review card unless it is on it
// (onCard); the wheel scrolls the card it is on. taken is false when the act goes on
// to the panes; the hover that the pointer opened is over then.
func (x PopupPointer) Point(act PointerAct, onCard bool) (taken bool) {
	if act.Press {
		x.Popups.Hover().DropSel()
		switch {
		case x.Review.Card() == nil:
		case onCard:
			if act.Wheel != 0 {
				x.Scroll(view.PopupCard, act.Wheel)
			}
			return true // reading the card
		case act.Wheel == 0:
			x.Review.CloseCard()
		}
	}
	x.Popups.Hover().PointerMoved()
	return false
}

// PressElsewhere closes what a press outside it closes: the hover popup, the find
// box and the review card. A UI calls it before it does what the press is on.
func (x PopupPointer) PressElsewhere() {
	x.Find.Leave()
	x.Review.CloseCard()
	x.Popups.Hover().PointerMoved()
}

// Dismiss is a press outside the popup called name, which closes it if it is one
// that a press closes.
func (x PopupPointer) Dismiss(name view.PopupName) {
	switch name {
	case view.PopupHover, view.PopupCard, view.PopupFind:
		x.PressElsewhere()
	case view.PopupCompletion:
		x.Popups.CloseCompletion()
	case view.PopupPalette:
		x.Pal.Close()
	case view.PopupSearch:
		x.Search.Close()
	case view.PopupPoint, view.PopupSignature, view.PopupComposer, view.PopupMenu, view.PopupContext, view.PopupProposal, view.PopupKeys, view.PopupTrust, view.PopupCmdline, view.PopupConfirm:
		// closed with the keys
	}
}

// Scroll is the wheel over the popup called name, by rows.
func (x PopupPointer) Scroll(name view.PopupName, by int) {
	switch name {
	case view.PopupHover:
		x.Popups.Hover().ScrollBy(by)
	case view.PopupCard:
		if c := x.Review.Card(); c != nil {
			c.ScrollBy(by)
		}
	case view.PopupSearch:
		x.Search.Move(by)
	case view.PopupPalette:
		x.Pal.yanks.Scroll(by)
	case view.PopupCompletion, view.PopupFind, view.PopupPoint, view.PopupSignature, view.PopupComposer, view.PopupMenu, view.PopupContext, view.PopupProposal, view.PopupKeys,
		view.PopupTrust, view.PopupCmdline, view.PopupConfirm:
		// moved with the keys
	}
}
