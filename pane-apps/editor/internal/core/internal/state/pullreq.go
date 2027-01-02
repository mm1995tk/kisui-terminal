package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/comparing"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// comparing is what does the outcomes of a pull request, of diff mode and of the review.
func (a *State) comparing() comparing.Followup {
	files := a.files()
	return comparing.NewFollowup(
		files, &a.desk, a.explorer, &a.pulls, &a.trust, &a.ask, a.pal, &a.status, a.root,
		comparing.NewDiffFollowup(files, a.stage(), &a.desk, &a.link, &a.status),
		comparing.NewReviewFollowup(
			files, a.disk(), &a.desk, a.stage(), a.lang.Popups(), a.pulls.Review(), a.edits(), a.pal, &a.status,
		),
	)
}

// Reviews is the operations on the review of the pull request compared with.
func (a *State) Reviews() comparing.Reviews {
	return comparing.NewReviews(&a.desk, &a.regions, &a.pulls, a.comparing())
}

// reviewOperations is the operations on the review.
var reviewOperations = operations{
	"review_comment": reviewing(func(a *State) []event.Effect {
		return a.Reviews().CommentLines(a.DiffSides().DiffFor(a.desk.CurText()))
	}),
	"review_file_comment": reviewing(func(a *State) []event.Effect { return a.Reviews().CommentFile() }),
	"review_thread": reviewing(func(a *State) []event.Effect {
		return a.Reviews().OpenThread(a.texts().DiffOf(a.desk.CurText()))
	}),
	"review_toggle_viewed":   reviewing(func(a *State) []event.Effect { return a.Reviews().ToggleViewed() }),
	"review_approve":         reviewing(func(a *State) []event.Effect { return a.Reviews().StartSubmit(review.Approve) }),
	"review_request_changes": reviewing(func(a *State) []event.Effect { return a.Reviews().StartSubmit(review.RequestChanges) }),
	"review_comment_only":    reviewing(func(a *State) []event.Effect { return a.Reviews().StartSubmit(review.CommentOnly) }),
	"copy_pr_url":            reviewing(quiet(func(a *State) { a.webPages().CopyPR(a.desk.Diff().Pr().URL) })),
	"open_pr_url":            reviewing(quiet(func(a *State) { a.webPages().OpenPR(a.desk.Diff().Pr().URL) })),
}

// reviewing is do while a pull request is compared with; otherwise it says where reviewing
// works. The menu of Space has these only then, and the palette always.
func reviewing(do func(a *State) []event.Effect) func(*State) []event.Effect {
	return func(a *State) []event.Effect {
		if !a.desk.Diff().PrShown() {
			a.status.Info(msg.T(dict.Dict.ReviewNeedPR))
			return nil
		}
		return do(a)
	}
}

// handleCardKey handles a key while a card is open: a key of its table
// (AreaCard), or another key, which closes the card and goes on to whatever
// has the focus (handled is false).
func (a *State) handleCardKey(in keys.Key) ([]event.Effect, bool) {
	if effs, handled := a.areaKey(regions.AreaCard, in.String()); handled {
		return effs, true
	}
	a.pulls.Review().CloseCard()
	return nil, false
}
