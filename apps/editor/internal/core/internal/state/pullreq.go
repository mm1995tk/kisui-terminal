package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Comparing with a pull request and reviewing it (internal/core/internal/flow/pullreq) in
// the editor: what follows from it, and from diff mode, in the files, the focus, the
// palette and the status line. The keys of a review sit under Space v, since the right
// side of the diff is an editor.

// pullDid does what the outcomes of a pull request ask of the editor.
func (a *State) pullDid(outcomes []pullreq.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case pullreq.Run:
			effs = append(effs, async(func() Event { return PullReply{Reply: o.Do()} })...)
		case pullreq.Ask:
			a.ask.Open(Question{
				Prompt: o.Prompt,
				Yes:    o.Yes,
				No:     o.No,
				OnYes:  func() []Effect { return a.pullDid(o.OnYes()) },
				OnNo:   func() []Effect { return a.pullDid(o.OnNo()) },

				Discards: false,
			})
		case pullreq.Pick:
			a.status.Clear()
			items := make([]palette.Item, len(o.Rows))
			for i, r := range o.Rows {
				items[i] = palette.Item{Label: r.Label, Detail: r.Detail, About: nil}
			}
			effs = append(effs, a.pal.Pick(msg.T(dict.Dict.DiffPRs), items, func(i int) []Effect {
				return a.pullDid(o.OnPick(i))
			})...)
		case pullreq.Trust:
			if a.trust.AsksForPR(a.root) {
				a.trust.AskForPR()
			} else {
				effs = append(effs, a.pullDid(a.pulls.OpenWaiting(&a.desk))...)
			}
		case pullreq.Rewritten:
			a.deskDid(a.desk.Reload()) // also when watching files is off
			a.explorer.Refresh()
			a.explorer.LoadGitStatus()
		case pullreq.InDiff:
			effs = append(effs, a.diffChanged(o.Out)...)
		case pullreq.InReview:
			effs = append(effs, a.reviewChanged(o.Out)...)
		case pullreq.Notice:
			a.status.Say(o.Msg, o.Bad)
		}
	}
	return effs
}

// diffDid does what the outcomes of diff mode ask.
func (a *State) diffDid(outcomes []gitdiff.Outcome) []Effect {
	return a.pullDid(a.pulls.DiffDid(&a.desk, outcomes))
}

// reviewed does what the outcomes of the review ask.
func (a *State) reviewed(outcomes []review.Outcome) []Effect {
	return a.pullDid(a.pulls.ReviewDid(&a.desk, outcomes))
}

// diffChanged does what an outcome of diff mode asks of the editor.
func (a *State) diffChanged(o gitdiff.Outcome) []Effect {
	switch o := o.(type) {
	case gitdiff.Opened:
		a.SetSide(true)
		a.desk.Follow()
	case gitdiff.Closed:
		if a.regions.Focus() == regions.FocusChanges {
			a.SetFocus(regions.FocusExplorer)
		}
		a.desk.Follow()
	case gitdiff.Crossed:
		a.editKeys.BackToNormal()
		a.CloseCompletion()
		a.desk.Follow()
	case gitdiff.Follow:
		a.desk.Follow()
	case gitdiff.Chosen:
		return a.openChosen(o)
	case gitdiff.ToTree:
		return a.SetFocus(regions.FocusExplorer)
	case gitdiff.Leave:
		if len(a.desk.All()) > 0 {
			return a.SetFocus(regions.FocusEditor)
		}
		return a.SetFocus(regions.FocusExplorer)
	case gitdiff.Notice:
		a.status.Say(o.Msg, o.Bad)
	case gitdiff.Read, gitdiff.ReadReview, gitdiff.FindBranchPR, gitdiff.FindPR, gitdiff.ListPRs, gitdiff.PickPR, gitdiff.Found, gitdiff.Switch, gitdiff.Checkout, gitdiff.Pull, gitdiff.Again:
		// done by pullreq.State.DiffDid
	}
	return nil
}

// reviewChanged does what an outcome of the review asks of the editor.
func (a *State) reviewChanged(o review.Outcome) []Effect {
	switch o := o.(type) {
	case review.Composing:
		a.CloseCompletion()
		a.lang.Popups().Hover().Close()
	case review.Pick:
		items := make([]palette.Item, len(o.Rows))
		for i, r := range o.Rows {
			items[i] = palette.Item{Label: r.Label, Detail: r.Detail, About: nil}
		}
		return a.pal.Pick(o.Title, items, func(i int) []Effect {
			a.review().Picked(o.Rows[i])
			return nil
		})
	case review.Goto:
		return a.gotoThread(o)
	case review.Apply:
		return a.applySuggestion(o)
	case review.Notice:
		a.status.Say(o.Msg, o.Bad)
	case review.Load, review.Reread, review.EditAsked, review.ApplyAsked, review.SetViewed, review.Send, review.Reply, review.Resolve:
		// done by pullreq.State.ReviewDid
	}
	return nil
}

// review is the review of the pull request compared with.
func (a *State) review() *review.State { return a.pulls.Review() }

// ---- the operations ----

// reviewOperations is the operations on the review.
var reviewOperations = operations{
	"review_comment":         reviewing((*State).commentLines),
	"review_file_comment":    reviewing((*State).commentFile),
	"review_thread":          reviewing((*State).openThread),
	"review_toggle_viewed":   reviewing((*State).toggleViewed),
	"review_approve":         reviewing(func(a *State) []Effect { return a.startSubmit(review.Approve) }),
	"review_request_changes": reviewing(func(a *State) []Effect { return a.startSubmit(review.RequestChanges) }),
	"review_comment_only":    reviewing(func(a *State) []Effect { return a.startSubmit(review.CommentOnly) }),
	"copy_pr_url":            reviewing((*State).copyPRURL),
	"open_pr_url":            reviewing((*State).openPRURL),
}

// reviewing is do while a pull request is compared with; otherwise it says where reviewing
// works. The menu of Space has these only then, and the palette always.
func reviewing(do func(a *State) []Effect) func(*State) []Effect {
	return func(a *State) []Effect {
		if !a.desk.Diff().PrShown() {
			a.status.Info(msg.T(dict.Dict.ReviewNeedPR))
			return nil
		}
		return do(a)
	}
}

// onList reports whether a command on a file acts on the one selected in CHANGES.
func (a *State) onList() bool { return a.regions.Focus() == regions.FocusChanges }

// commentLines starts a comment on the cursor line or the selected lines.
func (a *State) commentLines() []Effect {
	return a.pullDid(a.pulls.CommentOnLines(&a.desk, a.onList(), a.DiffFor(a.desk.CurText())))
}

// commentFile starts a comment on the whole file.
func (a *State) commentFile() []Effect {
	return a.pullDid(a.pulls.CommentOnFile(&a.desk, a.onList()))
}

// openThread opens the thread on the cursor line as a card, or lets the person pick one of
// the file's threads.
func (a *State) openThread() []Effect {
	return a.pullDid(a.pulls.OpenThread(&a.desk, a.onList(), a.DiffOf(a.desk.CurText())))
}

func (a *State) toggleViewed() []Effect {
	return a.pullDid(a.pulls.ToggleViewed(&a.desk, a.onList()))
}

// startSubmit starts a review of the pull request that says v.
func (a *State) startSubmit(v review.Verdict) []Effect {
	return a.pullDid(a.pulls.StartSend(&a.desk, v))
}

// ---- the comment card and the comment editor ----

// ShowCard opens the review thread th of the file path as a card, from its mark;
// byPointer says the pointer's hover opened it.
func (a *State) ShowCard(th *prdata.Thread, path string, byPointer bool) {
	a.review().OpenOnMark(th, a.desk.RepoPath(path), byPointer)
}

// handleCardKey handles a key while a card is open: a key of its table
// (AreaCard), or another key, which closes the card and goes on to whatever
// has the focus (handled is false).
func (a *State) handleCardKey(in keys.Key) ([]Effect, bool) {
	if effs, handled := a.areaKey(regions.AreaCard, in.String()); handled {
		return effs, true
	}
	a.review().CloseCard()
	return nil, false
}

// gotoThread opens the file of a thread with the cursor on its line.
func (a *State) gotoThread(o review.Goto) []Effect {
	if !a.OpenFile(filepath.Join(a.desk.Top(), o.Path)) {
		return nil
	}
	if t := a.desk.CurText(); t != nil && o.Line > 0 {
		a.desk.PutCursor(t, buffer.Pos{Row: o.Line - 1, Col: 0})
	}
	return a.SetFocus(regions.FocusEditor)
}

// applySuggestion replaces the lines of a thread with its suggestion and saves.
func (a *State) applySuggestion(o review.Apply) []Effect {
	if a.refusedByTour() {
		return nil
	}
	if !a.OpenFile(filepath.Join(a.desk.Top(), o.Path)) {
		return nil
	}
	t := a.desk.CurText()
	b := t.Buf
	if t.Dirty() {
		a.status.Fail(msg.Err(dict.Dict.ReviewSuggestionUnsaved))
		return nil
	}
	edit, row, ok := o.Edit(b.Lines)
	if !ok {
		a.status.Fail(msg.Err(dict.Dict.ReviewNoLineFile))
		return nil
	}
	b.ApplyEdits([]buffer.Edit{edit})
	a.desk.PutCursor(t, buffer.Pos{Row: row, Col: 0})
	a.review().CloseCard()
	if err := a.saveTab(t); err == nil {
		a.status.Info(msg.T1(dict.Dict.ReviewSuggestionApplied, o.Path))
	}
	return a.SetFocus(regions.FocusEditor)
}

// HandleComposerKey handles a key press in the review comment editor.
func (a *State) HandleComposerKey(in keys.Key) []Effect { return a.reviewed(a.review().Key(in)) }

// ---- the marks ----

// RowThreads are the review threads whose mark is on display row idx of the diff of t, in
// the pane of the base (left) or the pane of the file.
func (a *State) RowThreads(t *desk.Tab, idx int, left bool) []*prdata.Thread {
	return a.pulls.RowThreads(&a.desk, t, a.DiffOf(t), idx, left)
}

// CommentMark says which display rows of the diff of t, in which pane of it (left is the
// pane of the base), have the mark of a review thread. It is nil when no row has one.
func (a *State) CommentMark(t *desk.Tab) func(idx int, left bool) bool {
	return a.pulls.CommentMark(&a.desk, t, a.DiffOf(t))
}

// CursorOnThread reports whether the cursor of the diff of t is on the row, and in the
// pane, that shows the mark of th.
func (a *State) CursorOnThread(t *desk.Tab, th *prdata.Thread) bool {
	t = t.File()
	return t != nil && pullreq.CursorOnThread(&a.desk, t, a.DiffOf(t), th)
}

// markAt is where the mark of thread th is in the panes of t, the tab of its
// file. Side by side, a thread on the base is in the pane of the base; in one
// pane it is on the row that shows the line of the base, a deleted one too. ok is
// false when no row has the mark.
func (a *State) markAt(t *desk.Tab, th *prdata.Thread) (at view.AtText, ok bool) {
	dv := a.DiffOf(t)
	if th.File || th.Outdated || dv == nil {
		return at, false
	}
	idx, ok := dv.RowOf(th.Lines.End())
	id := t.Path()
	if th.Lines.Side() == prline.Base && dv.TwoPanes() {
		id = shape.BasePaneID(id)
	}
	return view.AtText{ID: id, Row: idx, Rows: 1, Col: 0, Above: false}, ok
}
