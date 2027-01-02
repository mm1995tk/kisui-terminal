package comparing

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Followup is what follows from comparing with a pull request: the questions, the pull
// requests to pick from, and what the outcomes of diff mode and of the review, which can lead
// to one another (pullreq.State), ask of the rest.
type Followup struct {
	files  stage.Files
	desk   *desk.State
	tree   *explorer.Tree
	pulls  *pullreq.State
	trust  *trust.State
	ask    *ask.State[func() []event.Effect]
	pal    *ops.Palette
	status *statusline.State
	root   string
	diff   DiffFollowup
	review ReviewFollowup
}

// NewFollowup is what does the outcomes of a pull request, of diff mode and of the review.
func NewFollowup(
	files stage.Files, desk *desk.State, tree *explorer.Tree, pulls *pullreq.State, trust *trust.State,
	ask *ask.State[func() []event.Effect], pal *ops.Palette, status *statusline.State, root string,
	diff DiffFollowup, review ReviewFollowup,
) Followup {
	return Followup{
		files: files, desk: desk, tree: tree, pulls: pulls, trust: trust, ask: ask, pal: pal, status: status,
		root: root, diff: diff, review: review,
	}
}

// PullDid does what the outcomes of a pull request ask of the editor.
func (c Followup) PullDid(outcomes []pullreq.Outcome) []event.Effect {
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
				OnYes:  func() []event.Effect { return c.PullDid(o.OnYes()) },
				OnNo:   func() []event.Effect { return c.PullDid(o.OnNo()) },

				Discards: false,
			})
		case pullreq.Pick:
			c.status.Clear()
			items := make([]palette.Item, len(o.Rows))
			for i, r := range o.Rows {
				items[i] = palette.Item{Label: r.Label, Detail: r.Detail, About: nil}
			}
			effs = append(effs, c.pal.Pick(msg.T(dict.Dict.DiffPRs), items, func(i int) []event.Effect {
				return c.PullDid(o.OnPick(i))
			})...)
		case pullreq.Trust:
			if c.trust.AsksForPR(c.root) {
				c.trust.AskForPR()
			} else {
				effs = append(effs, c.PullDid(c.pulls.OpenWaiting(c.desk))...)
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

// DiffDid does what the outcomes of diff mode ask.
func (c Followup) DiffDid(outcomes []gitdiff.Outcome) []event.Effect {
	return c.PullDid(c.pulls.DiffDid(c.desk, outcomes))
}

// Reviewed does what the outcomes of the review ask.
func (c Followup) Reviewed(outcomes []review.Outcome) []event.Effect {
	return c.PullDid(c.pulls.ReviewDid(c.desk, outcomes))
}

// Asked opens diff mode against HEAD for the control socket, and the file path in it unless
// that is "".
func (c Followup) Asked(path string) (agentlink.Answer, []event.Effect) {
	effs := c.DiffDid(c.desk.Diff().Open(gitdiff.BaseHead))
	if path != "" && !c.files.Show(path, nil) {
		return agentlink.CantOpen(path), effs
	}
	return agentlink.Done(msg.S("")), effs
}

// ReviewFollowup is what follows from the review in the files, the focus, the palette and the
// status line.
type ReviewFollowup struct {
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

// NewReviewFollowup is what follows from the review.
func NewReviewFollowup(
	files stage.Files, disk stage.Disk, desk *desk.State, stage stage.Stage, popups *lspui.State,
	review *review.State, edits stage.Edits, pal *ops.Palette, status *statusline.State,
) ReviewFollowup {
	return ReviewFollowup{
		files: files, disk: disk, desk: desk, stage: stage, popups: popups, review: review, edits: edits,
		pal: pal, status: status,
	}
}

// changed does what an outcome of the review asks of the editor.
func (f ReviewFollowup) changed(o review.Outcome) []event.Effect {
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
func (f ReviewFollowup) gotoThread(o review.Goto) {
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
func (f ReviewFollowup) applySuggestion(o review.Apply) {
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

// Reviews is the operations on the review of the pull request compared with: its comments,
// the card of a thread and the comment editor.
type Reviews struct {
	desk      *desk.State
	regions   *regions.State
	pulls     *pullreq.State
	comparing Followup
}

// NewReviews is the operations on the review of the pull request compared with.
func NewReviews(desk *desk.State, regions *regions.State, pulls *pullreq.State, comparing Followup) Reviews {
	return Reviews{desk: desk, regions: regions, pulls: pulls, comparing: comparing}
}

// onList reports whether a command on a file acts on the one selected in CHANGES.
func (r Reviews) onList() bool { return r.regions.Focus() == regions.FocusChanges }

// CommentLines starts a comment on the cursor line or the selected lines. dv is the
// up-to-date diff of the current text.
func (r Reviews) CommentLines(dv *desk.DiffView) []event.Effect {
	return r.comparing.PullDid(r.pulls.CommentOnLines(r.desk, r.onList(), dv))
}

// CommentFile starts a comment on the whole file.
func (r Reviews) CommentFile() []event.Effect {
	return r.comparing.PullDid(r.pulls.CommentOnFile(r.desk, r.onList()))
}

// OpenThread opens the thread on the cursor line as a card, or lets the person pick one of
// the file's threads. dv is the diff that the current text shows.
func (r Reviews) OpenThread(dv *desk.DiffView) []event.Effect {
	return r.comparing.PullDid(r.pulls.OpenThread(r.desk, r.onList(), dv))
}

// ToggleViewed marks the file as viewed in the pull request, or takes the mark back.
func (r Reviews) ToggleViewed() []event.Effect {
	return r.comparing.PullDid(r.pulls.ToggleViewed(r.desk, r.onList()))
}

// StartSubmit starts a review of the pull request that says v.
func (r Reviews) StartSubmit(v review.Verdict) []event.Effect {
	return r.comparing.PullDid(r.pulls.StartSend(r.desk, v))
}

// HandleComposerKey handles a key press in the review comment editor.
func (r Reviews) HandleComposerKey(in keys.Key) []event.Effect {
	return r.comparing.Reviewed(r.pulls.Review().Key(in))
}
