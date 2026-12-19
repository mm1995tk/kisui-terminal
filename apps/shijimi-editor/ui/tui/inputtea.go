package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/input"
)

// This file is the only place bubbletea's input types are read or built. fromTea
// turns the messages Update gets (tea.KeyPressMsg, tea.PasteMsg, tea.MouseMsg,
// tea.KeyReleaseMsg, tea.KeyboardEnhancementsMsg, tea.WindowSizeMsg) into Input
// or the KeyReleased and ReleasesReported notices. It also turns an input.Event back into a tea.Msg for
// the bubbles widget that still takes one (the review composer's textarea; P10h
// removes it).

// Named keys. Their values are bubbletea's, so a Key from the TUI needs no
// translation; inputtea_test.go checks they match.
const (
	KeyExtended  = rune(tea.KeyExtended)
	KeyUp        = rune(tea.KeyUp)
	KeyDown      = rune(tea.KeyDown)
	KeyRight     = rune(tea.KeyRight)
	KeyLeft      = rune(tea.KeyLeft)
	KeyHome      = rune(tea.KeyHome)
	KeyEnd       = rune(tea.KeyEnd)
	KeyPgUp      = rune(tea.KeyPgUp)
	KeyPgDown    = rune(tea.KeyPgDown)
	KeyInsert    = rune(tea.KeyInsert)
	KeyDelete    = rune(tea.KeyDelete)
	KeyF1        = rune(tea.KeyF1)
	KeyF2        = rune(tea.KeyF2)
	KeyF3        = rune(tea.KeyF3)
	KeyF4        = rune(tea.KeyF4)
	KeyF5        = rune(tea.KeyF5)
	KeyF6        = rune(tea.KeyF6)
	KeyF7        = rune(tea.KeyF7)
	KeyF8        = rune(tea.KeyF8)
	KeyF9        = rune(tea.KeyF9)
	KeyF10       = rune(tea.KeyF10)
	KeyF11       = rune(tea.KeyF11)
	KeyF12       = rune(tea.KeyF12)
	KeyBackspace = rune(tea.KeyBackspace)
	KeyTab       = rune(tea.KeyTab)
	KeyEnter     = rune(tea.KeyEnter)
	KeyEscape    = rune(tea.KeyEscape)
	KeyEsc       = rune(tea.KeyEsc)
	KeySpace     = rune(tea.KeySpace)
)

var modPairs = [...]struct {
	in  input.Mod
	tea tea.KeyMod
}{
	{in: input.ModShift, tea: tea.ModShift},
	{in: input.ModAlt, tea: tea.ModAlt},
	{in: input.ModCtrl, tea: tea.ModCtrl},
	{in: input.ModMeta, tea: tea.ModMeta},
	{in: input.ModHyper, tea: tea.ModHyper},
	{in: input.ModSuper, tea: tea.ModSuper},
}

func modFromTea(m tea.KeyMod) (r input.Mod) {
	for _, p := range modPairs {
		if m.Contains(p.tea) {
			r |= p.in
		}
	}
	return r
}

func modToTea(m input.Mod) (r tea.KeyMod) {
	for _, p := range modPairs {
		if m.Has(p.in) {
			r |= p.tea
		}
	}
	return r
}

func keyFromTea(m tea.KeyPressMsg) input.Key {
	return input.Key{
		Code: m.Code, ShiftedCode: m.ShiftedCode, BaseCode: m.BaseCode,
		Text: m.Text, Mod: modFromTea(m.Mod), Repeat: m.IsRepeat,
	}
}

func keyToTea(k input.Key) tea.KeyPressMsg {
	return tea.KeyPressMsg{
		Code: k.Code, ShiftedCode: k.ShiftedCode, BaseCode: k.BaseCode,
		Text: k.Text, Mod: modToTea(k.Mod), IsRepeat: k.Repeat,
	}
}

// keyReleaseFromTea is the key of a release message. Whether the terminal reports
// releases reaches the core as the core.ReleasesReported Input; a release itself
// is carried by core.KeyReleased.
func keyReleaseFromTea(m tea.KeyReleaseMsg) input.Key {
	return keyFromTea(tea.KeyPressMsg(m))
}

func pasteFromTea(m tea.PasteMsg) input.Paste { return input.Paste{Content: m.Content} }

var buttonFromTea = map[tea.MouseButton]input.MouseButton{
	tea.MouseNone:       input.MouseNone,
	tea.MouseLeft:       input.MouseLeft,
	tea.MouseMiddle:     input.MouseMiddle,
	tea.MouseRight:      input.MouseRight,
	tea.MouseWheelUp:    input.MouseWheelUp,
	tea.MouseWheelDown:  input.MouseWheelDown,
	tea.MouseWheelLeft:  input.MouseWheelLeft,
	tea.MouseWheelRight: input.MouseWheelRight,
}

// mouseFromTea builds the Mouse for a tea mouse message. The hit test (which
// region the cell is in, and where inside it) is the TUI's, so it happens here.
func (a *App) mouseFromTea(msg tea.MouseMsg) input.Mouse {
	m := msg.Mouse()
	button := input.MouseOther
	if b, ok := buttonFromTea[m.Button]; ok {
		button = b
	}
	action := input.MousePress
	switch msg.(type) {
	case tea.MouseReleaseMsg:
		action = input.MouseRelease
	case tea.MouseMotionMsg:
		action = input.MouseMotion
	}
	clicks := 0
	if action == input.MousePress && button == input.MouseLeft {
		clicks = a.clicks(m.X, m.Y)
	}
	return a.locate(m.X, m.Y, input.Mouse{
		Button: button,
		Shift:  m.Mod.Contains(tea.ModShift),
		Alt:    m.Mod.Contains(tea.ModAlt),
		Ctrl:   m.Mod.Contains(tea.ModCtrl),
		Region: 0,
		Row:    0,
		Col:    0,
		Action: action,
		Clicks: clicks,
	})
}

// locate fills in Region, Row and Col from the screen cell x, y. It keeps
// state: a press starts the capture and a release ends it.
//
// While a button is held, the pointer is captured by the region the press was
// in (as a browser does with setPointerCapture): the drag and the release keep
// that Region, and Row and Col go on counting from its corner, so they may be
// negative or past its edge. A GUI sends its events the same way.
func (a *App) locate(x, y int, m input.Mouse) input.Mouse {
	l := a.layout()
	button := m.Button.IsButton()
	if m.Action == input.MouseMotion {
		switch {
		case button:
			a.ptr.dragButton = true
		case a.ptr.dragButton && a.core.IsDragging():
			// This terminal says which button a drag holds, so motion with none
			// means the button is up: the release did not reach the editor.
			// Without this, the pointer would go on selecting with no button held.
			a.core.SetDragging(false)
		}
	}
	switch {
	case m.Action == input.MousePress && button:
		// capture starts
		m.Region, m.Row, m.Col = a.hitTest(l, x, y)
		a.ptr.capture = m.Region
	case m.Action != input.MousePress && a.ptr.capture != input.RegionNone && (m.Action == input.MouseRelease || m.Button != input.MouseNone || a.pointerHeld()):
		x0, y0 := a.regionOrigin(l, a.ptr.capture)
		m.Region, m.Row, m.Col = a.ptr.capture, y-y0, x-x0
		if m.Action == input.MouseRelease { // capture ends
			a.ptr.capture = input.RegionNone
		}
	default:
		m.Region, m.Row, m.Col = a.hitTest(l, x, y)
	}
	return m
}

// pointerHeld reports whether something is being dragged, for the terminals
// that report a drag as motion with no button.
func (a *App) pointerHeld() bool {
	return a.areas.resizing != input.ResizeNone || a.core.IsDragging() || a.term.Selecting() || a.hsel.dragging || a.term.Grabbed() || a.core.PreviewDragging()
}

// regionOrigin is the screen cell that is row 0, column 0 of a region.
func (a *App) regionOrigin(l layout, r input.Region) (x, y int) {
	switch r {
	case input.RegionExplorer:
		return 0, l.top
	case input.RegionTerminal:
		return l.fullX, l.panelY + 2
	case input.RegionOther:
		return l.otherX, l.top
	case input.RegionEditor:
		return l.rightX, l.top
	case input.RegionNone:
		// handled after the switch
	}
	return 0, 0
}

// hitTest says which part of the screen a cell is in, and where inside it.
func (a *App) hitTest(l layout, x, y int) (input.Region, int, int) {
	switch {
	case y < l.top || y >= l.top+l.bodyH:
		return input.RegionNone, y, x
	case a.core.SideVisible() && x < l.sideW:
		return input.RegionExplorer, y - l.top, x
	case a.areas.showTerm && y >= l.panelY:
		return input.RegionTerminal, y - l.panelY - 2, x - l.fullX // row 0 is the first body line, under the frame and title
	case l.inOtherPane(x, y):
		return input.RegionOther, y - l.top, x - l.otherX
	case x >= l.rightX && x < l.rightX+l.rightW:
		return input.RegionEditor, y - l.top, x - l.rightX // the title row is row 0
	}
	return input.RegionNone, y, x
}

// fromTea is the one place Update's tea.Msg becomes an input.Event or a core.Event. What
// is not a bubbletea input message (the Events and the terminal panel's own
// messages) passes through as it is.
func (a *App) fromTea(msg tea.Msg) any {
	switch msg := msg.(type) {
	case tea.KeyboardEnhancementsMsg:
		return core.ReleasesReported{On: msg.SupportsEventTypes()}
	case tea.KeyReleaseMsg:
		return core.KeyReleased{Key: keyReleaseFromTea(msg)}
	case tea.MouseMsg:
		return a.mouseFromTea(msg)
	case tea.KeyPressMsg:
		return keyFromTea(msg)
	case tea.PasteMsg:
		return pasteFromTea(msg)
	}
	return msg
}

// pointerState is what the pointer is doing: the region a held button is
// captured by, the previous left press, whether the terminal says which
// button a drag holds, and the axis the wheel is locked to.
type pointerState struct {
	capture    input.Region // the region a held pointer button is captured by (see locate)
	lastClick  click        // the previous left press (see clicks)
	dragButton bool         // the terminal has said which button a drag holds (see locate)
	wheelAxis  wheelLock    // the axis the current wheel gesture is locked to (see wheellock.go)
}

// click is a left press, kept to tell a double click from two single ones.
type click struct {
	x, y int
	at   time.Time
}

const doubleClickTime = 400 * time.Millisecond

// clicks records a left press at (x, y) and returns how many presses in a row
// it makes: 2 for the second press of a double click, else 1. A third press
// starts over. A GUI counts for itself and sends Mouse.Clicks.
func (a *App) clicks(x, y int) int {
	now := time.Now()
	p := a.ptr.lastClick
	double := !p.at.IsZero() && p.x == x && p.y == y && now.Sub(p.at) < doubleClickTime
	a.ptr.lastClick = click{x: x, y: y, at: now}
	if double {
		a.ptr.lastClick.at = time.Time{}
		return 2
	}
	return 1
}

// screenCell is the cell on the whole screen that a Mouse is over: the inverse
// of locate. Popups and borders hang from screen cells, which only the TUI has.
func (a *App) screenCell(l layout, m input.Mouse) (x, y int) {
	x0, y0 := a.regionOrigin(l, m.Region)
	return x0 + m.Col, y0 + m.Row
}
