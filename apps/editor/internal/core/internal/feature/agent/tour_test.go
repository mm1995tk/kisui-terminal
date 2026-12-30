package agent

import "testing"

// The steps of a tour: a stop that is not shown leaves it where it is, and the
// step past the last stop ends it with its light.
func TestStepTour(t *testing.T) {
	s := State{
		point:   Pointing{cur: nil, seq: 0},
		tour:    nil,
		marks:   Marks{state: nil, gen: 0},
		context: nil,
	}
	show := func(v Visit) {
		s.point.Show(v.Pointer)
		s.Visited(v)
	}
	visit := func(outs []Outcome) Visit {
		t.Helper()
		if len(outs) == 1 {
			if v, ok := outs[0].(Visit); ok {
				return v
			}
		}
		t.Fatalf("got %#v", outs)
		panic("unreachable")
	}

	tour := NewTour([]Pointer{PointerTo("/a", 0, 0), PointerTo("/b", 1, 1)})
	s.point.Show(tour.First().Pointer)
	s.Begin(tour)
	if outs := s.StepTour(-1); outs != nil || s.tour.At != 0 {
		t.Fatalf("before the first stop: %#v at %d", outs, s.tour.At)
	}
	second := visit(s.StepTour(1))
	if second.At != 1 || second.Pointer.Path != "/b" || !second.Pointer.Bare || s.tour.At != 0 {
		t.Fatalf("second = %+v, at %d before it is shown", second, s.tour.At)
	}
	show(second)
	if !s.tour.Last() {
		t.Fatalf("at %d", s.tour.At)
	}
	if outs := s.StepTour(1); outs != nil || s.tour != nil || s.point.Cur() != nil {
		t.Fatalf("past the last stop: %#v, tour %v, point %v", outs, s.tour, s.point.Cur())
	}
}

// Ending a tour leaves a pointing that came after its stop.
func TestEndTourLeavesALaterPointing(t *testing.T) {
	s := State{
		point:   Pointing{cur: nil, seq: 0},
		tour:    nil,
		marks:   Marks{state: nil, gen: 0},
		context: nil,
	}
	tour := NewTour([]Pointer{PointerTo("/a", 0, 0)})
	s.point.Show(tour.First().Pointer)
	s.Begin(tour)
	s.point.Show(PointerTo("/b", 3, 3))
	s.EndTour()
	if s.tour != nil || s.point.Cur() == nil || s.point.Cur().Path != "/b" {
		t.Fatalf("tour %v, point %+v", s.tour, s.point.Cur())
	}
}
