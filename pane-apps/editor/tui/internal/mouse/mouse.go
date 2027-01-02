// Package mouse is what the pointer does, in the parts of the screen: which part
// it is over and where in it, how many presses are one click, and the axis of the
// wheel. App works it out from bubbletea's messages
// (tui/inputtea.go) and handles it; the core never sees it.
package mouse

// Button is the button of an Event, or a wheel step.
type Button uint8

const (
	None Button = iota
	Left
	Middle
	Right
	WheelUp
	WheelDown
	WheelLeft
	WheelRight
	Other
)

// Action is what the pointer did.
type Action int

const (
	Press Action = iota // a button press or a wheel step
	Release
	Motion
)

// Region is the part of the screen a pointer is over.
type Region uint8

const (
	RegionNone     Region = iota // the diff header, the help line, the status line, a border
	RegionEditor                 // the focused editor pane
	RegionOther                  // the other editor pane while split
	RegionExplorer               // the file tree, and the changes list under it
	RegionTerminal
)

// Event is a pointer event.
//
// Region, Row and Col say where it is: which part of the screen, and the line
// and column inside that part (0-based, from the part's top-left corner).
// Clicks is how many presses in a row hit the same spot: the TUI counts them
// (ClickCounter). Zero means not counted (not a left press).
//
// There is no screen cell in an Event. Where a TUI popup or a border hangs from
// a screen cell, the TUI works the cell out from Region, Row and Col
// (App.screenCell). While a button is held, Region stays the one the press was in (see App.locate) and Row and Col may fall
// outside it. For RegionNone, which has no corner of its own, Row and Col count
// from the top-left of the screen.
type Event struct {
	Region           Region
	Row, Col         int
	Button           Button
	Action           Action
	Shift, Alt, Ctrl bool
	Clicks           int
}

// IsButton reports whether b is a real button, not a wheel step or nothing.
func (b Button) IsButton() bool {
	return b == Left || b == Middle || b == Right || b == Other
}
