package saving

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/session"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Restarting starts the editor again in the version that is installed now (Space q r): the
// program ends, and the one that takes its place goes on from what this one left
// (internal/core/internal/flow/session). It is for a UI whose process outlives an update
// of the editor: a pane of kisui-terminal.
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

// NewRestarting is what starts the editor again.
func NewRestarting(
	leaving Leaving, review *review.State, status *statusline.State, ui restartingUI, desk *desk.State,
	tree *explorer.Tree, regions *regions.State,
) Restarting {
	return Restarting{leaving: leaving, review: review, status: status, ui: ui, desk: desk, tree: tree, regions: regions}
}

// restartingUI is the part of the Port that starts the next version.
type restartingUI interface{ Restart(left []byte) }

// Restart ends the program for the UI to start it again. It refuses while
// something is in no file: changes that are not saved, and review comments that
// are not sent.
func (r Restarting) Restart() []event.Effect {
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
