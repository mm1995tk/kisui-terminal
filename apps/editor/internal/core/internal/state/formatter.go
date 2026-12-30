package state

import (
	"context"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/formatter"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// FormatterDoneMsg carries the output of an external formatter.
type FormatterDoneMsg struct {
	tab  *desk.Tab
	in   string // buffer text the formatter was given
	out  string
	Err  error
	save bool
}

// runFormatter formats the current buffer with the language's formatter
// command.
func (a *State) runFormatter(t *desk.Tab, f *config.Formatter, save bool) []Effect {
	in, root, name := t.Buf.Text(), a.root, a.Rel(t.Buf.Path)
	return async(func() Event {
		out, err := formatter.Run(f, root, name, in)
		return FormatterDoneMsg{tab: t, in: in, out: out, Err: err, save: save}
	})
}

// handleFormatterDone replaces only the lines the formatter changed, as one
// undo step, so the cursor and scroll stay where they were.
func (a *State) handleFormatterDone(res FormatterDoneMsg) []Effect {
	if res.Err != nil {
		a.status.Fail(res.Err)
		return nil
	}
	b := res.tab.Buf
	if b.Text() != res.in {
		a.status.Fail(msg.Err(dict.Dict.FormatterStale))
		return nil
	}
	if edit, ok := b.EditTo(res.out); ok {
		b.ApplyEdits([]buffer.Edit{edit})
	}
	if res.save {
		return shown(a.saveTab(res.tab))
	}
	a.status.Info(msg.T(dict.Dict.Formatted))
	return nil
}

type formatMsg struct {
	tab   *desk.Tab
	edits []lspdata.TextEdit
	save  bool
}

// formatNow formats the current file because the person asked for it.
func (a *State) formatNow() []Effect {
	if a.desk.Editable() == nil {
		return nil
	}
	return a.Format(false)
}

// Format formats the current file with its formatter or language server; save
// saves it afterwards.
func (a *State) Format(save bool) []Effect {
	t := a.Cur()
	if t == nil || t.Kind() != desk.TabText {
		return nil
	}
	if t.Lang() != nil && t.Lang().Formatter != nil {
		return a.runFormatter(t, t.Lang().Formatter, save)
	}
	unit := t.Buf.IndentUnit()
	return a.lspRequest(t, "documentFormattingProvider", func(ctx context.Context, c *lsp.Client, t *desk.Tab) Event {
		edits, err := c.Format(ctx, t.Buf.Path, max(1, len(unit)), unit != "\t")
		if err != nil {
			return lspErrMsg{err: err}
		}
		return formatMsg{tab: t, edits: edits, save: save}
	})
}
