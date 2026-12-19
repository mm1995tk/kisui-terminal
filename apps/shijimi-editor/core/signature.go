package core

import (
	"context"

	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/lsp"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// sigHelp is the signature help popup and the count that tells a stale reply.
type sigHelp struct {
	popup *SignaturePopup
	seq   int // bumped on every request and close; stale replies are dropped
}

// SignaturePopup shows the parameters of the call the cursor is in, just above
// the cursor. It lives while the cursor stays on the row it was opened on.
type SignaturePopup struct {
	tab  *Tab
	row  int
	Help *lsp.SignatureHelp
}

type signatureMsg struct {
	tab    *Tab
	pos    buffer.Pos // where the request was made
	seq    int        // a.sigSeq at the time; a closed popup bumps it
	manual bool       // asked for with :signature; say so when there is nothing
	help   *lsp.SignatureHelp
}

// signatureHelp asks the server for the signature at the cursor. Typing must
// not report a missing or starting server; only an explicit request does.
func (a *Core) signatureHelp(manual bool) []Effect {
	t := a.CurText()
	if t == nil {
		return nil
	}
	pos, seq := t.Buf.Cur, a.sig.seq+1
	a.sig.seq = seq
	lp := lspPos(t.Buf, pos)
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
	if t == nil || t != m.tab || m.seq != a.sig.seq || t.Buf.Cur.Row != m.pos.Row || a.Helix.Mode != ModeInsert && !m.manual {
		return
	}
	if m.help == nil {
		a.sig.popup = nil
		if m.manual {
			a.InfoText(msg.T("sig.none"))
		}
		return
	}
	signaturePopup := SignaturePopup{tab: t, row: m.pos.Row, Help: m.help}
	a.sig.popup = &signaturePopup
}

// signatureTyped keeps the popup in step with a typed rune: ")" closes it, a
// trigger character (re)opens it.
func (a *Core) signatureTyped(t *Tab, r rune) []Effect {
	if r == ')' {
		a.closeSignature()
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

// Overlay is the popup as a screen.Overlay: one line, the signature with the
// active parameter in its own span, anchored at the cursor. It changes
// nothing. Drawing it as cells is drawSignature's work.
func (s *SignaturePopup) Overlay() screen.Overlay {
	rs := []rune(s.Help.Label)
	pre, hi, post := rs, []rune(nil), []rune(nil)
	if h := s.Help; h.ParamStart >= 0 && h.ParamEnd <= len(rs) && h.ParamStart < h.ParamEnd {
		pre, hi, post = rs[:h.ParamStart], rs[h.ParamStart:h.ParamEnd], rs[h.ParamEnd:]
	}
	var spans []screen.Span
	for _, sp := range []screen.Span{{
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
		Style:     screen.StylePaletteHi,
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
	ln := screen.Line{
		No:     0,
		Spans:  spans,
		Marks:  nil,
		Diag:   nil,
		Guides: nil,
		Blank:  false,
		Words:  nil,
		Indent: 0,
		Band:   "",
		Dim:    false,
		Rule:   false,
		Point:  false,
		Note:   "",
		Head:   nil,
	}
	pane := ""
	var at *screen.Pos
	if s.tab != nil {
		cur := ToScreenPos(s.tab.Buf.Cur)
		pane, at = s.tab.Path(), &cur
	}
	return screen.Overlay{
		Kind:      screen.OverlaySignature,
		Lines:     []screen.Line{ln},
		Pane:      pane,
		At:        at,
		Title:     msg.Msg{Key: "", Args: nil},
		Items:     nil,
		Active:    0,
		Field:     nil,
		View:      nil,
		Hint:      msg.Msg{Key: "", Args: nil},
		CopyLabel: msg.Msg{Key: "", Args: nil},
		Images:    nil,
		Compose:   nil,
	}
}

// sigVisible reports whether the popup still belongs to the cursor's row.
func (a *Core) sigVisible() bool {
	t := a.CurText()
	return a.sig.popup != nil && t == a.sig.popup.tab && !a.FullPreview(t) && t.Buf.Cur.Row == a.sig.popup.row
}

// closeSignature hides the popup and drops replies to requests still in flight.
func (a *Core) closeSignature() {
	a.sig.popup = nil
	a.sig.seq++
}
