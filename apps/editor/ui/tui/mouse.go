package tui

import (
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/draw"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mouse"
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
		a.core.CopyText(r.Copied)
		a.core.Status.Info("app.termcopied", utf8.RuneCountInString(r.Copied))
		a.SelectionCopied()
	}
	if r.Focus {
		return a.core.SetFocus(core.FocusTerminal), true
	}
	return nil, r.Handled
}

// HandleMouse handles a pointer event.
func (a *App) HandleMouse(msg mouse.Event) []core.Effect {
	if msg.Action == mouse.Release && a.ptr.dragging {
		// A release ends a drag in the editor, also when a popup or another
		// part of the screen takes it.
		defer func() { a.ptr.dragging = false }()
	}
	if a.core.Trust.Ask != nil {
		return nil // the question is answered with keys; nothing else happens until then
	}
	if msg.Action == mouse.Press && msg.Button == mouse.Left {
		l := a.layout()
		if b, ok := a.popup(core.PopupConfirm, l); ok {
			if i, ok := b.Answer(a.screenCell(l, msg)); ok {
				return a.core.PressItem(core.PopupConfirm, 0, i)
			}
		}
	}
	if a.core.Search.Open {
		return a.searchMouse(msg)
	}
	if a.core.Pal.Open {
		return a.paletteMouse(msg)
	}
	l := a.layout()
	// A press or the wheel over the other pane first moves the focus there.
	if msg.Region == mouse.RegionOther && msg.Action == mouse.Press && (msg.Button == mouse.Left || msg.Button == mouse.WheelUp || msg.Button == mouse.WheelDown) {
		a.core.FocusPane(a.core.Tabs.OtherSide())
		l = a.layout()
		// The pane under the pointer is the focused one now. Its corner has not
		// moved, so Row and Col stay; only the name of the region changes.
		msg.Region = mouse.RegionEditor
		if a.ptr.capture == mouse.RegionOther {
			a.ptr.capture = mouse.RegionEditor
		}
	}
	if a.core.PreviewDragging() {
		if effs, taken := a.previewDrag(l, msg); taken {
			return effs
		}
	}
	if a.hsel.dragging {
		x, y := a.screenCell(l, msg)
		if a.hoverSelect(l, msg, x, y) {
			return nil
		}
	}
	// Some terminals report a drag as motion with no button; while a border
	// or a selection is being dragged, motion is the drag whatever it says.
	if msg.Action == mouse.Motion && msg.Button == mouse.None && a.areas.resizing == core.ResizeNone && !a.ptr.dragging && !a.term.Selecting() && !a.hsel.dragging {
		return a.passiveMotion(l, msg)
	}
	shiftSideways := msg.Shift && a.inEditorText(l, msg) // Shift turns the vertical wheel sideways, over the text only
	if !a.ptr.wheelAxis.allow(msg, shiftSideways) {
		return nil
	}
	x, y := a.screenCell(l, msg)
	wheel := 0
	switch msg.Button {
	case mouse.WheelUp:
		wheel = -3
	case mouse.WheelDown:
		wheel = 3
	case mouse.None, mouse.Left, mouse.Middle, mouse.Right, mouse.WheelLeft, mouse.WheelRight, mouse.Other:
		// not the vertical wheel
	}
	// Sideways: the horizontal wheel, or the vertical one with Shift held.
	hwheel := 0
	switch msg.Button {
	case mouse.WheelLeft:
		hwheel = -core.HscrollWheel
	case mouse.WheelRight:
		hwheel = core.HscrollWheel
	case mouse.None, mouse.Left, mouse.Middle, mouse.Right, mouse.WheelUp, mouse.WheelDown, mouse.Other:
		// not the horizontal wheel
	}
	// A popup the pointer opened only owns the wheel while the pointer is on it.
	if wheel != 0 && a.core.LspUI.Hover.Open() && (!a.core.LspUI.Hover.ByPointer() || a.inHoverBox(l, core.ScreenPt{X: x, Y: y})) {
		if msg.Action == mouse.Press {
			a.core.LspUI.Hover.ScrollBy(wheel)
		}
		return nil
	}
	if a.core.LspUI.Hover.Open() && msg.Button == mouse.Left {
		// A heading takes the press: its copy icon copies the section, the
		// rest of it makes the section the current one. The matching release
		// must not close the hover.
		if b, ok := a.popup(core.PopupHover, l); ok && !a.hsel.dragging {
			if action := b.Action(x, y); action != "" {
				if msg.Action != mouse.Press {
					return nil
				}
				return a.core.Press(action)
			}
		}
		if a.hoverSelect(l, msg, x, y) {
			return nil // selecting its text; the popup stays
		}
	}
	if msg.Action == mouse.Press {
		a.hsel = noHoverSel() // a press the popup does not take: whatever was selected is gone
	}
	if a.core.Review.Card != nil && msg.Action == mouse.Press {
		if b, ok := a.popup(core.PopupCard, l); ok && b.Has(x, y) {
			if wheel != 0 {
				a.core.Review.Card.ScrollBy(wheel)
			}
			return nil // reading the card
		}
		if wheel == 0 {
			a.core.Review.CloseCard()
		}
	}
	// Past the branches that keep the popup open: the pointer's hover is over.
	a.core.LspUI.Hover.PointerMoved()
	if msg.Action == mouse.Press && hwheel == 0 && wheel != 0 && shiftSideways {
		hwheel = wheel / 3 * core.HscrollWheel
	}
	if hwheel != 0 && msg.Action == mouse.Press {
		if a.inEditorText(l, msg) {
			a.core.ScrollCols(a.core.Cur(), hwheel)
			return nil
		}
	}
	if wheel != 0 && msg.Action == mouse.Press {
		switch {
		case msg.Region == mouse.RegionNone:
			// the diff mode header and help lines
		case msg.Region == mouse.RegionExplorer:
			a.core.WheelSide(msg.Row, l.bodyH, wheel)
		case msg.Region == mouse.RegionTerminal:
			a.term.Wheel(msg, msg.Col, msg.Row, wheel)
		case msg.Region == mouse.RegionEditor && (a.overPreview(l, msg) || a.core.FullPreview(a.core.CurText())):
			p := a.core.BuildPreviewPane(a.core.CurText(), a.previewW(a.core.CurText(), l), l.editH)
			a.core.WheelPreview(core.Clamp(wheel, -p.Viewport.Rows, p.Viewport.Rows))
		default:
			a.core.WheelEditor(wheel)
		}
		return nil
	}

	if a.areas.resizing != core.ResizeNone {
		switch msg.Action {
		case mouse.Motion:
			a.dragResize(l, x, y)
			return nil
		case mouse.Release:
			a.areas.resizing = core.ResizeNone
			return nil
		case mouse.Press:
			// handled after the switch
		}
		// A press means the release was lost (pointer left the window).
		a.areas.resizing = core.ResizeNone
	}
	if msg.Action == mouse.Press && msg.Button == mouse.Left {
		if r := a.resizeHit(l, x, y); r != core.ResizeNone {
			a.areas.resizing = r
			if r == core.ResizeExplorer {
				return a.core.SetFocus(core.FocusChanges)
			}
			return nil
		}
	}

	if cmd, ok := a.termMouse(l, msg); ok {
		return cmd
	}

	left := msg.Button == mouse.Left
	switch msg.Action {
	case mouse.Release:
		a.ptr.dragging = false
		return nil
	case mouse.Motion:
		if a.ptr.dragging {
			a.mouseToCursor(l, msg.Row, msg.Col, true)
		}
		return nil
	case mouse.Press:
		// handled after the switch
	}
	if !left {
		return nil
	}
	double := msg.Clicks >= 2

	if b, ok := a.popup(core.PopupFind, l); ok && msg.Region == mouse.RegionEditor && y == l.editY-1 {
		if list, i, ok := b.FindItem(x); ok {
			return a.core.PressItem(core.PopupFind, list, i)
		}
		return nil // on the rest of its row
	}
	a.core.LeaveFind()

	if msg.Region == mouse.RegionEditor && a.copyButtonHit(l, msg) {
		return a.core.CopyActivePath()
	}

	switch {
	case msg.Region == mouse.RegionNone:
		return nil // the diff mode header and help lines
	case msg.Region == mouse.RegionEditor && msg.Row == 0 && a.diffHeaderShown():
		if f := a.core.DiffFileOf(a.core.Cur()); !core.DiffSingle(f) { // the header of a diff, in the place of the title row
			a.core.ToggleSplit()
		}
		return nil
	case msg.Region == mouse.RegionExplorer:
		return a.core.ClickSide(msg.Row, double)
	case msg.Region == mouse.RegionTerminal:
		return a.core.SetFocus(core.FocusTerminal)
	case msg.Region == mouse.RegionEditor && msg.Row >= l.editY-l.top && msg.Row < l.editY-l.top+l.editH:
		t := a.core.Cur()
		if t == nil {
			return nil
		}
		if t.Kind() == core.TabText {
			if a.core.DiffFileOf(t) != nil {
				g := a.dvGeom(l)
				if msg.Col >= g.BarX-l.rightX {
					if dv := a.core.DiffFor(t); dv != nil {
						dv.BarClick(t.Buf, g, y)
					}
					return nil
				}
				if msg.Col < g.RightX-l.rightX {
					if msg.Col >= g.LeftW { // the line between the sides
						return nil
					}
					if th := a.markerAt(l, x, y); th != nil {
						a.showCard(th, t, x, y, false)
						return nil
					}
					// the base side: the cursor moves there and selects, and it cannot change
					if !a.core.SetDiffSide(true) {
						return nil
					}
					return a.pressInEditor(l, msg, double)
				}
				a.core.SetDiffSide(false)
				if th := a.markerAt(l, x, y); th != nil {
					a.showCard(th, t, x, y, false)
					return nil
				}
			} else if t.Md.Mode != core.PreviewOff && msg.Col >= a.editAreaW(t, l) {
				if msg.Col == l.rightW-1 && a.previewAreaW(t, l) > 0 {
					a.core.PreviewBarClick(t, a.previewW(t, l), l.editH, msg.Row-(l.editY-l.top))
					return nil
				}
				// the preview text is read-only; a drag selects and copies it
				if px, py := a.previewOrigin(t, l); x >= px {
					// a click with no drag on the summary of a <details> opens or closes it
					a.core.PreviewSelStart(t, a.previewW(t, l), core.TextPos{Row: t.Md.Top + y - py, Col: x - px})
				}
				return nil
			} else if ew := a.editW(t, l); ew > 0 && msg.Col == ew { // the scroll bar
				a.core.TextBarClick(t, l.editH, msg.Row-(l.editY-l.top))
				return nil
			}
			return a.pressInEditor(l, msg, double)
		}
	}
	return nil
}

// pressInEditor is a left press on the text of the editor: the cursor goes
// under the pointer and a drag may follow. The second press of a double click
// also selects the word there, if the pointer is on text.
func (a *App) pressInEditor(l layout, msg mouse.Event, double bool) []core.Effect {
	a.core.CloseCompletion()
	if onText := a.mouseToCursor(l, msg.Row, msg.Col, false); onText && double {
		a.core.SelectWordAtPointer()
	}
	a.ptr.dragging = true
	return a.core.SetFocus(core.FocusEditor)
}

// mouseToCursor moves the cursor to the cell (row, col) of the pane, or
// extends the selection to it. It reports whether the pointer is on text: a
// character cell of a line that is on the side it moved the cursor in, not the
// gutter, the space past the last line, or a row that has no line on that side.
func (a *App) mouseToCursor(l layout, row, col int, extend bool) bool {
	t := a.core.CurText()
	if t == nil {
		return false
	}
	// row and col count from the pane's corner; the text starts below the title
	// (and the find box), after the line numbers of its side.
	left := core.GutterWidth(t.Buf)
	if dv := a.core.DiffFor(t); dv != nil {
		if a.core.DiffLeft(t) != nil {
			left = core.GutterWidthFor(len(dv.OldIdx))
		} else {
			left += a.dvGeom(l).RightX - l.rightX
		}
	}
	if col -= left; col >= 0 {
		col += t.Buf.ScrollCol
	}
	a.pushSizes() // another pane can have the focus since the last message
	return a.core.PointAt(a.core.TextTop(t)+row-(l.editY-l.top), col, extend)
}

// passiveMotion handles pointer movement with no button held. It never moves
// the cursor: it only starts the dwell timer, or closes a popup the pointer
// left.
func (a *App) passiveMotion(l layout, msg mouse.Event) []core.Effect {
	x, y := a.screenCell(l, msg)
	if cmd, ok := a.termMouse(l, msg); ok {
		return cmd
	}
	if th := a.markerAt(l, x, y); th != nil && a.core.Cfg.Editor.MouseHover && a.core.Focus == core.FocusEditor && !a.core.HoverBlocked() && a.areas.resizing == core.ResizeNone {
		// resting on a comment marker shows its thread
		if !a.core.CardOnThread(th) {
			a.showCard(th, a.core.CurText(), x, y, true)
			a.core.LspUI.Hover.Close()
		}
		return nil
	}
	if a.core.PointerCard() {
		// like a hover, it stays while the pointer reads it, and closes when it leaves
		if b, ok := a.popup(core.PopupCard, l); !ok || !b.Has(x, y) {
			a.core.Review.CloseCard()
		}
	}
	if !a.core.Cfg.Editor.MouseHover || a.core.HoverBlocked() || a.areas.resizing != core.ResizeNone {
		return nil
	}
	if a.core.Focus != core.FocusEditor {
		// The keys belong to another pane; a popup must not open over them.
		if a.core.LspUI.Hover.ByPointer() {
			a.core.LspUI.Hover.Close()
		}
		return nil
	}
	pt := core.ScreenPt{X: x, Y: y}
	if a.core.LspUI.Hover.RestedOn(pt) {
		return nil
	}
	pos, word, ok := a.mouseWord(l, pt)
	return a.core.PointerRests(pos, word, ok, a.core.LspUI.Hover.Open() && a.inHoverBox(l, pt))
}

// mouseBufPos maps a screen cell to the buffer position of the character under
// it. ok is false outside the text of a plain editor, including past the end
// of a line.
func (a *App) mouseBufPos(l layout, x, y int) (core.Pos, bool) {
	t := a.core.CurText()
	if t == nil || a.core.FullPreview(t) || a.core.DiffFor(t) != nil {
		return core.Pos{Row: 0, Col: 0}, false
	}
	b := t.Buf
	gw := core.GutterWidth(b)
	if y < l.editY || y >= l.editY+l.editH || x < l.rightX+gw || x >= l.rightX+a.editW(t, l) {
		return core.Pos{Row: 0, Col: 0}, false
	}
	row, note := a.core.TextLineAt(t, y-l.editY)
	if note || row >= len(b.Lines) {
		return core.Pos{Row: 0, Col: 0}, false
	}
	line := b.Lines[row]
	vis := x - l.rightX - gw + b.ScrollCol
	if vis >= core.VisualCol(line, len(line)) {
		return core.Pos{Row: 0, Col: 0}, false
	}
	return core.Pos{Row: row, Col: core.ColFromVisual(line, vis)}, true
}

// mouseWord is mouseBufPos plus the word the character belongs to.
func (a *App) mouseWord(l layout, pt core.ScreenPt) (core.Pos, core.WordSpan, bool) {
	pos, ok := a.mouseBufPos(l, pt.X, pt.Y)
	if !ok {
		return pos, core.WordSpan{Row: 0, Start: 0, End: 0}, false
	}
	s, e := core.WordRange(a.core.CurText().Buf.Lines[pos.Row], pos.Col)
	return pos, core.NewWordSpan(pos.Row, s, e), true
}

// inHoverBox reports whether pt is on the open hover popup.
func (a *App) inHoverBox(l layout, pt core.ScreenPt) bool {
	b, ok := a.popup(core.PopupHover, l)
	return ok && b.Has(pt.X, pt.Y)
}

func (a *App) searchMouse(msg mouse.Event) []core.Effect {
	if msg.Action != mouse.Press {
		return nil
	}
	switch msg.Button {
	case mouse.WheelUp:
		a.core.Search.Move(-3)
	case mouse.WheelDown:
		a.core.Search.Move(3)
	case mouse.Left:
		l := a.layout()
		x, y := a.screenCell(l, msg)
		if b, ok := a.popup(core.PopupSearch, l); ok && !b.Has(x, y) {
			a.core.Search.Close()
		}
	case mouse.None, mouse.Middle, mouse.Right, mouse.WheelLeft, mouse.WheelRight, mouse.Other:
		// nothing to do
	}
	return nil
}

// paletteMouse handles a pointer event while the palette is open: a press closes
// it, and the wheel scrolls the text under the list.
func (a *App) paletteMouse(msg mouse.Event) []core.Effect {
	if msg.Action != mouse.Press {
		return nil
	}
	switch msg.Button {
	case mouse.WheelUp:
		a.core.ScrollPopup(core.PopupPalette, -3)
	case mouse.WheelDown:
		a.core.ScrollPopup(core.PopupPalette, 3)
	case mouse.Left:
		a.core.Pal.Close()
	case mouse.None, mouse.Middle, mouse.Right, mouse.WheelLeft, mouse.WheelRight, mouse.Other:
		// nothing to do
	}
	return nil
}

// copyButtonHit reports whether msg is a press on the copy icon or the name of
// the file, at the start of the title row of the current pane or of the header
// of a diff.
func (a *App) copyButtonHit(l layout, msg mouse.Event) bool {
	if msg.Row != 0 {
		return false
	}
	t := a.core.Cur()
	head := headOf(a.core.PaneView(t, a.paneRoom(t, l), true))
	return draw.BarAction(head, l.rightW, msg.Col) == core.PressCopyPath
}

// diffHeaderShown reports whether the current pane shows the header of a diff
// in the place of its title row.
func (a *App) diffHeaderShown() bool {
	return a.core.DiffFileOf(a.core.Cur()) != nil
}

// hoverSelect is the left button on the hover popup's text: a press starts a
// selection, motion widens it (it stops at the edge of the box), and the
// release copies what it covers. The popup stays open throughout. handled is
// false when the event is not for the selection.
func (a *App) hoverSelect(l layout, msg mouse.Event, x, y int) (handled bool) {
	if a.hsel.dragging {
		switch msg.Action {
		case mouse.Motion, mouse.Release:
		case mouse.Press:
			a.hsel.dragging = false // the release was lost
			return false
		}
		if !a.core.LspUI.Hover.Open() || !a.hoverSelLive() {
			a.hsel = noHoverSel()
			return true
		}
		b, ok := a.popup(core.PopupHover, l)
		if !ok {
			a.hsel = noHoverSel()
			return true
		}
		a.hsel.b = hoverPt(b, x, y)
		a.hsel.on = a.hsel.a != a.hsel.b
		if msg.Action == mouse.Release {
			a.hsel.dragging = false
			if s := a.core.LspUI.Hover.SelText(a.hsel.a, a.hsel.b); a.hsel.on && s != "" { // empty when only the blank right of a short line was dragged: the clipboard stays
				a.core.CopyText(s)
				a.core.Status.Info("app.hoverselcopied", utf8.RuneCountInString(s))
				a.SelectionCopied()
			} else if url := b.Link(x, y); !a.hsel.on && url != "" { // a click on a link opens it
				a.core.OpenHoverLink(url)
			}
		}
		return true
	}
	if msg.Action != mouse.Press || msg.Button != mouse.Left || !a.core.LspUI.Hover.Open() {
		return false
	}
	if b, ok := a.popup(core.PopupHover, l); ok && b.Has(x, y) {
		p := hoverPt(b, x, y)
		a.hsel = hoverSel{
			text:     a.core.LspUI.Hover.Text,
			dragging: true,
			a:        p,
			b:        p,
			on:       false,
		}
		return true
	}
	return false
}

// hoverPt is the cell of the text of the hover popup b under the screen cell (x, y).
func hoverPt(b draw.Box, x, y int) core.HoverPt {
	row, col := b.TextPos(x, y)
	return core.HoverPt{Row: row, Col: col}
}

// previewOrigin is the screen cell of the first column of the text of t's
// Markdown preview, in its first row.
func (a *App) previewOrigin(t *core.Tab, l layout) (x, y int) {
	x = l.rightX
	if t.Md.Mode != core.PreviewFull {
		x += a.editAreaW(t, l) + 1 // the editor and the line between
	}
	return x, l.editY
}

// previewDrag follows a drag that began on the text of the Markdown preview,
// wherever the pointer goes; past the top or the bottom of the preview it
// scrolls. taken is false when the event is not part of it.
func (a *App) previewDrag(l layout, msg mouse.Event) (effs []core.Effect, taken bool) {
	switch {
	case msg.Action == mouse.Press && (msg.Button == mouse.WheelUp || msg.Button == mouse.WheelDown):
		return nil, false // scrolling keeps the selection
	case msg.Action == mouse.Press:
		a.core.Previews.Sel.Dragging = false // the release was lost
		return nil, false
	}
	t := a.core.CurText()
	if t == nil || t.Md.Mode == core.PreviewOff || a.core.DiffFileOf(t) != nil {
		a.core.Previews.DropSel()
		return nil, true
	}
	x, y := a.screenCell(l, msg)
	px, py := a.previewOrigin(t, l)
	w := a.previewW(t, l)
	rows := a.core.BuildPreviewPane(t, w, l.editH).Viewport.Rows
	row := y - py
	switch {
	case row < 0:
		t.Md.Top = max(0, t.Md.Top-1)
		row = 0
	case row >= rows:
		t.Md.Top++ // BuildPreviewPane keeps it inside the document
		row = rows - 1
	}
	return a.core.PreviewSelMove(t, w, core.TextPos{Row: t.Md.Top + row, Col: x - px}, msg.Action == mouse.Release), true
}
