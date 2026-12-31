package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/session"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The editor starts again in the version that is installed now (Space q r): the
// program ends, and the one that takes its place goes on from what this one left
// (internal/core/internal/flow/session). It is for a UI whose process outlives an update
// of the editor: a pane of kisui-terminal.

// RestartReported says whether the UI can start the editor again. As
// ReleasesReported, it is the front end telling about itself.
type RestartReported struct{ On bool }

// Restarting ends the program for another version of the editor to go on from.
type Restarting struct {
	Leaving Leaving
	Review  *review.State // its comments that are not sent
	Status  *statusline.State
	UI      restartingUI

	// What the next version goes on with.
	Desk    *desk.State
	Tree    *explorer.Tree
	Regions *regions.State
}

// restartingUI is the part of the Port that starts the next version.
type restartingUI interface{ Restart(left []byte) }

// Restarting is what starts the editor again.
func (a *State) Restarting() Restarting {
	return Restarting{
		Leaving: a.Leaving(), Review: a.pulls.Review(), Status: &a.status, UI: a.out.ui,
		Desk: &a.desk, Tree: a.explorer, Regions: &a.regions,
	}
}

// Restart ends the program for the UI to start it again. It refuses while
// something is in no file: changes that are not saved, and review comments that
// are not sent.
func (r Restarting) Restart() []Effect {
	if n := r.Leaving.Unsaved(); n > 0 {
		r.Status.Fail(msg.Err1(dict.Dict.RestartUnsaved, n))
		return nil
	}
	if n, writing := r.Review.Discards(0); n > 0 || writing {
		r.Status.Fail(msg.Err(dict.Dict.RestartUnsent))
		return nil
	}
	left, err := session.Of(r.Desk, r.Tree, r.Regions).Encode()
	if err != nil {
		r.Status.Fail(err)
		return nil
	}
	r.UI.Restart(left)
	return r.Leaving.leave()
}

// Resume goes on from what the editor whose place this one takes left (Restarting.Restart).
// It is for right after the start.
func (a *State) Resume(left []byte) []Effect {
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
	effs := a.comparing().diffDid(s.Compare(a.desk.Diff()))
	if s.SideBar != a.regions.Layout().SideShown {
		a.stage().ShowSide(s.SideBar)
	}
	effs = Batch(effs, a.SetFocus(s.Focused(&a.desk)))
	a.desk.Stay() // each text is scrolled to where it was, with the cursor in view or not
	return effs
}
