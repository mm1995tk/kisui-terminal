package state

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
)

// popups.go says which popups are over the screen and in which order. What each looks like
// is in package scene for those that hang from a text, and in package shape for the others.

// Popups is what is over the screen now, in the room r, from the bottom to the
// top.
func (a *State) Popups(r frame.Room) []view.Popup {
	var out []view.Popup
	taker := a.route().Taker()
	add := func(p view.Popup, ok bool) {
		if ok {
			if !taker.TypesInto(p.Name) {
				p.Fields = unfocused(p.Fields)
			}
			out = append(out, p)
		}
	}
	if a.find.Open() && a.desk.Side().IsText() {
		add(shape.Find(a.FindBox().Shown()), true)
	}
	lang, review := a.languagePopups(), a.reviewPopups()
	add(a.texts().PointPopup(r.Main.Cols))
	add(lang.Completion(r.Main))
	add(lang.Hover(r.Main))
	add(lang.Signature())
	add(review.Card(r.Main))
	add(review.Composer(r.Main))
	menu, rows, open := a.SpaceMenu().Guide()
	add(shape.Keys(view.PopupMenu, menu, rows, open))
	ctrl, rows, open := a.textKeys().CtrlGuide()
	add(shape.Keys(view.PopupMenu, ctrl, rows, open))
	add(shape.Palette(&a.pal.State, a.pal.Yanks()))
	add(shape.Search(a.SearchView().Shown()))
	add(shape.Context(a.link.Agent().Context(), agentlink.ContextRows(a.regions.Sizes().PopupH())))
	question := a.ask.Current()
	if question == nil { // it gets the keys, and the same y would seem to accept the change
		add(shape.Proposal(a.link.Proposals(), a.root, agentlink.ProposalRows(a.regions.Sizes().PopupH())))
	}
	help, rows, open := a.KeyHelp()
	add(shape.Keys(view.PopupKeys, help, rows, open))
	add(shape.Trust(&a.trust, a.root))
	add(shape.Cmdline(&a.cmd))
	add(shape.Confirm(question))
	return out
}

// unfocused is fields without the cursor in any of them.
func unfocused(fields []view.Field) []view.Field {
	out := slices.Clone(fields)
	for i := range out {
		out[i].Focused = false
	}
	return out
}

// fitPopups brings the state of the open popups that depends on the room they
// have up to date for the frame about to be drawn: their scrolls, the widths of
// their inputs, and what the search window previews.
func (a *State) fitPopups(r frame.Room) {
	fitHover(a.languagePopups(), &a.desk, r.Main)
	a.pal.FitIn(a.regions.Sizes(), a.settings.Commands)
	a.SearchView().Fit()
	a.link.Fit(a.regions.Sizes().PopupH())
	shape.FitFind(&a.find, r.Main.Width)
	a.cmd.Fit(a.regions.Sizes().ScreenW)
	fitReview(a.reviewPopups(), r.Main)
}

// fitHover keeps the scroll of the hover popup of x, over what d shows, inside its rows in the room r. A
// popup that opens again starts without the old selection.
func fitHover(x scene.Language, d *desk.State, r frame.PaneRoom) {
	hover := x.Lang.Popups().Hover()
	if !hover.Open() && !hover.Selecting() {
		hover.DropSel()
	}
	if x.Lang.HoverShown(d) {
		hover.Fit(x.HoverIn(r))
	}
}

// fitReview keeps the scroll of the open review card of x inside its rows in the room
// r (the keys scroll it without an upper bound), and gives the text of the
// comment editor its width.
func fitReview(x scene.Review, r frame.PaneRoom) {
	if x.Review.CardShown() {
		if rows, most, ok := x.CardIn(r); ok {
			x.Review.Card().Fit(rows, most)
		}
	}
	if x.Review.Composing() {
		ta := x.Review.Composer().Input()
		cols, _ := x.ComposerSize(r, ta)
		ta.SetWidth(cols)
	}
}
