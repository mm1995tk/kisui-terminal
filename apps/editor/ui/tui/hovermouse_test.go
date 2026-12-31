package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mouse"
)

func move(a *App, x, y int) tea.Cmd {
	return a.effectCmd(a.HandleMouse(a.locate(x, y, mouse.Event{
		Action: mouse.Motion,
		Button: mouse.None,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))...)
}

func TestMouseHoverDwellKeepsCursor(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond\n")
	l := a.layout()
	b := a.core.Facts().Cur.Text().Buf
	x := l.rightX + core.GutterWidth(b) + 7 // on "o" of world
	if cmd := move(a, x, l.editY); cmd == nil {
		t.Fatal("moving onto text should start the dwell timer")
	}
	if b.Cur.Row != 0 || b.Cur.Col != 0 {
		t.Fatalf("cursor moved to %v", b.Cur)
	}
	if r := a.resting(l, x, l.editY); !r.OnText || r.Row != 0 || r.Col != 7 {
		t.Fatalf("resting at %+v", r)
	}
	if cmd := move(a, x, l.editY); cmd != nil {
		t.Fatal("staying in the same cell must not restart the timer")
	}
	// Past the end of a line is not a word.
	if cmd := move(a, x+20, l.editY); cmd != nil {
		t.Fatal("empty space after the line should not hover")
	}
}

func TestMouseHoverStaleDwellIgnored(t *testing.T) {
	a := newTestApp(t, "hello world\n")
	l := a.layout()
	gw := core.GutterWidth(a.core.Facts().Cur.Text().Buf)
	move(a, l.rightX+gw+1, l.editY)
	seq := *coretest.HoverParts(inside(a).LspUI).Seq
	move(a, l.rightX+gw+3, l.editY)
	if cmd := a.core.TextPointer().Dwell(core.HoverDwell{Seq: seq}); cmd != nil {
		t.Fatal("a timer from an earlier cell must be dropped")
	}
}

func TestMouseHoverPopupStaysOnPointerAndCloses(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond\n")
	l := a.layout()
	gw := core.GutterWidth(a.core.Facts().Cur.Text().Buf)
	x, y := l.rightX+gw+2, l.editY
	move(a, x, y)
	*coretest.HoverParts(inside(a).LspUI).Text, *coretest.HoverParts(inside(a).LspUI).Scroll = "text", 0
	pos := core.Pos{Row: y - l.editY, Col: x - l.rightX - core.GutterWidth(a.core.Facts().Cur.Text().Buf)}
	*coretest.HoverParts(inside(a).LspUI).At = &pos
	*coretest.HoverParts(inside(a).LspUI).Word = core.WordSpan{Row: 0, Start: 0, End: 5}
	move(a, x, y+1) // onto the popup below the word
	if !inside(a).LspUI.Hover().Open() {
		t.Fatal("popup closed while the pointer is on it")
	}
	move(a, l.rightX+gw+30, y+10) // away
	if inside(a).LspUI.Hover().Open() || inside(a).LspUI.Hover().ByPointer() {
		t.Fatal("popup should close when the pointer leaves")
	}
}

func TestMouseHoverReplyDroppedWhenStale(t *testing.T) {
	a := newTestApp(t, "hello world\n")
	tb := a.core.Facts().Cur.Tab
	seq := *coretest.HoverParts(inside(a).LspUI).Seq
	*coretest.HoverParts(inside(a).LspUI).Seq++
	a.Update(coretest.HoveredAt("x", tb.Buf, seq))
	if inside(a).LspUI.Hover().Open() {
		t.Fatal("reply for an old pointer position was shown")
	}
	seq = *coretest.HoverParts(inside(a).LspUI).Seq
	a.Update(coretest.HoveredAt("x", tb.Buf, seq))
	if *coretest.HoverParts(inside(a).LspUI).Text != "x" || !inside(a).LspUI.Hover().ByPointer() {
		t.Fatal("current reply should show at the pointer")
	}
}

func TestMouseHoverDisabled(t *testing.T) {
	a := newTestApp(t, "hello world\n")
	inside(a).Cfg.Editor.MouseHover = false
	l := a.layout()
	if cmd := move(a, l.rightX+core.GutterWidth(a.core.Facts().Cur.Text().Buf)+1, l.editY); cmd != nil {
		t.Fatal("disabled: no timer")
	}
}

func wheelDown(a *App, x, y int) {
	a.HandleMouse(a.locate(x, y, mouse.Event{
		Action: mouse.Press,
		Button: mouse.WheelDown,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
}

func TestMouseHoverWheelOutsidePopupScrollsBuffer(t *testing.T) {
	lines := ""
	for range 60 {
		lines += "hello world\n"
	}
	a := newTestApp(t, lines)
	l := a.layout()
	b := a.core.Facts().Cur.Text().Buf
	x, y := l.rightX+core.GutterWidth(b)+2, l.editY
	pos := core.Pos{Row: y - l.editY, Col: x - l.rightX - core.GutterWidth(a.core.Facts().Cur.Text().Buf)}
	*coretest.HoverParts(inside(a).LspUI).Text, *coretest.HoverParts(inside(a).LspUI).At = "text", &pos
	*coretest.HoverParts(inside(a).LspUI).Word = core.WordSpan{Row: 0, Start: 0, End: 5}
	wheelDown(a, x, y) // on the word, outside the popup below it
	if inside(a).LspUI.Hover().Open() || inside(a).LspUI.Hover().ByPointer() {
		t.Fatal("popup should close when the wheel turns outside it")
	}
	if b.ScrollRow == 0 {
		t.Fatal("the wheel outside the popup should scroll the buffer")
	}
}

func TestMouseHoverWheelOnPopupScrollsPopup(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond\n")
	l := a.layout()
	b := a.core.Facts().Cur.Text().Buf
	x, y := l.rightX+core.GutterWidth(b)+2, l.editY
	long := ""
	for i := range 40 {
		long += "line " + string(rune('a'+i%26)) + "\n\n"
	}
	pos := core.Pos{Row: y - l.editY, Col: x - l.rightX - core.GutterWidth(a.core.Facts().Cur.Text().Buf)}
	*coretest.HoverParts(inside(a).LspUI).Text, *coretest.HoverParts(inside(a).LspUI).At = long, &pos
	wheelDown(a, x, y+1) // on the popup
	if !inside(a).LspUI.Hover().Open() || *coretest.HoverParts(inside(a).LspUI).Scroll == 0 {
		t.Fatalf("wheel on the popup should scroll it: text=%v scroll=%d", inside(a).LspUI.Hover().Open(), *coretest.HoverParts(inside(a).LspUI).Scroll)
	}
	if b.ScrollRow != 0 {
		t.Fatal("buffer must not scroll while the popup takes the wheel")
	}
}

func TestMouseHoverStaysAcrossWordAndClosesOutside(t *testing.T) {
	a := newTestApp(t, "hello world\n")
	l := a.layout()
	gw := core.GutterWidth(a.core.Facts().Cur.Text().Buf)
	x, y := l.rightX+gw+1, l.editY
	inside(a).Regions.SetFocus(core.FocusEditor)
	cmd := move(a, x, y)
	if cmd == nil {
		t.Fatal("entering a word should start the timer")
	}
	seq := *coretest.HoverParts(inside(a).LspUI).Seq
	if cmd := move(a, x+2, y); cmd != nil || *coretest.HoverParts(inside(a).LspUI).Seq != seq {
		t.Fatal("moving inside the same word must not restart the timer")
	}
	pos := core.Pos{Row: y - l.editY, Col: x + 2 - l.rightX - core.GutterWidth(a.core.Facts().Cur.Text().Buf)}
	*coretest.HoverParts(inside(a).LspUI).Text, *coretest.HoverParts(inside(a).LspUI).At = "text", &pos
	move(a, x+3, y) // "hello" is columns 0-4; still inside
	if !inside(a).LspUI.Hover().Open() {
		t.Fatal("popup closed while moving within the word")
	}
	move(a, l.rightX+gw+7, y) // "world"
	if inside(a).LspUI.Hover().Open() {
		t.Fatal("popup should close on another word")
	}
}

func TestMouseHoverNeedsEditorFocus(t *testing.T) {
	for _, f := range []core.Focus{core.FocusExplorer, core.FocusTerminal} {
		a := newTestApp(t, "hello world\n")
		inside(a).Regions.SetFocus(f)
		l := a.layout()
		if cmd := move(a, l.rightX+core.GutterWidth(a.core.Facts().Cur.Text().Buf)+1, l.editY); cmd != nil {
			t.Fatalf("focus %v: timer started", f)
		}
		*coretest.HoverParts(inside(a).LspUI).Cell = core.ScreenPt{X: l.rightX + core.GutterWidth(a.core.Facts().Cur.Text().Buf) + 1, Y: l.editY}
		if cmd := a.core.TextPointer().Dwell(core.HoverDwell{Seq: *coretest.HoverParts(inside(a).LspUI).Seq}); cmd != nil {
			t.Fatalf("focus %v: dwell sent a request", f)
		}
	}
}

func TestMouseHoverPopupDoesNotTakeKeys(t *testing.T) {
	a := newTestApp(t, "hello world\n")
	inside(a).Regions.SetFocus(core.FocusEditor)
	pos := core.Pos{Col: 2, Row: 0}
	*coretest.HoverParts(inside(a).LspUI).Text, *coretest.HoverParts(inside(a).LspUI).At = "text", &pos
	*coretest.HoverParts(inside(a).LspUI).Scroll = 0
	a.core.HandleKey(textKey(string('y')))
	if inside(a).LspUI.Hover().Open() || inside(a).LspUI.Hover().ByPointer() {
		t.Fatal("a pointer popup should close on any key")
	}
	if inside(a).EditKeys.Register() == "text" {
		t.Fatal("y must not copy the pointer popup")
	}
	// A popup opened from the keyboard keeps its key handling.
	*coretest.HoverParts(inside(a).LspUI).Text, *coretest.HoverParts(inside(a).LspUI).At = "text", nil
	a.core.HandleKey(textKey(string('y')))
	if !inside(a).LspUI.Hover().Open() {
		t.Fatal("keyboard popup should still handle y (copy), staying open")
	}
}

func TestMouseHoverKeptAfterWheelOnPopup(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond line\n")
	inside(a).Regions.SetFocus(core.FocusEditor)
	l := a.layout()
	gw := core.GutterWidth(a.core.Facts().Cur.Text().Buf)
	x, y := l.rightX+gw+1, l.editY
	long := ""
	for range 40 {
		long += "line\n\n"
	}
	pos := core.Pos{Row: y - l.editY, Col: x - l.rightX - core.GutterWidth(a.core.Facts().Cur.Text().Buf)}
	*coretest.HoverParts(inside(a).LspUI).Text, *coretest.HoverParts(inside(a).LspUI).At = long, &pos
	*coretest.HoverParts(inside(a).LspUI).Word = core.WordSpan{Row: 0, Start: 0, End: 5}
	*coretest.HoverParts(inside(a).LspUI).Cell = core.ScreenPt{X: x, Y: y}
	wheelDown(a, x, y+1) // on the popup
	if !inside(a).LspUI.Hover().Open() || *coretest.HoverParts(inside(a).LspUI).Word != (core.WordSpan{Row: 0, Start: 0, End: 5}) {
		t.Fatal("wheel on the popup must keep the popup and its word")
	}
	if cmd := move(a, x+2, y); cmd != nil || !inside(a).LspUI.Hover().Open() {
		t.Fatal("back on the word after scrolling: the popup must stay and no timer start")
	}
}

func TestMouseHoverOverKeyboardPopupAsksNothing(t *testing.T) {
	a := newTestApp(t, "hello world\nsecond line\nthird\n")
	inside(a).Regions.SetFocus(core.FocusEditor)
	*coretest.HoverParts(inside(a).LspUI).Text, *coretest.HoverParts(inside(a).LspUI).At = "text", nil // opened with Space k
	b := boxOf(t, a, core.PopupHover)
	if cmd := move(a, b.X+2, b.Y+1); cmd != nil {
		t.Fatal("the pointer on a keyboard popup must not start a hover for the text below")
	}
	if *coretest.HoverParts(inside(a).LspUI).Word != (core.WordSpan{Row: 0, Start: 0, End: 0}) || *coretest.HoverParts(inside(a).LspUI).Text != "text" {
		t.Fatal("popup replaced or word armed")
	}
}

func TestMouseHoverBlockedByKeyOwners(t *testing.T) {
	for name, set := range map[string]func(*App){
		"cmdline": func(a *App) { inside(a).Cmd.Open("#", "") },
		"resize":  func(a *App) { a.areas.resizeMode = true; a.pushLayout() },
		"palette": func(a *App) { inside(a).Pal.Show(*inside(a).Root, "") },
	} {
		a := newTestApp(t, "hello world\n")
		inside(a).Regions.SetFocus(core.FocusEditor)
		set(a)
		l := a.layout()
		x, y := l.rightX+core.GutterWidth(a.core.Facts().Cur.Text().Buf)+1, l.editY
		if cmd := move(a, x, y); cmd != nil {
			t.Fatalf("%s: timer started", name)
		}
		*coretest.HoverParts(inside(a).LspUI).Cell = core.ScreenPt{X: x, Y: y}
		if cmd := a.core.TextPointer().Dwell(core.HoverDwell{Seq: *coretest.HoverParts(inside(a).LspUI).Seq}); cmd != nil {
			t.Fatalf("%s: dwell sent a request", name)
		}
	}
}

func TestMouseHoverClosedByKeyInCommandLine(t *testing.T) {
	a := newTestApp(t, "hello world\n")
	inside(a).Regions.SetFocus(core.FocusEditor)
	inside(a).Cmd.Open("#", "")
	pos := core.Pos{Col: 2, Row: 0}
	*coretest.HoverParts(inside(a).LspUI).Text, *coretest.HoverParts(inside(a).LspUI).At = "text", &pos
	a.core.HandleKey(textKey(string('w')))
	if inside(a).LspUI.Hover().Open() || inside(a).LspUI.Hover().ByPointer() {
		t.Fatal("the pointer popup should close on a key typed in the command line")
	}
	if !inside(a).Cmd.IsOpen() {
		t.Fatal("the command line must stay open")
	}
}
