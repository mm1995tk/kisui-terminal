package review

import (
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/popup"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/prline"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/style"
)

// Card is a thread shown like a hover popup. It takes the keys while open.
type Card struct {
	Thread    *prdata.Thread
	Path      string
	scroll    int
	ByPointer bool            // opened by resting the pointer: it takes no keys, like a hover
	At        *popup.ScreenPt // the marker it hangs from when the mouse opened it
}

// open shows thread t of file p as a card.
func (s *State) open(t *prdata.Thread, p string) {
	card := Card{
		Thread:    t,
		Path:      p,
		scroll:    0,
		ByPointer: false,
		At:        nil,
	}
	s.Card = &card
}

// OpenAt shows thread t of file p as a card that hangs from the screen cell
// at; byPointer says the pointer's hover opened it.
func (s *State) OpenAt(t *prdata.Thread, p string, at popup.ScreenPt, byPointer bool) {
	card := Card{
		Thread:    t,
		Path:      p,
		scroll:    0,
		ByPointer: byPointer,
		At:        &at,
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
		return refused(msg.T("rv.openfile"))
	}
	if ts := s.MarkedAt(p, lines...); len(ts) == 1 {
		s.open(ts[0], p)
		return nil
	}
	all := s.ThreadsIn(p)
	switch len(all) {
	case 0:
		return said(msg.T("rv.nocomments"))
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
	return []Outcome{Pick{Title: msg.T("rv.commentlabel").Add(p), Rows: rows}}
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

// Overlay is the card, whose rows are lines, with those in view when scrolled
// by its scroll: at most maxH of them, w cells wide, with View telling where
// they are among all of them. It hangs on at (nil: none) in the pane pane.
func (c *Card) Overlay(lines []style.Line, w, maxH int, pane string, at *buffer.Pos) popup.Overlay {
	top, h := c.top(len(lines), maxH), min(len(lines), maxH)
	view := style.Viewport{
		Top:   top,
		Rows:  h,
		Cols:  w,
		Total: len(lines),
		Left:  0,
	}
	var shown []style.Line
	for i, l := range lines[top : top+h] {
		l.No = top + i
		shown = append(shown, l)
	}
	return popup.Overlay{
		Kind:   popup.OverlayReviewCard,
		View:   &view,
		Hint:   c.hint(),
		Pane:   pane,
		At:     at,
		Title:  msg.Msg{Key: "", Args: nil},
		Lines:  shown,
		Items:  nil,
		Active: 0,
		Field:  nil,
	}
}

// hint lists the card's keys.
func (c *Card) hint() msg.Msg {
	t := c.Thread
	if t.Pending {
		return msg.T("rv.hint.own")
	}
	resolve := msg.T("rv.resolve")
	if t.Resolved {
		resolve = msg.T("rv.unresolve")
	}
	var s msg.Msg
	if Suggestion(t) != nil {
		s = msg.T("rv.applysuggestion")
	}
	return msg.Cat(msg.T("rv.hint.reply1"), resolve, s, msg.T("rv.hint.reply2"))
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
	return s.Compose(msg.T("rv.editlabel").Add(where(t)), t.Comments[0].Body, orig, func(body string) []Outcome {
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
	return said(msg.T("rv.deletedunsent"))
}

// ReplyCard opens the comment editor for a reply to the thread of the card.
func (s *State) ReplyCard() []Outcome {
	t := s.Card.Thread
	return s.Compose(msg.T("rv.replylabel").Add(where(t)), "", nil, func(body string) []Outcome {
		return append(said(msg.T("rv.replying")), Reply{PR: s.pr, ID: t.ID, Body: body})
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
		return refused(msg.T("rv.sugglocal"))
	}
	c := s.Card
	return []Outcome{Apply{Path: c.Path, at: c.Thread.Lines, lines: Suggestion(c.Thread)}}
}
