package editor

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/prline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/port/prhost"
)

// Reviewing a pull request inside diff mode (base PR): comments on lines,
// ranges and files, replies, resolving, suggestions, viewed marks and
// sending the review. The keys sit under Space v, since the right side is
// an editor. The review itself (its threads, the card, the comment editor) is
// internal/core/internal/feature/review; here it is told what the tabs and the diff
// show, and what it asks for in return is done.

// reviewed does what the outcomes of the review ask of the editor.
func (a *State) reviewed(outcomes []review.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case review.Load:
			effs = append(effs, a.fetchReview(o)...)
		case review.Reread:
			effs = append(effs, a.ReloadChanges()...)
		case review.Composing:
			a.LspUI.Comp, a.LspUI.Hover.Text = nil, ""
		case review.Pick:
			items := make([]palette.Item, len(o.Rows))
			for i, r := range o.Rows {
				items[i] = palette.Item{Label: r.Label, Detail: r.Detail, About: nil}
			}
			effs = append(effs, a.Pal.Pick(o.Title, items, func(i int) []Effect {
				a.Review.Picked(o.Rows[i])
				return nil
			})...)
		case review.Goto:
			effs = append(effs, a.gotoThread(o)...)
		case review.Apply:
			effs = append(effs, a.applySuggestion(o)...)
		case review.SetViewed:
			root, pr := a.Root, o.PR
			effs = append(effs, async(func() Event {
				return viewedMsg{Num: pr.Number, Path: o.Path, Viewed: o.Viewed, Err: prhost.SetViewed(root, pr, o.Path, o.Viewed)}
			})...)
		case review.Send:
			root := a.Root
			effs = append(effs, async(func() Event { return sendReview(root, o) })...)
		case review.Reply:
			root, pr := a.Root, o.PR
			effs = append(effs, async(func() Event {
				return reviewSentMsg(o.Sent(pr.Number, prhost.Reply(root, pr, o.ID, o.Body)))
			})...)
		case review.Resolve:
			root, pr := a.Root, o.PR
			effs = append(effs, async(func() Event {
				return reviewSentMsg(o.Sent(pr.Number, prhost.Resolve(root, pr, o.ID, o.Resolve)))
			})...)
		case review.Notice:
			a.Status.Msg, a.Status.Err = o.Msg, o.Bad
		}
	}
	return effs
}

// ---- loading ----

// prReviewMsg carries the review of a pull request and how HEAD stands
// against its head commit.
type prReviewMsg review.Loaded

// loadReview reads the review of the pull request compared with.
func (a *State) loadReview() []Effect {
	if a.Gd.Pr == nil {
		return nil
	}
	return a.reviewed(a.Review.Load(a.Gd.Pr))
}

// fetchReview fetches the pull request's head commit, compares it with HEAD
// and reads its comments and viewed files. In a folder that is not trusted it
// fetches nothing and says so: the comparison uses what the repository has.
func (a *State) fetchReview(o review.Load) []Effect {
	root, pr, fetch := a.Root, o.PR, !a.gitRestricted()
	return async(func() Event {
		if fetch {
			prhost.Fetch(root, pr)
		}
		sync := prdata.SyncWith(root, pr.HeadRefOid)
		sync.NotFetched = !fetch
		data, err := prdata.Review{Threads: nil, Viewed: nil}, error(nil)
		if pr.ID != "" {
			data, err = prhost.LoadReview(root, pr)
		}
		return prReviewMsg{
			Seq:  o.Seq,
			Num:  pr.Number,
			Sync: sync,
			Data: data,
			Err:  err,
		}
	})
}

// ---- files ----

// RepoPath is abs relative to the repository top, as GitHub names files.
func (a *State) RepoPath(abs string) string {
	if r, err := filepath.Rel(a.GitTopDir(), abs); err == nil {
		return filepath.ToSlash(r)
	}
	return abs
}

// ---- the Space v menu (its rows are in spaceTree) ----

// ReviewCommand runs Space v <key> from the command palette.
func (a *State) ReviewCommand(key string) []Effect {
	if !a.Gd.PrShown() {
		a.Status.InfoText(msg.T("rv.needpr")) // says where reviewing works
		return nil
	}
	return a.ReviewKey(key)
}

// ReviewKey runs Space v <key>.
func (a *State) ReviewKey(key string) []Effect {
	a.EditKeys.Pending = spaceGroupPending("v")
	return a.spaceKey(key)
}

// reviewTarget is the file a review command acts on: the selected one in
// CHANGES, otherwise the current tab's.
func (a *State) reviewTarget() (string, *Tab) {
	if a.Focus == FocusChanges {
		if f := a.Gd.File(); f != nil {
			abs := filepath.Join(a.GitTopDir(), f.Path())
			for _, t := range a.Tabs.All() {
				if t.Path() == abs {
					return f.Path(), t
				}
			}
			return f.Path(), nil
		}
		return "", nil
	}
	if t := a.CurText(); t != nil && t.Buf.Path != "" {
		return a.RepoPath(t.Buf.Path), t
	}
	return "", nil
}

// checkCommentable reports why file p of tab t cannot take comments, or nil.
func (a *State) checkCommentable(p string, t *Tab) error {
	if p == "" || a.Gd.ByAbs[filepath.Join(a.GitTopDir(), p)] == nil {
		return msg.Err("rv.needchanged")
	}
	if a.Gd.IsStale(p) {
		return msg.Err("rv.localchanged")
	}
	if t != nil && t.dirty() {
		return msg.Err("rv.unsaved")
	}
	return nil
}

// commentLines starts a comment on the cursor line or the selected lines,
// of the side of the diff the cursor is on: with the cursor on the left side
// the comment goes on lines of the base.
func (a *State) commentLines() []Effect {
	p, t := a.reviewTarget()
	if a.Focus == FocusChanges || t == nil {
		a.Status.Fail(msg.Err("rv.selectline"))
		return nil
	}
	if err := a.checkCommentable(p, t); err != nil {
		a.Status.Fail(err)
		return nil
	}
	at := a.cursorLines(t)
	dv := a.DiffFor(t)
	return a.reviewed(a.Review.CommentOnLines(review.Spot{
		Path:   p,
		Lines:  at,
		InDiff: dv != nil && dv.InHunk(at),
		Text:   a.suggestFrom(p, at),
	}, a.Gd.Pr, a.you))
}

// you names the person in a comment that is not sent yet.
func (a *State) you() string { return a.text(msg.T("rv.you")) }

// commentFile starts a comment on the whole current file.
func (a *State) commentFile() []Effect {
	p, t := a.reviewTarget()
	if err := a.checkCommentable(p, t); err != nil {
		a.Status.Fail(err)
		return nil
	}
	return a.reviewed(a.Review.CommentOnFile(p, a.Gd.Pr, a.you))
}

// openThread opens the thread on the cursor line as a card (a thread whose
// mark is on the row of the cursor, in the pane the cursor is in), or lets
// the user pick one of the file's threads.
func (a *State) openThread() []Effect {
	p, t := a.reviewTarget()
	var lines []prline.Range
	if p != "" && t != nil && a.Focus != FocusChanges && !a.Gd.IsStale(p) {
		lines = a.cursorRowLines(t)
	}
	return a.reviewed(a.Review.OpenThread(p, lines))
}

// viewedMsg reports the end of marking a file viewed or not.
type viewedMsg review.ViewedSet

func (a *State) toggleViewed() []Effect {
	p, _ := a.reviewTarget()
	return a.reviewed(a.Review.ToggleViewed(p, a.Gd.Pr))
}

// ---- sending ----

// reviewSentMsg reports the end of sending something to the host; the review
// is reloaded after it.
type reviewSentMsg review.Sent

// startSubmit starts a review of the pull request that says v.
func (a *State) startSubmit(v review.Verdict) []Effect {
	return a.reviewed(a.Review.StartSend(v, a.Gd.Pr))
}

// sendReview sends the review o. A review that went out, but not as it was
// asked for (prhost.SentBut), is a sent one: the host's words are shown in
// place of the usual ones.
func sendReview(root string, o review.Send) reviewSentMsg {
	err := prhost.Submit(root, o.PR, string(o.Verdict), o.Body, o.Threads)
	if but, ok := errors.AsType[*prhost.SentBut](err); ok {
		return reviewSentMsg(o.SentAs(o.PR.Number, but.Msg))
	}
	return reviewSentMsg(o.Sent(o.PR.Number, err))
}

// ---- the comment card ----

// CardOpen reports whether a review thread is shown (it gives way to the
// comment editor).
func (a *State) CardOpen() bool { return a.Review.Card != nil && a.Review.Composer == nil }

// Composing reports whether the review comment editor is open.
func (a *State) Composing() bool { return a.Review.Composer != nil }

// ShowCard opens the review thread th of the file path as a card, from its mark;
// byPointer says the pointer's hover opened it.
func (a *State) ShowCard(th *prdata.Thread, path string, byPointer bool) {
	a.Review.OpenOnMark(th, a.RepoPath(path), byPointer)
}

// CardOnThread reports whether the open card is on the thread th.
func (a *State) CardOnThread(th *prdata.Thread) bool {
	return a.Review.Card != nil && a.Review.Card.Thread == th
}

// PointerCard reports whether the open card was opened by the pointer's hover.
func (a *State) PointerCard() bool { return a.Review.Card != nil && a.Review.Card.ByPointer }

// cardDoc lays the thread out as markdown at width w (content only): for
// each comment a header line, then its body, with a rule between comments.
func (a *State) cardDoc(c *review.Card, w int) markdown.Doc {
	t := c.Thread
	var lines []style.Line
	var images []markdown.PreviewImage
	for i, cm := range t.Comments {
		if i > 0 {
			lines = append(lines, markdown.Row(review.Rule(w)))
		}
		lines = append(lines, markdown.Row(markdown.Graphemes(review.Heading(t, i, a.text)).Prefix(w).Spans()...))
		body := markdown.Render(cm.Body, w, markdown.Opts{
			Mermaid:     a.MermaidLines,
			DetailsName: a.text(msg.T("preview.details.name")),
			Image:       nil,
			Wrapped:     nil,
			Exact:       nil,
			FrontMatter: false,
			DetailsOpen: nil,
			DetailsHint: nil,
		})
		for _, im := range body.Images {
			im.Row += len(lines)
			images = append(images, im)
		}
		lines = append(lines, body.Lines...)
	}
	return markdown.Doc{Lines: lines, Images: images, Copy: nil, Details: nil}
}

// handleCardKey handles a key while a card is open: a key of its table
// (AreaCard), or another key, which closes the card and goes on to whatever
// has the focus (handled is false).
func (a *State) handleCardKey(in keys.Key) ([]Effect, bool) {
	if effs, handled := a.areaKey(AreaCard, in.String()); handled {
		return effs, true
	}
	a.Review.CloseCard()
	return nil, false
}

// cardEdit is r on the card of an unsent comment: edit it.
func (a *State) cardEdit() []Effect {
	c := a.Review.Card
	return a.reviewed(a.Review.EditCard(a.suggestFrom(c.Path, c.Thread.Lines)))
}

// gotoThread opens the file of a thread with the cursor on its line.
func (a *State) gotoThread(o review.Goto) []Effect {
	if !a.OpenFile(filepath.Join(a.GitTopDir(), o.Path)) {
		return nil
	}
	if t := a.CurText(); t != nil && o.Line > 0 {
		t.Buf.Anchor = nil
		t.Buf.Cur = t.Buf.ClampPos(buffer.Pos{Row: o.Line - 1, Col: 0})
		a.Follow = true
	}
	return a.SetFocus(FocusEditor)
}

// suggestFrom returns the lines of file p that a suggestion in a comment on
// lines at starts from (Ctrl+S in the comment editor), from what is shown for
// the open buffer (HEAD's lines while the right side is HEAD, which the
// working tree may differ from). nil is none: a suggestion replaces lines of
// the head commit, so a comment on the base, or on no line, takes none.
func (a *State) suggestFrom(p string, at prline.Range) []string {
	first, last, ok := at.On(prline.Head)
	if !ok {
		return nil
	}
	abs := filepath.Join(a.GitTopDir(), p)
	for _, tb := range a.Tabs.All() {
		if tb.Path() == abs && tb.Kind() == TabText && tb.leftOf == nil {
			lines := a.shownTab(tb).Buf.Lines
			var out []string
			for r := first - 1; r < last && r < len(lines); r++ {
				out = append(out, string(lines[r]))
			}
			return out
		}
	}
	return nil
}

// cardApply is s on the card of a thread with a suggestion: put it in the file.
func (a *State) cardApply() []Effect {
	stale := a.checkCommentable(a.Review.Card.Path, nil) != nil
	return a.reviewed(a.Review.ApplySuggestion(stale))
}

// applySuggestion replaces the lines of a thread with its suggestion and saves.
func (a *State) applySuggestion(o review.Apply) []Effect {
	if a.refusedByTour() {
		return nil
	}
	if !a.OpenFile(filepath.Join(a.GitTopDir(), o.Path)) {
		return nil
	}
	t := a.CurText()
	b := t.Buf
	if t.dirty() {
		a.Status.Fail(msg.Err("rv.suggunsaved"))
		return nil
	}
	edit, row, ok := o.Edit(b.Lines)
	if !ok {
		a.Status.Fail(msg.Err("rv.nolinefile"))
		return nil
	}
	b.ApplyEdits([]buffer.Edit{edit})
	b.Anchor = nil
	b.Cur = b.ClampPos(buffer.Pos{Row: row, Col: 0})
	a.Review.CloseCard()
	a.Follow = true
	cmd := a.saveTab(t)
	if !a.Status.Err {
		a.Status.Info("rv.suggapplied", o.Path)
	}
	return Batch(cmd, a.SetFocus(FocusEditor))
}

// ---- the comment editor ----

// HandleComposerKey handles a key press in the review comment editor.
func (a *State) HandleComposerKey(in keys.Key) []Effect { return a.reviewed(a.Review.Key(in)) }

// composerPreview is the first rows lines of text rendered as markdown at
// width w, and the images on them; nothing when text is blank.
func (a *State) composerPreview(text string, w, rows int) ([]style.Line, []markdown.PreviewImage) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	doc := markdown.Render(text, w, markdown.Opts{
		Mermaid:     a.MermaidLines,
		DetailsName: a.text(msg.T("preview.details.name")),
		Image:       nil,
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
	})
	n := min(len(doc.Lines), rows)
	var lines []style.Line
	for i, l := range doc.Lines[:n] {
		l.No = i
		lines = append(lines, l)
	}
	var images []markdown.PreviewImage
	for _, im := range doc.Images {
		if im.Row < n {
			images = append(images, im)
		}
	}
	return lines, images
}

// reviewMermaid returns the mermaid blocks of the open card and editor.
func (a *State) reviewMermaid() []string {
	var out []string
	if c := a.Review.Card; c != nil {
		for _, cm := range c.Thread.Comments {
			out = append(out, markdown.DiagramsIn(cm.Body)...)
		}
	}
	if c := a.Review.Composer; c != nil {
		out = append(out, markdown.DiagramsIn(c.Ta.Value())...)
	}
	return out
}

// reviewNote is what the file name line of a diff says about the review of
// t's file: whether it differs from the pull request, and its comments
// that have no line to sit on.
func (a *State) reviewNote(t *Tab) msg.Msg {
	if !a.Gd.PrShown() {
		return msg.Msg{Key: "", Args: nil}
	}
	p := a.RepoPath(t.Buf.Path)
	return a.Review.Note(p, a.Gd.IsStale(p))
}

// statusUnsent is the count of the review comments not sent yet, or nothing.
func (a *State) statusUnsent() msg.Msg {
	if !a.Gd.PrShown() {
		return msg.Msg{Key: "", Args: nil}
	}
	return a.Review.Unsent()
}
