package lspui

import (
	"slices"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// hoverDelay is how long the pointer must rest on a word before its hover shows.
const hoverDelay = 500 * time.Millisecond

// WordSpan is the word under the pointer: columns [start, end) of one row. The
// zero value is no word.
type WordSpan struct{ Row, Start, End int }

// NewWordSpan is the word of line row from column start up to end.
func NewWordSpan(row, start, end int) WordSpan { return WordSpan{Row: row, Start: start, End: end} }

// ScreenPt is a screen cell.
type ScreenPt struct{ X, Y int }

// HoverPopup is the hover popup of the language server: its text, where it
// hangs from, how it is scrolled, and the pointer that opens it.
type HoverPopup struct {
	text   string
	scroll int
	sec    hoverState  // the popup's diagnostics, current section and zoom
	at     *buffer.Pos // the character a mouse-triggered popup hangs from (a place in the file, not on the screen); nil = at the cursor
	word   WordSpan    // word the pointer's pending or open hover belongs to
	cell   ScreenPt    // last cell the pointer rested on without a button
	pos    buffer.Pos  // the character under that cell (posOK: there is one)
	posOK  bool
	seq    int // bumped on every input; stale dwell timers and replies are dropped
	laid   laidHover
	sel    hoverSel
}

// newHoverPopup is a closed popup that the pointer has not rested on.
func newHoverPopup() HoverPopup {
	return HoverPopup{
		text:   "",
		scroll: 0,
		sec: hoverState{
			diags:     nil,
			focus:     0,
			pref:      0,
			prefSet:   false,
			copied:    0,
			copiedSeq: 0,
			zoom:      false,
			follow:    false,
		},
		at:    nil,
		word:  WordSpan{Row: 0, Start: 0, End: 0},
		cell:  ScreenPt{X: 0, Y: 0},
		pos:   buffer.Pos{Row: 0, Col: 0},
		posOK: false,
		seq:   0,
		laid: laidHover{
			text: "", diags: nil, boxW: 0, boxH: 0, fill: false, gen: 0,
			v:  HoverView{lines: nil, secs: nil, secRow: nil, fill: false, Width: 0, Height: 0},
			ok: false,
		},
		sel: noHoverSel(),
	}
}

// laidHover is the last layout of the popup and what it was made of. Laying out
// is slow for a long hover (gopls sends hundreds of lines for a large struct,
// each one highlighted and wrapped), and every frame and mouse event asks for
// the layout. The code's styles come from the theme, so a new theme (gen) lays
// it out again.
type laidHover struct {
	text       string
	diags      []HoverDiag
	boxW, boxH int
	fill       bool
	gen        int
	v          HoverView
	ok         bool
}

// View is the open popup laid out in a box of at most boxW x boxH cells, or, when
// it is zoomed, of just that size (NewHoverView).
func (hp *HoverPopup) View(boxW, boxH int) HoverView {
	l, diags, fill, gen := &hp.laid, hp.sec.diags, hp.sec.zoom, theme.Gen()
	if !l.ok || l.text != hp.text || !slices.Equal(l.diags, diags) || l.boxW != boxW || l.boxH != boxH || l.fill != fill || l.gen != gen {
		*l = laidHover{
			text: hp.text, diags: diags, boxW: boxW, boxH: boxH, fill: fill, gen: gen,
			v: NewHoverView(hp.text, diags, boxW, boxH, fill), ok: true,
		}
	}
	return l.v
}

// hoverState is what the hover popup keeps besides its text: the diagnostics
// at its place, the section the keys act on, and whether it is zoomed.
type hoverState struct {
	diags     []HoverDiag
	focus     int       // the current section (Tab moves it, y copies it)
	pref      HoverKind // the kind of section last chosen with Tab: a new popup starts there
	prefSet   bool
	copied    int // the section just copied + 1 (0: none); its icon shows it for a moment
	copiedSeq int // bumped on every copy; the timer of an older one is dropped
	zoom      bool
	follow    bool // the focus moved: the UI scrolls its heading into view
}

// diagOnlyHover is the hover text of a popup that shows only diagnostics (the
// server had nothing to say there). It is blank, so it makes no section.
const diagOnlyHover = " "

// Show opens the popup with text and the diagnostics at its place. It
// starts on the kind of section chosen last, when it has one.
func (hp *HoverPopup) Show(text string, diags []HoverDiag) {
	if isBlankText(text) {
		text = diagOnlyHover
	}
	hp.text, hp.scroll = text, 0
	pref, prefSet := hp.sec.pref, hp.sec.prefSet
	hp.sec = hoverState{
		diags:     diags,
		pref:      pref,
		prefSet:   prefSet,
		focus:     0,
		copied:    0,
		copiedSeq: 0,
		zoom:      false,
		follow:    false,
	}
	if prefSet {
		for i, k := range HoverKinds(text, diags) {
			if k == pref {
				hp.sec.focus, hp.sec.follow = i, i > 0 // bring its heading into view
				break
			}
		}
	}
}

func isBlankText(s string) bool {
	for _, r := range s {
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			return false
		}
	}
	return true
}

// Open reports whether a hover popup is open.
func (hp *HoverPopup) Open() bool { return hp.text != "" }

// Scroll is the row at the top of the popup.
func (hp *HoverPopup) Scroll() int { return hp.scroll }

// Close closes the hover popup.
func (hp *HoverPopup) Close() { hp.text, hp.at = "", nil }

// Diagnostics is the diagnostics the open popup shows.
func (hp *HoverPopup) Diagnostics() []HoverDiag { return hp.sec.diags }

// Focus is the current section of the popup.
func (hp *HoverPopup) Focus() int { return hp.sec.focus }

// Copied is the section whose copy icon shows a copy, or -1.
func (hp *HoverPopup) Copied() int { return hp.sec.copied - 1 }

// Zoomed reports whether the popup is zoomed (z).
func (hp *HoverPopup) Zoomed() bool { return hp.sec.zoom }

// takeFollow reports, once, that the focus moved to another section, so
// that its heading is brought into view.
func (hp *HoverPopup) takeFollow() bool {
	f := hp.sec.follow
	hp.sec.follow = false
	return f
}

// NextSection moves the focus to the next section (Tab), after the last
// one to the first. The kind of section is remembered for the next popup.
func (hp *HoverPopup) NextSection() {
	kinds := HoverKinds(hp.text, hp.sec.diags)
	if len(kinds) == 0 {
		return
	}
	hp.FocusSection((hp.sec.focus + 1) % len(kinds))
}

// FocusSection makes section i the current one.
func (hp *HoverPopup) FocusSection(i int) {
	kinds := HoverKinds(hp.text, hp.sec.diags)
	if i < 0 || i >= len(kinds) {
		return
	}
	hp.sec.focus, hp.sec.copied, hp.sec.follow = i, 0, true
	hp.sec.pref, hp.sec.prefSet = kinds[i], true
}

// Copy copies section i (y copies the current one, the copy icon of a heading
// its section): the diagnostic's message, the signature's code or the doc's
// text. The icon of the section shows the copy until CopiedFaded. ok is false
// when there is nothing to copy.
func (hp *HoverPopup) Copy(i int) (c Copied, ok bool) {
	text := HoverSectionText(hp.text, hp.sec.diags, i)
	if text == "" {
		return c, false
	}
	hp.sec.copiedSeq++
	hp.sec.copied = i + 1
	return Copied{Text: text, seq: hp.sec.copiedSeq}, true
}

// CopiedFaded puts the copy icon of the copy c back when it is still the one
// shown.
func (hp *HoverPopup) CopiedFaded(c Copied) {
	if c.seq == hp.sec.copiedSeq {
		hp.sec.copied = 0
	}
}

// ToggleZoom makes the popup bigger for a while (z), or back. The text
// wraps again in the new width, so the current section's heading is brought
// back into view when it went out.
func (hp *HoverPopup) ToggleZoom() { hp.sec.zoom, hp.sec.follow = !hp.sec.zoom, true }

// Fit scrolls the popup, laid out as v, so that a section just moved to has its
// heading in view, and keeps the scroll inside the rows.
func (hp *HoverPopup) Fit(v HoverView) {
	if hp.takeFollow() {
		if r := v.SectionRow(hp.sec.focus); r < hp.scroll || r >= hp.scroll+v.Height {
			hp.scroll = r
		}
	}
	hp.scroll = clamp(hp.scroll, 0, v.MaxScroll())
}

// ScrollBy scrolls the hover popup by d rows. How far it can go depends on the
// room the popup has, so the scroll is kept inside the rows when the popup is
// fitted to it (Fit).
func (hp *HoverPopup) ScrollBy(d int) { hp.scroll = max(0, hp.scroll+d) }

// Key handles a key while the popup is open. handled is false when the key goes on
// to what is under the popup, which a key that is none of its own closes.
func (hp *HoverPopup) Key(key string) (outs []Outcome, handled bool) {
	if !hp.Open() {
		return nil, false
	}
	switch key {
	case "ctrl+d", "pgdown":
		hp.ScrollBy(5)
	case "ctrl+u", "pgup":
		hp.ScrollBy(-5)
	case "y":
		if c, ok := hp.Copy(hp.sec.focus); ok {
			outs = []Outcome{c}
		}
		return outs, true
	case "tab":
		hp.NextSection()
	case "z":
		hp.ToggleZoom()
	default:
		hp.Close()
		return nil, key == "esc"
	}
	return nil, true
}

// ByPointer reports whether the open hover popup was opened by the
// pointer (it hangs from the character under it, not from the cursor).
func (hp *HoverPopup) ByPointer() bool { return hp.at != nil }

// StaleMouse drops a mouse hover that is pending: the reply or the
// timer of the word the pointer rested on is for a place that is gone, and
// the word is forgotten so that resting on it again asks anew.
func (hp *HoverPopup) StaleMouse() {
	hp.seq++
	hp.word = WordSpan{Row: 0, Start: 0, End: 0}
}

// PointerMoved ends the pointer's hover: a pending one is stale, the word it
// belonged to and the cell it rested on are forgotten, and an open popup closes.
func (hp *HoverPopup) PointerMoved() {
	hp.StaleMouse()
	hp.cell = ScreenPt{X: -1, Y: -1}
	hp.posOK = false
	hp.Close()
}

// RestedOn reports whether the pointer rested on the cell pt last time, and
// remembers pt as the cell it rests on.
func (hp *HoverPopup) RestedOn(pt ScreenPt) bool {
	if pt == hp.cell {
		return true
	}
	hp.cell = pt
	return false
}

// Rest is the pointer resting on a cell of the editor, over the character at
// pos (ok: there is one), whose word is word (ok: there is one). inBox says
// it is on the open hover popup. It leaves a popup that the pointer is
// reading or whose word it is still on; otherwise the hover of the word is to
// be asked for after the pointer has rested a while: wait is true, and d is that wait.
func (hp *HoverPopup) Rest(pos buffer.Pos, word WordSpan, ok, inBox bool) (d Dwell, wait bool) {
	hp.pos, hp.posOK = pos, ok
	if hp.text != "" && inBox {
		return d, false // reading it (the wheel scrolls it); whatever hides below is not asked about
	}
	if hp.text != "" && hp.at != nil {
		// A pointer popup also stays while the pointer is on the word it describes.
		if ok && word == hp.word {
			return d, false
		}
		hp.Close()
	} else if ok && word == hp.word {
		return d, false // the timer for this word is already running
	}
	hp.StaleMouse()
	if !ok {
		return d, false
	}
	hp.word = word
	return Dwell{After: hoverDelay, Seq: hp.seq}, true
}

// MouseHover is the word under a resting pointer that a language server is
// asked about.
type MouseHover struct {
	Buf  *buffer.Buffer // the file it is in
	Seq  int            // HoverPopup.Seq when it was asked
	pos  buffer.Pos
	word WordSpan
}

// Pos is the character under the pointer.
func (m MouseHover) Pos() buffer.Pos { return m.pos }

// Dwelt is called when the wait of a Dwell is over. It gives what to ask the
// server about in b, the file shown (nil: none). ok is false when the pointer
// has moved since, or is not on text.
func (hp *HoverPopup) Dwelt(seq int, b *buffer.Buffer) (asked MouseHover, ok bool) {
	pos := hp.pos
	if seq != hp.seq || b == nil || !hp.posOK || pos.Row < 0 || pos.Row >= len(b.Lines) || pos.Col < 0 || pos.Col >= len(b.Lines[pos.Row]) {
		return MouseHover{Buf: nil, Seq: 0, pos: buffer.Pos{Row: 0, Col: 0}, word: WordSpan{Row: 0, Start: 0, End: 0}}, false
	}
	s, e := buffer.WordRange(b.Lines[pos.Row], pos.Col)
	return MouseHover{Buf: b, Seq: seq, pos: pos, word: NewWordSpan(pos.Row, s, e)}, true
}

// CursorHover is the place of the cursor that a language server is asked about
// (K).
type CursorHover struct {
	buf     *buffer.Buffer // nil: no file was shown
	version int            // Buffer.Version when it was asked
	pos     buffer.Pos
}

// AtCursor is the place of the cursor in b, the file shown (nil: none).
func AtCursor(b *buffer.Buffer) CursorHover {
	if b == nil {
		return CursorHover{buf: nil, version: 0, pos: buffer.Pos{Row: 0, Col: 0}}
	}
	return CursorHover{buf: b, version: b.Version, pos: b.Cur}
}

// Pos is the character under the cursor.
func (c CursorHover) Pos() buffer.Pos { return c.pos }

// HoverReply is the language server's hover text.
type HoverReply struct {
	Text   string
	Mouse  *MouseHover // set when the pointer, not the cursor, asked for it
	Cursor CursorHover // where the cursor was when it asked (Mouse is nil)
}

// Take opens the popup with the reply r and the diagnostics of ds that cover
// its place. b is the file shown (nil: none) and ds its diagnostics. A reply
// for a place that the pointer or the cursor that asked has left is dropped.
func (hp *HoverPopup) Take(r HoverReply, b *buffer.Buffer, ds []lspdata.Diagnostic) []Outcome {
	blank := strings.TrimSpace(r.Text) == ""
	if m := r.Mouse; m != nil {
		if m.Seq != hp.seq || b == nil || m.Buf != b {
			return nil
		}
		diags := hoverDiags(b, m.pos, ds)
		if blank && len(diags) == 0 {
			return nil
		}
		hp.Show(r.Text, diags)
		hp.at, hp.word = &m.pos, m.word
		return nil
	}
	if r.Cursor != AtCursor(b) {
		return nil
	}
	var diags []HoverDiag
	if b != nil {
		diags = hoverDiags(b, b.Cur, ds)
	}
	if blank && len(diags) == 0 {
		return said(msg.T(dict.Dict.NoHover))
	}
	hp.Show(r.Text, diags)
	hp.at = nil
	return nil
}

// hoverDiags is the diagnostics of ds, those of b, that cover pos, for the
// popup.
func hoverDiags(b *buffer.Buffer, pos buffer.Pos, ds []lspdata.Diagnostic) []HoverDiag {
	if pos.Row < 0 || pos.Row >= len(b.Lines) {
		return nil
	}
	p := lspdata.PosOf(b, pos)
	var out []HoverDiag
	for _, d := range ds {
		if !covers(d.Range, p) {
			continue
		}
		label := d.Source
		if c := d.CodeString(); c != "" && c != d.Source {
			if label == "" {
				label = c
			} else {
				label += "(" + c + ")"
			}
		}
		href := ""
		if d.CodeDescription != nil {
			href = d.CodeDescription.Href
		}
		out = append(out, HoverDiag{
			Severity: d.Severity,
			Message:  d.Message,
			Label:    label,
			Href:     href,
		})
	}
	return out
}
