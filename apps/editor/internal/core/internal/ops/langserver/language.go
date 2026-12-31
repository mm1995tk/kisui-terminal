package langserver

import (
	"strings"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Language asks the language servers what the person wants to know of the text, and does
// what their answers and their popups ask of the editor.
type Language struct {
	servers *language.State
	desk    *desk.State
	files   stage.Files
	disk    stage.Disk // a file is formatted to be saved
	accepts ops.Completions
	palette *ops.Palette // the lists to pick from, and the new name
	status  *statusline.State
	edits   stage.Edits
	copies  HoverCopies
	pages   ops.WebPages // those that a server wants shown
}

// NewLanguage is the language servers with what follows from their answers.
func NewLanguage(
	servers *language.State, desk *desk.State, files stage.Files, disk stage.Disk, accepts ops.Completions,
	palette *ops.Palette, status *statusline.State, edits stage.Edits, copies HoverCopies, pages ops.WebPages,
) Language {
	return Language{
		servers: servers, desk: desk, files: files, disk: disk, accepts: accepts, palette: palette,
		status: status, edits: edits, copies: copies, pages: pages,
	}
}

// HoverCopies is what the person copies from the hover popup.
type HoverCopies struct {
	copy   ops.Copies
	ui     event.DisplayPort
	status *statusline.State
}

// NewHoverCopies is what copies from the hover popup.
func NewHoverCopies(copy ops.Copies, ui event.DisplayPort, status *statusline.State) HoverCopies {
	return HoverCopies{copy: copy, ui: ui, status: status}
}

// section copies a section of the popup. Its icon shows the copy for a moment.
func (x HoverCopies) section(o lspui.Copied) []event.Effect {
	x.copy.Text(o.Text)
	x.status.Info(msg.T(dict.Dict.CopiedHover))
	return []event.Effect{event.StartTimer{After: ops.CopiedFor, Fire: event.HoverCopiedFade{Copied: o}}}
}

// selection copies the text selected in the popup.
func (x HoverCopies) selection(o lspui.SelCopied) {
	x.copy.Text(o.Text)
	x.status.Info(msg.T1(dict.Dict.CopiedHoverSelection, utf8.RuneCountInString(o.Text)))
	x.ui.SelectionCopied()
}

// Did does what the outcomes of the language servers' part ask of the editor.
func (x Language) Did(outcomes []language.Outcome) []event.Effect {
	var effs []event.Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case language.Ask:
			effs = append(effs, event.AskServers([]language.Ask{o})...)
		case language.Show:
			effs = append(effs, x.answered(o.From, o.Outs)...)
		case language.Formatted:
			x.formatted(o.Tab, o.Save)
		case language.ShowDocument:
			effs = append(effs, x.showDocument(o.URI)...)
		case language.Failed:
			x.status.Fail(o.Err)
		}
	}
	return effs
}

// PopupsDid does what the outcomes of the popups of the language servers ask of the editor.
func (x Language) PopupsDid(outcomes []lspui.Outcome) []event.Effect {
	var none language.Server
	return x.answered(none, outcomes)
}

// answered is PopupsDid for what the server from answered: a code action goes
// back to the server that offered it.
func (x Language) answered(from language.Server, outcomes []lspui.Outcome) []event.Effect {
	var effs []event.Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case lspui.Copied:
			effs = append(effs, x.copies.section(o)...)
		case lspui.Insert:
			x.accepts.Insert(o)
		case lspui.Goto:
			x.jumpTo(o.To)
		case lspui.MoveCursor:
			b := o.In
			b.Anchor = nil
			b.SetCursor(o.To.Row, buffer.VisualCol(b.Lines[o.To.Row], o.To.Col), false)
			x.desk.Follow()
		case lspui.Pick:
			effs = append(effs, x.palette.Pick(o.Title, rowItems(o.Rows), func(i int) []event.Effect {
				return x.answered(from, o.Rows[i].Picked())
			})...)
		case lspui.SymbolsTyped:
			effs = append(effs, event.StartTimer{After: o.After, Fire: event.SymbolsSettled{Typed: o}})
		case lspui.SymbolsWanted:
			effs = append(effs, x.Did(x.servers.QuerySymbols(o, x.palette.Input().Value()))...)
		case lspui.Relist:
			if x.palette.Live() {
				x.palette.Relist(rowItems(o.Rows))
			}
		case lspui.Resolve:
			effs = append(effs, x.Did(x.servers.Resolve(from, o))...)
		case lspui.Edit:
			if x.edits.RefusedByTour() {
				return effs // what comes after builds on the edit
			}
			x.edits.Apply(o.Files)
		case lspui.Execute:
			if x.edits.RefusedByTour() {
				return effs
			}
			effs = append(effs, x.Did(x.servers.Execute(x.desk, from, o))...)
		case lspui.Notice:
			x.status.Say(o.Msg, o.Bad)
		}
	}
	return effs
}

// rowItems is rows as the palette lists them.
func rowItems(rows []lspui.Row) []palette.Item {
	items := make([]palette.Item, len(rows))
	for i, r := range rows {
		items[i] = palette.Item{
			Label:  r.Label,
			Detail: r.Detail,
			About:  r.About,
		}
	}
	return items
}

// jumpTo opens the file of l and puts the cursor at the start of its range.
func (x Language) jumpTo(l lspdata.Location) {
	x.files.GoTo(lspdata.Path(l.URI), func(t *desk.Tab) {
		p := lspdata.PosIn(t.Buf, l.Range.Start)
		t.Buf.SetCursor(p.Row, buffer.VisualCol(t.Buf.Lines[p.Row], p.Col), false)
		x.desk.Follow()
	})
}

// showDocument shows the file or the web page at uri, because a server wants it.
func (x Language) showDocument(uri string) []event.Effect {
	if !strings.HasPrefix(uri, "file:") {
		return x.pages.Open(uri)
	}
	x.files.Show(lspdata.Path(uri), nil)
	return nil
}

// Rename asks for the new name of what the cursor of t is on, and has it renamed.
func (x Language) Rename(t *desk.Tab) []event.Effect {
	if !t.IsText() {
		return nil
	}
	pos := t.Buf.Cur
	old := lspui.WordAt(t.Buf)
	return x.palette.Ask(msg.T(dict.Dict.NewName), old, func(v string) []event.Effect {
		v = strings.TrimSpace(v)
		if v == "" || v == old {
			return nil
		}
		return x.Did(x.servers.Rename(x.desk, t, pos, v))
	})
}

// CodeAction lists the quick fixes and refactorings for the selection, or
// for the cursor position when nothing is selected.
func (x Language) CodeAction() []event.Effect {
	return x.Did(x.servers.Actions(x.desk, x.desk.Editable()))
}

// WorkspaceSymbols opens a picker over the project's symbols. The language
// server does the matching: the list is asked for again as the input changes.
func (x Language) WorkspaceSymbols() []event.Effect {
	outs, ok := x.servers.OpenSymbols(x.desk, x.desk.Cur())
	if !ok {
		return x.Did(outs)
	}
	return x.palette.PickLive(msg.T(dict.Dict.SpaceWorkspaceSymbols), func(i int) []event.Effect {
		return x.PopupsDid(x.servers.Popups().Symbols().Picked(i))
	})
}

// Command carries out what a ":" command asks of the language servers.
func (x Language) Command(do excmd.LanguageDo) []event.Effect {
	switch do {
	case excmd.Format:
		return x.formatNow()
	case excmd.Signature:
		return x.Did(x.servers.Signature(x.desk, x.desk.CurText()))
	case excmd.CodeAction:
		return x.CodeAction()
	case excmd.Symbols:
		return x.Did(x.servers.DocumentSymbols(x.desk, x.desk.Cur()))
	case excmd.AllSymbols:
		return x.WorkspaceSymbols()
	case excmd.RestartLSP:
		x.disk.Servers.Restart(x.desk.All())
	}
	return nil
}

// formatted is what follows the text of t being formatted: it is saved, or the person is
// told.
func (x Language) formatted(t *desk.Tab, save bool) {
	if save {
		x.disk.Save(t)
		return
	}
	x.status.Info(msg.T(dict.Dict.Formatted))
}

// formatNow formats the current file, with its formatter or its language server, because the
// person asked for it.
func (x Language) formatNow() []event.Effect {
	if x.desk.Editable() == nil {
		return nil
	}
	return x.Did(x.servers.Format(x.desk, x.desk.Cur(), false))
}
