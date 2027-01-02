package agentlink

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// tour.go is the tour of an agent (shj tour, #698): the places it wants the
// person to see, in order, which the person steps through at their own pace
// with n and p. Each stop is shown as a pointing (point.go) whose lines stay
// lit until the next stop, with the heading "Tour 2/5" and the keys on the
// bubble, and the status line says "TOUR 2/5" while the tour lasts, also
// when the bubble is closed.

// BeginTour handles "tour" of the control socket: shj tour <file.json>. Every
// stop is checked (target) before anything changes; a stop that cannot be
// shown is an error that names it, and the tour that was running goes on. A
// new tour replaces the one running.
func (s *State) BeginTour(d *desk.State, sz frame.Sizes, r ctl.Request) (Answer, []Outcome) {
	if len(r.Stops) == 0 {
		return Refused(msg.T(dict.Dict.ControlTourEmpty)), nil
	}
	refused := func(i int, why msg.Msg) Answer {
		return Refused(msg.Cat(msg.T1(dict.Dict.ControlTourStop, i+1), why))
	}
	stops := make([]agent.Pointer, 0, len(r.Stops))
	for i, stop := range r.Stops {
		p, why := agent.PointerOf(stop.Path, stop.Line, stop.Text)
		if why.IsZero() {
			_, why = s.target(d, p)
		}
		if !why.IsZero() {
			return refused(i, why), nil
		}
		stops = append(stops, p)
	}
	tour := agent.NewTour(stops)
	why, outs := s.show(d, sz, tour.First().Pointer, 0)
	if !why.IsZero() {
		return refused(0, why), outs
	}
	s.agent.Begin(tour)
	return Done(msg.S("")), outs
}

// TourDid does what outs, the outcomes of the tour, ask for. A stop that cannot be shown
// (since the tour began, the file went away, lost the lines or cannot be read) leaves it at
// the stop it was at.
func (s *State) TourDid(d *desk.State, sz frame.Sizes, outs []agent.Outcome) []Outcome {
	return s.moved(d, sz, d.Cur(), outs)
}
