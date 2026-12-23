package core

import (
	"context"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/popup"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/lspui"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/lsp"
)

// SigHelp is the signature help popup and the count that tells a stale reply.
type SigHelp struct {
	popup *SignaturePopup
	seq   int // bumped on every request and close; stale replies are dropped
}

// SignaturePopup shows the parameters of the call the cursor is in, just above
// the cursor. It lives while the cursor stays on the row it was opened on.
type SignaturePopup struct {
	tab  *Tab
	row  int
	Help *lspdata.SignatureHelp
}

type signatureMsg struct {
	tab    *Tab
	pos    buffer.Pos // where the request was made
	seq    int        // a.sigSeq at the time; a closed popup bumps it
	manual bool       // asked for with :signature; say so when there is nothing
	help   *lspdata.SignatureHelp
}

// signatureHelp asks the server for the signature at the cursor. Typing must
// not report a missing or starting server; only an explicit request does.
func (a *Core) signatureHelp(manual bool) []Effect {
	t := a.CurText()
	if t == nil {
		return nil
	}
	pos, seq := t.Buf.Cur, a.Sig.seq+1
	a.Sig.seq = seq
	lp := lspdata.PosOf(t.Buf, pos)
	req := func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		h, err := c.SignatureHelp(ctx, t.Buf.Path, lp)
		if err != nil {
			if !manual {
				return nil
			}
			return lspErrMsg{err: err}
		}
		return signatureMsg{tab: t, pos: pos, seq: seq, manual: manual, help: h}
	}
	if manual {
		return a.lspRequest("signatureHelpProvider", req)
	}
	c := a.Lsp.client(t, "signatureHelpProvider")
	if c == nil {
		return nil
	}
	a.SyncLSP()
	return a.lspReq(func(ctx context.Context) Event { return req(ctx, c, t) })
}

func (a *Core) showSignature(m signatureMsg) {
	t := a.CurText()
	if t == nil || t != m.tab || m.seq != a.Sig.seq || t.Buf.Cur.Row != m.pos.Row || a.Helix.Mode != ModeInsert && !m.manual {
		return
	}
	if m.help == nil {
		a.Sig.popup = nil
		if m.manual {
			a.Status.InfoText(msg.T("sig.none"))
		}
		return
	}
	signaturePopup := SignaturePopup{tab: t, row: m.pos.Row, Help: m.help}
	a.Sig.popup = &signaturePopup
}

// signatureTyped keeps the popup in step with a typed rune: ")" closes it, a
// trigger character (re)opens it.
func (a *Core) signatureTyped(t *Tab, r rune) []Effect {
	if r == ')' {
		a.Sig.close()
		return nil
	}
	cs, _ := a.Lsp.clientsFor(t)
	for _, c := range cs {
		if c.IsSignatureTrigger(r) {
			return a.signatureHelp(false)
		}
	}
	return nil
}

// Overlay is the popup as a popup.Overlay: one line, the signature with the
// active parameter in its own span, anchored at the cursor. It changes
// nothing. Drawing it as cells is drawSignature's work.
func (s *SignaturePopup) Overlay() popup.Overlay {
	pane := ""
	var at *buffer.Pos
	if s.tab != nil {
		cur := s.tab.Buf.Cur
		pane, at = s.tab.Path(), &cur
	}
	return lspui.SignatureOverlay(s.Help, pane, at)
}

// sigVisible reports whether the popup still belongs to the cursor's row.
func (a *Core) sigVisible() bool {
	t := a.CurText()
	return a.Sig.popup != nil && t == a.Sig.popup.tab && !a.FullPreview(t) && t.Buf.Cur.Row == a.Sig.popup.row
}

// close hides the popup and drops replies to requests still in flight.
func (sh *SigHelp) close() {
	sh.popup = nil
	sh.seq++
}
