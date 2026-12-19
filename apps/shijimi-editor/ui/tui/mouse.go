package tui

import (
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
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
func (a *App) termMouse(l layout, msg input.Mouse) (cmd []core.Effect, ok bool) {
	t := a.term
	if !a.areas.showTerm {
		return nil, false
	}
	x, y := msg.Col, msg.Row
	if t.sel.dragging {
		switch msg.Action {
		case input.MouseMotion:
			t.dragTo(x, y)
		case input.MouseRelease:
			t.dragTo(x, y)
			if s := t.endSelect(); s != "" {
				a.core.CopyText(s)
				a.core.Status.Info("app.termcopied", utf8.RuneCountInString(s))
				a.SelectionCopied()
			}
		case input.MousePress:
			t.sel.dragging = false // the release was lost
			return nil, false
		}
		return nil, true
	}
	inBody := msg.Region == input.RegionTerminal && x >= 0 && x < l.fullW && y >= 0
	grabbed := t.grab
	if !grabbed && !inBody {
		return nil, false
	}
	sent := false
	if grabbed || !msg.Shift {
		sent = t.mouse(msg, x, y)
	}
	switch msg.Action {
	case input.MousePress:
		if sent {
			t.sel = termSel{
				on:       false,
				dragging: false,
				a:        termPos{row: 0, col: 0},
				b:        termPos{row: 0, col: 0},
			}
			t.grab = true
			return a.core.SetFocus(core.FocusTerminal), true
		}
		if msg.Button == input.MouseLeft {
			t.selectAt(x, y)
			return a.core.SetFocus(core.FocusTerminal), true
		}
	case input.MouseRelease:
		t.grab = false
	case input.MouseMotion:
		// nothing to do
	}
	return nil, sent || grabbed
}

// HandleMouse handles a pointer event.
func (a *App) HandleMouse(msg input.Mouse) []core.Effect {
	if msg.Action == input.MouseRelease && a.core.IsDragging() {
		// A release ends a drag in the editor, also when a popup or another
		// part of the screen takes it.
		defer a.core.SetDragging(false)
	}
	if a.core.Trust.Ask != nil {
		return nil // the question is answered with keys; nothing else happens until then
	}
	if a.core.SearchOpen() {
		return a.searchMouse(msg)
	}
	if a.core.PaletteOpen() {
		if msg.Action == input.MousePress && msg.Button == input.MouseLeft {
			a.core.ClosePalette()
		}
		return nil
	}
	l := a.layout()
	// A press or the wheel over the other pane first moves the focus there.
	if msg.Region == input.RegionOther && msg.Action == input.MousePress && (msg.Button == input.MouseLeft || msg.Button == input.MouseWheelUp || msg.Button == input.MouseWheelDown) {
		a.core.FocusPane(a.core.Panes.OtherPane())
		l = a.layout()
		// The pane under the pointer is the focused one now. Its corner has not
		// moved, so Row and Col stay; only the name of the region changes.
		msg.Region = input.RegionEditor
		if a.ptr.capture == input.RegionOther {
			a.ptr.capture = input.RegionEditor
		}
	}
	if a.core.PreviewDragging() {
		if a.previewDrag(l, msg) {
			return nil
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
	if msg.Action == input.MouseMotion && msg.Button == input.MouseNone && a.areas.resizing == input.ResizeNone && !a.core.IsDragging() && !a.term.sel.dragging && !a.hsel.dragging {
		return a.passiveMotion(l, msg)
	}
	shiftSideways := msg.Shift && a.inEditorText(l, msg) // Shift turns the vertical wheel sideways, over the text only
	if !a.ptr.wheelAxis.allow(msg, shiftSideways) {
		return nil
	}
	x, y := a.screenCell(l, msg)
	wheel := 0
	switch msg.Button {
	case input.MouseWheelUp:
		wheel = -3
	case input.MouseWheelDown:
		wheel = 3
	case input.MouseNone, input.MouseLeft, input.MouseMiddle, input.MouseRight, input.MouseWheelLeft, input.MouseWheelRight, input.MouseOther:
		// not the vertical wheel
	}
	// Sideways: the horizontal wheel, or the vertical one with Shift held.
	hwheel := 0
	switch msg.Button {
	case input.MouseWheelLeft:
		hwheel = -core.HscrollWheel
	case input.MouseWheelRight:
		hwheel = core.HscrollWheel
	case input.MouseNone, input.MouseLeft, input.MouseMiddle, input.MouseRight, input.MouseWheelUp, input.MouseWheelDown, input.MouseOther:
		// not the horizontal wheel
	}
	// A popup the pointer opened only owns the wheel while the pointer is on it.
	if wheel != 0 && a.core.Hover.Open() && (!a.core.Hover.ByPointer() || a.inHoverBox(l, core.ScreenPt{X: x, Y: y})) {
		if msg.Action == input.MousePress {
			a.core.Hover.ScrollBy(wheel)
		}
		return nil
	}
	if a.core.Hover.Open() && msg.Button == input.MouseLeft {
		// A heading takes the press: its copy icon copies the section, the
		// rest of it makes the section the current one. The matching release
		// must not close the hover.
		if bx, by, ok := a.hoverPos(l); ok && !a.hsel.dragging {
			v := a.hoverView(l)
			if sec, ok := v.HeadAt(y-by, a.core.Hover.Scroll); ok && x-bx >= 0 && x-bx < v.Width+4 {
				if msg.Action != input.MousePress {
					return nil
				}
				// the icon: the last cells of the text, where drawHoverHead puts it
				if c := x - bx - 2; c >= v.Width-hoverIconWidth(a.core.Cfg.Editor.FileIcons) && c < v.Width {
					return a.core.CopyHoverSection(sec)
				}
				a.core.Hover.FocusSection(sec)
				return nil
			}
		}
		if a.hoverSelect(l, msg, x, y) {
			return nil // selecting its text; the popup stays
		}
	}
	if msg.Action == input.MousePress {
		a.hsel = hoverSel{
			text:     "",
			dragging: false,
			on:       false,
			a:        core.HoverPt{Row: 0, Col: 0},
			b:        core.HoverPt{Row: 0, Col: 0},
		} // a press the popup does not take: whatever was selected is gone
	}
	if a.core.OpenCard() != nil && msg.Action == input.MousePress {
		if box, bx, by := a.cardBox(l); box != nil && x >= bx && y >= by && y < by+len(box) && x < bx+ansi.StringWidth(box[0]) {
			if wheel != 0 {
				a.core.ScrollCard(wheel)
			}
			return nil // reading the card
		}
		if wheel == 0 {
			a.core.CloseCard()
		}
	}
	// Past the branches that keep the popup open: the pointer's hover is over.
	a.core.Hover.PointerMoved()
	if msg.Action == input.MousePress && hwheel == 0 && wheel != 0 && shiftSideways {
		hwheel = wheel / 3 * core.HscrollWheel
	}
	if hwheel != 0 && msg.Action == input.MousePress {
		if a.inEditorText(l, msg) {
			a.core.ScrollCols(a.core.Cur(), hwheel)
			return nil
		}
	}
	if wheel != 0 && msg.Action == input.MousePress {
		switch {
		case msg.Region == input.RegionNone:
			// the diff mode header and help lines
		case msg.Region == input.RegionExplorer:
			a.core.WheelSide(msg.Row, l.bodyH, wheel)
		case msg.Region == input.RegionTerminal:
			a.term.wheel(msg, msg.Col, msg.Row, wheel)
		case msg.Region == input.RegionEditor && (a.overPreview(l, msg) || a.core.FullPreview(a.core.CurText())):
			p := a.core.BuildPreviewPane(a.core.CurText(), a.previewW(a.core.CurText(), l), l.editH)
			a.core.WheelPreview(core.Clamp(wheel, -p.Viewport.Rows, p.Viewport.Rows))
		default:
			a.core.WheelEditor(wheel)
		}
		return nil
	}

	if a.areas.resizing != input.ResizeNone {
		switch msg.Action {
		case input.MouseMotion:
			a.dragResize(l, x, y)
			return nil
		case input.MouseRelease:
			a.areas.resizing = input.ResizeNone
			return nil
		case input.MousePress:
			// handled after the switch
		}
		// A press means the release was lost (pointer left the window).
		a.areas.resizing = input.ResizeNone
	}
	if msg.Action == input.MousePress && msg.Button == input.MouseLeft {
		if r := a.resizeHit(l, x, y); r != input.ResizeNone {
			a.areas.resizing = r
			if r == input.ResizeExplorer {
				return a.core.SetFocus(core.FocusChanges)
			}
			return nil
		}
	}

	if cmd, ok := a.termMouse(l, msg); ok {
		return cmd
	}

	left := msg.Button == input.MouseLeft
	switch msg.Action {
	case input.MouseRelease:
		a.core.SetDragging(false)
		return nil
	case input.MouseMotion:
		if a.core.IsDragging() {
			a.mouseToCursor(l, msg.Row, msg.Col, true)
		}
		return nil
	case input.MousePress:
		// handled after the switch
	}
	if !left {
		return nil
	}
	double := msg.Clicks >= 2

	if msg.Region == input.RegionEditor && a.copyButtonHit(l, msg) {
		return a.core.CopyActivePath()
	}

	switch {
	case msg.Region == input.RegionNone:
		return nil // the diff mode header and help lines
	case msg.Region == input.RegionEditor && msg.Row == 0 && a.diffHeaderShown():
		if f := a.core.Gd.FileOf(a.core.Cur()); !a.core.DiffSingle(f) { // the header of a diff, in the place of the title row
			a.core.ToggleSplit()
		}
		return nil
	case msg.Region == input.RegionExplorer:
		return a.core.ClickSide(msg.Row, double)
	case msg.Region == input.RegionTerminal:
		return a.core.SetFocus(core.FocusTerminal)
	case msg.Region == input.RegionEditor && msg.Row >= l.editY-l.top && msg.Row < l.editY-l.top+l.editH:
		t := a.core.Cur()
		if t == nil {
			return nil
		}
		if t.Kind == core.TabText {
			if a.core.Gd.FileOf(t) != nil {
				g := a.dvGeom(l)
				if msg.Col >= g.BarX-l.rightX {
					if dv := a.core.DiffFor(t); dv != nil {
						a.core.DiffBarClick(t, dv, g, y)
					}
					return nil
				}
				if msg.Col < g.RightX-l.rightX {
					if msg.Col >= g.LeftW { // the line between the sides
						return nil
					}
					if th := a.markerAt(l, x, y); th != nil {
						a.core.ShowCard(th, t.Buf.Path, x, y, false)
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
					a.core.ShowCard(th, t.Buf.Path, x, y, false)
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
func (a *App) pressInEditor(l layout, msg input.Mouse, double bool) []core.Effect {
	a.core.CloseCompletion()
	if onText := a.mouseToCursor(l, msg.Row, msg.Col, false); onText && double {
		a.core.SelectWordAtPointer()
	}
	a.core.SetDragging(true)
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
	if dv := a.core.DiffFor(t); dv != nil {
		return a.diffMouseToCursor(t, dv, l, row, col, extend)
	}
	// row and col count from the pane's corner; the text starts below the title
	// (and the find bar).
	body := row - (l.editY - l.top)
	col = min(col, a.editW(t, l)-1)
	b := t.Buf
	if body < 0 {
		b.MoveLines(-1, extend)
	} else if body >= l.editH {
		b.MoveLines(1, extend)
	}
	r, note := a.core.TextLineAt(t, core.Clamp(body, 0, max(0, l.editH-1)))
	onText := body >= 0 && body < l.editH && !note && r < len(b.Lines) && col >= core.GutterWidth(b) // before r is kept in the file: below its end is not text
	r = min(r, max(0, len(b.Lines)-1))
	vis := max(0, col-core.GutterWidth(b)) + b.ScrollCol
	if extend {
		b.SetCursorDrag(r, vis)
	} else {
		b.StartDrag(r, vis)
	}
	a.core.FollowCursor()
	return onText
}

// passiveMotion handles pointer movement with no button held. It never moves
// the cursor: it only starts the dwell timer, or closes a popup the pointer
// left.
func (a *App) passiveMotion(l layout, msg input.Mouse) []core.Effect {
	x, y := a.screenCell(l, msg)
	if cmd, ok := a.termMouse(l, msg); ok {
		return cmd
	}
	if th := a.markerAt(l, x, y); th != nil && a.core.Settings().Editor.MouseHover && a.core.FocusIs(core.FocusEditor) && !a.core.HoverBlocked() && a.areas.resizing == input.ResizeNone {
		// resting on a comment marker shows its thread
		if !a.core.CardOnThread(th) {
			a.core.ShowCard(th, a.core.CurText().Buf.Path, x, y, true)
			a.core.Hover.Close()
		}
		return nil
	}
	if a.core.PointerCard() {
		// like a hover, it stays while the pointer reads it, and closes when it leaves
		if box, bx, by := a.cardBox(l); box == nil || x < bx || y < by || y >= by+len(box) || x >= bx+ansi.StringWidth(box[0]) {
			a.core.CloseCard()
		}
	}
	if !a.core.Settings().Editor.MouseHover || a.core.HoverBlocked() || a.areas.resizing != input.ResizeNone {
		return nil
	}
	if !a.core.FocusIs(core.FocusEditor) {
		// The keys belong to another pane; a popup must not open over them.
		if a.core.Hover.ByPointer() {
			a.core.Hover.Close()
		}
		return nil
	}
	pt := core.ScreenPt{X: x, Y: y}
	if a.core.Hover.RestedOn(pt) {
		return nil
	}
	pos, word, ok := a.mouseWord(l, pt)
	return a.core.Hover.PointerRests(pos, word, ok, a.core.Hover.Open() && a.inHoverBox(l, pt))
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
	x, y, ok := a.hoverPos(l)
	if !ok {
		return false
	}
	box := a.hoverBox(l)
	bw := 0
	for _, s := range box {
		bw = max(bw, ansi.StringWidth(s))
	}
	return pt.X >= x && pt.X < x+bw && pt.Y >= y && pt.Y < y+len(box)
}

func (a *App) searchMouse(msg input.Mouse) []core.Effect {
	if msg.Action != input.MousePress {
		return nil
	}
	switch msg.Button {
	case input.MouseWheelUp:
		a.core.SearchScroll(-3)
	case input.MouseWheelDown:
		a.core.SearchScroll(3)
	case input.MouseLeft:
		x, y := a.screenCell(a.layout(), msg)
		a.core.SearchClick(x, y)
	case input.MouseNone, input.MouseMiddle, input.MouseRight, input.MouseWheelLeft, input.MouseWheelRight, input.MouseOther:
		// nothing to do
	}
	return nil
}

// copyButtonHit reports whether msg is a press on the copy icon at the start
// of the title row of the current pane, or of the header of a diff.
func (a *App) copyButtonHit(l layout, msg input.Mouse) bool {
	t := a.core.Cur()
	if t == nil {
		return false
	}
	if msg.Row != 0 {
		return false
	}
	w := l.rightW
	if a.diffHeaderShown() { // the header of a diff: the hint takes its width first
		w -= draw.DiffHintWidth(draw.DiffHint(a.core.DiffFor(t)))
	}
	bw := draw.TitleCopyWidth(a.core.TitleOf(t), w, a.core.Cfg.Editor.FileIcons) // the same width as draw.DiffHeader
	return bw > 0 && msg.Col >= 0 && msg.Col < bw
}

// diffHeaderShown reports whether the current pane shows the header of a diff
// in the place of its title row.
func (a *App) diffHeaderShown() bool {
	return a.core.Gd.FileOf(a.core.Cur()) != nil
}

// hoverSelect is the left button on the hover popup's text: a press starts a
// selection, motion widens it (it stops at the edge of the box), and the
// release copies what it covers. The popup stays open throughout. handled is
// false when the event is not for the selection.
func (a *App) hoverSelect(l layout, msg input.Mouse, x, y int) (handled bool) {
	if a.hsel.dragging {
		switch msg.Action {
		case input.MouseMotion, input.MouseRelease:
		case input.MousePress:
			a.hsel.dragging = false // the release was lost
			return false
		}
		if !a.core.Hover.Open() || !a.hoverSelLive() {
			a.hsel = hoverSel{
				text:     "",
				dragging: false,
				on:       false,
				a:        core.HoverPt{Row: 0, Col: 0},
				b:        core.HoverPt{Row: 0, Col: 0},
			}
			return true
		}
		bx, by, ok := a.hoverPos(l)
		if !ok {
			a.hsel = hoverSel{
				text:     "",
				dragging: false,
				on:       false,
				a:        core.HoverPt{Row: 0, Col: 0},
				b:        core.HoverPt{Row: 0, Col: 0},
			}
			return true
		}
		v := a.hoverView(l)
		a.hsel.b = v.PointAt(x-bx, y-by, a.core.Hover.Scroll)
		a.hsel.on = a.hsel.a != a.hsel.b
		if msg.Action == input.MouseRelease {
			a.hsel.dragging = false
			if s := v.SelText(a.hsel.a, a.hsel.b); a.hsel.on && s != "" { // empty when only the blank right of a short line was dragged: the clipboard stays
				a.core.CopyText(s)
				a.core.Status.Info("app.hoverselcopied", utf8.RuneCountInString(s))
				a.SelectionCopied()
			} else if url := v.LinkAt(x-bx, y-by, a.core.Hover.Scroll); !a.hsel.on && url != "" { // a click on a link opens it
				a.core.OpenHoverLink(url)
			}
		}
		return true
	}
	if msg.Action == input.MousePress && msg.Button == input.MouseLeft && a.core.Hover.Open() && a.inHoverBox(l, core.ScreenPt{X: x, Y: y}) {
		bx, by, ok := a.hoverPos(l)
		if !ok {
			return false
		}
		p := a.hoverView(l).PointAt(x-bx, y-by, a.core.Hover.Scroll)
		a.hsel = hoverSel{
			text:     a.core.Hover.Text,
			dragging: true,
			a:        p,
			b:        p,
			on:       false,
		}
		return true
	}
	return false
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
// scrolls. It reports false when the event is not part of it.
func (a *App) previewDrag(l layout, msg input.Mouse) bool {
	switch {
	case msg.Action == input.MousePress && (msg.Button == input.MouseWheelUp || msg.Button == input.MouseWheelDown):
		return false // scrolling keeps the selection
	case msg.Action == input.MousePress:
		a.core.PrevSel.Dragging = false // the release was lost
		return false
	}
	t := a.core.CurText()
	if t == nil || t.Md.Mode == core.PreviewOff || a.core.Gd.FileOf(t) != nil {
		a.core.PrevSel = core.PreviewSel{
			On:       false,
			Dragging: false,
			A:        core.TextPos{Row: 0, Col: 0},
			B:        core.TextPos{Row: 0, Col: 0},
		}
		return true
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
	a.core.PreviewSelMove(t, w, core.TextPos{Row: t.Md.Top + row, Col: x - px}, msg.Action == input.MouseRelease)
	return true
}
