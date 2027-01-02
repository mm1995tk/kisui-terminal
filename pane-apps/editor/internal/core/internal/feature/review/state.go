package review

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// State is the review of the pull request shown. Paths of files are from the
// top of the repository, as the hosts name them.
type State struct {
	num     int              // the pull request this state belongs to
	pr      *prdata.Info     // that pull request as it was last read; nil = none
	threads []*prdata.Thread // from the host
	pending []*prdata.Thread // written here, sent with the review
	viewed  map[string]bool
	sync    prdata.Sync      // HEAD against the pull request's head commit
	seq     int              // bumped on every load; older answers are dropped
	leaving []*prdata.Thread // of Pending, those given up when a switch to another pull request started (Leave)

	card     *Card     // the thread shown like a hover; nil = none
	composer *Composer // the editor of a comment; nil = none
}

// newState is the review of pull request num, which is pr, with nothing read.
func newState(num int, pr *prdata.Info) State {
	return State{
		num:     num,
		pr:      pr,
		threads: nil,
		pending: nil,
		viewed:  nil,
		sync: prdata.Sync{
			Known:      false,
			Ahead:      0,
			Behind:     0,
			NotFetched: false,
		},
		seq:      0,
		leaving:  nil,
		card:     nil,
		composer: nil,
	}
}

// NewState is the review of no pull request.
func NewState() State { return newState(0, nil) }

// Show takes diff mode opening, or going to other sides, with the pull request
// pr (nil: against HEAD). The card closes. With another pull request, what was
// read or written for the last one goes, with what is being written for it (ask
// first: Discards, Composing); comparing with HEAD keeps it for coming back.
func (s *State) Show(pr *prdata.Info) {
	s.card = nil
	if pr == nil {
		return
	}
	if s.num == pr.Number {
		s.pr = pr
		return
	}
	*s = newState(pr.Number, pr)
}

// Discards is what would go if pull request num were opened: how many comments
// not sent yet (n), and whether something is being written.
func (s *State) Discards(num int) (n int, writing bool) {
	if s.num == num {
		return 0, false
	}
	return len(s.pending), s.Composing()
}

// Leave takes a switch to the branch of another pull request starting: the
// person has agreed to lose the comments not sent yet.
func (s *State) Leave() { s.leaving = slices.Clone(s.pending) }

// WroteSinceLeaving reports whether a comment was written or edited since Leave,
// or something is being written.
func (s *State) WroteSinceLeaving() bool {
	return s.Composing() || slices.ContainsFunc(s.pending, func(t *prdata.Thread) bool {
		return !slices.Contains(s.leaving, t)
	})
}

// Num is the pull request that the review belongs to.
func (s *State) Num() int { return s.num }

// Sync is how HEAD stands against the head commit of that pull request.
func (s *State) Sync() prdata.Sync { return s.sync }

// ---- loading ----

// Loaded is what the load of Seq found of pull request Num.
type Loaded struct {
	Seq  int
	Num  int
	Sync prdata.Sync
	Data prdata.Review
	Err  error // the review could not be read; Sync still holds
}

// Load reads the review of pr, the pull request shown.
func (s *State) Load(pr *prdata.Info) []Outcome {
	s.seq++
	s.pr = pr
	return []Outcome{Load{Seq: s.seq, PR: pr}}
}

// Take takes what a load found, unless a newer one was started or shown (the
// pull request diff mode compares with now; nil: none) is another one. An open
// card goes on with its thread as it was read, and closes when the thread is
// gone.
func (s *State) Take(m Loaded, shown *prdata.Info) []Outcome {
	if m.Seq != s.seq || shown == nil || shown.Number != m.Num {
		return nil
	}
	s.sync = m.Sync
	if m.Err != nil {
		return append(refused(msg.Of(m.Err)), Reread{})
	}
	s.threads, s.viewed = m.Data.Threads, m.Data.Viewed
	if c := s.card; c != nil && !c.thread.Pending {
		s.card = nil
		for _, t := range s.threads {
			if t.ID == c.thread.ID {
				again := *c // it takes keys and hangs as before
				again.thread, again.scroll = t, 0
				s.card = &again
			}
		}
	}
	return []Outcome{Reread{}}
}

// ---- threads ----

// ThreadsIn returns the threads of file p, sent ones first.
func (s *State) ThreadsIn(p string) []*prdata.Thread {
	var out []*prdata.Thread
	for _, ts := range [][]*prdata.Thread{s.threads, s.pending} {
		for _, t := range ts {
			if t.Path == p {
				out = append(out, t)
			}
		}
	}
	return out
}

// MarkedAt returns the threads of file p whose mark is shown at one of
// lines, each a line of one side of the diff.
func (s *State) MarkedAt(p string, lines ...prline.Range) []*prdata.Thread {
	var out []*prdata.Thread
	for _, t := range s.ThreadsIn(p) {
		if slices.ContainsFunc(lines, t.MarkAt) {
			out = append(out, t)
		}
	}
	return out
}

// MarkedLines is the lines of file p, each a line of one side of the diff,
// that show the mark of a thread.
func (s *State) MarkedLines(p string) map[prline.Range]bool {
	marked := map[prline.Range]bool{}
	for _, t := range s.ThreadsIn(p) {
		if t.MarkAt(t.Lines.End()) {
			marked[t.Lines.End()] = true
		}
	}
	return marked
}

// Note is what the file name line of the diff of file p says of its review:
// that it differs from the pull request (stale), and its comments that have
// no line to sit on.
func (s *State) Note(p string, stale bool) msg.Msg {
	threads := s.ThreadsIn(p)
	if stale {
		m := msg.T(dict.Dict.ReviewLocalDiff)
		if n := len(threads); n > 0 {
			m = m.Add(msg.T1(dict.Dict.ReviewThreadCount, n))
		}
		return m
	}
	onFile := 0
	for _, t := range threads {
		if t.File {
			onFile++
		}
	}
	if onFile > 0 {
		return msg.T1(dict.Dict.ReviewFileThreadCount, onFile)
	}
	return msg.S("")
}

// Unsent is the count of the comments not sent yet, for the status line, or
// nothing.
func (s *State) Unsent() msg.Msg {
	if n := len(s.pending); n > 0 {
		return msg.T1(dict.Dict.PendingComments, n)
	}
	return msg.S("")
}

// ---- viewed files ----

// IsViewed reports whether file p is marked as viewed.
func (s *State) IsViewed(p string) bool { return s.viewed[p] }

// ViewedCount is how many of files are marked as viewed.
func (s *State) ViewedCount(files []*diff.File) int {
	n := 0
	for _, f := range files {
		if s.viewed[f.Path()] {
			n++
		}
	}
	return n
}

// ViewedSet is how marking the file Path of pull request Num as viewed, or not,
// went.
type ViewedSet struct {
	Num    int
	Path   string
	Viewed bool
	Err    error
}

// ToggleViewed marks file p of pr as viewed, or takes the mark away. p is ""
// when there is no file to mark.
func (s *State) ToggleViewed(p string, pr *prdata.Info) []Outcome {
	if p == "" {
		return refused(msg.T(dict.Dict.ReviewOpenFile))
	}
	if pr.ID == "" {
		return nil
	}
	return []Outcome{SetViewed{PR: pr, Path: p, Viewed: !s.viewed[p]}}
}

// TakeViewed takes how marking a file went, unless shown (the pull request
// diff mode compares with now; nil: none) is another one.
func (s *State) TakeViewed(m ViewedSet, shown *prdata.Info) []Outcome {
	if shown == nil || shown.Number != m.Num {
		return nil
	}
	if m.Err != nil {
		return refused(msg.Of(m.Err))
	}
	if s.viewed == nil {
		s.viewed = map[string]bool{}
	}
	s.viewed[m.Path] = m.Viewed
	switch {
	case m.Viewed && shown.Host == prdata.GitLab:
		// the mark is the editor's own there
		return said(msg.T1(dict.Dict.ReviewViewedOnLocal, m.Path))
	case m.Viewed && shown.Host == prdata.Forgejo:
		return said(msg.T1(dict.Dict.ReviewViewedOnLocalForgejo, m.Path))
	case m.Viewed:
		return said(msg.T1(dict.Dict.ReviewViewedOn, m.Path))
	}
	return said(msg.T1(dict.Dict.ReviewViewedOff, m.Path))
}
