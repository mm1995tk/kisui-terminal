package tui

import (
	"time"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/draw"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/mouse"
)

// mouse.go is where a pointer on the screen is worked out: which cell it is
// over, what is drawn there (a popup, a border, the terminal, a text
// column), and what that means for the state. The hit tests need the layout,
// so they stay in the TUI; the state they change (the cursor, a hover, a
// selection) is the core's, reached through the same methods the keys use.
// Mouse arrives as a Region plus a row and column in it (see Mouse).

// termMouse passes presses, drags and releases over the terminal body to a
// program that asked for mouse input (vim, htop, tmux). Once a press went to
// the program, its drag and release do too, wherever the pointer is. Otherwise
// (or with Shift held) a left drag selects text and copies it on release. ok
// is false when the event is not for the terminal.
func (a *App) termMouse(l layout, msg mouse.Event) (cmd []core.Effect, ok bool) {
	if !a.areas.showTerm {
		return nil, false
	}
	x, y := msg.Col, msg.Row
	inBody := msg.Region == mouse.RegionTerminal && x >= 0 && x < l.fullW && y >= 0
	r := a.term.Pointer(msg, inBody)
	if r.Copied != "" {
		a.core.Copies().Text(r.Copied)
		a.core.StatusLine().Info(core.MsgT1(dict.Dict.TermCopied, utf8.RuneCountInString(r.Copied)))
		a.SelectionCopied()
	}
	if r.Focus {
		return a.core.SetFocus(core.FocusTerminal), true
	}
	return nil, r.Handled
}

// pointerAct is msg as the core has it.
func pointerAct(msg mouse.Event) core.PointerAct {
	wheel := 0
	switch msg.Button {
	case mouse.WheelUp:
		wheel = -wheelRows
	case mouse.WheelDown:
		wheel = wheelRows
	case mouse.None, mouse.Left, mouse.Middle, mouse.Right, mouse.WheelLeft, mouse.WheelRight, mouse.Other:
		// not the vertical wheel
	}
	return core.PointerAct{Press: msg.Action == mouse.Press, Release: msg.Action == mouse.Release, Left: msg.Button == mouse.Left, Wheel: wheel}
}

// wheelRows is how many rows one step of the wheel scrolls.
const wheelRows = 3

// HandleMouse handles a pointer event: it finds what the pointer is on, from the
// front to the back (the popups, the borders, the terminal, the panes), and the core
// says what that does.
func (a *App) HandleMouse(msg mouse.Event) []core.Effect {
	if msg.Action == mouse.Release && a.ptr.dragging {
		// A release ends a drag in the editor, also when a popup or another
		// part of the screen takes it.
		defer func() { a.ptr.dragging = false }()
	}
	act, l := pointerAct(msg), a.layout()
	owner := a.core.Facts().PointerOwner
	if owner != core.PopupTrust && act.Press && act.Left {
		if b, ok := a.popup(core.PopupConfirm, l); ok {
			if i, ok := b.Answer(a.screenCell(l, msg)); ok {
				return a.core.PressItem(core.PopupConfirm, 0, i)
			}
		}
	}
	if owner != "" {
		b, ok := a.popup(owner, l)
		a.core.PopupPointer().PointOwner(act, !ok || b.Has(a.screenCell(l, msg)))
		return nil
	}
	l, msg = a.focusUnderPointer(l, msg)
	x, y := a.screenCell(l, msg)
	if a.core.Facts().PreviewDragging {
		if a.core.PreviewText().Point(act, a.overPreviewText(l, x, y)) {
			return nil
		}
	}
	if a.core.Facts().HoverSelecting {
		if effs, taken := a.core.HoverPointer().Select(act, a.overHover(l, x, y)); taken {
			return effs
		}
	}
	// Some terminals report a drag as motion with no button; while a border
	// or a selection is being dragged, motion is the drag whatever it says.
	if msg.Action == mouse.Motion && msg.Button == mouse.None && a.areas.resizing == core.ResizeNone && !a.ptr.dragging && !a.term.Selecting() && !a.core.Facts().HoverSelecting {
		return a.passiveMotion(l, msg)
	}
	shiftSideways := msg.Shift && a.inEditorText(l, msg) // Shift turns the vertical wheel sideways, over the text only
	if !a.ptr.wheelAxis.Allow(msg, shiftSideways, time.Now()) {
		return nil
	}
	if effs, taken := a.core.HoverPointer().Point(act, a.overHover(l, x, y)); taken {
		return effs
	}
	if a.core.PopupPointer().Point(act, act.Press && a.onCard(l, x, y)) {
		return nil
	}
	if msg.Action == mouse.Press && a.turnWheel(l, msg, act.Wheel, shiftSideways) {
		return nil
	}
	if effs, taken := a.borderMouse(l, msg, x, y); taken {
		return effs
	}
	if effs, taken := a.termMouse(l, msg); taken {
		return effs
	}
	switch msg.Action {
	case mouse.Release:
		a.ptr.dragging = false
	case mouse.Motion:
		if a.ptr.dragging {
			a.mouseToCursor(l, msg.Row, msg.Col, true)
		}
	case mouse.Press:
		if act.Left {
			return a.pressPane(l, msg, x, y)
		}
	}
	return nil
}

// focusUnderPointer moves the focus to the other pane when msg is a press or the
// wheel over it, and returns the layout and msg as they are after that.
func (a *App) focusUnderPointer(l layout, msg mouse.Event) (layout, mouse.Event) {
	if msg.Region != mouse.RegionOther || msg.Action != mouse.Press || msg.Button != mouse.Left && msg.Button != mouse.WheelUp && msg.Button != mouse.WheelDown {
		return l, msg
	}
	a.core.TwoPanes().Focus(1 - a.core.Facts().Side)
	// The pane under the pointer is the focused one now. Its corner has not
	// moved, so Row and Col stay; only the name of the region changes.
	msg.Region = mouse.RegionEditor
	if a.ptr.capture == mouse.RegionOther {
		a.ptr.capture = mouse.RegionEditor
	}
	return a.layout(), msg
}

// turnWheel scrolls what is under the pointer: by wheel rows, or sideways with the
// horizontal wheel, or with Shift held over the text (shiftSideways). It reports
// whether msg was the wheel.
func (a *App) turnWheel(l layout, msg mouse.Event, wheel int, shiftSideways bool) bool {
	hwheel := 0
	switch msg.Button {
	case mouse.WheelLeft:
		hwheel = -core.HscrollWheel
	case mouse.WheelRight:
		hwheel = core.HscrollWheel
	case mouse.None, mouse.Left, mouse.Middle, mouse.Right, mouse.WheelUp, mouse.WheelDown, mouse.Other:
		// not the horizontal wheel
	}
	if wheel != 0 && shiftSideways {
		hwheel = wheel / wheelRows * core.HscrollWheel
	}
	if hwheel != 0 && a.inEditorText(l, msg) {
		a.core.Scroll().Cols(a.core.Facts().Cur.Tab, hwheel)
		return true
	}
	if wheel == 0 {
		return false
	}
	switch {
	case msg.Region == mouse.RegionNone:
		// the diff mode header and help lines
	case msg.Region == mouse.RegionExplorer:
		a.core.SideBar().Wheel(msg.Row, l.bodyH, wheel)
	case msg.Region == mouse.RegionTerminal:
		a.term.Wheel(msg, msg.Col, msg.Row, wheel)
	case msg.Region == mouse.RegionEditor && (a.overPreview(l, msg) || a.core.Facts().Cur.Full):
		p := a.core.Panes().Previews.Pane(a.core.Facts().Cur.Text(), a.previewW(a.core.Facts().Cur.Text(), l), l.editH)
		a.core.Scroll().WheelPreview(core.Clamp(wheel, -p.Viewport.Rows, p.Viewport.Rows))
	default:
		a.core.Scroll().Wheel(wheel)
	}
	return true
}

// borderMouse drags the borders between the areas: a press on one takes it, and it
// follows the pointer until the release. taken is false when msg is not for a border.
func (a *App) borderMouse(l layout, msg mouse.Event, x, y int) (effs []core.Effect, taken bool) {
	if a.areas.resizing != core.ResizeNone {
		if msg.Action == mouse.Motion {
			a.dragResize(l, x, y)
			return nil, true
		}
		a.areas.resizing = core.ResizeNone
		if msg.Action == mouse.Release {
			return nil, true
		}
		// A press means the release was lost (pointer left the window).
	}
	if msg.Action != mouse.Press || msg.Button != mouse.Left {
		return nil, false
	}
	r := a.resizeHit(l, x, y)
	if r == core.ResizeNone {
		return nil, false
	}
	a.areas.resizing = r
	if r == core.ResizeExplorer {
		return a.core.SetFocus(core.FocusChanges), true
	}
	return nil, true
}

// pressPane is a left press on what the popups, the borders and the program in the
// terminal did not take.
func (a *App) pressPane(l layout, msg mouse.Event, x, y int) []core.Effect {
	double := msg.Clicks >= 2
	if b, ok := a.popup(core.PopupFind, l); ok && msg.Region == mouse.RegionEditor && y == l.editY-1 {
		if list, i, ok := b.FindItem(x); ok {
			return a.core.PressItem(core.PopupFind, list, i)
		}
		return nil // on the rest of its row
	}
	a.core.FindBox().Leave()

	switch msg.Region {
	case mouse.RegionExplorer:
		return a.core.SidePointer().Click(msg.Row, double)
	case mouse.RegionTerminal:
		return a.core.SetFocus(core.FocusTerminal)
	case mouse.RegionEditor:
		// handled after the switch
	case mouse.RegionNone, mouse.RegionOther:
		return nil // the diff mode header and help lines
	}
	top := l.editY - l.top
	switch {
	case a.copyButtonHit(l, msg):
		return a.core.CurPath().CopyRel()
	case msg.Row == 0 && a.diffHeaderShown(): // the header of a diff, in the place of the title row
		a.core.Diffs().PressHeader()
	case msg.Row >= top && msg.Row < top+l.editH:
		a.pressText(l, msg, x, y, double)
	}
	return nil
}

// pressText is a left press on the current text: on a side of its diff, its
// preview, a scroll bar or the text itself.
func (a *App) pressText(l layout, msg mouse.Event, x, y int, double bool) {
	t := a.core.Facts().Cur.Text()
	if t == nil {
		return
	}
	row := msg.Row - (l.editY - l.top)
	if a.core.Facts().Of(t).Diff != nil {
		g := a.dvGeom(l)
		switch {
		case msg.Col >= g.BarX-l.rightX:
			if dv := a.core.DiffSides().DiffFor(t); dv != nil {
				dv.BarClick(t.Buf, g, y)
			}
		case msg.Col >= g.RightX-l.rightX:
			a.pressInEditor(l, msg, false, double)
		case msg.Col >= g.LeftW: // the line between the sides
		default:
			a.pressInEditor(l, msg, true, double)
		}
		return
	}
	if t.Preview().Mode() != core.PreviewOff && msg.Col >= a.editAreaW(t, l) {
		if msg.Col == l.rightW-1 && a.previewAreaW(t, l) > 0 {
			a.core.PreviewText().BarClick(t, a.previewW(t, l), l.editH, row)
			return
		}
		// the preview text is read-only; a drag selects and copies it
		if px, py := a.previewOrigin(t, l); x >= px {
			// a click with no drag on the summary of a <details> opens or closes it
			a.core.PreviewText().SelStart(t, a.previewW(t, l), core.TextPos{Row: t.Preview().Top() + y - py, Col: x - px})
		}
		return
	}
	if ew := a.editW(t, l); ew > 0 && msg.Col == ew { // the scroll bar
		a.core.Scroll().PressBar(t, l.editH, row)
		return
	}
	a.pressInEditor(l, msg, false, double)
}

// pressInEditor is a left press on the text of the editor, on the base side of its
// diff when base is set (TextPointer.Press); a drag may follow.
func (a *App) pressInEditor(l layout, msg mouse.Event, base, double bool) {
	a.pushSizes() // another pane can have the focus since the last message
	before := a.core.Facts().Card
	row, col := a.textPlace(l, msg.Row, msg.Col, base)
	// a terminal does not tell which half of the cell the pointer is on
	if a.core.TextPointer().Press(base, row, col, false, double) {
		a.ptr.dragging = true
	}
	x, y := a.screenCell(l, msg)
	a.cardFromCell(before, x, y)
}

// mouseToCursor moves the cursor to the cell (row, col) of the pane, on the side
// of its diff that it is on, or extends the selection to it. It reports whether
// the pointer is on text (TextPointer.PointAt).
func (a *App) mouseToCursor(l layout, row, col int, extend bool) bool {
	t := a.core.Facts().Cur.Text()
	if t == nil {
		return false
	}
	row, col = a.textPlace(l, row, col, a.core.Facts().Cur.Left != nil)
	a.pushSizes() // another pane can have the focus since the last message
	return a.core.TextPointer().PointAt(row, col, extend)
}

// textPlace is where the cell (row, col), counted from the corner of the pane, is
// in the current text as the core counts it (core's TextPointer): the display row
// of the whole text, and the column of it. base is for the base side of its diff.
func (a *App) textPlace(l layout, row, col int, base bool) (textRow, textCol int) {
	t := a.core.Facts().Cur.Text()
	// the text starts below the title (and the find box), after the line numbers
	// of its side
	left := core.GutterWidth(t.Buf)
	if dv := a.core.DiffSides().DiffFor(t); dv != nil {
		if base {
			left = core.GutterWidthFor(len(dv.Old()))
		} else {
			left += a.dvGeom(l).RightX - l.rightX
		}
	}
	if col -= left; col >= 0 {
		col += t.Buf.ScrollCol
	}
	return a.core.Scroll().Top(t) + row - (l.editY - l.top), col
}

// passiveMotion handles pointer movement with no button held. It never moves
// the cursor: it only starts the dwell timer, or closes a popup the pointer
// left.
func (a *App) passiveMotion(l layout, msg mouse.Event) []core.Effect {
	if cmd, ok := a.termMouse(l, msg); ok {
		return cmd
	}
	x, y := a.screenCell(l, msg)
	r := a.resting(l, x, y)
	before := a.core.Facts().Card
	effs := a.core.TextPointer().Rest(r)
	a.cardFromCell(before, x, y)
	return effs
}

// resting is what the pointer at the screen cell (x, y) is over.
func (a *App) resting(l layout, x, y int) core.Resting {
	onText, base := a.overText(l, x, y)
	row, col := 0, 0
	if onText {
		row, col = a.textPlace(l, y-l.top, x-l.rightX, base)
	}
	return core.Resting{
		Cell: core.ScreenPt{X: x, Y: y}, OnText: onText, Base: base, Row: row, Col: col,
		OnHover: a.overHover(l, x, y).On, OnCard: a.core.Facts().CardByPointer && a.onCard(l, x, y),
	}
}

// overText reports whether the screen cell (x, y) is on the current text, its line
// numbers included, and whether that is the base side of its diff.
func (a *App) overText(l layout, x, y int) (onText, base bool) {
	f := a.core.Facts()
	t := f.Cur.Text()
	if t == nil || f.Cur.Full || y < l.editY || y >= l.editY+l.editH || x < l.rightX {
		return false, false
	}
	if a.core.DiffSides().DiffFor(t) == nil {
		return x < l.rightX+a.editW(t, l), false
	}
	g := a.dvGeom(l)
	base = x < l.rightX+g.LeftW
	return base || x >= g.RightX && x < g.BarX, base
}

// onCard reports whether the screen cell (x, y) is on the open review card.
func (a *App) onCard(l layout, x, y int) bool {
	if a.core.Facts().Card == nil {
		return false
	}
	b, ok := a.popup(core.PopupCard, l)
	return ok && b.Has(x, y)
}

// overHover is what of the hover popup is at the screen cell (x, y).
func (a *App) overHover(l layout, x, y int) core.OverHover {
	none := core.OverHover{Shown: false, On: false, At: core.HoverPt{Row: 0, Col: 0}, Action: "", Link: ""}
	if !a.core.Facts().HoverOpen {
		return none
	}
	b, ok := a.popup(core.PopupHover, l)
	if !ok {
		return none
	}
	row, col := b.TextPos(x, y)
	return core.OverHover{Shown: true, On: b.Has(x, y), At: core.HoverPt{Row: row, Col: col}, Action: b.Action(x, y), Link: b.Link(x, y)}
}

// overPreviewText is where the screen cell (x, y) is in the Markdown preview of the
// current text.
func (a *App) overPreviewText(l layout, x, y int) core.OverPreview {
	t := a.core.Facts().Cur.Text()
	if t == nil {
		return core.OverPreview{Cols: 0, Height: 0, Row: 0, Col: 0}
	}
	px, py := a.previewOrigin(t, l)
	return core.OverPreview{Cols: a.previewW(t, l), Height: l.editH, Row: y - py, Col: x - px}
}

// copyButtonHit reports whether msg is a press on the copy icon or the name of
// the file, at the start of the title row of the current pane or of the header
// of a diff.
func (a *App) copyButtonHit(l layout, msg mouse.Event) bool {
	if msg.Row != 0 {
		return false
	}
	t := a.core.Facts().Cur.Tab
	head := headOf(a.core.Panes().Pane(t, a.paneRoom(t, l), true, false))
	return draw.BarAction(head, l.rightW, msg.Col) == core.PressCopyPath
}

// diffHeaderShown reports whether the current pane shows the header of a diff
// in the place of its title row.
func (a *App) diffHeaderShown() bool {
	return a.core.Facts().Cur.Diff != nil
}

// previewOrigin is the screen cell of the first column of the text of t's
// Markdown preview, in its first row.
func (a *App) previewOrigin(t *core.Tab, l layout) (x, y int) {
	x = l.rightX
	if t.Preview().Mode() != core.PreviewFull {
		x += a.editAreaW(t, l) + 1 // the editor and the line between
	}
	return x, l.editY
}
