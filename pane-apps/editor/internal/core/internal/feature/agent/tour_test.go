package agent_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
)

// The steps of a tour: a stop that is not shown leaves it where it is, and the
// step past the last stop ends it with its light.
func TestStepTour(t *testing.T) {
	var s agent.State
	show := func(v agent.Visit) {
		s.Point().Show(v.Pointer)
		s.Visited(v)
	}
	visit := func(outs []agent.Outcome) agent.Visit {
		t.Helper()
		if len(outs) == 1 {
			if v, ok := outs[0].(agent.Visit); ok {
				return v
			}
		}
		t.Fatalf("got %#v", outs)
		panic("unreachable")
	}

	tour := agent.NewTour([]agent.Pointer{agent.PointerTo("/a", 0, 0), agent.PointerTo("/b", 1, 1)})
	s.Point().Show(tour.First().Pointer)
	s.Begin(tour)
	if outs := s.StepTour(-1); outs != nil || s.Tour().At != 0 {
		t.Fatalf("before the first stop: %#v at %d", outs, s.Tour().At)
	}
	second := visit(s.StepTour(1))
	if second.At != 1 || second.Pointer.Path != "/b" || !second.Pointer.Bare || s.Tour().At != 0 {
		t.Fatalf("second = %+v, at %d before it is shown", second, s.Tour().At)
	}
	show(second)
	if !s.Tour().Last() {
		t.Fatalf("at %d", s.Tour().At)
	}
	if outs := s.StepTour(1); outs != nil || s.Tour() != nil || s.Point().Cur() != nil {
		t.Fatalf("past the last stop: %#v, tour %v, point %v", outs, s.Tour(), s.Point().Cur())
	}
}

// Ending a tour leaves a pointing that came after its stop.
func TestEndTourLeavesALaterPointing(t *testing.T) {
	var s agent.State
	tour := agent.NewTour([]agent.Pointer{agent.PointerTo("/a", 0, 0)})
	s.Point().Show(tour.First().Pointer)
	s.Begin(tour)
	s.Point().Show(agent.PointerTo("/b", 3, 3))
	s.EndTour()
	if s.Tour() != nil || s.Point().Cur() == nil || s.Point().Cur().Path != "/b" {
		t.Fatalf("tour %v, point %+v", s.Tour(), s.Point().Cur())
	}
}
