package desk

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// MinSplitW is the narrowest editor area that is split: two panes of at
// least 20 columns and the line between them.
const MinSplitW = 41

// Split splits the editor area, cols columns wide. The file stays in the left pane,
// and the right pane, which gets the focus, shows the last file (ga), or nothing with
// none. ok is whether it was split.
func (s *State) Split(cols int) (outs []Outcome, ok bool) {
	cur := s.tabs.Cur()
	switch {
	case s.at.Single:
		return nil, false
	case s.tabs.IsSplit():
		return info(msg.T(dict.Dict.WindowAlready)), false
	case s.diff.On():
		return info(msg.T(dict.Dict.WindowNoDiff)), false
	case cols < MinSplitW:
		return info(msg.T(dict.Dict.WindowNarrow)), false
	case cur == nil:
		return info(msg.T(dict.Dict.WindowNoFile)), false
	}
	cur.Keep()
	s.tabs.Split()
	return s.turned(), true
}

// FocusSide moves the focus to the pane on side (0 = left, 1 = right). ok is whether
// there are panes to choose from.
func (s *State) FocusSide(side int) (outs []Outcome, ok bool) {
	switch {
	case s.SplitWanted():
	case s.tabs.IsSplit():
		return info(msg.T(dict.Dict.WindowNoDiff)), false
	default:
		return info(msg.T(dict.Dict.WindowNoSplit)), false
	}
	if s.tabs.FocusSide(side) {
		outs = s.turned()
	}
	return outs, true
}

// Unsplit goes back to one pane. keepFocused picks which file stays in it;
// the other file stays open, only not shown.
func (s *State) Unsplit(keepFocused bool) []Outcome {
	if !s.tabs.IsSplit() {
		return info(msg.T(dict.Dict.WindowNoSplit))
	}
	s.follow = true
	if s.tabs.Unsplit(keepFocused) {
		return s.turned()
	}
	return nil
}

// ShowHere shows the open tab t in the focused pane. A tab that the other pane
// shows is swapped over instead, so that the focus stays where it is.
func (s *State) ShowHere(t *Tab) []Outcome {
	s.tabs.ShowHere(t)
	return s.turned()
}

// ShowLast shows the file shown before the current one (ga). The cursor was in from.
func (s *State) ShowLast(from *Tab) []Outcome {
	last := s.tabs.Last()
	if last == nil {
		return info(msg.T(dict.Dict.NoLast))
	}
	s.MarkJump(from)
	return s.ShowHere(last)
}

// turned is the focused pane showing another file.
func (s *State) turned() []Outcome {
	s.follow = true
	return []Outcome{Turned{}}
}

// Arrange puts back what an editor before this one showed: the tabs of recent, the
// one shown last first, and beside the current one, when split, the tab beside (nil:
// nothing) in a second pane, with the current one on side.
func (s *State) Arrange(recent []*Tab, split bool, beside *Tab, side int) {
	for _, r := range slices.Backward(recent) {
		if t := r; t != nil {
			s.tabs.Show(t)
			s.tabs.Settle()
		}
	}
	if split && !s.at.Single {
		s.tabs.Beside(beside, side)
	}
}
