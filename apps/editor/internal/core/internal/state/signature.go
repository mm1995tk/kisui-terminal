package state

import (
	"context"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
)

// signatureMsg is the signature a language server answered with.
type signatureMsg lspui.SignatureReply

// signatureHelp asks the server for the signature at the cursor of t. Typing must
// not report a missing or starting server; only an explicit request does.
func (a *State) signatureHelp(t *desk.Tab, manual bool) []Effect {
	if t == nil {
		return nil
	}
	asked := a.lspUI.Sig().Ask(t.Buf, manual)
	lp := lspdata.PosOf(t.Buf, asked.Pos())
	req := func(ctx context.Context, c *lsp.Client, t *desk.Tab) Event {
		h, err := c.SignatureHelp(ctx, t.Buf.Path, lp)
		if err != nil {
			if !manual {
				return nil
			}
			return lspErrMsg{err: err}
		}
		return signatureMsg{Asked: asked, Help: h}
	}
	if manual {
		return a.lspRequest(t, "signatureHelpProvider", req)
	}
	c := a.clientWith(t, "signatureHelpProvider")
	if c == nil {
		return nil
	}
	a.SyncLSP()
	return a.lspReq(func(ctx context.Context) Event { return req(ctx, c, t) })
}

// signatureTyped keeps the popup in step with a typed rune: ")" closes it, a
// trigger character (re)opens it.
func (a *State) signatureTyped(t *desk.Tab, r rune) []Effect {
	if r == ')' {
		a.lspUI.Sig().Close()
		return nil
	}
	cs, _ := a.clientsFor(t)
	for _, c := range cs {
		if c.IsSignatureTrigger(r) {
			return a.signatureHelp(t, false)
		}
	}
	return nil
}

// sigVisible reports whether the popup still belongs to the cursor's row.
func (a *State) sigVisible() bool {
	t := a.CurText()
	return t != nil && !a.desk.FullPreview(t) && a.lspUI.Sig().On(t.Buf)
}
