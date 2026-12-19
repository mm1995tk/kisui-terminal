package core

import (
	"github.com/mm1995tk/shijimi-editor/core/ctl"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// tour.go is the tour of an agent (shj tour, #698): the places it wants the
// person to see, in order, which the person steps through at their own pace
// with n and p. Each stop is shown as a pointing (point.go) whose lines stay
// lit until the next stop, with the heading "Tour 2/5" and the keys on the
// bubble, and the status line says "TOUR 2/5" while the tour lasts, also
// when the bubble is closed.

// Tour is the tour being shown.
type Tour struct {
	Stops []Pointer // the places, as the agent sent them (path, lines and text)
	At    int       // the stop shown now, 0-based
	seq   int       // pointSeq of the pointing that shows the stop; another pointing has come since when it differs
}

// ctlTour handles "tour" of the control socket: shj tour <file.json>. Every
// stop is checked (pointTarget) before anything changes; a stop that cannot be
// shown is an error that names it, and the tour that was running goes on. A
// new tour replaces the one running.
func (a *Core) ctlTour(r ctl.Request) (CtlResponse, []Effect) {
	if len(r.Stops) == 0 {
		return CtlResponse{Error: msg.T("ctl.tour.empty"), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	stops := make([]Pointer, 0, len(r.Stops))
	for i, s := range r.Stops {
		bad := func(m msg.Msg) (CtlResponse, []Effect) {
			return CtlResponse{Error: msg.Cat(msg.T("ctl.tour.stop", i+1), m), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
		}
		p, m := pointerOf(s.Path, s.Line, s.Text)
		if !m.IsZero() {
			return bad(m)
		}
		if _, m := a.pointTarget(p); !m.IsZero() {
			return bad(m)
		}
		stops = append(stops, p)
	}
	prev := a.Tour
	tour := Tour{Stops: stops, At: 0, seq: 0}
	a.Tour = &tour
	if m, effs := a.tourShow(0); !m.IsZero() {
		a.Tour = prev
		return CtlResponse{Error: msg.Cat(msg.T("ctl.tour.stop", 1), m), OK: false, Message: msg.Msg{Key: "", Args: nil}}, effs
	}
	return CtlResponse{OK: true, Error: msg.Msg{Key: "", Args: nil}, Message: msg.Msg{Key: "", Args: nil}}, nil
}

// tourShow shows stop i of the tour as a pointing that stays lit. The answer
// is the reason when it cannot be shown (since the tour began, the file went
// away, lost the lines or cannot be read); the tour then stays at the stop it
// was at.
func (a *Core) tourShow(i int) (msg.Msg, []Effect) {
	tr := a.Tour
	p := tr.Stops[i]
	p.Title = msg.T("tour.title", i+1, len(tr.Stops))
	p.Hint = tourHint(i, len(tr.Stops))
	p.Bare = true // without text too, the bubble shows where the tour is and its keys
	if m, effs := a.pointAt(p, 0); !m.IsZero() {
		return m, effs
	}
	tr.At, tr.seq = i, a.Point.seq
	return msg.Msg{Key: "", Args: nil}, nil
}

// tourHint is the keys on the bubble of stop i of n: no "p prev" on the first
// and no "n next" on the last.
func tourHint(i, n int) msg.Msg {
	parts := []any{" "}
	if i < n-1 {
		parts = append(parts, msg.T("tour.key.next"), "  ")
	}
	if i > 0 {
		parts = append(parts, msg.T("tour.key.prev"), "  ")
	}
	return msg.Cat(append(parts, msg.T("tour.key.end"), " ")...)
}

// tourStep moves the tour d stops (1 = next, -1 = previous). Past the last
// stop the tour ends.
func (a *Core) tourStep(d int) []Effect {
	i := a.Tour.At + d
	if i >= len(a.Tour.Stops) {
		a.endTour()
		return nil
	}
	if i < 0 {
		return nil
	}
	if m, effs := a.tourShow(i); !m.IsZero() {
		a.Status.Fail(msg.ErrOf(m))
		return effs
	}
	return nil
}

// endTour ends the tour, with the light and the bubble of its stop when that
// is still the pointing shown. n and p are the editor's again.
func (a *Core) endTour() {
	if a.Tour == nil {
		return
	}
	if a.Point.cur != nil && a.Point.seq == a.Tour.seq {
		a.Point.cur = nil
	}
	a.Tour = nil
}

// tourHasKeys reports whether the tour takes n, p, q and ? now: a tour is
// shown and the editor has the keys in Normal mode, with no key sequence
// begun and the find bar closed.
func (a *Core) tourHasKeys() bool {
	return a.Tour != nil && a.Focus == FocusEditor && a.CurText() != nil &&
		a.Helix.Mode == ModeNormal && a.Helix.Pending == "" && a.Helix.count == 0 && !a.Find.Open
}

// TourStatus is what the status line shows of the tour ("TOUR 2/5"), or
// nothing when there is no tour.
func (a *Core) TourStatus() msg.Msg {
	if a.Tour == nil {
		return msg.Msg{Key: "", Args: nil}
	}
	return msg.T("tour.status", a.Tour.At+1, len(a.Tour.Stops))
}

// tourTable is the table of the tour, while it has the keys (tourHasKeys).
func tourTable() areaTable {
	last := func(a *Core) bool { return a.Tour.At == len(a.Tour.Stops)-1 }
	return areaTable{title: "areakey.tour.title", rows: []keyNode{
		{
			key:   "n",
			label: "areakey.tour.next",
			ok:    func(a *Core) bool { return !last(a) },
			run:   func(a *Core) []Effect { return a.tourStep(1) },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "n",
			label: "areakey.tour.end",
			ok:    last,
			run:   func(a *Core) []Effect { a.endTour(); return nil },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "p",
			label: "areakey.tour.prev",
			ok:    func(a *Core) bool { return a.Tour.At > 0 },
			run:   func(a *Core) []Effect { return a.tourStep(-1) },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "q",
			label: "areakey.tour.end",
			run:   func(a *Core) []Effect { a.endTour(); return nil },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		helpRow(AreaTour),
	}}
}
