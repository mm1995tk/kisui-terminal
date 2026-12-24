package core

import (
	"context"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/port/lsp"
)

// signatureMsg is the signature a language server answered with.
type signatureMsg lspui.SignatureReply

// signatureHelp asks the server for the signature at the cursor of t. Typing must
// not report a missing or starting server; only an explicit request does.
func (a *Core) signatureHelp(t *Tab, manual bool) []Effect {
	if t == nil {
		return nil
	}
	asked := a.LspUI.Sig.Ask(t.Buf, manual)
	lp := lspdata.PosOf(t.Buf, asked.Pos())
	req := func(ctx context.Context, c *lsp.Client, t *Tab) Event {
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
func (a *Core) signatureTyped(t *Tab, r rune) []Effect {
	if r == ')' {
		a.LspUI.Sig.Close()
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
func (a *Core) sigVisible() bool {
	t := a.CurText()
	return t != nil && !a.FullPreview(t) && a.LspUI.Sig.On(t.Buf)
}

// SignatureTab is the tab whose signature help is to be shown, or nil when
// none is (a completion or a hover takes its place).
func (a *Core) SignatureTab() *Tab {
	if a.LspUI.Comp == nil && !a.LspUI.Hover.Open() && a.sigVisible() {
		return a.CurText()
	}
	return nil
}
