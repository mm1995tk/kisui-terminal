package pullreq

import (
	"errors"
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// review.go is the review of the pull request compared with: comments on lines, ranges and
// files, replies, resolving, suggestions, viewed marks and sending the review. The review
// itself is the feature; here it is told what the files and the diff show, and what it
// asks of the host is done.

// ReviewDid does what outs, the outcomes of the review, ask of the host and of diff mode,
// and gives back the rest.
func (s *State) ReviewDid(d *desk.State, outs []review.Outcome) []Outcome {
	var left []Outcome
	root := s.root
	for _, o := range outs {
		switch o := o.(type) {
		case review.Load:
			left = append(left, s.fetch(o)...)
		case review.Reread:
			left = append(left, s.DiffDid(d, d.Diff().Reload())...)
		case review.Composing, review.Pick, review.Goto, review.Apply, review.Notice:
			left = append(left, InReview{Out: o})
		case review.EditAsked:
			left = append(left, s.editCard(d)...)
		case review.ApplyAsked:
			left = append(left, s.applyCard(d)...)
		case review.SetViewed:
			left = append(left, run(func() Reply {
				return Viewed{Num: o.PR.Number, Path: o.Path, Viewed: o.Viewed, Err: prhost.SetViewed(root, o.PR, o.Path, o.Viewed)}
			})...)
		case review.Send:
			left = append(left, run(func() Reply { return send(root, o) })...)
		case review.Reply:
			left = append(left, run(func() Reply {
				return Sent(o.Sent(o.PR.Number, prhost.Reply(root, o.PR, o.ID, o.Body)))
			})...)
		case review.Resolve:
			left = append(left, run(func() Reply {
				return Sent(o.Sent(o.PR.Number, prhost.Resolve(root, o.PR, o.ID, o.Resolve)))
			})...)
		}
	}
	return left
}

// send sends the review o. A review that went out, but not as it was asked for
// (prhost.SentBut), is a sent one: the host's words are shown in place of the usual ones.
func send(root string, o review.Send) Sent {
	err := prhost.Submit(root, o.PR, string(o.Verdict), o.Body, o.Threads)
	if but, ok := errors.AsType[*prhost.SentBut](err); ok {
		return Sent(o.SentAs(o.PR.Number, but.Msg))
	}
	return Sent(o.Sent(o.PR.Number, err))
}

// ---- reading it ----

// ReadReview reads the review of the pull request compared with.
func (s *State) ReadReview(d *desk.State) []Outcome {
	if d.Diff().Pr() == nil {
		return nil
	}
	return s.ReviewDid(d, s.review.Load(d.Diff().Pr()))
}

// ReadUnfetched is ReadReview for a pull request that was opened without being fetched,
// now that the folder is trusted.
func (s *State) ReadUnfetched(d *desk.State) []Outcome {
	if !d.Diff().PrShown() || !s.review.Sync().NotFetched {
		return nil
	}
	return s.ReadReview(d)
}

// fetch fetches the pull request's head commit, compares it with HEAD and reads its
// comments and viewed files. In a folder that is not trusted it fetches nothing and says
// so: the comparison uses what the repository has.
func (s *State) fetch(o review.Load) []Outcome {
	root, pr, fetch := s.root, o.PR, !s.restricted()
	return run(func() Reply {
		if fetch {
			prhost.Fetch(root, pr)
		}
		sync := prdata.SyncWith(root, pr.HeadRefOid)
		sync.NotFetched = !fetch
		data, err := prdata.Review{Threads: nil, Viewed: nil}, error(nil)
		if pr.ID != "" {
			data, err = prhost.LoadReview(root, pr)
		}
		return Reviewed{
			Seq:  o.Seq,
			Num:  pr.Number,
			Sync: sync,
			Data: data,
			Err:  err,
		}
	})
}

// ---- what a command acts on ----

// target is the file a command acts on, from the top of the repository, and its tab: the
// one selected in the list of changes when onList is set, otherwise the current one. Path
// is "" when there is none, and tab is nil when it is not open.
func target(d *desk.State, onList bool) (path string, t *desk.Tab) {
	if onList {
		f := d.Diff().File()
		if f == nil {
			return "", nil
		}
		abs := filepath.Join(d.Top(), f.Path())
		for _, t := range d.All() {
			if t.Path() == abs {
				return f.Path(), t
			}
		}
		return f.Path(), nil
	}
	if t := d.CurText(); t != nil && t.Buf.Path != "" {
		return d.RepoPath(t.Buf.Path), t
	}
	return "", nil
}

// takesComments reports why file p of tab t cannot take comments, or nil.
func takesComments(d *desk.State, p string, t *desk.Tab) error {
	if p == "" || d.Diff().ByAbs()[filepath.Join(d.Top(), p)] == nil {
		return msg.Err(dict.Dict.ReviewNeedChanged)
	}
	if d.Diff().IsStale(p) {
		return msg.Err(dict.Dict.ReviewLocalChanged)
	}
	if t != nil && t.Dirty() {
		return msg.Err(dict.Dict.ReviewUnsaved)
	}
	return nil
}

// you names the person in a comment that is not sent yet.
func you() string { return dict.Current().ReviewYou() }

// ---- the commands ----

// CommentOnLines starts a comment on the cursor line or the selected lines, of the side of
// the diff dv the cursor is on: with the cursor on the left side the comment goes on lines
// of the base.
func (s *State) CommentOnLines(d *desk.State, onList bool, dv *desk.DiffView) []Outcome {
	p, t := target(d, onList)
	if onList || t == nil {
		return failed(msg.Err(dict.Dict.ReviewSelectLine))
	}
	if err := takesComments(d, p, t); err != nil {
		return failed(err)
	}
	at := cursorLines(d, t)
	return s.ReviewDid(d, s.review.CommentOnLines(review.Spot{
		Path:   p,
		Lines:  at,
		InDiff: dv != nil && dv.InHunk(at),
		Text:   suggestFrom(d, p, at),
	}, d.Diff().Pr(), you))
}

// CommentOnFile starts a comment on the whole file.
func (s *State) CommentOnFile(d *desk.State, onList bool) []Outcome {
	p, t := target(d, onList)
	if err := takesComments(d, p, t); err != nil {
		return failed(err)
	}
	return s.ReviewDid(d, s.review.CommentOnFile(p, d.Diff().Pr(), you))
}

// OpenThread opens the thread on the cursor line as a card (a thread whose mark is on the
// row of the cursor, in the pane of the diff dv the cursor is in), or lets the person pick
// one of the file's threads.
func (s *State) OpenThread(d *desk.State, onList bool, dv *desk.DiffView) []Outcome {
	p, t := target(d, onList)
	var lines []prline.Range
	if p != "" && t != nil && !onList && !d.Diff().IsStale(p) {
		lines = cursorRowLines(d, t, dv)
	}
	return s.ReviewDid(d, s.review.OpenThread(p, lines))
}

// ToggleViewed marks the file as viewed, or takes the mark away.
func (s *State) ToggleViewed(d *desk.State, onList bool) []Outcome {
	p, _ := target(d, onList)
	return s.ReviewDid(d, s.review.ToggleViewed(p, d.Diff().Pr()))
}

// StartSend starts a review of the pull request that says v.
func (s *State) StartSend(d *desk.State, v review.Verdict) []Outcome {
	return s.ReviewDid(d, s.review.StartSend(v, d.Diff().Pr()))
}

// editCard edits the comment of the card, which is not sent yet.
func (s *State) editCard(d *desk.State) []Outcome {
	c := s.review.Card()
	return s.ReviewDid(d, s.review.EditCard(suggestFrom(d, c.Path(), c.Thread().Lines)))
}

// applyCard puts the suggestion of the card's thread in the file.
func (s *State) applyCard(d *desk.State) []Outcome {
	stale := takesComments(d, s.review.Card().Path(), nil) != nil
	return s.ReviewDid(d, s.review.ApplySuggestion(stale))
}

// suggestFrom returns the lines of file p that a suggestion in a comment on lines at starts
// from (Ctrl+S in the comment editor), from what is shown for the open buffer (HEAD's lines
// while the right side is HEAD, which the working tree may differ from). nil is none: a
// suggestion replaces lines of the head commit, so a comment on the base, or on no line,
// takes none.
func suggestFrom(d *desk.State, p string, at prline.Range) []string {
	first, last, ok := at.On(prline.Head)
	if !ok {
		return nil
	}
	abs := filepath.Join(d.Top(), p)
	for _, tb := range d.All() {
		if tb.Path() == abs && tb.IsText() && !tb.IsBase() {
			lines := d.Shown(tb).Buf.Lines
			var out []string
			for r := first - 1; r < last && r < len(lines); r++ {
				out = append(out, string(lines[r]))
			}
			return out
		}
	}
	return nil
}

// ---- what is said of it ----

// Note is what the file name line of a diff says about the review of t's file: whether it
// differs from the pull request, and its comments that have no line to sit on.
func (s *State) Note(d *desk.State, t *desk.Tab) msg.Msg {
	if !d.Diff().PrShown() {
		return msg.S("")
	}
	p := d.RepoPath(t.Buf.Path)
	return s.review.Note(p, d.Diff().IsStale(p))
}

// Unsent is the count of the review comments not sent yet, or nothing.
func (s *State) Unsent(d *desk.State) msg.Msg {
	if !d.Diff().PrShown() {
		return msg.S("")
	}
	return s.review.Unsent()
}

// Behind is how HEAD stands against the pull request shown, or nothing.
func (s *State) Behind(d *desk.State) msg.Msg {
	if !d.Diff().PrShown() {
		return msg.S("")
	}
	return s.review.Sync().Text()
}

// Diagrams is the diagrams (mermaid) in the open card and the comment editor.
func (s *State) Diagrams() []string {
	var out []string
	if c := s.review.Card(); c != nil {
		for _, cm := range c.Thread().Comments {
			out = append(out, markdown.DiagramsIn(cm.Body)...)
		}
	}
	if c := s.review.Composer(); c != nil {
		out = append(out, markdown.DiagramsIn(c.Input().Value())...)
	}
	return out
}
