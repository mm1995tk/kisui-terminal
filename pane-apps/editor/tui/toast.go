package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// copiedToastFor is how long the "Copied" notice stays.
const copiedToastFor = 1500 * time.Millisecond

// copiedToast is the "Copied" notice at the bottom middle of the screen, shown
// for a moment after text selected with the mouse was copied (the status line
// alone is easy to miss).
type copiedToast struct {
	seq int // bumped on every copy; the fade of an older one is dropped
	on  bool
}

// copiedToastFade takes the notice of copy seq away when it is still the one
// shown.
type copiedToastFade struct{ seq int }

// SelectionCopied is core.Port's: text selected with the mouse was copied.
func (a *App) SelectionCopied() {
	a.toast.seq++
	a.toast.on = true
	seq := a.toast.seq
	a.later = append(a.later, tea.Tick(copiedToastFor, func(time.Time) tea.Msg { return copiedToastFade{seq: seq} }))
}

// toastEvent handles the notice's own messages; it reports whether m was one.
func (a *App) toastEvent(m tea.Msg) bool {
	switch m := m.(type) {
	case copiedToastFade:
		if m.seq == a.toast.seq {
			a.toast.on = false
		}
	default:
		return false
	}
	return true
}
