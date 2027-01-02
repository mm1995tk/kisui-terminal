// Package panes is which files are open and which of them the editor panes
// show. The editor area can be split into two panes side by side (never more,
// and never one above the other): the focused pane shows Cur, which is what
// every command acts on, and the other pane shows Other. The same file is never
// in both.
//
// What a file is does not matter here: T is the tab of the editor, a pointer.
// The zero T is no file.
package panes

import "slices"

// State is the open files and what the panes show. Every file shown is an open
// one: closing a file takes it out of the panes too.
type State[T comparable] struct {
	open  []T
	cur   T    // the file of the focused pane (zero: the pane is empty)
	split bool // two panes
	side  int  // the side (0 = left) the focused pane is on
	other T    // the file of the other pane (zero: empty, or not split)

	// The file each pane showed before its current one (ga), and what cur was
	// when Settle last looked.
	prev, otherPrev, settled T

	// The open files that had the focus, the last one at the end (Settle).
	seen []T
}

// All is the open files, in the order they are listed. The caller does not
// change it.
func (s *State[T]) All() []T { return s.open }

// Recent is the open files, the one that had the focus last first. Those that
// never had it come after them as they are listed, and Cur is at the end.
func (s *State[T]) Recent() []T {
	out := make([]T, 0, len(s.open))
	for _, t := range slices.Backward(s.seen) {
		if t != s.cur {
			out = append(out, t)
		}
	}
	for _, t := range s.open {
		if t != s.cur && !slices.Contains(s.seen, t) {
			out = append(out, t)
		}
	}
	if s.Has(s.cur) {
		out = append(out, s.cur)
	}
	return out
}

// Cur is the file of the focused pane.
func (s *State[T]) Cur() T { return s.cur }

// Other is the file of the pane that is not focused.
func (s *State[T]) Other() T { return s.other }

// IsSplit reports whether there are two panes.
func (s *State[T]) IsSplit() bool { return s.split }

// Side is the side (0 = left) the focused pane is on.
func (s *State[T]) Side() int { return s.side }

// OtherSide is the side the pane that is not focused is on.
func (s *State[T]) OtherSide() int { return 1 - s.side }

// Has reports whether t is open.
func (s *State[T]) Has(t T) bool { return slices.Contains(s.open, t) }

// ---- the open files ----

// Add opens t as the last file and shows it.
func (s *State[T]) Add(t T) {
	s.open = append(s.open, t)
	s.cur = t
}

// Replace closes old and puts t, which is open, in its place.
func (s *State[T]) Replace(old, t T) {
	s.open = slices.DeleteFunc(s.open, func(o T) bool { return o == t })
	i := slices.Index(s.open, old)
	s.drop(old)
	s.open = slices.Insert(s.open, i, t)
}

// Close closes t. When split, the pane that shows it goes and the other file
// fills the area; without a split, the next file is shown when t was.
func (s *State[T]) Close(t T) {
	i := slices.Index(s.open, t)
	if i < 0 {
		return
	}
	focused, beside := t == s.cur, t == s.other
	s.drop(t)
	var none T
	switch {
	case focused && s.other != none: // not the file closed, which drop took out of there too
		s.cur = s.other
		s.onePane()
	case focused && len(s.open) > 0:
		s.cur = s.open[min(i, len(s.open)-1)]
	case !focused && beside:
		s.onePane()
	}
}

// CloseAllBut closes every file but keep (zero: none stays), which fills the
// area, and gives those it closed.
func (s *State[T]) CloseAllBut(keep T) []T {
	var closed, left []T
	for _, t := range s.open {
		if t == keep {
			left = append(left, t)
		} else {
			closed = append(closed, t)
		}
	}
	var none T
	if len(left) == 0 {
		keep = none
	}
	s.open, s.cur, s.settled, s.prev = left, keep, keep, none
	s.seen = slices.Clone(left)
	s.onePane()
	return closed
}

// drop takes t out of the open files and of all that names it.
func (s *State[T]) drop(t T) {
	s.open = slices.DeleteFunc(s.open, func(o T) bool { return o == t })
	s.seen = slices.DeleteFunc(s.seen, func(o T) bool { return o == t })
	var none T
	for _, p := range []*T{&s.cur, &s.other, &s.prev, &s.otherPrev, &s.settled} {
		if *p == t {
			*p = none
		}
	}
}

// ---- what the panes show ----

// Show shows t, which is open, in the focused pane. When the other pane shows
// it, Settle moves the focus there instead.
func (s *State[T]) Show(t T) {
	if s.Has(t) {
		s.cur = t
	}
}

// ShowHere is Show, but a file that the other pane shows is swapped over, so
// that the focus stays where it is.
func (s *State[T]) ShowHere(t T) {
	if !s.Has(t) {
		return
	}
	if s.split && t == s.other {
		s.other = s.cur
		s.otherPrev, s.prev = s.prev, s.otherPrev
	}
	s.cur = t
}

// Last is the file the focused pane showed before the current one, zero when
// there is none to go back to.
func (s *State[T]) Last() T {
	if s.prev == s.cur {
		var none T
		return none
	}
	return s.prev
}

// Split adds the second pane, on the right and focused. The file stays on the
// left, and the right pane shows the last one, or nothing.
func (s *State[T]) Split() {
	var none T
	cur, last := s.cur, s.Last()
	s.split, s.side = true, 1
	s.other, s.otherPrev = cur, none
	s.cur, s.prev, s.settled = last, none, last
}

// Beside puts other (zero: nothing) in a second pane beside the current file,
// which keeps the focus and goes to side.
func (s *State[T]) Beside(other T, side int) {
	var none T
	if side != 1 {
		side = 0
	}
	if other == s.cur {
		other = none
	}
	s.split, s.side, s.other, s.otherPrev = true, side, other, none
}

// FocusSide moves the focus to the pane on side, and reports whether it was
// not there yet.
func (s *State[T]) FocusSide(side int) bool {
	if !s.split || side == s.side {
		return false
	}
	s.swap()
	s.side = side
	return true
}

// Unsplit goes back to one pane, with the file of the focused pane
// (keepFocused) or else that of the other one, if it shows any. The file that
// goes stays open. It reports whether the focused pane shows another file now.
func (s *State[T]) Unsplit(keepFocused bool) bool {
	var none T
	swapped := !keepFocused && s.other != none
	if swapped {
		s.swap()
	}
	s.onePane()
	return swapped
}

// swap makes the other pane's file the focused one's, and the reverse. Each
// keeps its own last file.
func (s *State[T]) swap() {
	s.cur, s.other = s.other, s.cur
	s.prev, s.otherPrev = s.otherPrev, s.prev
	s.settled = s.cur
}

// onePane drops the other pane.
func (s *State[T]) onePane() {
	var none T
	s.split, s.side, s.other, s.otherPrev = false, 0, none, none
}

// Settle is called after every event, when what it showed is known: a file
// chosen that the other pane shows takes the focus to that pane, a split with
// no file is dropped, and the file that was shown before the event is
// remembered (Last, Recent).
func (s *State[T]) Settle() {
	var none T
	if s.split && s.cur != none && s.cur == s.other {
		s.other = none
		if s.settled != s.cur {
			s.other = s.settled
		}
		s.side = 1 - s.side
		s.prev, s.otherPrev = s.otherPrev, s.prev
		s.settled = s.cur
	}
	if s.cur == none && s.other == none {
		s.onePane()
	}
	if s.cur != s.settled {
		if s.settled != none {
			s.prev = s.settled
		}
		s.settled = s.cur
	}
	if n := len(s.seen); s.cur != none && (n == 0 || s.seen[n-1] != s.cur) {
		s.seen = append(slices.DeleteFunc(s.seen, func(o T) bool { return o == s.cur }), s.cur)
	}
}
