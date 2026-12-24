package lspui

import (
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/popup"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/style"
)

// SigHelp is the signature help popup and the count that tells a stale reply.
type SigHelp struct {
	popup *SignaturePopup
	seq   int // bumped on every request and close; stale replies are dropped
}

// SignaturePopup shows the parameters of the call the cursor is in, just above
// the cursor. It lives while the cursor stays on the row it was opened on.
type SignaturePopup struct {
	buf  *buffer.Buffer
	row  int
	Help *lspdata.SignatureHelp
}

// SignatureAsk is a request for the signature at a place.
type SignatureAsk struct {
	buf    *buffer.Buffer
	pos    buffer.Pos
	seq    int
	manual bool // the person asked for it: say so when there is nothing
}

// Pos is where the request was made.
func (q SignatureAsk) Pos() buffer.Pos { return q.pos }

// SignatureReply is what the server answered to Asked. Help is nil when there
// is no signature there.
type SignatureReply struct {
	Asked SignatureAsk
	Help  *lspdata.SignatureHelp
}

// Ask is a request for the signature at the cursor of b; the replies to the
// ones before are stale from now on. manual says that the person asked for it.
func (sh *SigHelp) Ask(b *buffer.Buffer, manual bool) SignatureAsk {
	sh.seq++
	return SignatureAsk{buf: b, pos: b.Cur, seq: sh.seq, manual: manual}
}

// Take opens the popup with the reply r, or closes it when there is no
// signature. b is the file shown (nil: none) and inserting whether text is
// being typed into it. A reply is dropped when a newer request was made, or
// when the cursor has left its row.
func (sh *SigHelp) Take(r SignatureReply, b *buffer.Buffer, inserting bool) []Outcome {
	q := r.Asked
	if b == nil || b != q.buf || q.seq != sh.seq || b.Cur.Row != q.pos.Row || !inserting && !q.manual {
		return nil
	}
	if r.Help == nil {
		sh.popup = nil
		if q.manual {
			return said(msg.T("sig.none"))
		}
		return nil
	}
	signaturePopup := SignaturePopup{buf: b, row: q.pos.Row, Help: r.Help}
	sh.popup = &signaturePopup
	return nil
}

// Open reports whether the popup is open. It may not belong to where the
// cursor is now (On).
func (sh *SigHelp) Open() bool { return sh.popup != nil }

// On reports whether the popup is open and still belongs to the row of the
// cursor in b.
func (sh *SigHelp) On(b *buffer.Buffer) bool {
	return sh.popup != nil && b != nil && b == sh.popup.buf && b.Cur.Row == sh.popup.row
}

// Close closes the popup and drops replies to requests still in flight.
func (sh *SigHelp) Close() {
	sh.popup = nil
	sh.seq++
}

// Overlay is the open popup as a popup.Overlay.
func (sh *SigHelp) Overlay() popup.Overlay { return sh.popup.Overlay() }

// Overlay is the popup as a popup.Overlay: one line, the signature with the
// active parameter in its own span, anchored at the cursor. It changes
// nothing. Drawing it as cells is drawSignature's work.
func (s *SignaturePopup) Overlay() popup.Overlay {
	pane := ""
	var at *buffer.Pos
	if s.buf != nil {
		cur := s.buf.Cur
		pane, at = s.buf.Path, &cur
	}
	h := s.Help
	rs := []rune(h.Label)
	pre, hi, post := rs, []rune(nil), []rune(nil)
	if h.ParamStart >= 0 && h.ParamEnd <= len(rs) && h.ParamStart < h.ParamEnd {
		pre, hi, post = rs[:h.ParamStart], rs[h.ParamStart:h.ParamEnd], rs[h.ParamEnd:]
	}
	var spans []style.Span
	for _, sp := range []style.Span{{
		Text:      string(pre),
		Style:     "",
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}, {
		Text:      string(hi),
		Style:     style.StylePaletteHi,
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}, {
		Text:      string(post),
		Style:     "",
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}} {
		if sp.Text != "" {
			spans = append(spans, sp)
		}
	}
	ln := style.Line{
		No:    0,
		Spans: spans,
	}
	return popup.Overlay{
		Kind:   popup.OverlaySignature,
		Lines:  []style.Line{ln},
		Pane:   pane,
		At:     at,
		Title:  msg.Msg{Key: "", Args: nil},
		Items:  nil,
		Active: 0,
		Field:  nil,
		View:   nil,
		Hint:   msg.Msg{Key: "", Args: nil},
	}
}
