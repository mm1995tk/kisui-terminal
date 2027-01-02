package agent

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// The tour of an agent (shj tour, #698): the places it wants the person to
// see, in order, which the person steps through at their own pace with n and
// p. Each stop is shown as a pointing whose lines stay lit until the next
// stop, with the heading "Tour 2/5" and the keys on the bubble, and the
// status line says "TOUR 2/5" while the tour lasts, also when the bubble is
// closed.

// Tour is the tour being shown.
type Tour struct {
	Stops []Pointer // the places, as the agent sent them (path, lines and text)
	At    int       // the stop shown now, 0-based
	seq   int       // the count of the pointing that shows the stop; another pointing has come since when it differs
}

// NewTour is the tour of stops, at its first stop.
func NewTour(stops []Pointer) *Tour {
	t := Tour{Stops: stops, At: 0, seq: 0}
	return &t
}

// Stop is stop i as it is shown: with the heading that says where the tour
// is and the keys on its bubble, which shows them also without text.
func (tr *Tour) Stop(i int) Pointer {
	p := tr.Stops[i]
	p.Title = msg.T2(dict.Dict.TourTitle, i+1, len(tr.Stops))
	p.Hint = Hint(i, len(tr.Stops))
	p.Bare = true // without text too, the bubble shows where the tour is and its keys
	return p
}

// First is the first stop of the tour, to show before it begins.
func (tr *Tour) First() Visit { return tr.visit(0) }

func (tr *Tour) visit(i int) Visit { return Visit{At: i, Pointer: tr.Stop(i)} }

// Begin makes tr the tour that is shown, in place of the one that was, once
// its first stop is shown.
func (s *State) Begin(tr *Tour) {
	s.tour = tr
	s.Visited(tr.First())
}

// Visited records that the stop v of the tour is shown, as the pointing shown
// last.
func (s *State) Visited(v Visit) { s.tour.At, s.tour.seq = v.At, s.point.seq }

// StepTour moves the tour d stops (1 = next, -1 = previous). Past the last
// stop the tour ends.
func (s *State) StepTour(d int) []Outcome {
	i := s.tour.At + d
	if i >= len(s.tour.Stops) {
		s.EndTour()
		return nil
	}
	if i < 0 {
		return nil
	}
	return []Outcome{s.tour.visit(i)}
}

// EndTour ends the tour, with the light and the bubble of its stop when that
// is still the pointing shown.
func (s *State) EndTour() {
	if s.tour == nil {
		return
	}
	s.point.drop(s.tour.seq)
	s.tour = nil
}

// Last reports whether the tour is at its last stop.
func (tr *Tour) Last() bool { return tr.At == len(tr.Stops)-1 }

// Status is what the status line shows of the tour ("TOUR 2/5"), or nothing
// when there is no tour (tr is nil).
func (tr *Tour) Status() msg.Msg {
	if tr == nil {
		return msg.S("")
	}
	return msg.T2(dict.Dict.TourStatus, tr.At+1, len(tr.Stops))
}

// Hint is the keys on the bubble of stop i of n: no "p:prev" on the first
// and no "n:next" on the last.
func Hint(i, n int) msg.Msg {
	var parts []any
	if i < n-1 {
		parts = append(parts, msg.T(dict.Dict.TourKeyNext), "  ")
	}
	if i > 0 {
		parts = append(parts, msg.T(dict.Dict.TourKeyPrev), "  ")
	}
	return msg.Cat(append(parts, msg.T(dict.Dict.TourKeyEnd))...)
}
