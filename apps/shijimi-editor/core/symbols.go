package core

import (
	"context"
	"fmt"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/lsp"
)

// symbolQueryDelay is how long the input rests before workspace/symbol is
// asked again.
const symbolQueryDelay = 250 * time.Millisecond

type symbolsMsg struct {
	path string
	syms []lspdata.Symbol
}

// symbolQueryMsg fires symbolQueryDelay after an edit of the picker's input.
type symbolQueryMsg struct{ seq int }

type workspaceSymbolsMsg struct {
	seq  int
	syms []lspdata.Symbol
}

// queryLater schedules a symbolQueryMsg for the current input.
func (p *Palette) queryLater() []Effect {
	p.liveSeq++
	seq := p.liveSeq
	return []Effect{StartTimer{After: symbolQueryDelay, Fire: symbolQueryMsg{seq: seq}}}
}

// documentSymbols lists the functions, types and variables of the current file.
func (a *Core) documentSymbols() []Effect {
	return a.lspRequest("documentSymbolProvider", func(ctx context.Context, c *lsp.Client, t *Tab) Event {
		syms, err := c.DocumentSymbols(ctx, t.Buf.Path)
		if err != nil {
			return lspErrMsg{err: err}
		}
		return symbolsMsg{path: t.Buf.Path, syms: syms}
	})
}

func (a *Core) showSymbols(m symbolsMsg) []Effect {
	if len(m.syms) == 0 {
		a.Status.InfoText(msg.T("symui.none"))
		return nil
	}
	items := make([]PaletteItem, len(m.syms))
	for i, s := range m.syms {
		items[i] = PaletteItem{
			Label:   msg.S(s.Name),
			Detail:  symbolDetail(s, ""),
			matched: nil,
			index:   0,
		}
	}
	return a.Pal.Pick(msg.T("symui.title"), items, func(i int) []Effect {
		return a.jumpTo(lspdata.Location{URI: m.syms[i].URI, Range: m.syms[i].Range})
	})
}

// symbolDetail is the dim text after a symbol's name: its kind, the symbol it
// is inside, and where it is (the file too, when file is not empty).
func symbolDetail(s lspdata.Symbol, file string) msg.Msg {
	d := lspdata.SymbolKindName(s.Kind)
	if s.Container != "" {
		d = d.Add("  ", s.Container)
	}
	line := fmt.Sprintf("%d", s.Range.Start.Line+1)
	if file != "" {
		return d.Add("  ", file, ":", line)
	}
	return d.Add("  ", msg.T("symui.line", line))
}

// symbolPicker is the project symbol picker: its rows, and the server it asks.
type symbolPicker struct {
	rows   []lspdata.Symbol
	client *lsp.Client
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
	c := a.Lsp.client(t, "workspaceSymbolProvider")
	if c == nil {
		a.Status.Fail(msg.Err("symui.wsunsupported"))
		return nil
	}
	a.SyncLSP()
	a.wsPick.rows = nil
	a.wsPick.client = c
	return a.Pal.pickLive(msg.T("space.wsymbols"), func(i int) []Effect {
		if i >= len(a.wsPick.rows) {
			return nil
		}
		return a.jumpTo(lspdata.Location{URI: a.wsPick.rows[i].URI, Range: a.wsPick.rows[i].Range})
	})
}

// runSymbolQuery asks the language server for the picker's current input,
// unless the input changed again since the timer was set.
func (a *Core) runSymbolQuery(m symbolQueryMsg) []Effect {
	p := a.Pal
	c := a.wsPick.client
	if !p.Open || !p.live || m.seq != p.liveSeq || c == nil {
		return nil
	}
	q := p.Input.Value()
	return a.lspReq(func(ctx context.Context) Event {
		syms, err := c.WorkspaceSymbols(ctx, q)
		if err != nil {
			return lspErrMsg{err: err}
		}
		return workspaceSymbolsMsg{seq: m.seq, syms: syms}
	})
}

func (a *Core) showWorkspaceSymbols(m workspaceSymbolsMsg) {
	p := a.Pal
	if !p.Open || !p.live || m.seq != p.liveSeq {
		return
	}
	a.wsPick.rows = m.syms
	items := make([]PaletteItem, len(m.syms))
	for i, s := range m.syms {
		items[i] = PaletteItem{
			Label:   msg.S(s.Name),
			Detail:  symbolDetail(s, a.Rel(lspdata.Path(s.URI))),
			matched: nil,
			index:   0,
		}
	}
	p.setPickItems(items)
}
