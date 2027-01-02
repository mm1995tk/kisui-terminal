package mouse

import "time"

// doubleClickTime is the longest time between the two presses of a double click.
const doubleClickTime = 400 * time.Millisecond

// ClickCounter tells a double click from two single ones. The zero value has seen no press.
type ClickCounter struct {
	x, y int
	at   time.Time // of the press that the next one can double; zero if none
}

// Count records a left press on the cell (x, y) at t and returns how many presses in a row
// it makes: 2 for the second press of a double click, else 1. A third press starts over.
func (c *ClickCounter) Count(x, y int, t time.Time) int {
	double := !c.at.IsZero() && c.x == x && c.y == y && t.Sub(c.at) < doubleClickTime
	*c = ClickCounter{x: x, y: y, at: t}
	if double {
		c.at = time.Time{}
		return 2
	}
	return 1
}
