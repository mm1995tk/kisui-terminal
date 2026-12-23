package core

import (
	"context"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/lspui"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/lsp"
)

type symbolsMsg struct{ syms []lspdata.Symbol }

// symbolQueryMsg fires a moment after an edit of the input of the project's
// symbols.
type symbolQueryMsg struct{ typed lspui.SymbolsTyped }

type workspaceSymbolsMsg struct {
	asked lspui.SymbolsWanted
	syms  []lspdata.Symbol
}

// documentSymbols lists the functions, types and variables of the current file.
func (a *Core) documentSymbols() []Effect {
	return a.lspRequest("documentSymbolProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		syms, err := c.DocumentSymbols(ctx, t.Buf.Path)
		if err != nil {
			return lspErrMsg{err: err}
		}
		return symbolsMsg{syms: syms}
	})
}

// workspaceSymbols opens a picker over the project's symbols. The language
// server does the matching: the list is asked for again as the input changes.
func (a *Core) workspaceSymbols() []Effect {
	t := a.Cur()
	if t == nil || t.Kind() != TabText {
		return nil
	}
	if t.Lang == nil {
		a.Status.Fail(msg.Err("lspui.noserver"))
		return nil
	}
	c := a.clientWith(t, "workspaceSymbolProvider")
	if c == nil {
		a.Status.Fail(msg.Err("symui.wsunsupported"))
		return nil
	}
	a.SyncLSP()
	a.symbolServer = c
	a.LspUI.Symbols.Open()
	return a.Pal.pickLive(msg.T("space.wsymbols"), func(i int) []Effect {
		return a.lspDid(a.LspUI.Symbols.Picked(i))
	})
}

// querySymbols asks the language server for the project's symbols that match
// the picker's input.
func (a *Core) querySymbols(w lspui.SymbolsWanted) []Effect {
	c, q := a.symbolServer, a.Pal.Input.Value()
	if c == nil {
		return nil
	}
	return a.lspReq(func(ctx context.Context) Event {
		syms, err := c.WorkspaceSymbols(ctx, q)
		if err != nil {
			return lspErrMsg{err: err}
		}
		return workspaceSymbolsMsg{asked: w, syms: syms}
	})
}
