package tui

import (
	"testing"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/input"
)

func TestWheelLock(t *testing.T) {
	clock := time.Unix(1000, 0)
	wheelLock2 := wheelLock{
		now:        func() time.Time { return clock },
		last:       time.Time{},
		horizontal: false,
		otherSince: time.Time{},
		otherLast:  time.Time{},
		otherCount: 0,
	}
	w := &wheelLock2
	ev := func(b input.MouseButton, shift bool) bool {
		return w.allow(input.Mouse{
			Action: input.MousePress,
			Button: b,
			Region: 0,
			Row:    0,
			Col:    0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
			Clicks: 0,
		}, shift)
	}
	step := func(d time.Duration) { clock = clock.Add(d) }

	if !ev(input.MouseWheelDown, false) {
		t.Fatal("first vertical event must pass")
	}
	step(20 * time.Millisecond)
	if ev(input.MouseWheelRight, false) {
		t.Fatal("horizontal event during a vertical gesture must be dropped")
	}
	step(40 * time.Millisecond)
	if !ev(input.MouseWheelDown, false) {
		t.Fatal("vertical event must pass")
	}
	step(100 * time.Millisecond) // no pause: dropped events keep the gesture
	if ev(input.MouseWheelLeft, false) {
		t.Fatal("still the vertical gesture")
	}
	if !ev(input.MouseWheelUp, false) {
		t.Fatal("vertical event must pass")
	}
	step(wheelIdle)
	if !ev(input.MouseWheelLeft, false) {
		t.Fatal("after a pause the other axis must work")
	}
	step(10 * time.Millisecond)
	if ev(input.MouseWheelDown, false) {
		t.Fatal("vertical event during a horizontal gesture must be dropped")
	}
	step(wheelIdle)
	if !ev(input.MouseWheelDown, true) {
		t.Fatal("Shift+vertical starts a horizontal gesture")
	}
	step(10 * time.Millisecond)
	if !ev(input.MouseWheelRight, false) {
		t.Fatal("Shift+vertical and horizontal are the same axis")
	}
	if !w.allow(input.Mouse{
		Action: input.MouseMotion,
		Button: input.MouseNone,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}, false) || !w.allow(input.Mouse{
		Action: input.MousePress,
		Button: input.MouseLeft,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}, false) {
		t.Fatal("non-wheel events always pass")
	}
}

func TestWheelLockSwitchesAxis(t *testing.T) {
	clock := time.Unix(1000, 0)
	wheelLock2 := wheelLock{
		now:        func() time.Time { return clock },
		last:       time.Time{},
		horizontal: false,
		otherSince: time.Time{},
		otherLast:  time.Time{},
		otherCount: 0,
	}
	w := &wheelLock2
	const step = 10 * time.Millisecond // never a pause
	ev := func(b input.MouseButton) bool {
		clock = clock.Add(step)
		return w.allow(input.Mouse{
			Action: input.MousePress,
			Button: b,
			Region: 0,
			Row:    0,
			Col:    0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
			Clicks: 0,
		}, false)
	}

	ev(input.MouseWheelRight)
	ev(input.MouseWheelRight)
	// A run of vertical events with no pause: dropped until it has lasted wheelSwitchAfter.
	if ev(input.MouseWheelDown) {
		t.Fatal("the first vertical event of the run must be dropped")
	}
	for i := time.Duration(1); i*step < wheelSwitchAfter; i++ {
		if ev(input.MouseWheelDown) {
			t.Fatalf("vertical event %d of the run must still be dropped", i)
		}
	}
	if !ev(input.MouseWheelDown) {
		t.Fatal("the lock must move to vertical once the run has lasted wheelSwitchAfter")
	}
	if !ev(input.MouseWheelUp) {
		t.Fatal("vertical must keep passing after the switch")
	}
	if ev(input.MouseWheelLeft) {
		t.Fatal("a single horizontal event in a vertical gesture is dropped")
	}
	// And back, the other way round.
	for range wheelSwitchAfter / step {
		ev(input.MouseWheelLeft)
	}
	if !ev(input.MouseWheelLeft) {
		t.Fatal("the lock must move back to horizontal")
	}
}

func TestWheelLockKeepsAxisAgainstStrays(t *testing.T) {
	clock := time.Unix(1000, 0)
	wheelLock2 := wheelLock{
		now:        func() time.Time { return clock },
		last:       time.Time{},
		horizontal: false,
		otherSince: time.Time{},
		otherLast:  time.Time{},
		otherCount: 0,
	}
	w := &wheelLock2
	ev := func(b input.MouseButton) bool {
		clock = clock.Add(10 * time.Millisecond)
		return w.allow(input.Mouse{
			Action: input.MousePress,
			Button: b,
			Region: 0,
			Row:    0,
			Col:    0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
			Clicks: 0,
		}, false)
	}

	ev(input.MouseWheelDown)
	// Horizontal events in short runs between vertical ones never switch.
	for range 20 {
		for range 4 {
			if ev(input.MouseWheelRight) {
				t.Fatal("stray horizontal events must be dropped")
			}
		}
		if !ev(input.MouseWheelDown) {
			t.Fatal("vertical must keep passing")
		}
	}
}

// A terminal may turn one trackpad event into many buttons that arrive at the
// same moment. However long such a bundle is, it is not a run that lasts.
func TestWheelLockKeepsAxisAgainstBundle(t *testing.T) {
	clock := time.Unix(1000, 0)
	wheelLock2 := wheelLock{
		now:        func() time.Time { return clock },
		last:       time.Time{},
		horizontal: false,
		otherSince: time.Time{},
		otherLast:  time.Time{},
		otherCount: 0,
	}
	w := &wheelLock2
	ev := func(b input.MouseButton) bool {
		return w.allow(input.Mouse{
			Action: input.MousePress,
			Button: b,
			Region: 0,
			Row:    0,
			Col:    0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
			Clicks: 0,
		}, false)
	}

	ev(input.MouseWheelDown)
	clock = clock.Add(10 * time.Millisecond)
	for range 12 {
		if ev(input.MouseWheelRight) {
			t.Fatal("a bundle of horizontal buttons at one moment must be dropped")
		}
	}
	clock = clock.Add(10 * time.Millisecond)
	if !ev(input.MouseWheelDown) {
		t.Fatal("vertical must keep passing")
	}
}

// bubbletea hands the buttons of a bundle over one at a time, so each gets its
// own time, a little apart. They still count as one moment.
func TestWheelLockBundleSpreadSlightly(t *testing.T) {
	clock := time.Unix(1000, 0)
	wheelLock2 := wheelLock{
		now:        func() time.Time { return clock },
		last:       time.Time{},
		horizontal: false,
		otherSince: time.Time{},
		otherLast:  time.Time{},
		otherCount: 0,
	}
	w := &wheelLock2
	ev := func(b input.MouseButton, gap time.Duration) bool {
		clock = clock.Add(gap)
		return w.allow(input.Mouse{
			Action: input.MousePress,
			Button: b,
			Region: 0,
			Row:    0,
			Col:    0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
			Clicks: 0,
		}, false)
	}

	ev(input.MouseWheelDown, 0)
	for range 12 {
		if ev(input.MouseWheelRight, 100*time.Microsecond) {
			t.Fatal("a bundle spread over a millisecond must be dropped")
		}
	}
	if ev(input.MouseWheelRight, 60*time.Millisecond) {
		t.Fatal("a bundle and one event 60ms later are two moments, not a turn")
	}
	if !ev(input.MouseWheelRight, 60*time.Millisecond) {
		t.Fatal("a third moment after 50ms must switch")
	}
}

// Shift turns the vertical wheel sideways over the editor text. Pressing Shift
// in the middle of a vertical gesture moves the lock to horizontal once the
// Shift+vertical events have lasted wheelSwitchAfter.
func TestWheelLockSwitchesWithShift(t *testing.T) {
	clock := time.Unix(1000, 0)
	wheelLock2 := wheelLock{
		now:        func() time.Time { return clock },
		last:       time.Time{},
		horizontal: false,
		otherSince: time.Time{},
		otherLast:  time.Time{},
		otherCount: 0,
	}
	w := &wheelLock2
	const step = 10 * time.Millisecond
	ev := func(b input.MouseButton, shift bool) bool {
		clock = clock.Add(step)
		return w.allow(input.Mouse{
			Action: input.MousePress,
			Button: b,
			Region: 0,
			Row:    0,
			Col:    0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
			Clicks: 0,
		}, shift)
	}

	ev(input.MouseWheelDown, false)
	ev(input.MouseWheelDown, false)
	if ev(input.MouseWheelDown, true) {
		t.Fatal("Shift+vertical right after plain vertical is dropped at first")
	}
	for range wheelSwitchAfter / step {
		ev(input.MouseWheelDown, true)
	}
	if !ev(input.MouseWheelDown, true) {
		t.Fatal("Shift+vertical must become the horizontal lock once it has lasted")
	}
	if !ev(input.MouseWheelRight, false) {
		t.Fatal("horizontal passes after the switch")
	}
}

// Slow events, 50 to 149ms apart: two of the other axis are not a turn, but a
// slow swipe that really turns is followed.
func TestWheelLockSlowEvents(t *testing.T) {
	clock := time.Unix(1000, 0)
	wheelLock2 := wheelLock{
		now:        func() time.Time { return clock },
		last:       time.Time{},
		horizontal: false,
		otherSince: time.Time{},
		otherLast:  time.Time{},
		otherCount: 0,
	}
	w := &wheelLock2
	ev := func(b input.MouseButton, gap time.Duration) bool {
		clock = clock.Add(gap)
		return w.allow(input.Mouse{
			Action: input.MousePress,
			Button: b,
			Region: 0,
			Row:    0,
			Col:    0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
			Clicks: 0,
		}, false)
	}

	ev(input.MouseWheelDown, 0)
	if ev(input.MouseWheelRight, 100*time.Millisecond) || ev(input.MouseWheelRight, 100*time.Millisecond) {
		t.Fatal("two slow horizontal events must not switch")
	}
	if !ev(input.MouseWheelDown, 60*time.Millisecond) {
		t.Fatal("vertical must keep passing")
	}
	if ev(input.MouseWheelRight, 60*time.Millisecond) || ev(input.MouseWheelRight, 100*time.Millisecond) {
		t.Fatal("two slow horizontal events must not switch, again")
	}

	// A slow turn: horizontal every 100ms goes on until it switches.
	switched := false
	for range wheelSwitchCount {
		switched = ev(input.MouseWheelRight, 100*time.Millisecond)
	}
	if !switched {
		t.Fatal("a slow, lasting horizontal run must switch eventually")
	}
	if !ev(input.MouseWheelLeft, 100*time.Millisecond) {
		t.Fatal("horizontal passes after the switch")
	}
}
