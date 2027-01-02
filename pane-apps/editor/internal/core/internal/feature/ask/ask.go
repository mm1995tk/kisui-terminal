// Package ask is what the person is asked before something is lost: the questions
// that y or n answers, and whether the unsaved changes are about to be discarded.
// What an answer does is of the type Do, which the package only hands back.
package ask

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
)

// Question is a question answered with y or n on the status line. Yes and No say
// what the answers do, and OnYes and OnNo do it.
type Question[Do any] struct {
	Prompt      msg.Msg
	Yes, No     msg.Msg
	OnYes, OnNo Do

	Discards bool // yes loses unsaved changes of open files (MayDiscard)
}

// State is what is asked. Its zero value asks nothing.
type State[Do any] struct {
	question *Question[Do] // about one thing in the editor
	leaving  *Question[Do] // before quitting with unsaved changes; it is before every other one

	refused msg.Msg // the message that refused to quit or to close and names the keys that discard; empty = none, or it is over (Settle)
	window  bool    // the window asks (InWindow)
	left    bool    // the person has answered, and the program is ending
}

// Open asks q, in the place of what Open asked before.
func (s *State[Do]) Open(q Question[Do]) { s.question = &q }

// OpenLeaving asks q before quitting. A question of Open stays, and is there again
// once q is answered.
func (s *State[Do]) OpenLeaving(q Question[Do]) { s.leaving = &q }

// Current is the question the person has to answer now, or nil.
func (s *State[Do]) Current() *Question[Do] {
	if s.leaving != nil {
		return s.leaving
	}
	return s.question
}

// Leaving reports whether the question before quitting is asked.
func (s *State[Do]) Leaving() bool { return s.leaving != nil }

// Asking reports whether a question of Open is asked, or waits for the one before
// quitting.
func (s *State[Do]) Asking() bool { return s.question != nil }

// Keys are the keys that answer a question, in the order they are shown.
func Keys() []string { return []string{"y", "n"} }

// Answer answers the current question with key, and takes it away. do is what the
// answer does. ok is false when key is no answer, or nothing is asked: a question
// stays open.
func (s *State[Do]) Answer(key string) (do Do, ok bool) {
	q := s.Current()
	if q == nil {
		return do, false
	}
	switch key {
	case "y", "Y":
		do = q.OnYes
	case "n", "N", "esc", "ctrl+c":
		do = q.OnNo
	default:
		return do, false
	}
	s.takeAway()
	return do, true
}

// takeAway ends the current question.
func (s *State[Do]) takeAway() {
	if s.leaving != nil {
		s.leaving = nil
		return
	}
	s.question = nil
}

// Refuse notes that quitting or closing was refused with why, which names the keys
// that discard the unsaved changes.
func (s *State[Do]) Refuse(why msg.Msg) { s.refused = why }

// Settle ends a refusal whose message is gone from the status line, which shows
// shown, whatever took it away (a key, a paste, the mouse, an agent, a language
// server): the person is no longer told how to discard. The Space tree is waited
// for, because the keys that discard start with Space, which takes the message away.
func (s *State[Do]) Settle(shown msg.Msg, inSpaceTree bool) {
	if !shown.Same(s.refused) && !inSpaceTree {
		s.refused = msg.S("")
	}
}

// InWindow says whether the window is asking, by itself, about losing the unsaved
// changes.
func (s *State[Do]) InWindow(on bool) { s.window = on }

// Leave says that the program is ending.
func (s *State[Do]) Leave() { s.left = true }

// MayDiscard reports whether the person is choosing between losing the unsaved
// changes and keeping them, or has chosen to end the program. Auto-save waits for
// it: what is about to be discarded must not reach the file in the meantime.
func (s *State[Do]) MayDiscard() bool {
	q := s.Current()
	return q != nil && q.Discards || !s.refused.IsZero() || s.window || s.left
}

// Before is what was asked at one moment (Mark).
type Before[Do any] struct {
	current *Question[Do]
	refused msg.Msg
}

// Mark is what is asked now, for Withdraw.
func (s *State[Do]) Mark() Before[Do] {
	return Before[Do]{current: s.Current(), refused: s.refused}
}

// Withdraw takes back what was asked since b for someone who is not the person (an
// agent): an answer to it would be taken for the person's, and a refusal was not
// told to them. It reports whether a question was taken away.
func (s *State[Do]) Withdraw(b Before[Do]) bool {
	s.refused = b.refused
	if q := s.Current(); q == nil || q == b.current {
		return false
	}
	s.takeAway()
	return true
}
