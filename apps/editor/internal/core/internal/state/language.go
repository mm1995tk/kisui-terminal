package state

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/snippet"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The language servers (internal/core/internal/flow/language) in the editor: what follows
// from their answers in the files, the palette, the clipboard and the status line.

// LspTimeout is how long a RunLSP may take.
const LspTimeout = 10 * time.Second

// Language asks the language servers what the person wants to know of the text, and does
// what their answers and their popups ask of the editor.
type Language struct {
	servers *language.State
	desk    *desk.State
	files   stage.Files
	disk    stage.Disk // a file is formatted to be saved
	accepts Completions
	palette *Palette // the lists to pick from, and the new name
	status  *statusline.State
	edits   stage.Edits
	copies  HoverCopies
	pages   WebPages // those that a server wants shown
}

// language is the language servers with what follows from their answers.
func (a *State) language() Language {
	return Language{
		servers: &a.lang,
		desk:    &a.desk,
		files:   a.files(),
		disk:    a.disk(),
		accepts: a.completions(),
		palette: a.pal,
		status:  &a.status,
		edits:   a.edits(),
		copies:  a.hoverCopies(),
		pages:   a.webPages(),
	}
}

// HoverCopies is what the person copies from the hover popup.
type HoverCopies struct {
	copy   Copies
	ui     DisplayPort
	status *statusline.State
}

// hoverCopies is what copies from the hover popup.
func (a *State) hoverCopies() HoverCopies {
	return HoverCopies{copy: a.Copies(), ui: a.out.ui, status: &a.status}
}

// section copies a section of the popup. Its icon shows the copy for a moment.
func (x HoverCopies) section(o lspui.Copied) []Effect {
	x.copy.Text(o.Text)
	x.status.Info(msg.T(dict.Dict.CopiedHover))
	return []Effect{StartTimer{After: hoverCopiedFor, Fire: HoverCopiedFade{copied: o}}}
}

// selection copies the text selected in the popup.
func (x HoverCopies) selection(o lspui.SelCopied) {
	x.copy.Text(o.Text)
	x.status.Info(msg.T1(dict.Dict.CopiedHoverSelection, utf8.RuneCountInString(o.Text)))
	x.ui.SelectionCopied()
}

// runLSP has the servers asked what is in asks.
func runLSP(asks []language.Ask) []Effect {
	var effs []Effect
	for _, o := range asks {
		effs = append(effs, RunLSP{Run: func(ctx context.Context) Event {
			if r := o.Run(ctx); r != nil {
				return LSPReply{Reply: r}
			}
			return nil
		}})
	}
	return effs
}

// did does what the outcomes of the language servers' part ask of the editor.
func (x Language) did(outcomes []language.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case language.Ask:
			effs = append(effs, runLSP([]language.Ask{o})...)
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

// popupsDid does what the outcomes of the popups of the language servers ask of the editor.
func (x Language) popupsDid(outcomes []lspui.Outcome) []Effect {
	var none language.Server
	return x.answered(none, outcomes)
}

// answered is popupsDid for what the server from answered: a code action goes
// back to the server that offered it.
func (x Language) answered(from language.Server, outcomes []lspui.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case lspui.Copied:
			effs = append(effs, x.copies.section(o)...)
		case lspui.Insert:
			x.accepts.insert(o)
		case lspui.Goto:
			x.jumpTo(o.To)
		case lspui.MoveCursor:
			b := o.In
			b.Anchor = nil
			b.SetCursor(o.To.Row, buffer.VisualCol(b.Lines[o.To.Row], o.To.Col), false)
			x.desk.Follow()
		case lspui.Pick:
			effs = append(effs, x.palette.Pick(o.Title, rowItems(o.Rows), func(i int) []Effect {
				return x.answered(from, o.Rows[i].Picked())
			})...)
		case lspui.SymbolsTyped:
			effs = append(effs, StartTimer{After: o.After, Fire: symbolsSettled{typed: o}})
		case lspui.SymbolsWanted:
			effs = append(effs, x.did(x.servers.QuerySymbols(o, x.palette.Input().Value()))...)
		case lspui.Relist:
			if x.palette.Live() {
				x.palette.Relist(rowItems(o.Rows))
			}
		case lspui.Resolve:
			effs = append(effs, x.did(x.servers.Resolve(from, o))...)
		case lspui.Edit:
			if x.edits.RefusedByTour() {
				return effs // what comes after builds on the edit
			}
			x.edits.Apply(o.Files)
		case lspui.Execute:
			if x.edits.RefusedByTour() {
				return effs
			}
			effs = append(effs, x.did(x.servers.Execute(x.desk, from, o))...)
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
func (x Language) showDocument(uri string) []Effect {
	if !strings.HasPrefix(uri, "file:") {
		return x.pages.open(uri)
	}
	x.files.Show(lspdata.Path(uri), nil)
	return nil
}

// Completions puts the candidates of the completion list that are accepted into the text.
type Completions struct {
	desk    *desk.State
	keys    *editkeys.State // repeats them
	snippet *snippet.State  // fills in one that is a snippet
}

// completions is what puts an accepted candidate into the text.
func (a *State) completions() Completions {
	return Completions{desk: &a.desk, keys: &a.editKeys, snippet: &a.snip}
}

// insert puts the accepted candidate into the current tab, as a step that "." repeats.
func (x Completions) insert(in lspui.Insert) {
	b := x.desk.CurText().Buf
	x.desk.Follow()
	if in.Snippet {
		x.snippet.Start(b, in.Start, in.Text)
		return
	}
	x.keys.InsertCompletion(b, in.Start, in.Text)
}

// ---- what the person asks for ----

// rename asks for the new name of what the cursor of t is on, and has it renamed.
func (x Language) rename(t *desk.Tab) []Effect {
	if !t.IsText() {
		return nil
	}
	pos := t.Buf.Cur
	old := lspui.WordAt(t.Buf)
	return x.palette.Ask(msg.T(dict.Dict.NewName), old, func(v string) []Effect {
		v = strings.TrimSpace(v)
		if v == "" || v == old {
			return nil
		}
		return x.did(x.servers.Rename(x.desk, t, pos, v))
	})
}

// codeAction lists the quick fixes and refactorings for the selection, or
// for the cursor position when nothing is selected.
func (x Language) codeAction() []Effect {
	return x.did(x.servers.Actions(x.desk, x.desk.Editable()))
}

// workspaceSymbols opens a picker over the project's symbols. The language
// server does the matching: the list is asked for again as the input changes.
func (x Language) workspaceSymbols() []Effect {
	outs, ok := x.servers.OpenSymbols(x.desk, x.desk.Cur())
	if !ok {
		return x.did(outs)
	}
	return x.palette.pickLive(msg.T(dict.Dict.SpaceWorkspaceSymbols), func(i int) []Effect {
		return x.popupsDid(x.servers.Popups().Symbols().Picked(i))
	})
}

// command carries out what a ":" command asks of the language servers.
func (x Language) command(do excmd.LanguageDo) []Effect {
	switch do {
	case excmd.Format:
		return x.formatNow()
	case excmd.Signature:
		return x.did(x.servers.Signature(x.desk, x.desk.CurText()))
	case excmd.CodeAction:
		return x.codeAction()
	case excmd.Symbols:
		return x.did(x.servers.DocumentSymbols(x.desk, x.desk.Cur()))
	case excmd.AllSymbols:
		return x.workspaceSymbols()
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
func (x Language) formatNow() []Effect {
	if x.desk.Editable() == nil {
		return nil
	}
	return x.did(x.servers.Format(x.desk, x.desk.Cur(), false))
}

// ---- the operations ----

// completion asks what can be typed at the cursor of t: the language server, or for a
// field the App it is in.
func (a *State) completion(t *desk.Tab) []Effect {
	if a.embedded != nil && t.IsText() {
		a.Field().ask(true)
		return nil
	}
	return a.language().did(a.lang.Completion(&a.desk, t))
}

// languageOperations is the operations that ask the language servers.
var languageOperations = operations{
	"hover":                   func(a *State) []Effect { return a.language().did(a.lang.Hover(&a.desk, a.desk.Cur())) },
	"goto_definition":         func(a *State) []Effect { return a.language().did(a.lang.Definition(&a.desk, a.desk.Cur())) },
	"goto_reference":          func(a *State) []Effect { return a.language().did(a.lang.References(&a.desk, a.desk.Cur())) },
	"rename_symbol":           func(a *State) []Effect { return a.language().rename(a.desk.Editable()) },
	"code_action":             func(a *State) []Effect { return a.language().codeAction() },
	"symbol_picker":           func(a *State) []Effect { return a.language().did(a.lang.DocumentSymbols(&a.desk, a.desk.Cur())) },
	"workspace_symbol_picker": func(a *State) []Effect { return a.language().workspaceSymbols() },
	"diagnostics_picker":      func(a *State) []Effect { return a.language().did(a.lang.ListDiagnostics()) },
}
