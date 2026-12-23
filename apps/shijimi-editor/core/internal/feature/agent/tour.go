package agent

import "github.com/mm1995tk/shijimi-editor/core/internal/base/msg"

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
	seq   int       // Pointing.Seq of the pointing that shows the stop; another pointing has come since when it differs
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
	p.Title = msg.T("tour.title", i+1, len(tr.Stops))
	p.Hint = Hint(i, len(tr.Stops))
	p.Bare = true // without text too, the bubble shows where the tour is and its keys
	return p
}

// Shown records that stop i is shown as the pointing seq.
func (tr *Tour) Shown(i, seq int) { tr.At, tr.seq = i, seq }

// Seq is the count of the pointing that shows the stop (Pointing.Seq).
func (tr *Tour) Seq() int { return tr.seq }

// Last reports whether the tour is at its last stop.
func (tr *Tour) Last() bool { return tr.At == len(tr.Stops)-1 }

// Status is what the status line shows of the tour ("TOUR 2/5"), or nothing
// when there is no tour (tr is nil).
func (tr *Tour) Status() msg.Msg {
	if tr == nil {
		return msg.Msg{Key: "", Args: nil}
	}
	return msg.T("tour.status", tr.At+1, len(tr.Stops))
}

// Hint is the keys on the bubble of stop i of n: no "p prev" on the first
// and no "n next" on the last.
func Hint(i, n int) msg.Msg {
	parts := []any{" "}
	if i < n-1 {
		parts = append(parts, msg.T("tour.key.next"), "  ")
	}
	if i > 0 {
		parts = append(parts, msg.T("tour.key.prev"), "  ")
	}
	return msg.Cat(append(parts, msg.T("tour.key.end"), " ")...)
}
