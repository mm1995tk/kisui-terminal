package state

import (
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

// Restart ends the program for the UI to start it again. It refuses while
// something is in no file: changes that are not saved, and review comments that
// are not sent.
func (l Leaving) Restart() []Effect {
	if n := l.Unsaved(); n > 0 {
		l.Files.Status.Fail(msg.Err1(dict.Dict.RestartUnsaved, n))
		return nil
	}
	if n, writing := l.Review.Discards(0); n > 0 || writing {
		l.Files.Status.Fail(msg.Err(dict.Dict.RestartUnsent))
		return nil
	}
	left, err := session.Of(l.Files.Desk, l.Files.Tree, l.Files.Stage.Regions).Encode()
	if err != nil {
		l.Files.Status.Fail(err)
		return nil
	}
	l.UI.Restart(left)
	return l.leave()
}

// Resume goes on from what the editor whose place this one takes left (Leaving.Restart).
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
