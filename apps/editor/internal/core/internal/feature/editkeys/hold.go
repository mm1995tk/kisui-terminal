package editkeys

import (
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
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

// Hold is the scroll that goes on while a key is held.
type Hold struct {
	Buf  *buffer.Buffer // nil when not scrolling
	dir  int            // +1 down, -1 up
	ext  bool           // extend the selection (select mode)
	code rune           // the held key: 'd' or 'u'
	Keep bool           // Ctrl+Alt: scroll the view only, the cursor stays on its line
	Seq  int            // tells the current chain of NextLine from stale ones
}

// continues reports whether a key press is the held key itself (or its repeat),
// so the running scroll goes on. Ctrl+D and Ctrl+Alt+D share a code but are
// different scrolls.
func (h *Hold) continues(k keys.Key) bool {
	return h.Buf != nil && k.Code == h.code && k.Mod.Has(keys.ModCtrl) && k.Mod.Has(keys.ModAlt) == h.Keep
}

// Pressed ends the scroll when k is another key than the held one.
func (h *Hold) Pressed(k keys.Key) {
	if h.Buf != nil && !h.continues(k) {
		h.stop()
	}
}

// Released stops the scroll when the held letter is let go. The
// release of D or U ends it even if Ctrl was let go first.
func (h *Hold) Released(k keys.Key) {
	if h.Buf != nil && k.Code == h.code {
		h.stop()
	}
}

func (h *Hold) stop() {
	*h = Hold{Buf: nil, dir: 0, ext: false, code: 0, Keep: false, Seq: h.Seq}
}

// halfPage handles Ctrl+D (dir = 1) and Ctrl+U (dir = -1), and with Alt added
// (Ctrl+Alt+D / Ctrl+Alt+U) the same scroll that leaves the cursor on its line.
func (s *State) halfPage(dir int, k keys.Key, on Shown) []Outcome {
	ext, keep := s.Mode == Select, k.Mod.Has(keys.ModAlt)
	if !on.Releases { // one press, half a page
		return []Outcome{HalfPage{Dir: dir, Extend: ext, Keep: keep}}
	}
	h := &s.Hold
	if k.Repeat || h.continues(k) {
		return nil // already scrolling until the release
	}
	*h = Hold{Buf: on.Buf, dir: dir, ext: ext, code: k.Code, Keep: keep, Seq: h.Seq + 1}
	return h.Tick(h.Seq)
}

// Tick scrolls the next line of the scroll whose NextLine had seq.
func (h *Hold) Tick(seq int) []Outcome {
	if h.Buf == nil || seq != h.Seq {
		return nil
	}
	return []Outcome{ScrollLine{Buf: h.Buf, Dir: h.dir, Extend: h.ext, Keep: h.Keep}}
}

// Scrolled takes whether a ScrollLine moved the text: at the start or the end
// of the file the scroll stops.
func (h *Hold) Scrolled(moved bool) []Outcome {
	if !moved {
		h.stop()
		return nil
	}
	return []Outcome{NextLine{After: holdFrame, Seq: h.Seq}}
}
