package editkeys

import (
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// Ctrl+D / Ctrl+U move half a page. A jump makes it easy to lose the line one
// was reading, so:
//   - When the terminal reports key releases (kitty keyboard protocol), the
//     keys scroll like the mouse wheel: line by line while held, stopping as
//     soon as the key is let go.
//   - Otherwise the cursor jumps half a page and its line is put in the middle
//     of the screen, so the eye always looks at the same place.
//
// Ctrl+Alt+D / Ctrl+Alt+U scroll the same way, but only the view: the cursor
// stays on its line until the screen edge pushes it.
//
// How far the text can scroll, and the rows of it that are no lines of the
// file, only the rest of the editor knows: it does the scrolling (HalfPage,
// ScrollLine).

const holdFrame = 16 * time.Millisecond // one line per frame

// hold is the scroll that goes on while a key is held.
type hold struct {
	buf  *buffer.Buffer // nil when not scrolling
	dir  int            // +1 down, -1 up
	ext  bool           // extend the selection (select mode)
	code rune           // the held key: 'd' or 'u'
	keep bool           // Ctrl+Alt: scroll the view only, the cursor stays on its line
	seq  int            // tells the current chain of NextLine from stale ones
}

// continues reports whether a key press is the held key itself (or its repeat),
// so the running scroll goes on. Ctrl+D and Ctrl+Alt+D share a code but are
// different scrolls.
func (h *hold) continues(k keys.Key) bool {
	return h.buf != nil && k.Code == h.code && k.Mod.Has(keys.ModCtrl) && k.Mod.Has(keys.ModAlt) == h.keep
}

// Scrolling reports whether the text scrolls because a key is held.
func (s *State) Scrolling() bool { return s.hold.buf != nil }

// ScrollSeq is the Seq of the NextLine a held scroll waits for, for the tests that
// let its time pass.
func (s *State) ScrollSeq() int { return s.hold.seq }

// Pressed ends the scroll of a held key when k is another one.
func (s *State) Pressed(k keys.Key) {
	if s.Scrolling() && !s.hold.continues(k) {
		s.hold.stop()
	}
}

// Released stops the scroll when the held letter is let go. The
// release of D or U ends it even if Ctrl was let go first.
func (s *State) Released(k keys.Key) {
	if s.Scrolling() && k.Code == s.hold.code {
		s.hold.stop()
	}
}

func (h *hold) stop() {
	*h = hold{buf: nil, dir: 0, ext: false, code: 0, keep: false, seq: h.seq}
}

// halfPage handles Ctrl+D (dir = 1) and Ctrl+U (dir = -1), and with Alt added
// (Ctrl+Alt+D / Ctrl+Alt+U) the same scroll that leaves the cursor on its line.
func (s *State) halfPage(dir int, k keys.Key, on Shown) []Outcome {
	ext, keep := s.mode == Select, k.Mod.Has(keys.ModAlt)
	if !on.Releases { // one press, half a page
		return []Outcome{HalfPage{Dir: dir, Extend: ext, Keep: keep}}
	}
	h := &s.hold
	if k.Repeat || h.continues(k) {
		return nil // already scrolling until the release
	}
	*h = hold{buf: on.Buf, dir: dir, ext: ext, code: k.Code, keep: keep, seq: h.seq + 1}
	return s.Tick(h.seq)
}

// Tick scrolls the next line of the scroll whose NextLine had seq.
func (s *State) Tick(seq int) []Outcome {
	h := &s.hold
	if h.buf == nil || seq != h.seq {
		return nil
	}
	return []Outcome{ScrollLine{Buf: h.buf, Dir: h.dir, Extend: h.ext, Keep: h.keep}}
}

// Scrolled takes whether a ScrollLine moved the text: at the start or the end
// of the file the scroll stops.
func (s *State) Scrolled(moved bool) []Outcome {
	if !moved {
		s.hold.stop()
		return nil
	}
	return []Outcome{NextLine{After: holdFrame, Seq: s.hold.seq}}
}
