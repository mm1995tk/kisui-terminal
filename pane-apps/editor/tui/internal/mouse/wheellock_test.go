package mouse_test

import (
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/mouse"
)

// The pauses and runs that the lock goes by (the constants of wheellock.go).
const (
	idle        = 150 * time.Millisecond // a pause that ends a gesture
	switchAfter = 50 * time.Millisecond  // how long a run of the other axis lasts that moves the lock
	switchCount = 3                      // and of how many moments it is
)

// wheel turns the wheel against a lock, on a clock of its own.
type wheel struct {
	lock mouse.WheelLock
	now  time.Time
}

func newWheel() *wheel { return &wheel{lock: mouse.WheelLock{}, now: time.Unix(1000, 0)} }

// turn is a step of the wheel, b, that comes gap after the one before. It reports whether
// the lock lets it through.
func (w *wheel) turn(b mouse.Button, gap time.Duration) bool { return w.step(b, false, gap) }

// shifted is turn with the vertical wheel turned sideways by Shift.
func (w *wheel) shifted(b mouse.Button, gap time.Duration) bool { return w.step(b, true, gap) }

func (w *wheel) step(b mouse.Button, sideways bool, gap time.Duration) bool {
	w.now = w.now.Add(gap)
	return w.lock.Allow(event(mouse.Press, b), sideways, w.now)
}

// event is a pointer event whose place does not matter.
func event(a mouse.Action, b mouse.Button) mouse.Event {
	return mouse.Event{Region: mouse.RegionNone, Row: 0, Col: 0, Button: b, Action: a, Shift: false, Alt: false, Ctrl: false, Clicks: 0}
}

func TestWheelLock(t *testing.T) {
	w := newWheel()

	if !w.turn(mouse.WheelDown, 0) {
		t.Fatal("first vertical event must pass")
	}
	if w.turn(mouse.WheelRight, 20*time.Millisecond) {
		t.Fatal("horizontal event during a vertical gesture must be dropped")
	}
	if !w.turn(mouse.WheelDown, 40*time.Millisecond) {
		t.Fatal("vertical event must pass")
	}
	// no pause: dropped events keep the gesture
	if w.turn(mouse.WheelLeft, 100*time.Millisecond) {
		t.Fatal("still the vertical gesture")
	}
	if !w.turn(mouse.WheelUp, 0) {
		t.Fatal("vertical event must pass")
	}
	if !w.turn(mouse.WheelLeft, idle) {
		t.Fatal("after a pause the other axis must work")
	}
	if w.turn(mouse.WheelDown, 10*time.Millisecond) {
		t.Fatal("vertical event during a horizontal gesture must be dropped")
	}
	if !w.shifted(mouse.WheelDown, idle) {
		t.Fatal("Shift+vertical starts a horizontal gesture")
	}
	if !w.turn(mouse.WheelRight, 10*time.Millisecond) {
		t.Fatal("Shift+vertical and horizontal are the same axis")
	}
	if !w.turn(mouse.Left, 0) || !w.lock.Allow(event(mouse.Motion, mouse.None), false, w.now) {
		t.Fatal("non-wheel events always pass")
	}
}

func TestWheelLockSwitchesAxis(t *testing.T) {
	w := newWheel()
	const step = 10 * time.Millisecond // never a pause
	w.turn(mouse.WheelRight, step)
	w.turn(mouse.WheelRight, step)
	// A run of vertical events with no pause: dropped until it has lasted switchAfter.
	if w.turn(mouse.WheelDown, step) {
		t.Fatal("the first vertical event of the run must be dropped")
	}
	for i := time.Duration(1); i*step < switchAfter; i++ {
		if w.turn(mouse.WheelDown, step) {
			t.Fatalf("vertical event %d of the run must still be dropped", i)
		}
	}
	if !w.turn(mouse.WheelDown, step) {
		t.Fatal("the lock must move to vertical once the run has lasted switchAfter")
	}
	if !w.turn(mouse.WheelUp, step) {
		t.Fatal("vertical must keep passing after the switch")
	}
	if w.turn(mouse.WheelLeft, step) {
		t.Fatal("a single horizontal event in a vertical gesture is dropped")
	}
	// And back, the other way round.
	for range switchAfter / step {
		w.turn(mouse.WheelLeft, step)
	}
	if !w.turn(mouse.WheelLeft, step) {
		t.Fatal("the lock must move back to horizontal")
	}
}

func TestWheelLockKeepsAxisAgainstStrays(t *testing.T) {
	w := newWheel()
	w.turn(mouse.WheelDown, 10*time.Millisecond)
	// Horizontal events in short runs between vertical ones never switch.
	for range 20 {
		for range 4 {
			if w.turn(mouse.WheelRight, 10*time.Millisecond) {
				t.Fatal("stray horizontal events must be dropped")
			}
		}
		if !w.turn(mouse.WheelDown, 10*time.Millisecond) {
			t.Fatal("vertical must keep passing")
		}
	}
}

// A terminal may turn one trackpad event into many buttons that arrive at the
// same moment. However long such a bundle is, it is not a run that lasts.
func TestWheelLockKeepsAxisAgainstBundle(t *testing.T) {
	w := newWheel()
	w.turn(mouse.WheelDown, 0)
	w.now = w.now.Add(10 * time.Millisecond)
	for range 12 {
		if w.turn(mouse.WheelRight, 0) {
			t.Fatal("a bundle of horizontal buttons at one moment must be dropped")
		}
	}
	if !w.turn(mouse.WheelDown, 10*time.Millisecond) {
		t.Fatal("vertical must keep passing")
	}
}

// bubbletea hands the buttons of a bundle over one at a time, so each gets its
// own time, a little apart. They still count as one moment.
func TestWheelLockBundleSpreadSlightly(t *testing.T) {
	w := newWheel()
	w.turn(mouse.WheelDown, 0)
	for range 12 {
		if w.turn(mouse.WheelRight, 100*time.Microsecond) {
			t.Fatal("a bundle spread over a millisecond must be dropped")
		}
	}
	if w.turn(mouse.WheelRight, 60*time.Millisecond) {
		t.Fatal("a bundle and one event 60ms later are two moments, not a turn")
	}
	if !w.turn(mouse.WheelRight, 60*time.Millisecond) {
		t.Fatal("a third moment after 50ms must switch")
	}
}

// Shift turns the vertical wheel sideways over the editor text. Pressing Shift
// in the middle of a vertical gesture moves the lock to horizontal once the
// Shift+vertical events have lasted switchAfter.
func TestWheelLockSwitchesWithShift(t *testing.T) {
	w := newWheel()
	const step = 10 * time.Millisecond
	w.turn(mouse.WheelDown, step)
	w.turn(mouse.WheelDown, step)
	if w.shifted(mouse.WheelDown, step) {
		t.Fatal("Shift+vertical right after plain vertical is dropped at first")
	}
	for range switchAfter / step {
		w.shifted(mouse.WheelDown, step)
	}
	if !w.shifted(mouse.WheelDown, step) {
		t.Fatal("Shift+vertical must become the horizontal lock once it has lasted")
	}
	if !w.turn(mouse.WheelRight, step) {
		t.Fatal("horizontal passes after the switch")
	}
}

// Slow events, 50 to 149ms apart: two of the other axis are not a turn, but a
// slow swipe that really turns is followed.
func TestWheelLockSlowEvents(t *testing.T) {
	w := newWheel()
	w.turn(mouse.WheelDown, 0)
	if w.turn(mouse.WheelRight, 100*time.Millisecond) || w.turn(mouse.WheelRight, 100*time.Millisecond) {
		t.Fatal("two slow horizontal events must not switch")
	}
	if !w.turn(mouse.WheelDown, 60*time.Millisecond) {
		t.Fatal("vertical must keep passing")
	}
	if w.turn(mouse.WheelRight, 60*time.Millisecond) || w.turn(mouse.WheelRight, 100*time.Millisecond) {
		t.Fatal("two slow horizontal events must not switch, again")
	}

	// A slow turn: horizontal every 100ms goes on until it switches.
	switched := false
	for range switchCount {
		switched = w.turn(mouse.WheelRight, 100*time.Millisecond)
	}
	if !switched {
		t.Fatal("a slow, lasting horizontal run must switch eventually")
	}
	if !w.turn(mouse.WheelLeft, 100*time.Millisecond) {
		t.Fatal("horizontal passes after the switch")
	}
}
