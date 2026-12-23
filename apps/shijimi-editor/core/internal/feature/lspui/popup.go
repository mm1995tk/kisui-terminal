package lspui

import "github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"

// ScreenPt is a screen cell.
type ScreenPt struct{ X, Y int }

// WordSpan is the word under the pointer: columns [start, end) of one row. The
// zero value is no word.
type WordSpan struct{ Row, Start, End int }

// NewWordSpan is the word of line row from column start up to end.
func NewWordSpan(row, start, end int) WordSpan { return WordSpan{Row: row, Start: start, End: end} }

// HoverPopup is the hover popup of the language server: its text, where it
// hangs from, how it is scrolled, and the pointer that opens it.
type HoverPopup struct {
	Text   string
	Scroll int
	sec    hoverState  // the popup's diagnostics, current section and zoom
	At     *buffer.Pos // the character a mouse-triggered popup hangs from (a place in the file, not on the screen); nil = at the cursor
	Word   WordSpan    // word the pointer's pending or open hover belongs to
	Cell   ScreenPt    // last cell the pointer rested on without a button
	pos    buffer.Pos  // the character under that cell (posOK: there is one)
	posOK  bool
	Seq    int // bumped on every input; stale dwell timers and replies are dropped
}

// NewHoverPopup is a closed popup that the pointer has not rested on.
func NewHoverPopup() HoverPopup {
	return HoverPopup{
		Text:   "",
		Scroll: 0,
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
		At:    nil,
		Word:  WordSpan{Row: 0, Start: 0, End: 0},
		Cell:  ScreenPt{X: 0, Y: 0},
		pos:   buffer.Pos{Row: 0, Col: 0},
		posOK: false,
		Seq:   0,
	}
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
	hp.Text, hp.Scroll = text, 0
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
func (hp *HoverPopup) Open() bool { return hp.Text != "" }

// Close closes the hover popup.
func (hp *HoverPopup) Close() { hp.Text, hp.At = "", nil }

// Diagnostics is the diagnostics the open popup shows.
func (hp *HoverPopup) Diagnostics() []HoverDiag { return hp.sec.diags }

// Focus is the current section of the popup.
func (hp *HoverPopup) Focus() int { return hp.sec.focus }

// Copied is the section whose copy icon shows a copy, or -1.
func (hp *HoverPopup) Copied() int { return hp.sec.copied - 1 }

// Zoomed reports whether the popup is zoomed (z).
func (hp *HoverPopup) Zoomed() bool { return hp.sec.zoom }

// TakeFollow reports, once, that the focus moved to another section, so
// that the UI brings its heading into view.
func (hp *HoverPopup) TakeFollow() bool {
	f := hp.sec.follow
	hp.sec.follow = false
	return f
}

// NextSection moves the focus to the next section (Tab), after the last
// one to the first. The kind of section is remembered for the next popup.
func (hp *HoverPopup) NextSection() {
	kinds := HoverKinds(hp.Text, hp.sec.diags)
	if len(kinds) == 0 {
		return
	}
	hp.FocusSection((hp.sec.focus + 1) % len(kinds))
}

// FocusSection makes section i the current one.
func (hp *HoverPopup) FocusSection(i int) {
	kinds := HoverKinds(hp.Text, hp.sec.diags)
	if i < 0 || i >= len(kinds) {
		return
	}
	hp.sec.focus, hp.sec.copied, hp.sec.follow = i, 0, true
	hp.sec.pref, hp.sec.prefSet = kinds[i], true
}

// MarkCopied shows on the copy icon of section i that it was copied, and
// returns the number of this copy: the timer that puts the icon back passes
// it to CopiedFaded.
func (hp *HoverPopup) MarkCopied(i int) int {
	hp.sec.copiedSeq++
	hp.sec.copied = i + 1
	return hp.sec.copiedSeq
}

// CopiedFaded puts the copy icon of copy seq back when it is still the one
// shown.
func (hp *HoverPopup) CopiedFaded(seq int) {
	if seq == hp.sec.copiedSeq {
		hp.sec.copied = 0
	}
}

// ToggleZoom makes the popup bigger for a while (z), or back. The text
// wraps again in the new width, so the current section's heading is brought
// back into view when it went out.
func (hp *HoverPopup) ToggleZoom() { hp.sec.zoom, hp.sec.follow = !hp.sec.zoom, true }

// SetTop scrolls the hover popup to row n.
func (hp *HoverPopup) SetTop(n int) { hp.Scroll = n }

// ScrollBy scrolls the hover popup by d rows. How far it can go depends on
// the popup's size on the UI's screen, so the UI keeps the scroll inside the
// rows (HoverPopup.SetTop) when it fits the popup.
func (hp *HoverPopup) ScrollBy(d int) { hp.Scroll = max(0, hp.Scroll+d) }

// ByPointer reports whether the open hover popup was opened by the
// pointer (it hangs from the character under it, not from the cursor).
func (hp *HoverPopup) ByPointer() bool { return hp.At != nil }

// StaleMouse drops a mouse hover that is pending: the reply or the
// timer of the word the pointer rested on is for a place that is gone, and
// the word is forgotten so that resting on it again asks anew.
func (hp *HoverPopup) StaleMouse() {
	hp.Seq++
	hp.Word = WordSpan{Row: 0, Start: 0, End: 0}
}

// PointerMoved ends the pointer's hover: a pending one is stale, the word it
// belonged to and the cell it rested on are forgotten, and an open popup closes.
func (hp *HoverPopup) PointerMoved() {
	hp.StaleMouse()
	hp.Cell = ScreenPt{X: -1, Y: -1}
	hp.posOK = false
	hp.Close()
}

// RestedOn reports whether the pointer rested on the cell pt last time, and
// remembers pt as the cell it rests on.
func (hp *HoverPopup) RestedOn(pt ScreenPt) bool {
	if pt == hp.Cell {
		return true
	}
	hp.Cell = pt
	return false
}

// PointerPos is the character under the cell the pointer last rested on (ok:
// there is one).
func (hp *HoverPopup) PointerPos() (pos buffer.Pos, ok bool) { return hp.pos, hp.posOK }

// Rest is the pointer resting on a cell of the editor, over the character at
// pos (ok: there is one), whose word is word (ok: there is one). inBox says
// it is on the open hover popup. It leaves a popup that the pointer is
// reading or whose word it is still on; otherwise wait is true when the
// hover of the word is to be asked for after the pointer has rested a while,
// with seq the number the answer must still carry.
func (hp *HoverPopup) Rest(pos buffer.Pos, word WordSpan, ok, inBox bool) (seq int, wait bool) {
	hp.pos, hp.posOK = pos, ok
	if hp.Text != "" && inBox {
		return 0, false // reading it (the wheel scrolls it); whatever hides below is not asked about
	}
	if hp.Text != "" && hp.At != nil {
		// A pointer popup also stays while the pointer is on the word it describes.
		if ok && word == hp.Word {
			return 0, false
		}
		hp.Close()
	} else if ok && word == hp.Word {
		return 0, false // the timer for this word is already running
	}
	hp.StaleMouse()
	if !ok {
		return 0, false
	}
	hp.Word = word
	return hp.Seq, true
}
