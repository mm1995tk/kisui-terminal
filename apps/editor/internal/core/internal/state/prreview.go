package state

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
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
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
			a.lspUI.Comp, a.lspUI.Hover.Text = nil, ""
		case review.Pick:
			items := make([]palette.Item, len(o.Rows))
			for i, r := range o.Rows {
				items[i] = palette.Item{Label: r.Label, Detail: r.Detail, About: nil}
			}
			effs = append(effs, a.pal.Pick(o.Title, items, func(i int) []Effect {
				a.review.Picked(o.Rows[i])
				return nil
			})...)
		case review.Goto:
			effs = append(effs, a.gotoThread(o)...)
		case review.Apply:
			effs = append(effs, a.applySuggestion(o)...)
		case review.SetViewed:
			root, pr := a.root, o.PR
			effs = append(effs, async(func() Event {
				return viewedMsg{Num: pr.Number, Path: o.Path, Viewed: o.Viewed, Err: prhost.SetViewed(root, pr, o.Path, o.Viewed)}
			})...)
		case review.Send:
			root := a.root
			effs = append(effs, async(func() Event { return sendReview(root, o) })...)
		case review.Reply:
			root, pr := a.root, o.PR
			effs = append(effs, async(func() Event {
				return reviewSentMsg(o.Sent(pr.Number, prhost.Reply(root, pr, o.ID, o.Body)))
			})...)
		case review.Resolve:
			root, pr := a.root, o.PR
			effs = append(effs, async(func() Event {
				return reviewSentMsg(o.Sent(pr.Number, prhost.Resolve(root, pr, o.ID, o.Resolve)))
			})...)
		case review.Notice:
			a.status.Msg, a.status.Err = o.Msg, o.Bad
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
	if a.gd.Pr == nil {
		return nil
	}
	return a.reviewed(a.review.Load(a.gd.Pr))
}

// fetchReview fetches the pull request's head commit, compares it with HEAD
// and reads its comments and viewed files. In a folder that is not trusted it
// fetches nothing and says so: the comparison uses what the repository has.
func (a *State) fetchReview(o review.Load) []Effect {
	root, pr, fetch := a.root, o.PR, !a.gitRestricted()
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
	if !a.gd.PrShown() {
		a.status.Info(msg.T(dict.Dict.ReviewNeedPR)) // says where reviewing works
		return nil
	}
	return a.ReviewKey(key)
}

// ReviewKey runs Space v <key>.
func (a *State) ReviewKey(key string) []Effect {
	a.editKeys.Pending = spaceGroupPending("v")
	return a.spaceKey(key)
}

// reviewTarget is the file a review command acts on: the selected one in
// CHANGES, otherwise the current tab's.
func (a *State) reviewTarget() (string, *Tab) {
	if a.focus == FocusChanges {
		if f := a.gd.File(); f != nil {
			abs := filepath.Join(a.GitTopDir(), f.Path())
			for _, t := range a.tabs.All() {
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
	if p == "" || a.gd.ByAbs[filepath.Join(a.GitTopDir(), p)] == nil {
		return msg.Err(dict.Dict.ReviewNeedChanged)
	}
	if a.gd.IsStale(p) {
		return msg.Err(dict.Dict.ReviewLocalChanged)
	}
	if t != nil && t.dirty() {
		return msg.Err(dict.Dict.ReviewUnsaved)
	}
	return nil
}

// commentLines starts a comment on the cursor line or the selected lines,
// of the side of the diff the cursor is on: with the cursor on the left side
// the comment goes on lines of the base.
func (a *State) commentLines() []Effect {
	p, t := a.reviewTarget()
	if a.focus == FocusChanges || t == nil {
		a.status.Fail(msg.Err(dict.Dict.ReviewSelectLine))
		return nil
	}
	if err := a.checkCommentable(p, t); err != nil {
		a.status.Fail(err)
		return nil
	}
	at := a.cursorLines(t)
	dv := a.DiffFor(t)
	return a.reviewed(a.review.CommentOnLines(review.Spot{
		Path:   p,
		Lines:  at,
		InDiff: dv != nil && dv.InHunk(at),
		Text:   a.suggestFrom(p, at),
	}, a.gd.Pr, a.you))
}

// you names the person in a comment that is not sent yet.
func (a *State) you() string { return dict.Current().ReviewYou() }

// commentFile starts a comment on the whole current file.
func (a *State) commentFile() []Effect {
	p, t := a.reviewTarget()
	if err := a.checkCommentable(p, t); err != nil {
		a.status.Fail(err)
		return nil
	}
	return a.reviewed(a.review.CommentOnFile(p, a.gd.Pr, a.you))
}

// openThread opens the thread on the cursor line as a card (a thread whose
// mark is on the row of the cursor, in the pane the cursor is in), or lets
// the user pick one of the file's threads.
func (a *State) openThread() []Effect {
	p, t := a.reviewTarget()
	var lines []prline.Range
	if p != "" && t != nil && a.focus != FocusChanges && !a.gd.IsStale(p) {
		lines = a.cursorRowLines(t)
	}
	return a.reviewed(a.review.OpenThread(p, lines))
}

// viewedMsg reports the end of marking a file viewed or not.
type viewedMsg review.ViewedSet

func (a *State) toggleViewed() []Effect {
	p, _ := a.reviewTarget()
	return a.reviewed(a.review.ToggleViewed(p, a.gd.Pr))
}

// ---- sending ----

// reviewSentMsg reports the end of sending something to the host; the review
// is reloaded after it.
type reviewSentMsg review.Sent

// startSubmit starts a review of the pull request that says v.
func (a *State) startSubmit(v review.Verdict) []Effect {
	return a.reviewed(a.review.StartSend(v, a.gd.Pr))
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
func (a *State) CardOpen() bool { return a.review.Card != nil && a.review.Composer == nil }

// Composing reports whether the review comment editor is open.
func (a *State) Composing() bool { return a.review.Composer != nil }

// ShowCard opens the review thread th of the file path as a card, from its mark;
// byPointer says the pointer's hover opened it.
func (a *State) ShowCard(th *prdata.Thread, path string, byPointer bool) {
	a.review.OpenOnMark(th, a.RepoPath(path), byPointer)
}

// CardOnThread reports whether the open card is on the thread th.
func (a *State) CardOnThread(th *prdata.Thread) bool {
	return a.review.Card != nil && a.review.Card.Thread == th
}

// PointerCard reports whether the open card was opened by the pointer's hover.
func (a *State) PointerCard() bool { return a.review.Card != nil && a.review.Card.ByPointer }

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
		lines = append(lines, markdown.Row(markdown.Graphemes(review.Heading(t, i)).Prefix(w).Spans()...))
		body := markdown.Render(cm.Body, w, markdown.Opts{
			Mermaid:     a.MermaidLines,
			DetailsName: dict.Current().PreviewDetailsName(),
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
	a.review.CloseCard()
	return nil, false
}

// cardEdit is r on the card of an unsent comment: edit it.
func (a *State) cardEdit() []Effect {
	c := a.review.Card
	return a.reviewed(a.review.EditCard(a.suggestFrom(c.Path, c.Thread.Lines)))
}

// gotoThread opens the file of a thread with the cursor on its line.
func (a *State) gotoThread(o review.Goto) []Effect {
	if !a.OpenFile(filepath.Join(a.GitTopDir(), o.Path)) {
		return nil
	}
	if t := a.CurText(); t != nil && o.Line > 0 {
		t.Buf.Anchor = nil
		t.Buf.Cur = t.Buf.ClampPos(buffer.Pos{Row: o.Line - 1, Col: 0})
		a.follow = true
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
	for _, tb := range a.tabs.All() {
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
	stale := a.checkCommentable(a.review.Card.Path, nil) != nil
	return a.reviewed(a.review.ApplySuggestion(stale))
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
		a.status.Fail(msg.Err(dict.Dict.ReviewSuggestionUnsaved))
		return nil
	}
	edit, row, ok := o.Edit(b.Lines)
	if !ok {
		a.status.Fail(msg.Err(dict.Dict.ReviewNoLineFile))
		return nil
	}
	b.ApplyEdits([]buffer.Edit{edit})
	b.Anchor = nil
	b.Cur = b.ClampPos(buffer.Pos{Row: row, Col: 0})
	a.review.CloseCard()
	a.follow = true
	cmd := a.saveTab(t)
	if !a.status.Err {
		a.status.Info(msg.T1(dict.Dict.ReviewSuggestionApplied, o.Path))
	}
	return Batch(cmd, a.SetFocus(FocusEditor))
}

// ---- the comment editor ----

// HandleComposerKey handles a key press in the review comment editor.
func (a *State) HandleComposerKey(in keys.Key) []Effect { return a.reviewed(a.review.Key(in)) }

// composerPreview is the first rows lines of text rendered as markdown at
// width w, and the images on them; nothing when text is blank.
func (a *State) composerPreview(text string, w, rows int) ([]style.Line, []markdown.PreviewImage) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	doc := markdown.Render(text, w, markdown.Opts{
		Mermaid:     a.MermaidLines,
		DetailsName: dict.Current().PreviewDetailsName(),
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
	if c := a.review.Card; c != nil {
		for _, cm := range c.Thread.Comments {
			out = append(out, markdown.DiagramsIn(cm.Body)...)
		}
	}
	if c := a.review.Composer; c != nil {
		out = append(out, markdown.DiagramsIn(c.Ta.Value())...)
	}
	return out
}

// reviewNote is what the file name line of a diff says about the review of
// t's file: whether it differs from the pull request, and its comments
// that have no line to sit on.
func (a *State) reviewNote(t *Tab) msg.Msg {
	if !a.gd.PrShown() {
		return msg.S("")
	}
	p := a.RepoPath(t.Buf.Path)
	return a.review.Note(p, a.gd.IsStale(p))
}

// statusUnsent is the count of the review comments not sent yet, or nothing.
func (a *State) statusUnsent() msg.Msg {
	if !a.gd.PrShown() {
		return msg.S("")
	}
	return a.review.Unsent()
}
