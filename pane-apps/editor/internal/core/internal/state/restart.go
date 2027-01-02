package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/session"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/saving"
)

// Restarting is what starts the editor again (Space q r).
func (a *State) Restarting() saving.Restarting {
	return saving.NewRestarting(
		a.Leaving(), a.pulls.Review(), &a.status, a.out.ui, &a.desk, a.explorer, &a.regions,
	)
}

// Resume goes on from what the editor whose place this one takes left (Restarting.Restart).
// It is for right after the start.
func (a *State) Resume(left []byte) []event.Effect {
	s, ok := session.Decode(left)
	if !ok {
		return nil // of a version that this one does not know
	}
	s.OpenFiles(&a.desk, a.files().Open)
	if a.single {
		a.desk.Stay()
		return nil
	}
	a.explorer.Restore(s.Folders, s.Selected)
	effs := a.comparing().DiffDid(s.Compare(a.desk.Diff()))
	if s.SideBar != a.regions.Layout().SideShown {
		a.stage().ShowSide(s.SideBar)
	}
	effs = event.Batch(effs, a.SetFocus(s.Focused(&a.desk)))
	a.desk.Stay() // each text is scrolled to where it was, with the cursor in view or not
	return effs
}
