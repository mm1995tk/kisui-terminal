package lspui

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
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
			return said(msg.T(dict.Dict.SignatureNone))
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

// Parts is the signature of the open popup, cut around the parameter that is
// being typed (all of it is before when there is none).
func (sh *SigHelp) Parts() (before, param, after string) {
	h := sh.popup.Help
	rs := []rune(h.Label)
	if h.ParamStart < 0 || h.ParamEnd > len(rs) || h.ParamStart >= h.ParamEnd {
		return h.Label, "", ""
	}
	return string(rs[:h.ParamStart]), string(rs[h.ParamStart:h.ParamEnd]), string(rs[h.ParamEnd:])
}
