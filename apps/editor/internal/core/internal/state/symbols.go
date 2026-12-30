package state

import (
	"context"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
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
func (a *State) documentSymbols() []Effect {
	return a.lspRequest(a.Cur(), "documentSymbolProvider", func(ctx context.Context, c *lsp.Client, t *desk.Tab) Event {
		syms, err := c.DocumentSymbols(ctx, t.Buf.Path)
		if err != nil {
			return lspErrMsg{err: err}
		}
		return symbolsMsg{syms: syms}
	})
}

// workspaceSymbols opens a picker over the project's symbols. The language
// server does the matching: the list is asked for again as the input changes.
func (a *State) workspaceSymbols() []Effect {
	t := a.Cur()
	if t == nil || t.Kind() != desk.TabText {
		return nil
	}
	if t.Lang() == nil {
		a.status.Fail(msg.Err(dict.Dict.LSPNoServer))
		return nil
	}
	c := a.clientWith(t, "workspaceSymbolProvider")
	if c == nil {
		a.status.Fail(msg.Err(dict.Dict.SymbolsWorkspaceUnsupported))
		return nil
	}
	a.SyncLSP()
	a.lspUI.Symbols().Open()
	return a.pal.pickLive(msg.T(dict.Dict.SpaceWorkspaceSymbols), func(i int) []Effect {
		return a.lspDid(a.lspUI.Symbols().Picked(i))
	}, func(w lspui.SymbolsWanted) []Effect {
		return a.querySymbols(c, w)
	})
}

// querySymbols asks the language server c for the project's symbols that match
// the picker's input.
func (a *State) querySymbols(c *lsp.Client, w lspui.SymbolsWanted) []Effect {
	q := a.pal.Input().Value()
	return a.lspReq(func(ctx context.Context) Event {
		syms, err := c.WorkspaceSymbols(ctx, q)
		if err != nil {
			return lspErrMsg{err: err}
		}
		return workspaceSymbolsMsg{asked: w, syms: syms}
	})
}
