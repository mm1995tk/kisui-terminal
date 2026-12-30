package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// tour.go is the tour of an agent (shj tour, #698): the places it wants the
// person to see, in order, which the person steps through at their own pace
// with n and p. Each stop is shown as a pointing (point.go) whose lines stay
// lit until the next stop, with the heading "Tour 2/5" and the keys on the
// bubble, and the status line says "TOUR 2/5" while the tour lasts, also
// when the bubble is closed.

// ctlTour handles "tour" of the control socket: shj tour <file.json>. Every
// stop is checked (pointTarget) before anything changes; a stop that cannot be
// shown is an error that names it, and the tour that was running goes on. A
// new tour replaces the one running.
func (a *State) ctlTour(r ctl.Request) (CtlAnswer, []Effect) {
	if len(r.Stops) == 0 {
		return CtlAnswer{Error: msg.T(dict.Dict.ControlTourEmpty), OK: false, Message: msg.S("")}, nil
	}
	stops := make([]agent.Pointer, 0, len(r.Stops))
	for i, s := range r.Stops {
		bad := func(m msg.Msg) (CtlAnswer, []Effect) {
			return CtlAnswer{Error: msg.Cat(msg.T1(dict.Dict.ControlTourStop, i+1), m), OK: false, Message: msg.S("")}, nil
		}
		p, m := agent.PointerOf(s.Path, s.Line, s.Text)
		if !m.IsZero() {
			return bad(m)
		}
		if _, m := a.pointTarget(p); !m.IsZero() {
			return bad(m)
		}
		stops = append(stops, p)
	}
	tour := agent.NewTour(stops)
	if m, _ := a.pointAt(tour.First().Pointer, 0); !m.IsZero() {
		return CtlAnswer{Error: msg.Cat(msg.T1(dict.Dict.ControlTourStop, 1), m), OK: false, Message: msg.S("")}, nil
	}
	a.agent.Begin(tour)
	return CtlAnswer{OK: true, Error: msg.S(""), Message: msg.S("")}, nil
}

// tourStep moves the tour d stops (1 = next, -1 = previous). A stop that cannot
// be shown (since the tour began, the file went away, lost the lines or cannot
// be read) leaves it at the stop it was at.
func (a *State) tourStep(d int) []Effect { return a.agentDid(a.agent.StepTour(d)) }

// tourHasKeys reports whether the tour takes n, p, q and ? now: a tour is
// shown and the editor has the keys in Normal mode, with no key sequence
// begun and the find box closed.
func (a *State) tourHasKeys() bool {
	return a.agent.Tour() != nil && a.regions.Focus() == regions.FocusEditor && a.CurText() != nil &&
		a.editKeys.Mode() == editkeys.Normal && !a.editKeys.Begun() && !a.find.Open()
}

// lockForTour makes the open files refuse edits while there is a tour: its stops
// are lines of the files as they were when the agent wrote it.
func (a *State) lockForTour() {
	for _, t := range a.tabs.All() {
		if t.IsText() {
			t.Buf.Locked = a.agent.Tour() != nil
		}
	}
}

// refusedByTour reports whether there is a tour, which allows no edits, and
// tells the person so. What opens a file and edits it at once asks this first:
// lockForTour has not come to that file yet.
func (a *State) refusedByTour() bool {
	if a.agent.Tour() == nil {
		return false
	}
	a.status.Fail(msg.Err(dict.Dict.ReadOnlyInTour))
	return true
}

// TourStatus is what the status line shows of the tour ("TOUR 2/5"), or
// nothing when there is no tour.
func (a *State) TourStatus() msg.Msg {
	return a.agent.Tour().Status()
}

// tourTable is the table of the tour, while it has the keys (tourHasKeys).
func tourTable() areaTable {
	last := func(a *State) bool { return a.agent.Tour().Last() }
	return areaTable{title: dict.Dict.KeyTourTitle, rows: []keyNode{
		{
			key:   "n",
			label: dict.Dict.KeyTourNext,
			ok:    func(a *State) bool { return !last(a) },
			run:   func(a *State) []Effect { return a.tourStep(1) },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "n",
			label: dict.Dict.KeyTourEnd,
			ok:    last,
			run:   func(a *State) []Effect { a.agent.EndTour(); return nil },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "p",
			label: dict.Dict.KeyTourPrev,
			ok:    func(a *State) bool { return a.agent.Tour().At > 0 },
			run:   func(a *State) []Effect { return a.tourStep(-1) },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "q",
			label: dict.Dict.KeyTourEnd,
			run:   func(a *State) []Effect { a.agent.EndTour(); return nil },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		helpRow(regions.AreaTour),
	}}
}
