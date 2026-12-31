package state

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
)

// popups.go turns what is open over the screen into view.Popup: the small ones
// here, those of the language servers in popupslsp.go, of the review of a pull
// request in popupsreview.go, and those that hang from no text in package shape.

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
	add(a.texts().PointPopup(r.Main.Cols))
	add(a.completionPopup(r.Main))
	add(a.hoverPopup(r.Main))
	add(a.signaturePopup())
	add(a.cardPopup(r.Main))
	add(a.composerPopup(r.Main))
	menu, rows, open := a.SpaceMenu()
	add(shape.Keys(view.PopupMenu, menu, rows, open))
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
