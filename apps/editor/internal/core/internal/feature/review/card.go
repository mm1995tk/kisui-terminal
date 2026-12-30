package review

import (
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Card is a thread shown like a hover popup. It takes the keys while open.
type Card struct {
	Thread    *prdata.Thread
	Path      string
	scroll    int
	ByPointer bool // opened by resting the pointer: it takes no keys, like a hover
	OnMark    bool // opened from the mark of its thread with the pointer: it hangs there, not from the cursor
}

// open shows thread t of file p as a card.
func (s *State) open(t *prdata.Thread, p string) {
	card := Card{
		Thread:    t,
		Path:      p,
		scroll:    0,
		ByPointer: false,
		OnMark:    false,
	}
	s.Card = &card
}

// OpenOnMark shows thread t of file p as a card that hangs from the mark of the
// thread; byPointer says the pointer's hover opened it.
func (s *State) OpenOnMark(t *prdata.Thread, p string, byPointer bool) {
	card := Card{
		Thread:    t,
		Path:      p,
		scroll:    0,
		ByPointer: byPointer,
		OnMark:    true,
	}
	s.Card = &card
}

// CloseCard closes the card.
func (s *State) CloseCard() { s.Card = nil }

// OpenThread opens a thread of file p ("" when there is no file): the one whose
// mark is at one of lines (those on the row of the cursor, in the pane the
// cursor is in), the only one of the file, or the one the person picks.
func (s *State) OpenThread(p string, lines []prline.Range) []Outcome {
	if p == "" {
		return refused(msg.T(dict.Dict.ReviewOpenFile))
	}
	if ts := s.MarkedAt(p, lines...); len(ts) == 1 {
		s.open(ts[0], p)
		return nil
	}
	all := s.ThreadsIn(p)
	switch len(all) {
	case 0:
		return said(msg.T(dict.Dict.ReviewNoComments))
	case 1:
		s.open(all[0], p)
		return nil
	}
	rows := make([]Row, len(all))
	for i, t := range all {
		first, _, _ := strings.Cut(t.Comments[0].Body, "\n")
		rows[i] = Row{
			Label:  where(t).Add("  ", first),
			Detail: msg.Cat("@", t.Comments[0].Author, tag(t)),
			thread: t,
		}
	}
	return []Outcome{Pick{Title: msg.T(dict.Dict.ReviewCommentLabel).Add(p), Rows: rows}}
}

// Picked opens the thread that was picked from a list (Pick).
func (s *State) Picked(r Row) { s.open(r.thread, r.thread.Path) }

// ---- the card as it is drawn ----

// Size is a card's content width and most rows in an area areaW x areaH; ok is
// false when the area is too narrow to show it.
func Size(areaW, areaH int) (cols, maxH int, ok bool) {
	w := min(84, areaW-2)
	return w - 4, max(3, areaH*2/3-2), w >= 20
}

// ScrollBy scrolls the card by d rows. Its end is kept by Fit.
func (c *Card) ScrollBy(d int) { c.scroll = max(0, c.scroll+d) }

// Fit keeps the scroll inside the n rows of the card, of which at most maxH
// are in view.
func (c *Card) Fit(n, maxH int) { c.scroll = c.top(n, maxH) }

// top is the first of the n rows of the card in view, when at most maxH are.
func (c *Card) top(n, maxH int) int { return max(0, min(c.scroll, n-min(n, maxH))) }

// InView is the rows in view of the n rows of the card, when at most maxH are:
// rows of them from top on.
func (c *Card) InView(n, maxH int) (top, rows int) { return c.top(n, maxH), min(n, maxH) }

// Hint lists the card's keys.
func (c *Card) Hint() msg.Msg {
	t := c.Thread
	if t.Pending {
		return msg.T(dict.Dict.ReviewHintOwn)
	}
	resolve := msg.T(dict.Dict.ReviewResolve)
	if t.Resolved {
		resolve = msg.T(dict.Dict.ReviewUnresolve)
	}
	var s msg.Msg
	if Suggestion(t) != nil {
		s = msg.T(dict.Dict.ReviewApplySuggestion)
	}
	return msg.Cat(msg.T(dict.Dict.ReviewHintReply1), resolve, s, msg.T(dict.Dict.ReviewHintReply2))
}

// ---- the keys of the card ----

// GotoThread closes the card to show the place of its thread. A thread on the
// base, on the file or on a line that is gone counts its lines in another
// version of the file, so it moves to none.
func (s *State) GotoThread() []Outcome {
	c := s.Card
	s.Card = nil
	line := 0
	if _, last, ok := Replaceable(c.Thread); ok && !c.Thread.Outdated {
		line = last
	}
	return []Outcome{Goto{Path: c.Path, Line: line}}
}

// EditCard opens the comment editor on the comment of the card, which is not
// sent yet. orig is the lines a suggestion starts from (nil: none).
func (s *State) EditCard(orig []string) []Outcome {
	t := s.Card.Thread
	return s.Compose(msg.T(dict.Dict.ReviewEditLabel).Add(where(t)), t.Comments[0].Body, orig, func(body string) []Outcome {
		t.Comments[0].Body = body
		// written again: giving it up was agreed to before that
		s.leaving = slices.DeleteFunc(s.leaving, func(p *prdata.Thread) bool { return p == t })
		return nil
	})
}

// DeleteCard deletes the comment of the card, which is not sent yet.
func (s *State) DeleteCard() []Outcome {
	t := s.Card.Thread
	for i, p := range s.Pending {
		if p == t {
			s.Pending = append(s.Pending[:i], s.Pending[i+1:]...)
			break
		}
	}
	s.Card = nil
	return said(msg.T(dict.Dict.ReviewDeletedUnsent))
}

// ReplyCard opens the comment editor for a reply to the thread of the card.
func (s *State) ReplyCard() []Outcome {
	t := s.Card.Thread
	return s.Compose(msg.T(dict.Dict.ReviewReplyLabel).Add(where(t)), "", nil, func(body string) []Outcome {
		return append(said(msg.T(dict.Dict.ReviewReplying)), Reply{PR: s.pr, ID: t.ID, Body: body})
	})
}

// ResolveCard resolves the thread of the card, or reopens it.
func (s *State) ResolveCard() []Outcome {
	t := s.Card.Thread
	return []Outcome{Resolve{PR: s.pr, ID: t.ID, Resolve: !t.Resolved}}
}

// ApplySuggestion puts the suggestion of the card's thread in the file. stale
// says that the file differs from the pull request, so that the lines may be
// others.
func (s *State) ApplySuggestion(stale bool) []Outcome {
	if stale {
		return refused(msg.T(dict.Dict.ReviewSuggestionLocal))
	}
	c := s.Card
	return []Outcome{Apply{Path: c.Path, at: c.Thread.Lines, lines: Suggestion(c.Thread)}}
}
