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
	leaving Leaving
	review  *review.State // its comments that are not sent
	status  *statusline.State
	ui      restartingUI

	// What the next version goes on with.
	desk    *desk.State
	tree    *explorer.Tree
	regions *regions.State
}

// restartingUI is the part of the Port that starts the next version.
type restartingUI interface{ Restart(left []byte) }

// Restarting is what starts the editor again.
func (a *State) Restarting() Restarting {
	return Restarting{
		leaving: a.Leaving(), review: a.pulls.Review(), status: &a.status, ui: a.out.ui,
		desk: &a.desk, tree: a.explorer, regions: &a.regions,
	}
}

// Restart ends the program for the UI to start it again. It refuses while
// something is in no file: changes that are not saved, and review comments that
// are not sent.
func (r Restarting) Restart() []Effect {
	if n := r.leaving.Unsaved(); n > 0 {
		r.status.Fail(msg.Err1(dict.Dict.RestartUnsaved, n))
		return nil
	}
	if n, writing := r.review.Discards(0); n > 0 || writing {
		r.status.Fail(msg.Err(dict.Dict.RestartUnsent))
		return nil
	}
	left, err := session.Of(r.desk, r.tree, r.regions).Encode()
	if err != nil {
		r.status.Fail(err)
		return nil
	}
	r.ui.Restart(left)
	return r.leaving.leave()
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
