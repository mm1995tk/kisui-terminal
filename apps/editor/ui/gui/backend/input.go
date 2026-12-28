package backend

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image/png"
	"strings"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/gui/schema"
)

// The most that a message of the window can say: more cells than a screen has,
// more pixels than a cell has, and a place past the end of any text. What the
// editor counts from them stays a number that it can count with.
const (
	maxCells  = 2000
	maxPixels = 1000
	maxPlace  = 1 << 24
)

// within is m with its numbers inside their limits. The window is a program apart,
// which can be newer or wrong: what it says must not end the editor, and the
// changes that are not saved with it.
func within(m schema.Request) schema.Request {
	cells := func(n int) int { return core.Clamp(n, 0, maxCells) }
	m.Cols, m.Rows = cells(m.Cols), cells(m.Rows)
	m.Main = schema.Extent{Cols: cells(m.Main.Cols), Rows: cells(m.Main.Rows)}
	m.Side = schema.Extent{Cols: cells(m.Side.Cols), Rows: cells(m.Side.Rows)}
	for b, share := range m.Borders {
		m.Borders[b] = min(1, max(0, share))
	}
	m.CellW, m.CellH = min(maxPixels, max(0, m.CellW)), min(maxPixels, max(0, m.CellH))
	for _, n := range []*int{&m.From, &m.To, &m.Top, &m.Left, &m.Row, &m.Col, &m.By} {
		*n = core.Clamp(*n, -maxPlace, maxPlace)
	}
	return m
}

// handle does what the message m of the window asks.
func (s *Session) handle(m schema.Request) {
	m = within(m)
	switch m.T {
	case "attach":
		s.forget()
		s.attached = true
		s.sideAsked = false // a window that opens does not open its side bar
		s.askedInWindow(false)
	case "size":
		s.size = m
		if m.CellW > 0 && m.CellH > 0 {
			core.UpdateCellSize(int(m.CellW+0.5), int(m.CellH+0.5))
		}
	case "focus":
		if s.focused = m.On; m.On {
			s.host.Focused()
		}
	case "discardAsked":
		s.askedInWindow(m.On)
	case "sideOpen":
		s.sideClosed = !m.On
		s.keepKeysInSight()
	case "hold":
		if t := s.texts[m.Key]; t != nil {
			t.want = core.RowRange{From: max(0, m.From), To: min(m.To, max(0, m.From)+maxHold)}
			if t.want.From >= t.want.To {
				t.want = core.RowRange{From: 0, To: 0}
			}
		}
	case "view":
		s.scrolled(m)
	case "key":
		if k, ok := keyOf(m.Press); ok {
			s.update(k)
		}
	case "keyup":
		if k, ok := keyOf(m.Press); ok {
			s.update(core.KeyReleased{Key: k})
		}
	case "text":
		s.typed(m.Text)
	case "paste":
		s.update(core.Paste{Content: m.Text})
	case "press", "drag", "release", "rest", "leave", "node", "nodeDo", "item", "dismiss", "popupScroll", "do":
		s.apply(func() []core.Effect { return s.pointer(m) })
	case "blob":
		s.sendImage(m.Blob)
	case "opened":
		s.opened(m.Error)
	case "terminalFailed":
		s.apply(func() []core.Effect { s.core.Status.Fail(errors.New(m.Error)); return nil })
	case "fieldStart", "fieldSet", "fieldPick", "fieldOffer":
		if s.core.IsField() {
			s.apply(func() []core.Effect { return s.forField(m) })
		}
	case "close":
		if s.apply(s.core.AskQuit); !s.leaving {
			s.tell(schema.AskingMsg{T: "asking"})
		}
	}
}

// askedInWindow tells the core whether the window asks about discarding the changes.
func (s *Session) askedInWindow(on bool) {
	s.apply(func() []core.Effect { s.core.AskedInWindow(on); return nil })
}

// keysInSide reports whether the keys go to the side.
func (s *Session) keysInSide() bool {
	return s.core.Focus == core.FocusExplorer || s.core.Focus == core.FocusChanges
}

// keepKeysInSight takes the keys out of a side that the window does not show, and
// is not asked to show: they would move, and change, what the person cannot see.
func (s *Session) keepKeysInSight() {
	if s.sideClosed && !s.sideAsked && s.keysInSide() {
		s.apply(func() []core.Effect { return s.core.SetFocus(core.FocusEditor) })
	}
}

// typed is text that no key says: what an input method made, or an accented
// letter. Lines are pasted, so that they do not run as keys.
func (s *Session) typed(text string) {
	if strings.ContainsAny(text, "\r\n") {
		s.update(core.Paste{Content: text})
		return
	}
	code, n := utf8.DecodeRuneInString(text)
	if n == 0 {
		return
	}
	if n < len(text) {
		code = core.KeyExtended
	}
	s.update(core.Key{Code: code, ShiftedCode: 0, BaseCode: 0, Text: text, Mod: 0, Repeat: false})
}

// mods are the modifier keys by the names of the messages.
var mods = map[string]core.Mod{
	"shift": core.ModShift, "alt": core.ModAlt, "ctrl": core.ModCtrl, "meta": core.ModMeta, "hyper": core.ModHyper, "super": core.ModSuper,
}

// keyOf is p as the core has it; ok is false for a key it has no name for.
func keyOf(p schema.KeyPress) (k core.Key, ok bool) {
	one := func(s string) rune {
		if r, n := utf8.DecodeRuneInString(s); n > 0 && n == len(s) {
			return r
		}
		return 0
	}
	code := one(p.Code)
	if code == 0 {
		if code, ok = core.KeyNamed(p.Code); !ok {
			return k, false
		}
	}
	k = core.Key{Code: code, ShiftedCode: one(p.Shifted), BaseCode: one(p.Base), Text: p.Text, Mod: 0, Repeat: p.Repeat}
	for _, m := range p.Mods {
		k.Mod |= mods[m]
	}
	return k, true
}

// covered reports whether a window that owns the pointer is open, and closes it
// when a press is outside it, as every press here is.
func (s *Session) covered(press bool) bool {
	c := s.core
	switch {
	case c.Trust.Ask != nil: // answered with the keys
	case c.Search.Open:
		if press {
			c.Dismiss(core.PopupSearch)
		}
	case c.Pal.Open:
		if press {
			c.Dismiss(core.PopupPalette)
		}
	default:
		return false
	}
	return true
}

// pointer does what the pointer did.
func (s *Session) pointer(m schema.Request) []core.Effect {
	c := s.core
	switch m.T {
	case "press":
		s.drag = noDrag
		if m.Name != "" {
			s.pressPopup(m)
			return nil
		}
		if s.covered(true) {
			return nil
		}
		return s.press(m)
	case "drag", "release":
		effs := s.dragged(m)
		if m.T == "release" {
			s.drag = noDrag
		}
		return effs
	case "rest":
		if t := s.texts[m.Key]; t != nil && !t.preview && t.tab == c.Cur() && !s.covered(false) {
			return c.RestOnText(t.base, m.Row, m.Col)
		}
	case "leave":
		c.LspUI.Hover.StaleMouse() // an open popup stays: the pointer may be going to it
	case "node":
		if !s.covered(true) {
			c.PressElsewhere()
			return c.PressNode(m.Key, m.Row, m.Clicks >= 2)
		}
	case "item":
		return c.PressItem(m.Name, m.List, m.Row)
	case "nodeDo":
		if !s.covered(true) && m.Key == core.TreeFiles {
			c.PressElsewhere()
			return c.DoNode(m.Row, m.ID, core.NodeAct(m.Do))
		}
	case "dismiss":
		c.Dismiss(m.Name)
	case "popupScroll":
		c.ScrollPopup(m.Name, m.By)
	case "do":
		return c.Press(m.Do)
	}
	return nil
}

// press is a press on a text of the panes.
func (s *Session) press(m schema.Request) []core.Effect {
	c := s.core
	c.PressElsewhere()
	t := s.texts[m.Key]
	if t == nil {
		return nil
	}
	var effs []core.Effect
	if s.split && t.side != c.Tabs.Side() {
		effs = c.FocusPane(t.side)
		s.measure() // the core has the widths of the pane that had the keys
	}
	if t.tab != c.Cur() || !t.tab.IsText() { // another tab, which the window does not show yet, or no text
		return effs
	}
	defer func() { c.Follow = false }() // what is pressed is in view: the window does not scroll for it
	if t.preview {
		c.PreviewSelStart(t.tab, t.cols, core.TextPos{Row: m.Row, Col: m.Col})
		s.drag.key = m.Key
		return effs
	}
	more, drag := c.PressText(t.base, m.Row, m.Col, m.Clicks >= 2)
	if drag {
		s.drag.key = m.Key
	}
	return append(effs, more...)
}

// dragged is the pointer moving with its button held, or letting it go.
func (s *Session) dragged(m schema.Request) []core.Effect {
	c, t := s.core, s.texts[s.drag.key]
	switch {
	case s.drag.name != "":
		s.dragPopup(m)
	case t == nil || t.tab != c.Cur():
	case t.preview:
		row := m.Row
		switch rows := t.rows; { // past an end of the view it scrolls
		case row < t.at.top:
			row = max(0, t.at.top-1)
			c.ScrollPreview(t.tab, row)
		case row >= t.at.top+rows:
			c.ScrollPreview(t.tab, t.at.top+1)
			row = t.at.top + rows
		}
		return c.PreviewSelMove(t.tab, t.cols, core.TextPos{Row: row, Col: m.Col}, m.T == "release")
	case m.T == "drag":
		c.PointAt(m.Row, m.Col, true)
	}
	return nil
}

// ---- the text of the hover popup ----

// hoverSel is the selection the pointer makes in the hover popup. It is of the
// text it was made in, and nothing when the popup shows other text.
type hoverSel struct {
	text string
	on   bool // it covers something
	a, b core.HoverPt
}

func noHoverSel() hoverSel {
	return hoverSel{text: "", on: false, a: core.HoverPt{Row: 0, Col: 0}, b: core.HoverPt{Row: 0, Col: 0}}
}

// hoverPt is where the pointer is in the text of the hover popup: over the space
// above or left of the text, at its edge.
func hoverPt(m schema.Request) core.HoverPt {
	return core.HoverPt{Row: max(0, m.Row), Col: max(0, m.Col)}
}

// pressPopup is a press on the text of a popup.
func (s *Session) pressPopup(m schema.Request) {
	h := &s.core.LspUI.Hover
	if m.Name != core.PopupHover || !h.Open() {
		return
	}
	at := hoverPt(m)
	s.hover = hoverSel{text: h.Text, on: false, a: at, b: at}
	s.drag.name = m.Name
}

// dragPopup widens the selection. Letting go copies it.
func (s *Session) dragPopup(m schema.Request) {
	h := &s.core.LspUI.Hover
	if s.hover.text != h.Text || !h.Open() {
		s.hover = noHoverSel()
		return
	}
	s.hover.b = hoverPt(m)
	s.hover.on = s.hover.a != s.hover.b
	if m.T != "release" || !s.hover.on {
		return
	}
	if text := h.SelText(s.hover.a, s.hover.b); text != "" {
		s.core.CopyText(text)
		s.core.Status.Info("app.hoverselcopied", utf8.RuneCountInString(text))
		s.SelectionCopied()
	}
}

// ---- images ----

// sendImage sends the image called blob.
func (s *Session) sendImage(blob string) {
	answer := func(data string) { s.tell(schema.ImageMsg{T: "image", Blob: blob, Data: data}) }
	v := s.core.BlobImage(blob)
	if v == nil || v.Img == nil {
		answer("")
		return
	}
	go func() { // a large image takes a while
		var b bytes.Buffer
		data := ""
		if png.Encode(&b, v.Img) == nil {
			data = base64.StdEncoding.EncodeToString(b.Bytes())
		}
		s.post(func() { answer(data) })
	}()
}
