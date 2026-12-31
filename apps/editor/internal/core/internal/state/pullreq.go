package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Comparing with a pull request and reviewing it (internal/core/internal/flow/pullreq) in
// the editor: what follows from it, and from diff mode, in the files, the focus, the
// palette and the status line. The keys of a review sit under Space v, since the right
// side of the diff is an editor.

// comparing is what follows from comparing with a pull request: the questions, the pull
// requests to pick from, and what the outcomes of diff mode and of the review, which can lead
// to one another (pullreq.State), ask of the rest.
type comparing struct {
	files  stage.Files
	desk   *desk.State
	tree   *explorer.Tree
	pulls  *pullreq.State
	trust  *trust.State
	ask    *ask.State[func() []event.Effect]
	pal    *ops.Palette
	status *statusline.State
	root   string
	diff   diffFollowup
	review reviewFollowup
}

// comparing is what does the outcomes of a pull request, of diff mode and of the review.
func (a *State) comparing() comparing {
	files := a.files()
	return comparing{
		files:  files,
		desk:   &a.desk,
		tree:   a.explorer,
		pulls:  &a.pulls,
		trust:  &a.trust,
		ask:    &a.ask,
		pal:    a.pal,
		status: &a.status,
		root:   a.root,
		diff:   diffFollowup{files: files, stage: a.stage(), desk: &a.desk, link: &a.link, status: &a.status},
		review: reviewFollowup{
			files: files, disk: a.disk(), desk: &a.desk, stage: a.stage(), popups: a.lang.Popups(), review: a.pulls.Review(),
			edits: a.edits(), pal: a.pal, status: &a.status,
		},
	}
}

// pullDid does what the outcomes of a pull request ask of the editor.
func (c comparing) pullDid(outcomes []pullreq.Outcome) []event.Effect {
	var effs []event.Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case pullreq.Run:
			effs = append(effs, event.Async(func() event.Event { return event.PullReply{Reply: o.Do()} })...)
		case pullreq.Ask:
			c.ask.Open(ops.Question{
				Prompt: o.Prompt,
				Yes:    o.Yes,
				No:     o.No,
				OnYes:  func() []event.Effect { return c.pullDid(o.OnYes()) },
				OnNo:   func() []event.Effect { return c.pullDid(o.OnNo()) },

				Discards: false,
			})
		case pullreq.Pick:
			c.status.Clear()
			items := make([]palette.Item, len(o.Rows))
			for i, r := range o.Rows {
				items[i] = palette.Item{Label: r.Label, Detail: r.Detail, About: nil}
			}
			effs = append(effs, c.pal.Pick(msg.T(dict.Dict.DiffPRs), items, func(i int) []event.Effect {
				return c.pullDid(o.OnPick(i))
			})...)
		case pullreq.Trust:
			if c.trust.AsksForPR(c.root) {
				c.trust.AskForPR()
			} else {
				effs = append(effs, c.pullDid(c.pulls.OpenWaiting(c.desk))...)
			}
		case pullreq.Rewritten:
			c.files.Did(c.desk.Reload()) // also when watching files is off
			c.tree.Refresh()
			c.tree.LoadGitStatus()
		case pullreq.InDiff:
			c.diff.changed(o.Out)
		case pullreq.InReview:
			effs = append(effs, c.review.changed(o.Out)...)
		case pullreq.Notice:
			c.status.Say(o.Msg, o.Bad)
		}
	}
	return effs
}

// diffDid does what the outcomes of diff mode ask.
func (c comparing) diffDid(outcomes []gitdiff.Outcome) []event.Effect {
	return c.pullDid(c.pulls.DiffDid(c.desk, outcomes))
}

// reviewed does what the outcomes of the review ask.
func (c comparing) reviewed(outcomes []review.Outcome) []event.Effect {
	return c.pullDid(c.pulls.ReviewDid(c.desk, outcomes))
}

// ---- what follows from the review ----

// reviewFollowup is what follows from the review in the files, the focus, the palette and the
// status line.
type reviewFollowup struct {
	files  stage.Files
	disk   stage.Disk // a suggestion that is applied is saved
	desk   *desk.State
	stage  stage.Stage
	popups *lspui.State // closed by the comment editor
	review *review.State
	edits  stage.Edits
	pal    *ops.Palette
	status *statusline.State
}

// changed does what an outcome of the review asks of the editor.
func (f reviewFollowup) changed(o review.Outcome) []event.Effect {
	switch o := o.(type) {
	case review.Composing:
		f.popups.CloseCompletion()
		f.popups.Hover().Close()
	case review.Pick:
		items := make([]palette.Item, len(o.Rows))
		for i, r := range o.Rows {
			items[i] = palette.Item{Label: r.Label, Detail: r.Detail, About: nil}
		}
		return f.pal.Pick(o.Title, items, func(i int) []event.Effect {
			f.review.Picked(o.Rows[i])
			return nil
		})
	case review.Goto:
		f.gotoThread(o)
	case review.Apply:
		f.applySuggestion(o)
	case review.Notice:
		f.status.Say(o.Msg, o.Bad)
	case review.Load, review.Reread, review.EditAsked, review.ApplyAsked, review.SetViewed, review.Send, review.Reply, review.Resolve:
		// done by pullreq.State.ReviewDid
	}
	return nil
}

// gotoThread opens the file of a thread with the cursor on its line. Ctrl+O comes back, unless
// the cursor does not move: a thread on the base side has no line in the file that is shown.
func (f reviewFollowup) gotoThread(o review.Goto) {
	d := f.desk
	path := filepath.Join(d.Top(), o.Path)
	if cur := d.CurText(); o.Line <= 0 && cur != nil && cur.Buf.Path == path {
		f.files.Show(path, nil)
		return
	}
	f.files.GoTo(path, func(t *desk.Tab) {
		if o.Line > 0 {
			d.PutCursor(t, buffer.Pos{Row: o.Line - 1, Col: 0})
		}
	})
}

// applySuggestion replaces the lines of a thread with its suggestion and saves.
func (f reviewFollowup) applySuggestion(o review.Apply) {
	d, status := f.desk, f.status
	if f.edits.RefusedByTour() {
		return
	}
	if !f.files.Open(filepath.Join(d.Top(), o.Path)) {
		return
	}
	t := d.CurText()
	b := t.Buf
	if t.Dirty() {
		status.Fail(msg.Err(dict.Dict.ReviewSuggestionUnsaved))
		return
	}
	edit, row, ok := o.Edit(b.Lines)
	if !ok {
		status.Fail(msg.Err(dict.Dict.ReviewNoLineFile))
		return
	}
	b.ApplyEdits([]buffer.Edit{edit})
	d.PutCursor(t, buffer.Pos{Row: row, Col: 0})
	f.review.CloseCard()
	if err := f.disk.Save(t); err == nil {
		status.Info(msg.T1(dict.Dict.ReviewSuggestionApplied, o.Path))
	}
	f.stage.Focus(regions.FocusEditor)
}

// ---- the operations ----

// Reviews is the operations on the review of the pull request compared with: its comments,
// the card of a thread and the comment editor.
type Reviews struct {
	desk      *desk.State
	regions   *regions.State
	pulls     *pullreq.State
	comparing comparing
}

// Reviews is the operations on the review of the pull request compared with.
func (a *State) Reviews() Reviews {
	return Reviews{desk: &a.desk, regions: &a.regions, pulls: &a.pulls, comparing: a.comparing()}
}

// reviewOperations is the operations on the review.
var reviewOperations = operations{
	"review_comment": reviewing(func(a *State) []event.Effect {
		return a.Reviews().commentLines(a.DiffSides().DiffFor(a.desk.CurText()))
	}),
	"review_file_comment": reviewing(func(a *State) []event.Effect { return a.Reviews().commentFile() }),
	"review_thread": reviewing(func(a *State) []event.Effect {
		return a.Reviews().openThread(a.texts().DiffOf(a.desk.CurText()))
	}),
	"review_toggle_viewed":   reviewing(func(a *State) []event.Effect { return a.Reviews().toggleViewed() }),
	"review_approve":         reviewing(func(a *State) []event.Effect { return a.Reviews().startSubmit(review.Approve) }),
	"review_request_changes": reviewing(func(a *State) []event.Effect { return a.Reviews().startSubmit(review.RequestChanges) }),
	"review_comment_only":    reviewing(func(a *State) []event.Effect { return a.Reviews().startSubmit(review.CommentOnly) }),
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

// onList reports whether a command on a file acts on the one selected in CHANGES.
func (r Reviews) onList() bool { return r.regions.Focus() == regions.FocusChanges }

// commentLines starts a comment on the cursor line or the selected lines. dv is the
// up-to-date diff of the current text.
func (r Reviews) commentLines(dv *desk.DiffView) []event.Effect {
	return r.comparing.pullDid(r.pulls.CommentOnLines(r.desk, r.onList(), dv))
}

// commentFile starts a comment on the whole file.
func (r Reviews) commentFile() []event.Effect {
	return r.comparing.pullDid(r.pulls.CommentOnFile(r.desk, r.onList()))
}

// openThread opens the thread on the cursor line as a card, or lets the person pick one of
// the file's threads. dv is the diff that the current text shows.
func (r Reviews) openThread(dv *desk.DiffView) []event.Effect {
	return r.comparing.pullDid(r.pulls.OpenThread(r.desk, r.onList(), dv))
}

func (r Reviews) toggleViewed() []event.Effect {
	return r.comparing.pullDid(r.pulls.ToggleViewed(r.desk, r.onList()))
}

// startSubmit starts a review of the pull request that says v.
func (r Reviews) startSubmit(v review.Verdict) []event.Effect {
	return r.comparing.pullDid(r.pulls.StartSend(r.desk, v))
}

// ---- the comment card and the comment editor ----

// HandleComposerKey handles a key press in the review comment editor.
func (r Reviews) HandleComposerKey(in keys.Key) []event.Effect {
	return r.comparing.reviewed(r.pulls.Review().Key(in))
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
