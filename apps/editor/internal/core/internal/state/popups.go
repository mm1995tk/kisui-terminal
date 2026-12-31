package state

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
)

// popups.go says which popups are over the screen and in which order. What each looks like
// is in package scene for those that hang from a text, and in package shape for the others.

// Popups is what is over the screen now, in the room r, from the bottom to the
// top.
func (a *State) Popups(r frame.Room) []view.Popup {
	var out []view.Popup
	add := func(p view.Popup, ok bool) {
		if ok {
			if !a.takesTyping(p.Name) {
				p.Fields = unfocused(p.Fields)
			}
			out = append(out, p)
		}
	}
	if a.find.Open() && a.desk.Side().IsText() {
		add(shape.Find(a.findIn()), true)
	}
	lang, review := a.languagePopups(), a.reviewPopups()
	add(a.texts().PointPopup(r.Main.Cols))
	add(lang.Completion(r.Main))
	add(lang.Hover(r.Main))
	add(lang.Signature())
	add(review.Card(r.Main))
	add(review.Composer(r.Main))
	menu, rows, open := a.SpaceMenu()
	add(shape.Keys(view.PopupMenu, menu, rows, open))
	ctrl, rows, open := a.ctrlGuide()
	add(shape.Keys(view.PopupMenu, ctrl, rows, open))
	add(shape.Palette(&a.pal.State, a.pal.yanks))
	add(shape.Search(a.searchIn()))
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
	a.fitHover(r.Main)
	a.fitPalette()
	a.fitSearch()
	a.link.Fit(a.regions.Sizes().PopupH())
	shape.FitFind(&a.find, r.Main.Width)
	a.cmd.Fit(a.regions.Sizes().ScreenW)
	a.fitReview(r.Main)
}

// fitHover keeps the scroll of the hover popup inside its rows in the room r. A
// popup that opens again starts without the old selection.
func (a *State) fitHover(r frame.PaneRoom) {
	hover := a.lang.Popups().Hover()
	if !hover.Open() && !hover.Selecting() {
		hover.DropSel()
	}
	if a.lang.HoverShown(&a.desk) {
		hover.Fit(a.languagePopups().HoverIn(r))
	}
}

// fitReview keeps the scroll of the open review card inside its rows in the room
// r (the keys scroll it without an upper bound), and gives the text of the
// comment editor its width.
func (a *State) fitReview(r frame.PaneRoom) {
	popups := a.reviewPopups()
	if a.pulls.Review().CardShown() {
		if rows, most, ok := popups.CardIn(r); ok {
			a.pulls.Review().Card().Fit(rows, most)
		}
	}
	if a.pulls.Review().Composing() {
		ta := a.pulls.Review().Composer().Input()
		cols, _ := popups.ComposerSize(r, ta)
		ta.SetWidth(cols)
	}
}
